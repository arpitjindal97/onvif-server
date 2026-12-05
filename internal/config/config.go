// Package config loads the YAML configuration for the ONVIF server.
package config

import (
	"errors"
	"os"

	"gopkg.in/yaml.v3"
)

// Config is the top-level application configuration.
type Config struct {
	Cameras         []CameraConfig `yaml:"cameras"`
	RTSPHost        string         `yaml:"rtsp_host"`
	RTSPPort        int            `yaml:"rtsp_port"`
	EnableDiscovery bool           `yaml:"enable_discovery"`
	Username        string         `yaml:"username"`
	Password        string         `yaml:"password"`
	OTel            OTelConfig     `yaml:"otel"`
}

// OTelConfig configures all OpenTelemetry signals over OTLP gRPC.
type OTelConfig struct {
	Enabled      bool   `yaml:"enabled"`
	OTLPEndpoint string `yaml:"otlp_endpoint"`
	Insecure     bool   `yaml:"insecure"`
	ServiceName  string `yaml:"service_name"`
}

// ErrOTelEndpointRequired is returned when OTel is enabled without an endpoint.
var ErrOTelEndpointRequired = errors.New(
	"config: otel.otlp_endpoint is required when otel.enabled is true",
)

// CameraConfig describes a single virtual ONVIF camera.
type CameraConfig struct {
	Name                 string `yaml:"name"`
	Manufacturer         string `yaml:"manufacturer"`
	Model                string `yaml:"model"`
	Serial               string `yaml:"serial"`
	HTTPPort             int    `yaml:"http_port"`
	RTSPStream           string `yaml:"rtsp_stream"`
	H264Profile          string `yaml:"h264_profile"`
	SubstreamEnabled     bool   `yaml:"substream_enabled"`
	SubstreamPath        string `yaml:"substream_path"`
	SubstreamH264Profile string `yaml:"substream_h264_profile"`
}

// Load reads and parses the configuration file at filename.
// Default credentials (admin/admin) are applied if not provided.
func Load(filename string) (*Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var c Config
	if err := yaml.Unmarshal(data, &c); err != nil {
		return nil, err
	}

	if c.Username == "" {
		c.Username = "admin"
	}
	if c.Password == "" {
		c.Password = "admin"
	}
	if c.OTel.ServiceName == "" {
		c.OTel.ServiceName = "onvif-server"
	}
	if c.OTel.Enabled && c.OTel.OTLPEndpoint == "" {
		return nil, ErrOTelEndpointRequired
	}

	return &c, nil
}
