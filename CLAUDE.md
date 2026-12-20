# CLAUDE.md

Rules for AI agents working in this repository. Read this first; it is short on purpose.

## Project

Real-time FX quotes and order execution platform in C# on .NET 10 (LTS), built as a portfolio and learning project for a Senior .NET role in fintech. The lead (Ilya) comes from TypeScript/Node.js (6+ years) and PHP, with some Unity, and is learning C#: explain C#- and .NET-specific choices, and compare with TypeScript/Node.js when it helps.

- Services: `MarketData`, `Order`, `Account`, `Gateway` in `src/Services/<Name>`; shared code in `src/BuildingBlocks`.
- Inter-service calls are gRPC (`Grpc.AspNetCore`); the external API is REST through gRPC JSON transcoding, plus gRPC.
- Storage: Postgres is the source of truth; Redis is a cache and idempotency store only. Data access library and migrations: see the data access ADR.
- Decisions live in Notion ADRs. Do not contradict an Accepted ADR; propose a new ADR instead (skill `adr`). The stack switch from Go is ADR-6.
- Talk to the lead in Russian. Code, comments, commit messages and PR descriptions are in English.

## Layout

```
FxTrading.slnx                        the solution: every project is listed here
global.json                           pins the .NET SDK and the test runner
Directory.Build.props                 compiler and analyzer settings for every project
Directory.Packages.props              every NuGet version (Central Package Management)
src/BuildingBlocks/FxTrading.*/       shared libraries (hosting, later money, outbox, telemetry)
src/Services/<Name>/FxTrading.<Name>/ one ASP.NET Core project per service; Program.cs is wiring only
tests/FxTrading.<Project>.Tests/      one test project per project under test
tools/notion-bridge/                  developer tooling outside the product (Go, see its README)
proto/                                protobuf contracts (buf)
deploy/                               Kubernetes manifests
```

New service: skill `new-service`. New RPC or message: skill `proto-gen`. Schema change: skill `db-migration`.

## C# style

Follow the .NET Framework Design Guidelines and the C# coding conventions from Microsoft Learn. In this repo specifically:

- Nullable reference types are on and warnings are errors. Do not silence a warning with `!` or `#pragma` without a comment that says why.
- Async all the way: I/O methods are `async Task`/`ValueTask`, named `...Async`, and take a `CancellationToken` as the last parameter. Pass it down. Never `.Result`, `.Wait()` or `async void` (except event handlers).
- Errors: exceptions for unexpected failures; expected business outcomes (rejected order, insufficient margin) are return values (a result type or a `OneOf`-style record), not exceptions. Never catch `Exception` without rethrowing or logging it with context. Guard public arguments with `ArgumentNullException.ThrowIfNull` and friends.
- Money and prices: `decimal` only, never `double`/`float`. Store as `NUMERIC` in Postgres, send as a string or a dedicated message in proto.
- Every mutating RPC accepts an idempotency key. Cross-service events go through the transactional outbox, never a direct publish inside a request.
- Dependency injection through the built-in container. Constructor injection (primary constructors are fine). Register in an `Add<Feature>` extension method next to the feature. No service locator (`IServiceProvider` in business code).
- Interfaces only when there are two implementations or a test needs a fake. Classes are `sealed` by default; types are `internal` unless another project needs them.
- Prefer `record`/`record struct` for immutable data and DTOs, `required`/`init` for construction, pattern matching and switch expressions over long `if` chains.
- Background work runs in a `BackgroundService` or a `Channel<T>` consumer with a clear owner and stops on the host's `CancellationToken`. No fire-and-forget `Task.Run`.
- Logging: `ILogger<T>` with message templates (`"Order {OrderId} filled"`), never string interpolation in log calls. Prefer `[LoggerMessage]` source-generated methods on hot paths. No `Console.WriteLine` in services.
- Configuration: `appsettings.json` + environment variables, bound to options classes (`IOptions<T>`) with validation on start. No `Environment.GetEnvironmentVariable` in business code.
- One type per file, file-scoped namespaces, namespace = folder path. No `Utils`, `Helpers`, `Common`, `Models` namespaces.
- Prefer the base class library and Microsoft.Extensions.*. Adding a NuGet package needs a one-line justification in the PR, and its version goes to `Directory.Packages.props`.

## Tests

- xUnit v3 on Microsoft.Testing.Platform. `[Fact]` for one case, `[Theory]` + `[InlineData]`/`[MemberData]` for tables (the analogue of table-driven tests). Name tests `Method_Condition_Result`.
- Pass `TestContext.Current.CancellationToken` to async calls in tests.
- HTTP and gRPC endpoints are tested in memory with `WebApplicationFactory<Program>`.
- Integration tests that need Postgres or Redis use Testcontainers for .NET and carry `[Trait("Category", "Integration")]`.
- Every bug fix starts with a failing test.
- `make test` must pass before you finish.

## Workflow

1. Work from a Linear issue (`EXC-<n>`). Branch name: `exc-<n>-short-slug`.
2. Keep PRs small and focused: one issue, one PR.
3. Before finishing: `make check` (format check + build + test) must pass. The Stop hook runs it for you and will send you back if it fails.
4. Commits follow Conventional Commits: `feat:`, `fix:`, `refactor:`, `test:`, `docs:`, `chore:`, `ci:`. Imperative mood, subject under 72 characters, body says why. Reference the issue: `Refs EXC-12`.
5. PR description: what and why, how it was checked, links to the Linear issue, ADR and learning page.
6. Never push to `main`, never force-push a shared branch, never skip hooks with `--no-verify`.

## Learning page per stage (required)

Each PR that introduces a new topic (a new library, pattern or language feature) ships with a page in Notion under "Учебник C#", written in Russian with the skill `learning-page`: what was done, which C# and .NET features were used with code from the PR, the TypeScript/Node.js equivalent and the key difference, common mistakes, exercises. Link the page in the PR description. A PR with a new topic and no learning page is not done.

## Commands

```sh
make check    # format check + build + test (same as CI)
make fmt      # dotnet format: whitespace, style and analyzer fixes
make lint     # dotnet format --verify-no-changes
make build    # dotnet build, warnings are errors
make test     # dotnet test over the solution
make cover    # tests with Cobertura coverage in ./coverage
dotnet run --project src/Services/MarketData/FxTrading.MarketData   # probes on :8081/healthz and /readyz
```
