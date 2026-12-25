//go:build no_otel

package observability

import (
	"context"
	"errors"
	"log/slog"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/noop"
)

// Tracer is a noop tracer when OpenTelemetry SDK/OTLP is compiled out.
var Tracer = noop.NewTracerProvider().Tracer("github.com/sebastienrousseau/rousseau-agent")

// StartOTel is a noop when endpoint is empty and returns an error if an
// OTLP endpoint is requested in a -tags=no_otel build.
func StartOTel(_ context.Context, endpoint, _ string, _ *slog.Logger) (func(context.Context) error, error) {
	if endpoint == "" {
		return func(context.Context) error { return nil }, nil
	}
	return nil, errors.New("otel: OpenTelemetry exporter compiled out under -tags=no_otel")
}

// StartSpan starts a noop span when OTel is compiled out.
func StartSpan(ctx context.Context, name string, kv ...attribute.KeyValue) (context.Context, trace.Span) {
	return Tracer.Start(ctx, name, trace.WithAttributes(kv...))
}
