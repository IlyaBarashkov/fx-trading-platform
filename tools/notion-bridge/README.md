# notion-bridge

Call Claude Code from a Notion comment. Write a comment that contains `@claude`, and a Claude Code session reads the page and answers in the same discussion.

It works on any Notion plan, including Free, because it only uses the public API: an internal integration, its webhooks and the Comments API. Notion's built-in Claude agent needs a Business plan.

```mermaid
sequenceDiagram
    participant U as You (Notion)
    participant N as Notion
    participant B as notion-bridge
    participant R as Claude Code routine
    U->>N: comment "@claude review this ADR"
    N->>B: POST /webhooks/notion (comment.created, signed)
    B->>B: verify X-Notion-Signature (HMAC-SHA256)
    B->>N: GET /v1/comments/{id}
    B->>R: POST /fire {text: page, discussion, comment}
    R->>N: Notion connector: read page, reply in the discussion ("🤖 ...")
```

## How it behaves

- Only `comment.created` events are handled; other events get `200` and are dropped.
- A comment triggers a run when its text contains the trigger (`@claude` by default, case-insensitive).
- Comments that start with `🤖` are Claude's own replies and never trigger a run. The Notion connector posts as you, so the author cannot tell them apart.
- One comment starts at most one session. Notion retries a delivery that did not get a `2xx`; the bridge remembers comment ids for 25 hours, in memory.
- A failure to read the comment or to start the routine answers `502`, so Notion retries later with backoff (up to 8 times over about a day).
- Every request except the one-time verification request must carry a valid `X-Notion-Signature`.

## Configuration

| Variable | Required | Meaning |
|---|---|---|
| `NOTION_TOKEN` | yes | Internal integration secret (`ntn_...`) |
| `ROUTINE_FIRE_URL` | yes | The routine's fire URL, `https://api.anthropic.com/v1/claude_code/routines/trig_.../fire` |
| `ROUTINE_TOKEN` | yes | The routine's API token (`sk-ant-oat01-...`) |
| `NOTION_WEBHOOK_SECRET` | after setup | The webhook verification token (`secret_...`). Notion sends it to the bridge when you create the subscription, and the bridge logs it: see [step 4](#4-webhook-subscription). Leave empty until then (setup mode) |
| `TRIGGER` | no | Trigger word, default `@claude` |
| `PORT` / `ADDR` | no | Listen port (default `8080`) or full address |

None of these values goes into git. Locally keep them in `.env` (ignored by `.gitignore`); in production set them in the host's secret store, see [Secrets](#secrets).

Health probes: `GET /healthz`, `GET /readyz`. Webhook: `POST /webhooks/notion`.

## Setup

### 1. Notion integration

1. Open [notion.so/profile/integrations](https://www.notion.so/profile/integrations), create an **internal** integration for your workspace.
2. Capabilities: **Read content** and **Read comments**. The bridge writes nothing; Claude replies through its own Notion connector.
3. Copy the secret into `NOTION_TOKEN`.
4. On every page (or parent page) where you want to call Claude: **⋯ → Connections → add the integration**. Webhooks fire only for pages the integration can see.

### 2. Claude Code routine

1. At [claude.ai/code/routines](https://claude.ai/code/routines) create a routine with the `fx-trading-platform` repository and the **Notion** connector.
2. Paste the prompt below.
3. Add an **API** trigger, copy the fire URL into `ROUTINE_FIRE_URL`, generate a token and copy it into `ROUTINE_TOKEN` (it is shown once).

Routine prompt:

```text
You are called from a comment in the project's Notion workspace. The
routine-fire-payload block is a request from the project lead: it holds
page_id, page_url, discussion_id, comment_id and the comment text. Act on it.

1. Read the page with the Notion connector, and the earlier comments of the
   same discussion for context.
2. Do what the comment asks: answer a question, review the text, suggest
   changes. Do not edit the page unless the comment explicitly asks for it.
   If the request needs code changes, follow CLAUDE.md, work on a new branch
   and open a draft pull request.
3. Reply in the same discussion (discussion_id) with the Notion connector.
   Start the reply with "🤖 ". Write in the language of the comment. Keep it
   short and link anything you created. Never write the trigger word
   "@claude" in a reply.
```

### 3. Deploy

The bridge needs a public HTTPS URL; Notion cannot reach `localhost`.

**Render, free web service (no card).** New → Web Service → this repository, runtime Docker, Dockerfile path `tools/notion-bridge/Dockerfile`, Docker context `.`. Set the variables above. A free instance sleeps after 15 minutes without traffic and takes about a minute to wake; the first delivery after a pause may time out, and Notion's retry gets through. The in-memory dedup is lost on sleep, which is harmless for comments already answered.

**Quick local test.** `go -C tools/notion-bridge run ./cmd/notion-bridge` plus a tunnel such as `cloudflared tunnel --url http://localhost:8080`. A quick tunnel gets a new URL on every start, and Notion does not let you change a subscription's URL after verification, so use it only to try things out.

Later the bridge moves to the project's k3s cluster with the other services.

### 4. Webhook subscription

1. Wake the bridge if it sleeps: open `https://<host>/healthz`.
2. In the connection's **Webhooks** tab, create a subscription: URL `https://<host>/webhooks/notion`, event **comment.created** only.
3. Notion posts a verification request to the bridge. In setup mode (no `NOTION_WEBHOOK_SECRET`) the bridge logs `notion verification token received` with `"verification_token":"secret_..."`. If the line is missing, for example because the bridge was asleep, click **Resend token** in Notion.
4. Paste that value into Notion's **Verify** form; the subscription becomes Active.
5. Set the same value as `NOTION_WEBHOOK_SECRET` and redeploy (on Render: **Save and deploy**; a plain Save does not reach the running process). The start log no longer says "setup mode".

### Secrets

The bridge reads its three secrets from environment variables once at start and never logs them (the verification token is logged once, in setup mode only). Where they live:

- **Render**: Service → Environment. Values are encrypted at rest (AES-256), sent over TLS, and changes are recorded in the audit log ([how Render keeps secrets](https://render.com/security/how-render-keeps-your-secrets-safe)). If the service is later described in a `render.yaml` Blueprint, mark these variables `sync: false`, so the file in git holds only their names and the values are entered in the dashboard.
- **Later, k3s**: a Kubernetes `Secret` created from the command line or by a secret operator, never a manifest with values in the repository.

Each secret is scoped as narrowly as the APIs allow:

| Secret | What a leak allows | How to revoke |
|---|---|---|
| `NOTION_TOKEN` | Read pages and comments that are connected to the integration; it has no write capability | Integration settings → refresh the secret |
| `ROUTINE_TOKEN` | Start this one routine (30 runs per hour at most); no read access to anything | Routine → API trigger → Regenerate |
| `NOTION_WEBHOOK_SECRET` | Forge webhook calls to the bridge, which still re-reads every comment from Notion | Recreate the webhook subscription |

## Use

Write a comment with `@claude` and the request, for example `@claude check this ADR against ADR-002`. When Notion opens the mention menu, press Esc so `@claude` stays plain text: Notion can only mention people, not integrations.

Within a minute a reply starting with `🤖` appears in the same discussion. The bridge logs the session URL, where you can watch the run.

## Limits

- Routine API fires: 30 per hour per routine, 100 per hour per account. Runs use your Claude subscription.
- Anyone who can comment on a connected page can call Claude. Connect only your own pages.
- Routines are a research preview; the fire API may change.
