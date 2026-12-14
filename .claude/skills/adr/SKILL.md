---
name: adr
description: Draft an Architecture Decision Record in the project's Notion ADR database. Use when a significant technical choice is made or an existing decision needs to change.
---

# Architecture Decision Record

ADRs live in Notion, database "ADR — архитектурные решения" under the page "FX Trading Platform".

- Data source: `collection://4360fc1c-ac98-8174-89db-000bca6eb817`
- Properties: `Название` (title), `Статус` (Proposed | Accepted | Superseded | Rejected), `Дата` (date), `Область` (architecture, data, infra, observability, process), `Linear` (URL). `Номер` is assigned automatically (ADR-N).

## When to write one

A choice that is costly to reverse or that a reviewer would ask "why?" about: a new dependency or datastore, a protocol, a consistency model, a deployment approach, a cross-service contract.

## Steps

1. Search the ADR database first (Notion search) for an existing decision on the topic. If one exists and is Accepted, the new ADR supersedes it: mention it and set the old one to Superseded only after the lead accepts.
2. Create a page in the data source with the Notion MCP `create-pages` tool, in Russian, `Статус: Proposed`, today's date, the area, and the Linear issue URL if there is one.
3. Body sections (same as the database template "Новое решение"):
   - **Контекст**: the problem and the forces at play.
   - **Рассмотренные варианты**: a table with at least two real alternatives, pros and cons.
   - **Решение**: "Мы выбираем ..., потому что ...".
   - **Последствия**: positive, negative and risks, when to revisit.
   - **Для собеседования**: how to explain the decision in one minute.
4. Link the ADR in the PR description. Only the lead changes the status to Accepted.
