package logging

import (
	"context"
	"fmt"
	"log/slog"
)

// LogFormat defines the output layout format of the logs.
type LogFormat string

const (
	FormatJSON   LogFormat = "json"
	FormatText   LogFormat = "text"
	FormatLogfmt LogFormat = "logfmt"
)

// Version exposes the current build tag of the framework.
func Version() string {
	return "1.0.0"
}

// MultiHandler routes a single log record to multiple underlying slog.Handlers.
type MultiHandler struct {
	handlers []slog.Handler
}

func NewMultiHandler(handlers ...slog.Handler) *MultiHandler {
	return &MultiHandler{handlers: handlers}
}

func (m *MultiHandler) Enabled(ctx context.Context, lvl slog.Level) bool {
	for _, h := range m.handlers {
		if h.Enabled(ctx, lvl) {
			return true
		}
	}
	return false
}

func (m *MultiHandler) Handle(ctx context.Context, r slog.Record) error {
	var errs []error
	for _, h := range m.handlers {
		if h.Enabled(ctx, r.Level) {
			// Isolating handler routing failures preserves multi-sink reliability
			if err := h.Handle(ctx, r); err != nil {
				errs = append(errs, err)
			}
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("multi-handler write anomalies occurred: %v", errs)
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
