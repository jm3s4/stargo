// Package telemetry configures structured logging with attribute redaction
// and OpenTelemetry distributed tracing export.
package telemetry

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"slices"
	"strings"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"

	"github.com/ju4n97/stargo/internal/config"
)

// Setup initializes the global logger and OpenTelemetry trace provider.
// It returns a shutdown function that flushes pending telemetry buffers.
func Setup(ctx context.Context, cfg config.Telemetry) (func(context.Context) error, error) {
	logger := NewLogger(os.Stdout, cfg.LogLevel, cfg.LogFormat, cfg.Redact.Fields)
	slog.SetDefault(logger)

	if cfg.OTLPEndpoint == "" {
		return func(context.Context) error { return nil }, nil
	}

	exporter, err := newExporter(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("telemetry: init exporter: %w", err)
	}

	res, err := resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceName(cfg.ServiceName),
			semconv.DeploymentEnvironment(cfg.Environment),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("telemetry: resource: %w", err)
	}

	var sampler sdktrace.Sampler
	switch {
	case cfg.OTLPSampleRate >= 1.0:
		sampler = sdktrace.AlwaysSample()
	case cfg.OTLPSampleRate <= 0.0:
		sampler = sdktrace.NeverSample()
	default:
		sampler = sdktrace.TraceIDRatioBased(cfg.OTLPSampleRate)
	}

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(res),
		sdktrace.WithSampler(sampler),
	)
	otel.SetTracerProvider(tp)

	return tp.Shutdown, nil
}

func newExporter(ctx context.Context, cfg config.Telemetry) (sdktrace.SpanExporter, error) {
	switch cfg.OTLPProtocol {
	case "grpc":
		return otlptracegrpc.New(ctx,
			otlptracegrpc.WithEndpoint(cfg.OTLPEndpoint),
			otlptracegrpc.WithInsecure(),
		)
	case "http/protobuf", "http/json":
		return otlptracehttp.New(ctx,
			otlptracehttp.WithEndpoint(cfg.OTLPEndpoint),
			otlptracehttp.WithInsecure(),
		)
	default:
		return nil, fmt.Errorf("unsupported protocol: %s", cfg.OTLPProtocol)
	}
}

// NewLogger constructs an slog.Logger that masks sensitive fields.
func NewLogger(w io.Writer, levelStr, format string, redactFields []string) *slog.Logger {
	var level slog.Level
	switch strings.ToLower(levelStr) {
	case "debug":
		level = slog.LevelDebug
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	default:
		level = slog.LevelInfo
	}

	cleanFields := make([]string, len(redactFields))
	for i, f := range redactFields {
		cleanFields[i] = strings.ToLower(strings.TrimSpace(f))
	}

	opts := &slog.HandlerOptions{
		Level: level,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if slices.Contains(cleanFields, strings.ToLower(a.Key)) {
				return slog.String(a.Key, "[REDACTED]")
			}
			return a
		},
	}

	var base slog.Handler
	if strings.ToLower(format) == "json" {
		base = slog.NewJSONHandler(w, opts)
	} else {
		base = slog.NewTextHandler(w, opts)
	}

	return slog.New(base)
}
