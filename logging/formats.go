package logging

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"sync"
	"time"
)

// bufPool recycles byte slices to achieve zero allocations on hot log paths.
var bufPool = sync.Pool{
	New: func() any {
		b := make([]byte, 0, 1024)
		return &b
	},
}

// ==============================================================================
// 1. JSON HANDLER
// ==============================================================================

type JSONHandler struct {
	next slog.Handler
}

func NewJSONHandler(out io.Writer, opts *slog.HandlerOptions) *JSONHandler {
	if opts == nil {
		opts = &slog.HandlerOptions{}
	}
	opts.AddSource = true
	return &JSONHandler{next: slog.NewJSONHandler(out, opts)}
}

func (j *JSONHandler) Enabled(ctx context.Context, lvl slog.Level) bool {
	return j.next.Enabled(ctx, lvl)
}

func (j *JSONHandler) Handle(ctx context.Context, r slog.Record) error {
	return j.next.Handle(ctx, r)
}

func (j *JSONHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &JSONHandler{next: j.next.WithAttrs(attrs)}
}

func (j *JSONHandler) WithGroup(name string) slog.Handler {
	return &JSONHandler{next: j.next.WithGroup(name)}
}

// ==============================================================================
// 2. TEXT HANDLER
// ==============================================================================

type TextHandler struct {
	mu             *sync.Mutex
	out            io.Writer
	opts           slog.HandlerOptions
	groupPrefix    string
	preformattedWg []byte
}

func NewTextHandler(out io.Writer, opts *slog.HandlerOptions) *TextHandler {
	if opts == nil {
		opts = &slog.HandlerOptions{}
	}
	return &TextHandler{mu: &sync.Mutex{}, out: out, opts: *opts}
}

func (t *TextHandler) Enabled(_ context.Context, level slog.Level) bool {
	minLevel := slog.LevelInfo
	if t.opts.Level != nil {
		minLevel = t.opts.Level.Level()
	}
	return level >= minLevel
}

func (t *TextHandler) Handle(ctx context.Context, r slog.Record) error {
	bufPtr := bufPool.Get().(*[]byte)
	buf := (*bufPtr)[:0]
	defer func() {
		// Guard against abnormal memory leak/high-watermark bloat
		if cap(buf) <= 4096 {
			*bufPtr = buf
			bufPool.Put(bufPtr)
		}
	}()

	timeStr := r.Time.Format(time.RFC3339)
	if r.Time.IsZero() {
		timeStr = time.Now().Format(time.RFC3339)
	}

	buf = append(buf, '[')
	buf = append(buf, timeStr...)
	buf = append(buf, "] "...)
	buf = append(buf, r.Level.String()...)
	buf = append(buf, ": "...)
	buf = append(buf, r.Message...)

	if len(t.preformattedWg) > 0 {
		buf = append(buf, t.preformattedWg...)
	}

	r.Attrs(func(a slog.Attr) bool {
		buf = append(buf, " | "...)
		if t.groupPrefix != "" {
			buf = append(buf, t.groupPrefix...)
		}
		buf = append(buf, a.Key...)
		buf = append(buf, '=')
		buf = append(buf, fmt.Sprint(a.Value.Any())...)
		return true
	})
	buf = append(buf, '\n')

	t.mu.Lock()
	defer t.mu.Unlock()
	_, err := t.out.Write(buf)
	return err
}

func (t *TextHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	if len(attrs) == 0 {
		return t
	}

	cloned := &TextHandler{
		mu:          t.mu,
		out:         t.out,
		opts:        t.opts,
		groupPrefix: t.groupPrefix,
	}

	// Create completely isolated backing slice allocations to prevent multi-thread data races
	cloned.preformattedWg = make([]byte, len(t.preformattedWg), len(t.preformattedWg)+128)
	copy(cloned.preformattedWg, t.preformattedWg)

	for _, a := range attrs {
		cloned.preformattedWg = append(cloned.preformattedWg, " | "...)
		if t.groupPrefix != "" {
			cloned.preformattedWg = append(cloned.preformattedWg, t.groupPrefix...)
		}
		cloned.preformattedWg = append(cloned.preformattedWg, a.Key...)
		cloned.preformattedWg = append(cloned.preformattedWg, '=')
		cloned.preformattedWg = append(cloned.preformattedWg, fmt.Sprint(a.Value.Any())...)
	}
	return cloned
}

func (t *TextHandler) WithGroup(name string) slog.Handler {
	if name == "" {
		return t
	}
	cloned := &TextHandler{
		mu:             t.mu,
		out:            t.out,
		opts:           t.opts,
		groupPrefix:    t.groupPrefix + name + ".",
		preformattedWg: make([]byte, len(t.preformattedWg)),
	}
	copy(cloned.preformattedWg, t.preformattedWg)
	return cloned
}
