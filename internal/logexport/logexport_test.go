package logexport

import (
	"context"
	"testing"
	"time"

	"github.com/aragarwal/onvif-server/internal/config"
)

func TestInitDisabledReturnsNoop(t *testing.T) {
	otelLogger, shutdown, err := Init(context.Background(), config.OTelConfig{Enabled: false}, "test")
	if err != nil {
		t.Fatalf("Init returned error: %v", err)
	}
	if otelLogger != nil {
		t.Fatal("expected nil logger when disabled")
	}
	if shutdown == nil {
		t.Fatal("expected non-nil shutdown function")
	}
	if err := shutdown(context.Background()); err != nil {
		t.Errorf("noop shutdown returned error: %v", err)
	}
}

func TestInitEnabledCreatesLogger(t *testing.T) {
	cfg := config.OTelConfig{
		Enabled:      true,
		OTLPEndpoint: "127.0.0.1:1",
		Insecure:     true,
		ServiceName:  "onvif-server-test",
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	otelLogger, shutdown, err := Init(ctx, cfg, "v0-test")
	if err != nil {
		t.Fatalf("Init returned error: %v", err)
	}
	if otelLogger == nil {
		t.Fatal("expected non-nil logger")
	}
	if shutdown == nil {
		t.Fatal("expected non-nil shutdown function")
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer shutdownCancel()
	_ = shutdown(shutdownCtx)
}
