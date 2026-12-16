# CLAUDE.md

Rules for AI agents working in this repository. Read this first; it is short on purpose.

## Project

Real-time FX quotes and order execution platform in Go, built as a portfolio and learning project. The lead (Ilya) comes from Node.js and is learning Go: explain Go-specific choices, and compare with Node.js when it helps.

- Services: `market-data`, `order`, `account`, `gateway` in `services/<name>`; shared code in `pkg/`.
- Inter-service calls are gRPC; external API is REST through grpc-gateway plus gRPC.
- Storage: Postgres (pgx, sqlc, goose) is the source of truth; Redis is a cache and idempotency store only.
- Decisions live in Notion ADRs. Do not contradict an Accepted ADR; propose a new ADR instead (skill `adr`).
- Talk to the lead in Russian. Code, comments, commit messages and PR descriptions are in English.

## Layout

```
go.work                       Go workspace, one module per service + pkg
pkg/<package>/                shared module, small focused packages (app, money, outbox, ...)
services/<name>/cmd/<name>/   main package: wiring only, run() error pattern
services/<name>/internal/     all service code, private to the service
tools/<name>/                 developer tooling outside the product (e.g. notion-bridge)
proto/                        protobuf contracts (buf)
deploy/                       Kubernetes manifests
```

New service: use skill `new-service`. New RPC or message: skill `proto-gen`. Schema change: skill `db-migration`.

## Go style

Follow Effective Go, Go Code Review Comments and the Google Go Style Guide. In this repo specifically:

- `context.Context` is the first parameter of anything that does I/O or may block. Never store it in a struct. Never call `context.Background()` below `main`.
- Errors: return them, wrap with `fmt.Errorf("doing x: %w", err)`, check with `errors.Is`/`errors.As`. No `panic` for expected failures. Error strings are lowercase, no trailing punctuation.
- Money and prices: `decimal` only, never `float32`/`float64`. Store as `NUMERIC` in Postgres.
- Every mutating RPC accepts an idempotency key. Cross-service events go through the transactional outbox, never a direct publish inside a request.
- Interfaces are declared by the consumer, kept small, and only when there are two implementations or a test needs a fake. Accept interfaces, return structs.
- Every goroutine has a clear owner and exit path (context cancel, closed channel, `errgroup`). No fire-and-forget.
- Logging: `log/slog` with typed attributes (`slog.String`, `slog.Int`), `*Context` methods when a ctx is in scope. No `fmt.Println` in services.
- Package names: short, singular, no `util`, `common`, `helpers`, `models`.
- Configuration from environment variables, read once in `main`, passed down as structs.
- Prefer the standard library. Adding a dependency needs a one-line justification in the PR.

## Tests

- Table-driven tests with `t.Run`, `t.Parallel()` where safe, `t.Context()` for contexts.
- Tests sit next to the code (`foo_test.go`). Use the external `_test` package for public API tests.
- Integration tests that need Postgres or Redis use testcontainers-go and the `integration` build tag.
- Every bug fix starts with a failing test.
- `make test` runs everything with `-race`; it must pass before you finish.

## Workflow

1. Work from a Linear issue (`EXC-<n>`). Branch name: `exc-<n>-short-slug`.
2. Keep PRs small and focused: one issue, one PR.
3. Before finishing: `make check` (lint + test + build) must pass. The Stop hook runs lint and tests for you and will send you back if they fail.
4. Commits follow Conventional Commits: `feat:`, `fix:`, `refactor:`, `test:`, `docs:`, `chore:`, `ci:`. Imperative mood, subject under 72 characters, body says why. Reference the issue: `Refs EXC-12`.
5. PR description: what and why, how it was checked, links to the Linear issue, ADR and learning page.
6. Never push to `main`, never force-push a shared branch, never skip hooks with `--no-verify`.

## Learning page per stage (required)

Each PR that introduces a new topic (a new library, pattern or language feature) ships with a page in Notion under "Учебник Go", written in Russian with the skill `learning-page`: what was done, which Go features and techniques were used with code from the PR, the Node.js equivalent and the key difference, common mistakes, exercises. Link the page in the PR description. A PR with a new topic and no learning page is not done.

## Commands

```sh
make check    # lint + test + build (same as CI)
make lint     # golangci-lint v2 over every module
make test     # go test -race over every module
make fmt      # gofmt + goimports
make tidy     # go mod tidy everywhere + go work sync
```
