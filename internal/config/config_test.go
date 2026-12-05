package config

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func writeTemp(t *testing.T, contents string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatalf("write temp config: %v", err)
	}
	return path
}

func TestLoad_AppliesDefaultCredentials(t *testing.T) {
	path := writeTemp(t, `
cameras:
  - name: cam1
    http_port: 8081
    rtsp_stream: /cam1
rtsp_port: 554
`)

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if cfg.Username != "admin" || cfg.Password != "admin" {
		t.Errorf("expected default admin/admin credentials, got %q/%q", cfg.Username, cfg.Password)
	}
	if len(cfg.Cameras) != 1 || cfg.Cameras[0].Name != "cam1" {
		t.Errorf("unexpected cameras parsed: %+v", cfg.Cameras)
	}
	if cfg.RTSPPort != 554 {
		t.Errorf("expected RTSPPort 554, got %d", cfg.RTSPPort)
	}
}

func TestLoad_PreservesExplicitCredentials(t *testing.T) {
	path := writeTemp(t, `
username: alice
password: s3cret
cameras: []
`)

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if cfg.Username != "alice" || cfg.Password != "s3cret" {
		t.Errorf("expected alice/s3cret, got %q/%q", cfg.Username, cfg.Password)
	}
}

func TestLoad_MissingFile(t *testing.T) {
	if _, err := Load(filepath.Join(t.TempDir(), "does-not-exist.yaml")); err == nil {
		t.Fatal("expected error for missing file, got nil")
	}
}

func TestLoad_InvalidYAML(t *testing.T) {
	path := writeTemp(t, "this: is: not: valid: yaml: [")
	if _, err := Load(path); err == nil {
		t.Fatal("expected YAML parse error, got nil")
	}
}

func TestLoad_AppliesDefaultOTel(t *testing.T) {
	path := writeTemp(t, `cameras: []`)
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if cfg.OTel.Enabled {
		t.Error("expected OTel.Enabled=false by default")
	}
	if cfg.OTel.OTLPEndpoint != "" {
		t.Errorf("OTLPEndpoint = %q, want empty (no default)", cfg.OTel.OTLPEndpoint)
	}
	if cfg.OTel.ServiceName != "onvif-server" {
		t.Errorf("ServiceName = %q, want onvif-server", cfg.OTel.ServiceName)
	}
}

func TestLoad_RejectsEnabledOTelWithoutEndpoint(t *testing.T) {
	path := writeTemp(t, `
cameras: []
otel:
  enabled: true
`)
	_, err := Load(path)
	if !errors.Is(err, ErrOTelEndpointRequired) {
		t.Fatalf("expected ErrOTelEndpointRequired, got %v", err)
	}
}

func TestLoad_PreservesExplicitOTel(t *testing.T) {
	path := writeTemp(t, `
cameras: []
otel:
  enabled: true
  otlp_endpoint: collector.example.com:4317
  insecure: true
  service_name: my-onvif
`)
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if !cfg.OTel.Enabled {
		t.Error("expected OTel.Enabled=true")
	}
	if cfg.OTel.OTLPEndpoint != "collector.example.com:4317" {
		t.Errorf("OTLPEndpoint = %q", cfg.OTel.OTLPEndpoint)
	}
	if !cfg.OTel.Insecure {
		t.Error("expected Insecure=true")
	}
	if cfg.OTel.ServiceName != "my-onvif" {
		t.Errorf("ServiceName = %q", cfg.OTel.ServiceName)
	}
}
