# Go Foundation

`go-foundation` is a modular internal framework providing high-performance, secure, and observable backend building blocks. Built 100% on the Go standard library with zero third-party dependencies, it ensures fast compilation, minimal maintenance overhead, and long-term backward compatibility.

## Core Design Principles

* **Zero Dependencies:** Uses only Go's built-in standard library tools (`log/slog`, `net/http` 1.22+, `crypto/tls`) to protect against dependency drift and supply-chain vulnerabilities.
* **Mutual TLS (mTLS) By Default:** Encrypts and validates all service-to-service communication out of the box using strict certificate verification.
* **Unified Request Lifecycles:** Uses Go contexts across all clients and servers to manage timeout propagation, cancellations, and distributed tracing IDs.

---

## Architecture & Module Layout

This repository is organized as a **Multi-Module Monorepo**. Every folder below represents an independent package with its own `go.mod` file. This allows applications to import *only* the specific packages they need, keeping final binaries lean.

```text
go-foundation/
├── context/               # Type-safe context keys for tracing and request lifecycles
├── telemetry/             # Native metrics counters and trace-id generation helpers
├── security/              # Pure crypto/tls configs for mTLS and token parsing
├── logging/               # Structured logging (slog + websocket streaming adapter)
├── database/
│   └── sqlite/            # Cgo-free SQLite pooler optimized for WAL-mode concurrency
├── clients/               # Outbound network clients that inject trace/security headers
│   ├── http/              # net/http.Client wrapper with optimized connection pooling
│   ├── rpc/               # Sub-modules for grpc and json-rpc network clients
│   ├── websocket/         # Outbound websocket dialer and byte-framing handler
│   └── mcp/               # Model Context Protocol client engine
└── servers/               # Inbound network servers enforcing security and metrics
    ├── http/              # net/http.Server bootstrap with standard middleware chains
    ├── rpc/               # Sub-modules for grpc and json-rpc server loops
    ├── websocket/         # Persistent connection tracker and HTTP hijacker
    └── mcp/               # JSON-RPC 2.0 Model Context Protocol over stdio or HTTP/SSE

```

---

## Local Development Workflow

Because each component is its own isolated Go module, this project uses **Go Workspaces** to let you write and test changes across multiple packages simultaneously without editing individual `go.mod` files.

### 1. Workspace Initialization

When cloning this repository for the first time, run the following command to generate your local workspace configuration:

`make init`

This runs the root `./setup.sh` script, which scans your directories and automatically builds a `go.work` file linking all modules together.

> **Note:** The `go.work` and `go.work.sum` files are strictly for local development and are excluded from source control via the `.gitignore` file.

### 2. Available Commands

Manage all packages simultaneously using simple, unified `make` shortcuts:

* **Validate Everything:** `make all` (Initializes workspace, tidies dependencies, formats code, runs static analysis, and executes tests).
* **Format & Lint:** `make fmt` or `make vet`
* **Run All Tests:** `make test` (Executes all module unit tests with the Go race detector enabled).
* **Reset Environment:** `make clean` (Wipes local `go.work` buffers and cleans up test artifact outputs).

---

## Documentation Index

For implementation details, code examples, and specific configuration options, see the detailed documentation inside the `/docs` folder:

### Core Packages

* 📘 **[docs/core/context-lifecycle.md](https://www.google.com/search?q=https://github.com/joshua-weigand/go-foundation/blob/main/docs/core/context-lifecycle.md)**: Request context rules, timeout management, and metadata injection.
* 📘 **[docs/core/security-auth.md](https://www.google.com/search?q=https://github.com/joshua-weigand/go-foundation/blob/main/docs/core/security-auth.md)**: Configuring mTLS certificates, CA validation, and token authentication middleware.
* 📘 **[docs/core/telemetry-metrics.md](https://www.google.com/search?q=https://github.com/joshua-weigand/go-foundation/blob/main/docs/core/telemetry-metrics.md)**: Creating thread-safe metrics counters and outputting data for Prometheus scraping.

### Logs & Storage

* 💾 **[docs/storage/sqlite-concurrency.md](https://www.google.com/search?q=https://github.com/joshua-weigand/go-foundation/blob/main/docs/storage/sqlite-concurrency.md)**: Database connection tuning, turning on Write-Ahead Logging (WAL), and preventing database locks.
* 🪵 **[docs/logging/websocket-pipeline.md](https://www.google.com/search?q=https://github.com/joshua-weigand/go-foundation/blob/main/docs/logging/websocket-pipeline.md)**: Custom `slog.Handler` architecture and streaming structured logs over WebSockets.

### Networking (Clients & Servers)

* 🌐 **[docs/network/http-routing.md](https://www.google.com/search?q=https://github.com/joshua-weigand/go-foundation/blob/main/docs/network/http-routing.md)**: Writing routes using Go 1.22+ path wildcards, building middleware chains, and managing client connection pools.
* ⚡ **[docs/network/rpc-protocols.md](https://www.google.com/search?q=https://github.com/joshua-weigand/go-foundation/blob/main/docs/network/rpc-protocols.md)**: Bootstrapping native gRPC listeners and using standard library `net/rpc/jsonrpc` streams.
* 🤖 **[docs/network/mcp-ai-agents.md](https://www.google.com/search?q=https://github.com/joshua-weigand/go-foundation/blob/main/docs/network/mcp-ai-agents.md)**: Setting up JSON-RPC 2.0 Model Context Protocol layers over standard-IO or HTTP/SSE pipelines for AI tools.

---

## Tagging & Releases

Because packages are isolated in subdirectories, Git tags must be prefixed with the specific module path so the Go toolchain can resolve dependencies correctly when imported by other applications:

```bash
# Tagging a release for the database/sqlite module
git tag database/sqlite/v1.0.0
git push origin database/sqlite/v1.0.0

# Tagging a release for the clients/http module
git tag clients/http/v1.1.2
git push origin clients/http/v1.1.2

```