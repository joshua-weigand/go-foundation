package logging

import (
	"context"
	"io"
	"log/slog"
	"os"
)

// LoggerBuilder manages configuration state fluently.
type LoggerBuilder struct {
	level     slog.Level
	format    LogFormat
	enableWeb bool
	output    io.Writer
	attrs     []slog.Attr
}

// NewBuilder initializes a builder instance with solid defaults.
func NewBuilder() *LoggerBuilder {
	return &LoggerBuilder{
		level:  slog.LevelInfo,
		format: FormatText,
		output: os.Stdout,
	}
}

// WithLevel sets the runtime recording threshold level.
func (b *LoggerBuilder) WithLevel(level slog.Level) *LoggerBuilder {
	b.level = level
	return b
}

// WithFormat adjusts the core output rendering architecture.
func (b *LoggerBuilder) WithFormat(format LogFormat) *LoggerBuilder {
	b.format = format
	return b
}

// WithOutput overrides standard console rendering target streams.
func (b *LoggerBuilder) WithOutput(w io.Writer) *LoggerBuilder {
	b.output = w
	return b
}

// EnableWebSink registers the underlying TCP placeholder multiplexer.
func (b *LoggerBuilder) EnableWebSink() *LoggerBuilder {
	b.enableWeb = true
	return b
}

// WithLabel appends permanent metadata tags to every single log pipeline execution.
func (b *LoggerBuilder) WithLabel(key string, value any) *LoggerBuilder {
	b.attrs = append(b.attrs, slog.Any(key, value))
	return b
}

// WithSystemLabels sets up indexed tracking parameters optimized for Grafana Loki query pipelines.
func (b *LoggerBuilder) WithSystemLabels(env, serviceName string) *LoggerBuilder {
	b.attrs = append(b.attrs,
		slog.String("env", env),
		slog.String("service", serviceName),
		slog.String("version", Version()),
	)
	return b
}

// Build processes variables and initializes the multi-stream pipeline system logger.
func (b *LoggerBuilder) Build() *slog.Logger {
	var activeHandlers []slog.Handler
	opts := &slog.HandlerOptions{Level: b.level}

	// 1. Establish primary logging output target layout
	var primaryHandler slog.Handler
	switch b.format {
	case FormatJSON:
		primaryHandler = NewJSONHandler(b.output, opts)
	case FormatText:
		primaryHandler = NewTextHandler(b.output, opts)
	case FormatLogfmt:
		primaryHandler = slog.NewTextHandler(b.output, opts)
	default:
		primaryHandler = slog.NewTextHandler(b.output, opts)
	}
	activeHandlers = append(activeHandlers, primaryHandler)

	// 2. Attach WebSocket Sink pipelines asynchronously if requested
	if b.enableWeb {
		rawWebSink := NewWebSinkStub(opts)
		// Wrap the high-latency network stub in a non-blocking channel buffer worker
		asyncWebSink := NewAsyncHandler(rawWebSink, 4096)
		activeHandlers = append(activeHandlers, asyncWebSink)
	}

	// 3. Chain multi-routing structural handlers
	var combinedHandler slog.Handler = NewMultiHandler(activeHandlers...)

	// Inject global Loki system labels/attributes if loaded
	if len(b.attrs) > 0 {
		combinedHandler = combinedHandler.WithAttrs(b.attrs)
	}

	return slog.New(combinedHandler)
}

// NewWebSinkStub discards writes until the internal TCP Hijacker architecture is finished.
func NewWebSinkStub(opts *slog.HandlerOptions) slog.Handler {
	return slog.NewJSONHandler(io.Discard, opts)
}

// ==============================================================================
// INTERNAL ASYNCHRONOUS HANDLER WRAPPER
// ==============================================================================

type asyncMessage struct {
	handler slog.Handler
	record  slog.Record
}

type AsyncHandler struct {
	next slog.Handler
	ch   chan asyncMessage
}

func NewAsyncHandler(next slog.Handler, bufferSize int) *AsyncHandler {
	ch := make(chan asyncMessage, bufferSize)
	ah := &AsyncHandler{
		next: next,
		ch:   ch,
	}

	// Spawns a dedicated worker uncoupled from the parent struct receiver mutations
	go func() {
		for msg := range ch {
			_ = msg.handler.Handle(context.Background(), msg.record)
		}
	}()

	return ah
}

func (ah *AsyncHandler) Enabled(ctx context.Context, lvl slog.Level) bool {
	return ah.next.Enabled(ctx, lvl)
}

func (ah *AsyncHandler) Handle(ctx context.Context, r slog.Record) error {
	select {
	case ah.ch <- asyncMessage{handler: ah.next, record: r.Clone()}: // Deep clone transfers thread state safely
		return nil
	default:
		// Drop log lines silently if the channel rings become oversaturated
		return nil
	}
}

func (ah *AsyncHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &AsyncHandler{next: ah.next.WithAttrs(attrs), ch: ah.ch}
}

func (ah *AsyncHandler) WithGroup(name string) slog.Handler {
	return &AsyncHandler{next: ah.next.WithGroup(name), ch: ah.ch}
}
