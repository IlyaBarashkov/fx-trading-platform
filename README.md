# fx-trading-platform

[![CI](https://github.com/IlyaBarashkov/fx-trading-platform/actions/workflows/ci.yml/badge.svg)](https://github.com/IlyaBarashkov/fx-trading-platform/actions/workflows/ci.yml)

A real-time FX quotes and order execution platform written in C# on .NET 10. It is a portfolio and learning project: production practices first, built in two-week sprints by one lead and a team of AI coding agents.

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
| `MarketData` | Ingests quotes over WebSocket, streams them over gRPC, keeps the latest price in Redis |
| `Order` | Accepts, validates and executes orders against current quotes |
| `Account` | Balances, margin, money movements |
| `Gateway` | Public REST API via gRPC JSON transcoding, plus gRPC |

Engineering rules: money is always `decimal`, never `float`; every mutating call is idempotent; cross-service events go through a transactional outbox; every service is observable (OpenTelemetry) and shuts down gracefully.

The platform started in Go and moved to .NET in Sprint 0; the reasons are in ADR-6 (Notion).

## Stack

C# 14 / .NET 10 LTS · ASP.NET Core · gRPC (Grpc.AspNetCore) + JSON transcoding · buf · Postgres · Redis · xUnit v3 + Testcontainers · OpenTelemetry → Grafana Cloud · Docker images in GHCR · kind + Tilt locally · k3s + Argo CD in production · GitHub Actions.

## Repository layout

```
.
├── FxTrading.slnx             # the solution
├── global.json                # pinned .NET SDK and test runner
├── Directory.Build.props      # compiler and analyzer settings for every project
├── Directory.Packages.props   # every NuGet version in one place
├── src/
│   ├── BuildingBlocks/        # shared code: hosting defaults, later money, outbox, telemetry
│   └── Services/
│       ├── MarketData/
│       ├── Order/
│       ├── Account/
│       └── Gateway/
├── tests/                     # one xUnit project per project under test
├── tools/
│   └── notion-bridge/         # call Claude Code from Notion comments (@claude), Go
├── proto/                     # gRPC contracts (buf)
├── deploy/                    # Kubernetes manifests, Argo CD apps
├── docs/
└── .github/workflows/         # CI: format, build, test
```

## Getting started

Requirements: [.NET SDK 10](https://dotnet.microsoft.com/download/dotnet/10.0), make. Go 1.27+ only for `tools/notion-bridge`.

```sh
make help     # list targets
make check    # format check + build + test, the same as CI
dotnet run --project src/Services/MarketData/FxTrading.MarketData   # probes on :8081/healthz and /readyz
```

## Roadmap

| Sprint | Goal |
|---|---|
| 0 | Repository, CI, Claude Code harness, process, ADRs |
| 1–2 | `market-data`: WebSocket ingest, gRPC streaming |
| 3–4 | `order`, `account`, `gateway` |
| 5–6 | Deployment to k3s, observability, SLOs, load tests and profiling (dotnet-trace, dotnet-counters) |

## License

[MIT](LICENSE)
