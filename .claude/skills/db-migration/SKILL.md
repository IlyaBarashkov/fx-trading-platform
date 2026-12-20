---
name: db-migration
description: Create a Postgres schema migration for a service and update its data access code. Use when a table, column, index or query changes.
---

# Database migration

Each service owns its own schema in one Postgres instance. The data access library and migration tool (EF Core migrations, or Npgsql + Dapper with plain SQL migrations) are chosen in the data access ADR. If that ADR is not Accepted yet, stop and ask the lead instead of picking one.

## Schema rules (any tool)

- Money: `NUMERIC(20,8)`, mapped to `decimal`. Never `REAL`/`DOUBLE PRECISION`.
- Timestamps: `TIMESTAMPTZ NOT NULL DEFAULT now()`, mapped to `DateTimeOffset` in UTC.
- IDs: `UUID` (v7, `Guid.CreateVersion7()`) or `BIGINT GENERATED ALWAYS AS IDENTITY`.
- Idempotency: a `UNIQUE` constraint on the idempotency key where requests are deduplicated.
- Outbox: the outbox table is written in the same transaction as the business change.
- Large tables: `CREATE INDEX CONCURRENTLY` in its own migration, outside a transaction.
- Never edit a migration that is already on `main`; add a new one. Every migration can be rolled back.

## Steps

1. Create the migration with the tool from the ADR, named `<Timestamp>_<PascalCaseDescription>`.
2. Review the generated or written SQL by hand: types, constraints, indexes, the down migration.
3. Update the data access code and its tests.
4. Add or update an integration test (Testcontainers for .NET, `[Trait("Category", "Integration")]`) that applies all migrations up and back down on a real Postgres.
5. `make check`, then `dotnet test --solution FxTrading.slnx -- --filter-trait "Category=Integration"` when Docker is available.

## Done when

Up and down both apply cleanly, the SQL was reviewed, tests pass.
