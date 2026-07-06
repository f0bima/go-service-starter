package telemetry

import (
	"context"
	"log/slog"
	"os"
	"strings"

	"go.opentelemetry.io/contrib/bridges/otelslog"
	"go.opentelemetry.io/otel/trace"
)

type teeHandler struct {
	handlers []slog.Handler
}

func (t teeHandler) Enabled(ctx context.Context, level slog.Level) bool {
	for _, h := range t.handlers {
		if h.Enabled(ctx, level) {
			return true
		}
	}
	return false
}

var sensitiveKeys = map[string]bool{
	"password":      true,
	"token":         true,
	"access_token":  true,
	"refresh_token": true,
	"secret":        true,
	"authorization": true,
}

func redactAny(data interface{}) interface{} {
	switch v := data.(type) {
	case map[string]interface{}:
		redacted := make(map[string]interface{})
		for k, val := range v {
			if sensitiveKeys[strings.ToLower(k)] {
				redacted[k] = "[REDACTED]"
			} else {
				redacted[k] = redactAny(val)
			}
		}
		return redacted
	case []interface{}:
		redacted := make([]interface{}, len(v))
		for i, val := range v {
			redacted[i] = redactAny(val)
		}
		return redacted
	default:
		return v
	}
}

func redactAttr(a slog.Attr) slog.Attr {
	if sensitiveKeys[strings.ToLower(a.Key)] {
		return slog.String(a.Key, "[REDACTED]")
	}

	if a.Value.Kind() == slog.KindAny {
		return slog.Any(a.Key, redactAny(a.Value.Any()))
	}

	if a.Value.Kind() == slog.KindGroup {
		attrs := a.Value.Group()
		redactedAttrs := make([]any, len(attrs))
		for i, attr := range attrs {
			redactedAttrs[i] = redactAttr(attr)
		}
		return slog.Group(a.Key, redactedAttrs...)
	}

	return a
}

func (t teeHandler) Handle(ctx context.Context, r slog.Record) error {
	redactedRecord := slog.NewRecord(r.Time, r.Level, r.Message, r.PC)
	r.Attrs(func(a slog.Attr) bool {
		redactedRecord.AddAttrs(redactAttr(a))
		return true
	})

	var errs []error
	for _, h := range t.handlers {
		if h.Enabled(ctx, r.Level) {
			if err := h.Handle(ctx, redactedRecord); err != nil {
				errs = append(errs, err)
			}
		}
	}
	if len(errs) > 0 {
		return errs[0]
	}
	return nil
}

func (t teeHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	var handlers []slog.Handler
	for _, h := range t.handlers {
		handlers = append(handlers, h.WithAttrs(attrs))
	}
	return teeHandler{handlers: handlers}
}

func (t teeHandler) WithGroup(name string) slog.Handler {
	var handlers []slog.Handler
	for _, h := range t.handlers {
		handlers = append(handlers, h.WithGroup(name))
	}
	return teeHandler{handlers: handlers}
}

type contextHandler struct {
	slog.Handler
}

func (h contextHandler) Handle(ctx context.Context, r slog.Record) error {
	span := trace.SpanFromContext(ctx)
	if span.SpanContext().HasTraceID() {
		r.AddAttrs(slog.String("trace_id", span.SpanContext().TraceID().String()))
	}
	if span.SpanContext().HasSpanID() {
		r.AddAttrs(slog.String("span_id", span.SpanContext().SpanID().String()))
	}
	return h.Handler.Handle(ctx, r)
}

// InitLogger initializes the global slog logger with the service name and sets it as default.
func InitLogger(serviceName string) {
	jsonHandler := contextHandler{
		Handler: slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level:     slog.LevelInfo,
			AddSource: true,
		}),
	}

	otelHandler := otelslog.NewHandler(serviceName, otelslog.WithSource(true))

	tee := teeHandler{
		handlers: []slog.Handler{jsonHandler, otelHandler},
	}

	logger := slog.New(tee)
	slog.SetDefault(logger)
}

// LogWithTrace injects trace_id and span_id into log context if available
func LogWithTrace(ctx context.Context, msg string, args ...any) {
	slog.InfoContext(ctx, msg, args...) // The contextHandler and otelHandler will extract trace_id natively
}
