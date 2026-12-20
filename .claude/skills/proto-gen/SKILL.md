---
name: proto-gen
description: Add or change gRPC/protobuf contracts in proto/ and generate C# code with Grpc.Tools, including gRPC JSON transcoding REST mappings. Use when an RPC, message or service API changes.
---

# Protobuf contracts and code generation

Contracts live in `proto/`. Tooling: [buf](https://buf.build) for formatting, lint and breaking-change checks; C# code is generated at build time by `Grpc.Tools` from `<Protobuf>` items in the `.csproj`, so nothing generated is committed. REST for external clients comes from `Microsoft.AspNetCore.Grpc.JsonTranscoding` and `google.api.http` annotations.

## Layout

```
proto/
  buf.yaml                         # module, lint (STANDARD), breaking (FILE), dep on googleapis
  fx/<service>/v1/<service>.proto
src/Services/<Name>/FxTrading.<Name>/FxTrading.<Name>.csproj
  <Protobuf Include="../../../../proto/fx/<service>/v1/*.proto" ProtoRoot="../../../../proto" GrpcServices="Server" />
```

Clients reference the same files with `GrpcServices="Client"`. Package naming: `fx.<service>.v1`, `option csharp_namespace = "FxTrading.Contracts.<Service>.V1";`.

## Steps

1. If `proto/buf.yaml` does not exist yet, create it (version v2, lint `STANDARD`, breaking `FILE`, `deps: [buf.build/googleapis/googleapis]`). Add `Grpc.AspNetCore` (and `Microsoft.AspNetCore.Grpc.JsonTranscoding` for the gateway) to `Directory.Packages.props` with a justification in the PR.
2. Edit or add `.proto` files. Rules:
   - Never reuse or renumber a field; delete with `reserved`.
   - Money and prices are `string` decimals (or a `Decimal` message), never `double`. Convert to `decimal` at the edge.
   - Mutating RPCs carry `string idempotency_key = 1;`.
   - Streams: server streaming for quotes; document backpressure behaviour in a comment.
   - External RPCs get `google.api.http` annotations for JSON transcoding.
3. `cd proto && buf format -w && buf lint`.
4. `buf breaking --against '.git#branch=main,subdir=proto'`. A breaking change needs a new version package (`v2`) or an explicit OK from the lead.
5. Add or update the `<Protobuf>` items, implement the generated `<Service>.<Service>Base` class, map it with `app.MapGrpcService<T>()`.
6. Test the service in memory with `WebApplicationFactory<Program>` and a `GrpcChannel` over the factory's handler.
7. `make check`.

## Done when

`buf lint` and `buf breaking` pass, the service builds with the generated code, tests cover the new RPC, `make check` passes.
