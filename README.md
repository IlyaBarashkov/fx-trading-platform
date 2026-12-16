# fx-trading-platform

[![CI](https://github.com/IlyaBarashkov/fx-trading-platform/actions/workflows/ci.yml/badge.svg)](https://github.com/IlyaBarashkov/fx-trading-platform/actions/workflows/ci.yml)

A real-time FX quotes and order execution platform written in Go. It is a portfolio and learning project: production practices first, built in two-week sprints by one lead and a team of AI coding agents.

## Architecture

```mermaid
flowchart LR
    client([Clients]) -- REST / gRPC --> gateway
    feed([Quote provider]) -- WebSocket --> md[market-data]
    gateway -- gRPC --> order
    gateway -- gRPC --> account
    gateway -- gRPC stream --> md
    order -- gRPC stream --> md
    order -- gRPC --> account
    md --> redis[(Redis)]
    md --> pg[(Postgres)]
    order --> pg
    account --> pg
```

| Service | Responsibility |
|---|---|
| `market-data` | Ingests quotes over WebSocket, streams them over gRPC, keeps the latest price in Redis |
| `order` | Accepts, validates and executes orders against current quotes |
| `account` | Balances, margin, money movements |
| `gateway` | Public REST API via grpc-gateway, plus gRPC |

Engineering rules: money is always `decimal`, never `float`; every mutating call is idempotent; cross-service events go through a transactional outbox; every service is observable (OpenTelemetry) and shuts down gracefully.

## Stack

Go 1.27 · gRPC + grpc-gateway · buf · Postgres (pgx, sqlc, goose) · Redis · OpenTelemetry → Grafana Cloud · Docker images in GHCR · kind + Tilt locally · k3s + Argo CD in production · GitHub Actions.

## Repository layout

```
.
├── go.work            # Go workspace: one module per service plus shared pkg
├── pkg/               # shared module: process lifecycle, later money, outbox, telemetry
├── services/
│   ├── market-data/   # cmd/<service> is the entry point, internal/ is private
│   ├── order/
│   ├── account/
│   └── gateway/
├── tools/
│   └── notion-bridge/ # call Claude Code from Notion comments (@claude)
├── proto/             # gRPC contracts (buf)
├── deploy/            # Kubernetes manifests, Argo CD apps
├── docs/
└── .github/workflows/ # CI: lint, test, build
```

## Getting started

Requirements: Go 1.27+, [golangci-lint v2](https://golangci-lint.run/welcome/install/), make.

```sh
make help     # list targets
make check    # lint + test + build, the same as CI
make build    # binaries in ./bin
./bin/market-data   # health probes on :8081/healthz and /readyz
```

## Roadmap

| Sprint | Goal |
|---|---|
| 0 | Repository, CI, Claude Code harness, process, ADRs |
| 1–2 | `market-data`: WebSocket ingest, gRPC streaming |
| 3–4 | `order`, `account`, `gateway` |
| 5–6 | Deployment to k3s, observability, SLOs, load tests and pprof |

## License

[MIT](LICENSE)
