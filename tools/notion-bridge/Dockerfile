# Build from the repository root:
#   docker build -f tools/notion-bridge/Dockerfile -t notion-bridge .
FROM golang:1.27 AS build
WORKDIR /src
COPY tools/notion-bridge/ tools/notion-bridge/
WORKDIR /src/tools/notion-bridge
# The module is self-contained: no workspace, no replace directives.
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/notion-bridge ./cmd/notion-bridge

# distroless/static has CA certificates for HTTPS calls and nothing else.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/notion-bridge /notion-bridge
EXPOSE 8080
ENTRYPOINT ["/notion-bridge"]
