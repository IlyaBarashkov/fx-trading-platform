module github.com/IlyaBarashkov/fx-trading-platform/services/market-data

go 1.27

toolchain go1.27.5

require github.com/IlyaBarashkov/fx-trading-platform/pkg v0.0.0

// Resolves the shared module outside the workspace (Docker builds, go mod tidy).
replace github.com/IlyaBarashkov/fx-trading-platform/pkg => ../../pkg
