package logging

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"sync"
	"time"
)

// ==============================================================================
// 1. MACHINE HANDLER
// ==============================================================================

type MachineHandler struct {
	next slog.Handler
}

func NewMachineHandler(opts *slog.HandlerOptions) *MachineHandler {
	if opts == nil {
		opts = &slog.HandlerOptions{}
	}
	opts.AddSource = true
	return &MachineHandler{next: slog.NewJSONHandler(os.Stdout, opts)}
}

func (m *MachineHandler) Enabled(ctx context.Context, lvl slog.Level) bool {
	return m.next.Enabled(ctx, lvl)
}

func (m *MachineHandler) Handle(ctx context.Context, r slog.Record) error {
	return m.next.Handle(ctx, r)
}

func (m *MachineHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &MachineHandler{next: m.next.WithAttrs(attrs)}
}

func (m *MachineHandler) WithGroup(name string) slog.Handler {
	return &MachineHandler{next: m.next.WithGroup(name)}
}

// ==============================================================================
// 2. HUMAN HANDLER
// ==============================================================================

type HumanHandler struct {
	mu    *sync.Mutex
	out   io.Writer
	opts  slog.HandlerOptions
	attrs []slog.Attr
}

func NewHumanHandler(out io.Writer, opts *slog.HandlerOptions) *HumanHandler {
	if opts == nil {
		opts = &slog.HandlerOptions{}
	}
	return &HumanHandler{mu: &sync.Mutex{}, out: out, opts: *opts}
}

func (h *HumanHandler) Enabled(_ context.Context, level slog.Level) bool {
	minLevel := slog.LevelInfo
	if h.opts.Level != nil {
		minLevel = h.opts.Level.Level()
	}
	return level >= minLevel
}

func (h *HumanHandler) Handle(ctx context.Context, r slog.Record) error {
	h.mu.Lock()
	defer h.mu.Unlock()

	timeStr := r.Time.Format(time.RFC3339)
	if r.Time.IsZero() {
		timeStr = time.Now().Format(time.RFC3339)
	}

	buf := fmt.Sprintf("[%s] %s: %s", timeStr, r.Level.String(), r.Message)
	r.Attrs(func(a slog.Attr) bool {
		buf += fmt.Sprintf(" | %s=%v", a.Key, a.Value.Any())
		return true
	})
	buf += "\n"

	_, err := io.WriteString(h.out, buf)
	return err
}

func (h *HumanHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &HumanHandler{mu: h.mu, out: h.out, opts: h.opts, attrs: append(h.attrs, attrs...)}
}

func (h *HumanHandler) WithGroup(name string) slog.Handler {
	return h
}
