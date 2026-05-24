package logging

import (
	"io"
	"log/slog"
	"os"
)

// LoggerBuilder holds the configuration state dynamically as it's being built.
type LoggerBuilder struct {
	level     slog.Level
	format    LogFormat
	enableWeb bool
	output    io.Writer // Adding flexibility for custom outputs
}

// NewBuilder initializes a builder with sensible defaults.
func NewBuilder() *LoggerBuilder {
	return &LoggerBuilder{
		level:  slog.LevelInfo,
		format: FormatHuman,
		output: os.Stdout,
	}
}

// WithLevel sets the minimum logging severity.
func (b *LoggerBuilder) WithLevel(level slog.Level) *LoggerBuilder {
	b.level = level
	return b
}

// WithFormat configures whether output is optimized for machines (JSON) or humans.
func (b *LoggerBuilder) WithFormat(format LogFormat) *LoggerBuilder {
	b.format = format
	return b
}

// WithOutput allows overriding stdout (great for testing or file logging).
func (b *LoggerBuilder) WithOutput(w io.Writer) *LoggerBuilder {
	b.output = w
	return b
}

// EnableWeb Sink activates the upcoming WebSocket/TCP pipeline stub.
func (b *LoggerBuilder) EnableWebSink() *LoggerBuilder {
	b.enableWeb = true
	return b
}

// Build compiles the configuration and constructs the final unified slog.Logger.
func (b *LoggerBuilder) Build() *slog.Logger {
	var activeHandlers []slog.Handler
	opts := &slog.HandlerOptions{Level: b.level}

	// 1. Build the primary output handler
	var primaryHandler slog.Handler
	switch b.format {
	case FormatJSON:
		// If MachineHandler expects os.Stdout inside its constructor,
		// you might want to refactor NewMachineHandler to accept an io.Writer!
		primaryHandler = NewMachineHandler(opts)
	case FormatHuman:
		primaryHandler = NewHumanHandler(b.output, opts)
	default:
		primaryHandler = slog.NewTextHandler(b.output, opts)
	}
	activeHandlers = append(activeHandlers, primaryHandler)

	// 2. Web Sink Handler
	if b.enableWeb {
		activeHandlers = append(activeHandlers, NewWebSinkStub(opts))
	}

	// Fuse handlers together using your existing MultiHandler
	combinedHandler := NewMultiHandler(activeHandlers...)
	return slog.New(combinedHandler)
}
