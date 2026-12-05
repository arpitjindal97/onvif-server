// Package logexport initializes direct OpenTelemetry log export over OTLP gRPC.
package logexport

import (
	"context"
	"fmt"

	"github.com/aragarwal/onvif-server/internal/config"

	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploggrpc"
	otellog "go.opentelemetry.io/otel/log"
	sdklog "go.opentelemetry.io/otel/sdk/log"
	"go.opentelemetry.io/otel/sdk/resource"
	semconv "go.opentelemetry.io/otel/semconv/v1.24.0"
)

// ShutdownFunc flushes queued log records and releases exporter resources.
type ShutdownFunc func(context.Context) error

func noop(context.Context) error { return nil }

// Init creates an OTLP-backed logger. It returns a nil logger when disabled.
func Init(ctx context.Context, cfg config.OTelConfig, version string) (otellog.Logger, ShutdownFunc, error) {
	if !cfg.Enabled {
		return nil, noop, nil
	}

	res, err := resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceName(cfg.ServiceName),
			semconv.ServiceVersion(version),
		),
		resource.WithHost(),
		resource.WithProcess(),
	)
	if err != nil {
		return nil, noop, fmt.Errorf("logs: build resource: %w", err)
	}

	opts := []otlploggrpc.Option{
		otlploggrpc.WithEndpoint(cfg.OTLPEndpoint),
	}
	if cfg.Insecure {
		opts = append(opts, otlploggrpc.WithInsecure())
	}

	exporter, err := otlploggrpc.New(ctx, opts...)
	if err != nil {
		return nil, noop, fmt.Errorf("logs: create OTLP exporter: %w", err)
	}

	provider := sdklog.NewLoggerProvider(
		sdklog.WithResource(res),
		sdklog.WithProcessor(sdklog.NewBatchProcessor(exporter)),
	)

	return provider.Logger("github.com/aragarwal/onvif-server"), provider.Shutdown, nil
}
