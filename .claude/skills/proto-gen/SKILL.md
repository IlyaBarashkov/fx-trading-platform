---
name: proto-gen
description: Add or change gRPC/protobuf contracts in proto/ and regenerate Go code with buf, including grpc-gateway REST mappings. Use when an RPC, message or service API changes.
---

# Protobuf contracts and code generation

Contracts live in `proto/`, generated Go code in the `gen` module. Tooling: [buf](https://buf.build) for lint, breaking-change checks and generation; plugins `protoc-gen-go`, `protoc-gen-go-grpc`, `protoc-gen-grpc-gateway`, `protoc-gen-openapiv2`.

## Layout

```
proto/
  buf.yaml                      # module, lint (STANDARD) and breaking (FILE) rules
  buf.gen.yaml                  # plugins and output to ../gen
  fx/<service>/v1/<service>.proto
gen/                            # separate Go module, added to go.work, never edited by hand
```

Package naming: `fx.<service>.v1`, `option go_package = "github.com/IlyaBarashkov/fx-trading-platform/gen/fx/<service>/v1;<service>v1";`.

## Steps

1. If `proto/buf.yaml` does not exist yet, create `buf.yaml` (version v2, lint `STANDARD`, breaking `FILE`) and `buf.gen.yaml` (managed mode, plugins above, `out: ../gen`, `opt: paths=source_relative`), and a `gen/go.mod` registered with `go work use ./gen`.
2. Edit or add `.proto` files. Rules:
   - Never reuse or renumber a field; delete with `reserved`.
   - Money and prices are `string` decimals (or a `Decimal` message), never `double`.
   - Mutating RPCs carry `string idempotency_key = 1;`.
   - Streams: server streaming for quotes; document backpressure behaviour in a comment.
   - External RPCs get `google.api.http` annotations for grpc-gateway.
3. `cd proto && buf format -w && buf lint`.
4. `buf breaking --against '.git#branch=main,subdir=proto'`. A breaking change needs a new version package (`v2`) or an explicit OK from the lead.
5. `buf generate`, then `make tidy` and `make check`.
6. Commit `.proto` and generated code in the same commit.

## Done when

`buf lint` and `buf breaking` pass, generated code is committed, `make check` passes.
