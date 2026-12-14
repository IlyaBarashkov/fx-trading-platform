---
name: db-migration
description: Create a Postgres schema migration with goose and update sqlc queries for a service. Use when a table, column, index or query changes.
---

# Database migration

Each service owns its own schema. Tools: [goose](https://github.com/pressly/goose) for SQL migrations, [sqlc](https://sqlc.dev) to generate typed Go from SQL, pgx/v5 as the driver.

## Layout per service

```
services/<name>/internal/store/
  migrations/                  # NNNNN_description.sql, embedded with //go:embed
  queries/*.sql                # sqlc queries
  sqlc.yaml
  db/                          # sqlc output, never edited by hand
```

## Steps

1. Create the file: `goose -dir services/<name>/internal/store/migrations create <snake_case_description> sql`. Use sequential numbering (`goose fix` if needed).
2. Write both `-- +goose Up` and `-- +goose Down`. Rules:
   - Money: `NUMERIC(20,8)`, never `REAL`/`DOUBLE PRECISION`.
   - Timestamps: `TIMESTAMPTZ NOT NULL DEFAULT now()`.
   - IDs: `UUID` (v7 generated in Go) or `BIGINT GENERATED ALWAYS AS IDENTITY`.
   - Idempotency: a `UNIQUE` constraint on the idempotency key where requests are deduplicated.
   - Large tables: `CREATE INDEX CONCURRENTLY` in its own migration with `-- +goose NO TRANSACTION`.
   - Never edit a migration that is already on `main`; add a new one.
3. Update `queries/*.sql`, then `sqlc generate` in the store directory.
4. Add or update an integration test (testcontainers-go, `//go:build integration`) that applies migrations up and down.
5. `make check` and `go test -tags integration ./services/<name>/...` when Docker is available.

## Done when

Up and down both apply cleanly, generated code is committed, tests pass.
