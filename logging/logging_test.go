package logging

import (
	"bufio"
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"strings"
	"testing"
)

// captureStdout runs a logging function and captures whatever it writes to os.Stdout.
// captureStdout runs a logging function and captures whatever it writes to os.Stdout.
func captureStdout(t *testing.T, logFunc func()) string {
	t.Helper()

	oldStdout := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("failed to create pipe: %v", err)
	}
	os.Stdout = w

	outChan := make(chan string)
	// Read the pipe in a separate goroutine so writing doesn't block indefinitely
	go func() {
		var buf strings.Builder
		scanner := bufio.NewScanner(r)
		for scanner.Scan() {
			buf.WriteString(scanner.Text())
			buf.WriteByte('\n')
		}
		// Handle any potential scanning errors before transmitting results
		if err := scanner.Err(); err != nil {
			t.Errorf("stdout pipe scanning encountered an unexpected error: %v", err)
		}
		outChan <- buf.String()
	}()

	// Execute the logging logic
	logFunc()

	// Restore stdout and close the writer to trigger EOF on the reader
	w.Close()
	os.Stdout = oldStdout

	return <-outChan
}

func TestHumanHandler(t *testing.T) {
	t.Run("formats log line cleanly with structural attributes", func(t *testing.T) {
		output := captureStdout(t, func() {
			logger := NewLogger(Config{
				Level:  slog.LevelInfo,
				Format: FormatHuman,
			})
			logger.Info("user logged in", slog.String("user_id", "usr_123"))
		})

		// Verify structural components exist in our custom text layout
		if !strings.Contains(output, "INFO: user logged in") {
			t.Errorf("expected level and message format missing. Got:\n%s", output)
		}
		if !strings.Contains(output, "user_id=usr_123") {
			t.Errorf("expected explicit attribute missing. Got:\n%s", output)
		}
	})

	t.Run("respects configured log level filtering", func(t *testing.T) {
		output := captureStdout(t, func() {
			logger := NewLogger(Config{
				Level:  slog.LevelWarn, // Mute Info and Debug
				Format: FormatHuman,
			})
			logger.Info("this should be muted")
			logger.Warn("this should be visible")
		})

		if strings.Contains(output, "this should be muted") {
			t.Error("found INFO log that should have been filtered out by WARN level threshold")
		}
		if !strings.Contains(output, "this should be visible") {
			t.Error("expected WARN log line was missing entirely")
		}
	})
}

func TestMachineHandler(t *testing.T) {
	t.Run("outputs valid json metadata for loki ingestion", func(t *testing.T) {
		output := captureStdout(t, func() {
			logger := NewLogger(Config{
				Level:  slog.LevelInfo,
				Format: FormatJSON,
			})
			logger.Info("api request received", slog.Int("status", 200))
		})

		// Parse the output line back into a generic map to validate true JSON structures
		var data map[string]interface{}
		if err := json.Unmarshal([]byte(output), &data); err != nil {
			t.Fatalf("machine handler failed to output valid JSON: %v. Got:\n%s", err, output)
		}

		// Verify structured fields
		if data["level"] != "INFO" {
			t.Errorf("expected level to be INFO, got %v", data["level"])
		}
		if data["msg"] != "api request received" {
			t.Errorf("expected msg field to match, got %v", data["msg"])
		}
		if data["status"] != float64(200) { // JSON numbers unmarshal as float64
			t.Errorf("expected custom structural attribute 'status' to be 200, got %v", data["status"])
		}

		// Verify that AddSource compilation tracking properties exist
		source, ok := data["source"].(map[string]interface{})
		if !ok {
			t.Fatal("expected 'source' metadata object block is missing")
		}
		if _, hasFile := source["file"]; !hasFile {
			t.Error("expected compiled source file path tracking key missing")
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

		// Bootstrapping with EnableWeb: true activates our MultiHandler fan-out loop
		logger := NewLogger(Config{
			Level:     slog.LevelDebug,
			Format:    FormatHuman,
			EnableWeb: true,
		})

		ctx := context.Background()
		logger.Log(ctx, slog.LevelInfo, "testing pipeline multiplexer abstraction")
	})
}
