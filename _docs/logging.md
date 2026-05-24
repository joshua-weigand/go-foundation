# Developer Guide: Logging Framework Features & Capabilities

This guide provides practical usage snippets and sample outputs to demonstrate the features of this structured logging framework. Built on top of Go's `log/slog`, it supports custom high-performance text styling, standard JSON formatting with automated source location tracking, multi-handler distribution, and high-throughput asynchronous delivery channels.

---

## 1. Fluent Builder & Output Formats

The `LoggerBuilder` manages configuration fluently and supports three structural output layouts: **Text**, **JSON**, and **Logfmt**.

### Text Layout (`FormatText`)

A custom, high-performance terminal layout that utilizes a reusable byte pool (`sync.Pool`) to eliminate allocations on hot paths.

```go
package main

import (
	"log/slog"
	"os"
	"yourproject/logging"
)

func main() {
	logger := logging.NewBuilder().
		WithFormat(logging.FormatText).
		WithLevel(slog.LevelInfo).
		WithOutput(os.Stdout).
		Build()

	logger.Info("user authentication successful", slog.String("user_id", "usr_9482"))
}

```

**Sample Output:**

```text
[2026-05-24T13:25:50-06:00] INFO: user authentication successful | user_id=usr_9482

```

### JSON Layout (`FormatJSON`)

Serializes log records natively into structured JSON objects. It automatically forces `AddSource = true` to inject caller source code coordinates (`file`, `line`, `function`) into every payload.

```go
package main

import (
	"log/slog"
	"os"
	"yourproject/logging"
)

func main() {
	logger := logging.NewBuilder().
		WithFormat(logging.FormatJSON).
		WithLevel(slog.LevelInfo).
		WithOutput(os.Stdout).
		Build()

	logger.Info("database cache synchronized", slog.Int("keys_evicted", 142))
}

```

**Sample Output:**

```json
{"time":"2026-05-24T13:25:50-06:00","level":"INFO","source":{"function":"main.main","file":"/app/main.go","line":14},"msg":"database cache synchronized","keys_evicted":142}

```

### Logfmt Layout (`FormatLogfmt`)

Outputs standard, space-delimited structured syntax optimized for cloud-native scrapers.

```go
package main

import (
	"log/slog"
	"os"
	"yourproject/logging"
)

func main() {
	logger := logging.NewBuilder().
		WithFormat(logging.FormatLogfmt).
		WithLevel(slog.LevelInfo).
		WithOutput(os.Stdout).
		Build()

	logger.Info("service mesh gateway heartbeat", slog.String("status", "healthy"))
}

```

**Sample Output:**

```text
time=2026-05-24T13:25:50-06:00 level=INFO msg="service mesh gateway heartbeat" status=healthy

```

---

## 2. Centralized Ingestion & Metadata Tagging

The framework provides specific bindings for inserting infrastructure-level tracking context across log lines, optimized for metrics and filtering engines like **Grafana Loki**.

```go
package main

import (
	"log/slog"
	"os"
	"yourproject/logging"
)

func main() {
	logger := logging.NewBuilder().
		WithFormat(logging.FormatJSON).
		WithSystemLabels("production", "payment-api"). // Adds env, service, and framework version
		WithLabel("region", "us-west-2").             // Adds permanent custom metadata
		WithOutput(os.Stdout).
		Build()

	logger.Warn("circuit breaker tripped", slog.String("dependency", "auth-service"))
}

```

**Sample Output:**

```json
{"time":"2026-05-24T13:25:50-06:00","level":"WARN","source":{"function":"main.main","file":"/app/main.go","line":15},"msg":"circuit breaker tripped","env":"production","service":"payment-api","version":"1.0.0","region":"us-west-2","dependency":"auth-service"}

```

---

## 3. Scoped Contexts & Attribute Grouping

Isolate downstream domain execution states cleanly by extending the log instance into sub-groups or attaching static contextual fields.

```go
package main

import (
	"log/slog"
	"os"
	"yourproject/logging"
)

func main() {
	logger := logging.NewBuilder().WithFormat(logging.FormatText).WithOutput(os.Stdout).Build()

	// Create a sub-logger isolated for a distinct HTTP request thread
	reqLogger := logger.WithGroup("http").With(
		slog.String("trace_id", "tx_abc123"),
		slog.String("method", "POST"),
	)

	reqLogger.Info("handling client request")
	reqLogger.Error("read timeout from origin upstream", slog.Int("status_code", 504))
}

```

**Sample Output:**

```text
[2026-05-24T13:25:50-06:00] INFO: handling client request | http.trace_id=tx_abc123 | http.method=POST
[2026-05-24T13:25:50-06:00] ERROR: read timeout from origin upstream | http.trace_id=tx_abc123 | http.method=POST | http.status_code=504

```

---

## 4. High-Throughput Non-Blocking Async Delivery

The `AsyncHandler` decouples application execution paths from high-latency network I/O streams. It uses an internal channel worker buffer; if the buffer channel reaches capacity, it drops messages silently to guarantee that logging under extreme loads never degrades live application latency.

```go
package main

import (
	"log/slog"
	"os"
	"yourproject/logging"
)

func main() {
	// Initialize your base concrete targets (e.g. JSON to stdout)
	baseHandler := logging.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})

	// Wrap within the thread-safe AsyncHandler with a fixed ring buffer channel size (e.g., 4096 entries)
	asyncHandler := logging.NewAsyncHandler(baseHandler, 4096)
	logger := slog.New(asyncHandler)

	logger.Info("high-frequency event dispatched", slog.String("topic", "telemetry-stream"))
}

```

**Sample Output:**

```json
{"time":"2026-05-24T13:25:50-06:00","level":"INFO","source":{"function":"main.main","file":"/app/main.go","line":16},"msg":"high-frequency event dispatched","topic":"telemetry-stream"}

```

---

## 5. Multi-Sink Pipeline Multiplexing

The framework includes a multiplexer (`MultiHandler`) that accepts an arbitrary set of handlers. This allows you to split output pathways (such as printing human-readable text to `Stdout` while concurrently processing structured network operations asynchronously).

```go
package main

import (
	"log/slog"
	"os"
	"yourproject/logging"
)

func main() {
	opts := &slog.HandlerOptions{Level: slog.LevelDebug}

	// Sink A: Human-readable standard debugging text to terminal console output
	consoleSink := logging.NewTextHandler(os.Stdout, opts)

	// Sink B: Asynchronous, non-blocking JSON formatting directed to a persistent tracking file
	logFile, _ := os.OpenFile("server.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	fileSink := logging.NewAsyncHandler(logging.NewJSONHandler(logFile, opts), 2048)

	// Combine sinks into a single pipeline engine
	combinedHandler := logging.NewMultiHandler(consoleSink, fileSink)
	logger := slog.New(combinedHandler)

	logger.Info("system state change broadcast complete", slog.String("state", "active"))
}

```

**Console Target Output (`os.Stdout`):**

```text
[2026-05-24T13:25:50-06:00] INFO: system state change broadcast complete | state=active

```

**File Target Output (`server.log`):**

```json
{"time":"2026-05-24T13:25:50-06:00","level":"INFO","source":{"function":"main.main","file":"/app/main.go","line":21},"msg":"system state change broadcast complete","state":"active"}

```