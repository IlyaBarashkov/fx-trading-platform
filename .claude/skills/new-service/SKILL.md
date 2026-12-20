---
name: new-service
description: Scaffold a new ASP.NET Core service in this .NET monorepo (project, Program.cs, solution entry, test project, CI pick-up). Use when asked to add or create a service.
---

# Scaffold a new service

Creates `src/Services/<Name>/FxTrading.<Name>` the same way the existing four services are built. Input: a service name in PascalCase (for example `Risk`) and its HTTP port.

## Steps

1. Check that `src/Services/<Name>` does not exist and the port is free (existing: Gateway 8080, MarketData 8081, Order 8082, Account 8083).
2. Copy `src/Services/Order/FxTrading.Order` to `src/Services/<Name>/FxTrading.<Name>` and rename the `.csproj`. Update the comment in the `.csproj` to say what the service owns.
3. Set the port in `appsettings.json` (`Urls`) and `Properties/launchSettings.json`.
4. Keep `Program.cs` as wiring only: `AddServiceDefaults()`, feature registrations (`builder.Services.Add<Feature>()`), `MapServiceDefaults()`, endpoint mapping.
5. Add a test project `tests/FxTrading.<Name>.Tests` by copying `tests/FxTrading.MarketData.Tests` (change the project reference and the namespace). Keep the health probe test.
6. Register both: `dotnet sln FxTrading.slnx add src/Services/<Name>/FxTrading.<Name>/FxTrading.<Name>.csproj tests/FxTrading.<Name>.Tests/FxTrading.<Name>.Tests.csproj`. CI builds the solution, so no workflow change is needed.
7. Run `dotnet restore` to create `packages.lock.json` for the new projects and commit the lock files.
8. Run `make check`.
9. Update the services table in `README.md`.
10. If the service owns data or a new responsibility, draft an ADR (skill `adr`).

## Done when

- `make check` passes and `dotnet run --project src/Services/<Name>/FxTrading.<Name>` answers on `/healthz` and `/readyz`.
- README lists the service.
