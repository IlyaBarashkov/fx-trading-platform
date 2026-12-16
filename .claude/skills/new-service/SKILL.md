---
name: new-service
description: Scaffold a new Go service in this monorepo (module, cmd entry point, internal package, workspace, Makefile and CI pick-up). Use when asked to add or create a service.
---

# Scaffold a new service

Creates `services/<name>` the same way the existing four services are built. Input: a service name in kebab-case (for example `risk`) and its ops port.

## Steps

1. Check that `services/<name>` does not exist and the port is free (existing: gateway 8080, market-data 8081, order 8082, account 8083).
2. Create `services/<name>/go.mod`. Copy `services/order/go.mod`, change the module path to `github.com/IlyaBarashkov/fx-trading-platform/services/<name>`. Keep the `go`, `toolchain`, `require` and `replace` lines.
3. Create `services/<name>/cmd/<name>/main.go` by copying `services/order/cmd/order/main.go` and replacing the name, description and default `OPS_ADDR` port. Keep the `run() error` pattern and `signal.NotifyContext`.
4. Create `services/<name>/internal/doc.go` with a package comment explaining what the service owns.
5. Register the module: `go work use ./services/<name>`, then `make tidy`.
6. Run `make check`. CI discovers modules from `go.work`, so no workflow change is needed.
7. Update the services table in `README.md`.
8. If the service owns data or a new responsibility, draft an ADR (skill `adr`).

## Done when

- `make check` passes and `./bin/<name>` answers on `/healthz`.
- README lists the service.
