package logging

import (
	"context"
	"io"
	"log/slog"
	"os"
)

// LogFormat defines the output layout format of the logs.
type LogFormat string

const (
	FormatJSON  LogFormat = "json"
	FormatHuman LogFormat = "human"
)

// Config holds the configuration setup for the foundation logger.
type Config struct {
	Level     slog.Level
	Format    LogFormat
	EnableWeb bool // Placeholder configuration for the upcoming web sink
}

// MultiHandler routes a single log record to multiple underlying slog.Handlers.
type MultiHandler struct {
	handlers []slog.Handler
}

func Version() string {
	return "1.0.0"
}

func NewMultiHandler(handlers ...slog.Handler) *MultiHandler {
	return &MultiHandler{handlers: handlers}
}

func (m *MultiHandler) Enabled(ctx context.Context, lvl slog.Level) bool {
	// If any underlying handler cares about this level, let it through
	for _, h := range m.handlers {
		if h.Enabled(ctx, lvl) {
			return true
		}
	}
	return false
}

func (m *MultiHandler) Handle(ctx context.Context, r slog.Record) error {
	for _, h := range m.handlers {
		if h.Enabled(ctx, r.Level) {
			if err := h.Handle(ctx, r.Clone()); err != nil {
				return err
			}
		}
	}
	return nil
}

func (m *MultiHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	nextHandlers := make([]slog.Handler, len(m.handlers))
	for i, h := range m.handlers {
		nextHandlers[i] = h.WithAttrs(attrs)
	}
	return &MultiHandler{handlers: nextHandlers}
}

func (m *MultiHandler) WithGroup(name string) slog.Handler {
	nextHandlers := make([]slog.Handler, len(m.handlers))
	for i, h := range m.handlers {
		nextHandlers[i] = h.WithGroup(name)
	}
	return &MultiHandler{handlers: nextHandlers}
}

// NewLogger instantiates the highly abstract pipeline based on configuration.
func NewLogger(cfg Config) *slog.Logger {
	var activeHandlers []slog.Handler

	// 1. Build the primary stdout handler
	var stdoutHandler slog.Handler
	opts := &slog.HandlerOptions{Level: cfg.Level}

	switch cfg.Format {
	case FormatJSON:
		stdoutHandler = NewMachineHandler(opts)
	case FormatHuman:
		// Falling back to our custom human-readable console handler
		stdoutHandler = NewHumanHandler(os.Stdout, opts)
	default:
		stdoutHandler = slog.NewTextHandler(os.Stdout, opts)
	}
	activeHandlers = append(activeHandlers, stdoutHandler)

	// 2. STUB: Web Sink Handler
	if cfg.EnableWeb {
		activeHandlers = append(activeHandlers, NewWebSinkStub(opts))
	}

	// Fuse them together into a unified multi-handler
	combinedHandler := NewMultiHandler(activeHandlers...)
	return slog.New(combinedHandler)
}

// NewWebSinkStub acts as a temporary placeholder for our WebSocket pipeline.
func NewWebSinkStub(opts *slog.HandlerOptions) slog.Handler {
	// For now, it just discards writes silently until we implement the TCP Hijacker
	return slog.NewJSONHandler(io.Discard, opts)
}
