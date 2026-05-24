package logging

import (
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
	"time"
)

func TestTextHandler(t *testing.T) {
	t.Run("formats log line cleanly with structural attributes", func(t *testing.T) {
		var buf strings.Builder

		logger := NewBuilder().
			WithFormat(FormatText).
			WithLevel(slog.LevelInfo).
			WithOutput(&buf).
			Build()

		logger.Info("user logged in", slog.String("user_id", "usr_123"))
		output := buf.String()

		if !strings.Contains(output, "INFO: user logged in") {
			t.Errorf("expected level and message format missing. Got:\n%s", output)
		}
		if !strings.Contains(output, "user_id=usr_123") {
			t.Errorf("expected explicit attribute missing. Got:\n%s", output)
		}
	})

	t.Run("respects configured log level filtering", func(t *testing.T) {
		var buf strings.Builder

		logger := NewBuilder().
			WithFormat(FormatText).
			WithLevel(slog.LevelWarn).
			WithOutput(&buf).
			Build()

		logger.Info("this should be muted")
		logger.Warn("this should be visible")
		output := buf.String()

		if strings.Contains(output, "this should be muted") {
			t.Error("found INFO log that should have been filtered out by WARN level threshold")
		}
		if !strings.Contains(output, "this should be visible") {
			t.Error("expected WARN log line was missing entirely")
		}
	})

	t.Run("formats nested groups correctly", func(t *testing.T) {
		var buf strings.Builder
		logger := NewBuilder().WithFormat(FormatText).WithOutput(&buf).Build()

		subLogger := logger.WithGroup("request").With("request_id", "req_abc")
		subLogger.Info("processed")

		output := buf.String()
		if !strings.Contains(output, "request.request_id=req_abc") {
			t.Errorf("expected text group formatting missing. Got:\n%s", output)
		}
	})
}

func TestJSONHandler(t *testing.T) {
	t.Run("outputs valid json metadata for loki ingestion", func(t *testing.T) {
		var buf strings.Builder

		logger := NewBuilder().
			WithFormat(FormatJSON).
			WithLevel(slog.LevelInfo).
			WithOutput(&buf).
			Build()

		logger.Info("api request received", slog.Int("status", 200))
		output := buf.String()

		var data map[string]interface{}
		if err := json.Unmarshal([]byte(output), &data); err != nil {
			t.Fatalf("JSON handler failed to output valid JSON: %v. Got:\n%s", err, output)
		}

		if data["level"] != "INFO" {
			t.Errorf("expected level to be INFO, got %v", data["level"])
		}
		if data["msg"] != "api request received" {
			t.Errorf("expected msg field to match, got %v", data["msg"])
		}
		if data["status"] != float64(200) {
			t.Errorf("expected custom structural attribute 'status' to be 200, got %v", data["status"])
		}

		source, ok := data["source"].(map[string]interface{})
		if !ok {
			t.Fatal("expected 'source' metadata object block is missing")
		}
		if _, hasFile := source["file"]; !hasFile {
			t.Error("expected compiled source file path tracking key missing")
		}
	})
}

func TestGrafanaLokiLabels(t *testing.T) {
	t.Run("attaches system and custom labels onto logfmt output", func(t *testing.T) {
		var buf strings.Builder

		logger := NewBuilder().
			WithFormat(FormatLogfmt).
			WithSystemLabels("staging", "auth-service").
			WithLabel("cluster", "us-east-1").
			WithOutput(&buf).
			Build()

		logger.Info("handshake initiated", slog.String("ip", "10.0.0.1"))
		output := buf.String()

		expectedKeys := []string{
			"level=INFO",
			"msg=\"handshake initiated\"",
			"env=staging",
			"service=auth-service",
			"cluster=us-east-1",
			"ip=10.0.0.1",
		}

		for _, key := range expectedKeys {
			if !strings.Contains(output, key) {
				t.Errorf("expected logfmt key-value pair %q missing from output:\n%s", key, output)
			}
		}
	})
}

func TestAsyncHandler(t *testing.T) {
	t.Run("processes network pipeline logs out-of-band without dropping lines", func(t *testing.T) {
		var buf strings.Builder

		baseHandler := NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelInfo})
		asyncHandler := NewAsyncHandler(baseHandler, 10)
		logger := slog.New(asyncHandler)

		logger.Info("async payload processing verified", slog.String("queue", "kafka-0"))

		var output string
		for i := 0; i < 10; i++ {
			output = buf.String()
			if strings.Contains(output, "async payload processing verified") {
				break
			}
			time.Sleep(5 * time.Millisecond)
		}

		if output == "" {
			t.Fatal("timeout reached: async background worker failed to flush record down stream")
		}

		if !strings.Contains(output, `"msg":"async payload processing verified"`) {
			t.Errorf("expected log string missing from async handler engine out. Got:\n%s", output)
		}
		if !strings.Contains(output, `"queue":"kafka-0"`) {
			t.Errorf("structural attribute validation tracking context block broken. Got:\n%s", output)
		}
	})

	t.Run("preserves contextual variations across cloned sub-loggers without mixing up fields", func(t *testing.T) {
		var buf strings.Builder
		baseHandler := NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelInfo})
		asyncHandler := NewAsyncHandler(baseHandler, 20)
		rootLogger := slog.New(asyncHandler)

		workerA := rootLogger.With(slog.String("worker_id", "A"))
		workerB := rootLogger.With(slog.String("worker_id", "B"))

		workerA.Info("processing job")
		workerB.Info("processing job")

		var output string
		for i := 0; i < 20; i++ {
			output = buf.String()
			if strings.Count(output, "processing job") >= 2 {
				break
			}
			time.Sleep(5 * time.Millisecond)
		}

		if !strings.Contains(output, `"worker_id":"A"`) || !strings.Contains(output, `"worker_id":"B"`) {
			t.Errorf("cloned async handlers bled contexts or missed attribute injection. Got:\n%s", output)
		}
	})
}

func TestMultiHandlerStubs(t *testing.T) {
	t.Run("running with web sink enabled does not crash application flow", func(t *testing.T) {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("multi-handler pipeline panicked when routing to active stubs: %v", r)
			}
		}()

		logger := NewBuilder().
			WithFormat(FormatText).
			WithLevel(slog.LevelDebug).
			EnableWebSink().
			Build()

		ctx := context.Background()
		logger.Log(ctx, slog.LevelInfo, "testing pipeline multiplexer abstraction")
	})
}
