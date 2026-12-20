// Package app holds the process lifecycle of notion-bridge: an HTTP server
// with health probes and graceful shutdown. It used to be the shared pkg/app
// module of the Go services; it moved here when the platform switched to
// .NET (ADR-6).
package app
