// Package diagnostics records HTTP failures without logging request secrets or
// arbitrary error messages. Handlers and middleware share the same request context.
package diagnostics

import (
	"context"
	"fmt"
	"log/slog"
	"runtime"
	"time"

	"github.com/gin-gonic/gin"
)

type requestContextKey struct{}

type requestContext struct {
	logger *slog.Logger
	id     string
}

func WithRequest(ctx context.Context, logger *slog.Logger, id string) context.Context {
	if logger == nil {
		logger = slog.Default()
	}
	return context.WithValue(ctx, requestContextKey{}, requestContext{logger: logger, id: id})
}

func RequestID(ctx context.Context) string {
	request, _ := ctx.Value(requestContextKey{}).(requestContext)
	return request.id
}

func logger(ctx context.Context) *slog.Logger {
	if request, ok := ctx.Value(requestContextKey{}).(requestContext); ok {
		return request.logger
	}
	return slog.Default()
}

func requestAttributes(c *gin.Context) []slog.Attr {
	route := c.FullPath()
	if route == "" {
		route = "unmatched"
	}
	return []slog.Attr{
		slog.String("request_id", RequestID(c.Request.Context())),
		slog.String("method", c.Request.Method),
		slog.String("route", route),
	}
}

func Complete(c *gin.Context, duration time.Duration) {
	attrs := append(requestAttributes(c),
		slog.Int("status", c.Writer.Status()),
		slog.Float64("duration_ms", float64(duration)/float64(time.Millisecond)),
	)
	logger(c.Request.Context()).LogAttrs(c.Request.Context(), slog.LevelInfo, "request completed", attrs...)
}

func Unexpected(c *gin.Context, operation string, err error) {
	attrs := append(requestAttributes(c), slog.String("operation", operation))
	attrs = append(attrs, errorAttributes(err)...)
	logger(c.Request.Context()).LogAttrs(c.Request.Context(), slog.LevelError, "request failed", attrs...)
}

func RecoveredPanic(c *gin.Context, value any) {
	attrs := append(requestAttributes(c),
		slog.String("operation", "http.recover"),
		slog.String("panic_type", fmt.Sprintf("%T", value)),
	)
	if err, ok := value.(error); ok {
		attrs = append(attrs, errorAttributes(err)...)
	}
	// Capture locations only: no argument values, source text, or panic strings.
	pcs := make([]uintptr, 64)
	n := runtime.Callers(2, pcs)
	frames := runtime.CallersFrames(pcs[:n])
	var stack []map[string]any
	for {
		frame, more := frames.Next()
		stack = append(stack, map[string]any{"function": frame.Function, "file": frame.File, "line": frame.Line})
		if !more {
			break
		}
	}
	attrs = append(attrs, slog.Any("stack", stack))
	logger(c.Request.Context()).LogAttrs(c.Request.Context(), slog.LevelError, "request panic recovered", attrs...)
}
