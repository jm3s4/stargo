package config_test

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/ju4n97/stargo/internal/config"
)

// TestConfig_Validate_Nil verifies that validating a nil configuration returns an error.
func TestConfig_Validate_Nil(t *testing.T) {
	t.Parallel()

	var cfg *config.Config
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected error validating nil config, got nil")
	}
}

// TestConfig_Validate verifies that all configuration invariants are strictly enforced.
func TestConfig_Validate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		modify  func(*config.Config)
		wantErr string
	}{
		// Server port
		{
			name:    "port zero",
			modify:  func(c *config.Config) { c.Server.Port = 0 },
			wantErr: "server.port must be between 1 and 65535",
		},
		{
			name:    "port out of range",
			modify:  func(c *config.Config) { c.Server.Port = 65536 },
			wantErr: "server.port must be between 1 and 65535",
		},

		// Server timeouts
		{
			name:    "read header timeout zero",
			modify:  func(c *config.Config) { c.Server.ReadHeaderTimeout = 0 },
			wantErr: "server.read_header_timeout must be greater than zero",
		},
		{
			name:    "read timeout negative",
			modify:  func(c *config.Config) { c.Server.ReadTimeout = -1 },
			wantErr: "server.read_timeout must not be negative",
		},
		{
			name: "read timeout smaller than read header timeout",
			modify: func(c *config.Config) {
				c.Server.ReadHeaderTimeout = config.Duration(10 * time.Second)
				c.Server.ReadTimeout = config.Duration(5 * time.Second)
			},
			wantErr: "server.read_timeout must be zero or greater than read_header_timeout",
		},
		{
			name:    "write timeout negative",
			modify:  func(c *config.Config) { c.Server.WriteTimeout = -1 },
			wantErr: "server.write_timeout must not be negative",
		},
		{
			name:    "idle timeout negative",
			modify:  func(c *config.Config) { c.Server.IdleTimeout = -1 },
			wantErr: "server.idle_timeout must not be negative",
		},
		{
			name:    "shutdown timeout zero",
			modify:  func(c *config.Config) { c.Server.ShutdownTimeout = 0 },
			wantErr: "server.shutdown_timeout must be greater than zero",
		},
		{
			name:    "max body size zero",
			modify:  func(c *config.Config) { c.Server.MaxBodySize = 0 },
			wantErr: "server.max_body_size must be greater than zero",
		},

		// TLS
		{
			name: "tls enabled missing cert",
			modify: func(c *config.Config) {
				c.Server.TLS = config.TLS{Enabled: true, KeyFile: "key.pem"}
			},
			wantErr: "server.tls.cert_file is required when TLS is enabled",
		},
		{
			name: "tls enabled missing key",
			modify: func(c *config.Config) {
				c.Server.TLS = config.TLS{Enabled: true, CertFile: "cert.pem"}
			},
			wantErr: "server.tls.key_file is required when TLS is enabled",
		},

		// CORS
		{
			name:    "cors negative max age",
			modify:  func(c *config.Config) { c.Server.CORS.MaxAge = -1 },
			wantErr: "server.cors.max_age must not be negative",
		},
		{
			name: "cors enabled missing origins",
			modify: func(c *config.Config) {
				c.Server.CORS = config.CORS{
					Enabled:        true,
					AllowedMethods: []string{"GET"},
				}
			},
			wantErr: "server.cors.allowed_origins must not be empty",
		},
		{
			name: "cors enabled missing methods",
			modify: func(c *config.Config) {
				c.Server.CORS = config.CORS{
					Enabled:        true,
					AllowedOrigins: []string{"https://example.com"},
				}
			},
			wantErr: "server.cors.allowed_methods must not be empty",
		},
		{
			name: "cors empty origin entry",
			modify: func(c *config.Config) {
				c.Server.CORS = config.CORS{
					Enabled:        true,
					AllowedOrigins: []string{""},
					AllowedMethods: []string{"GET"},
				}
			},
			wantErr: "server.cors.allowed_origins must not contain empty values",
		},
		{
			name: "cors credentials with wildcard origin",
			modify: func(c *config.Config) {
				c.Server.CORS = config.CORS{
					Enabled:          true,
					AllowedOrigins:   []string{"*"},
					AllowedMethods:   []string{"GET"},
					AllowCredentials: true,
				}
			},
			wantErr: "server.cors.allow_credentials cannot be used with wildcard origin",
		},

		// Telemetry
		{
			name:    "telemetry empty service name",
			modify:  func(c *config.Config) { c.Telemetry.ServiceName = "" },
			wantErr: "telemetry.service_name must not be empty",
		},
		{
			name:    "telemetry empty environment",
			modify:  func(c *config.Config) { c.Telemetry.Environment = "" },
			wantErr: "telemetry.environment must not be empty",
		},
		{
			name:    "telemetry invalid log level",
			modify:  func(c *config.Config) { c.Telemetry.LogLevel = "trace" },
			wantErr: "telemetry.log_level must be one of debug, info, warn, or error",
		},
		{
			name:    "telemetry invalid log format",
			modify:  func(c *config.Config) { c.Telemetry.LogFormat = "yaml" },
			wantErr: "telemetry.log_format must be one of text or json",
		},
		{
			name:    "telemetry sample rate NaN",
			modify:  func(c *config.Config) { c.Telemetry.OTLPSampleRate = math.NaN() },
			wantErr: "telemetry.otlp_sample_rate must be finite",
		},
		{
			name:    "telemetry sample rate out of bounds",
			modify:  func(c *config.Config) { c.Telemetry.OTLPSampleRate = 1.2 },
			wantErr: "telemetry.otlp_sample_rate must be between 0 and 1",
		},
		{
			name:    "telemetry invalid protocol",
			modify:  func(c *config.Config) { c.Telemetry.OTLPProtocol = "tcp" },
			wantErr: "telemetry.otlp_protocol has unsupported value",
		},
		{
			name: "telemetry redact empty item",
			modify: func(c *config.Config) {
				c.Telemetry.Redact.Fields = []string{"password", ""}
			},
			wantErr: "telemetry.redact.fields[1] must not be empty",
		},

		// MCP
		{
			name: "mcp enabled with empty path",
			modify: func(c *config.Config) {
				c.MCP = config.MCP{Enabled: true, Path: ""}
			},
			wantErr: "mcp.path must not be empty when MCP is enabled",
		},
		{
			name: "mcp path missing leading slash",
			modify: func(c *config.Config) {
				c.MCP = config.MCP{Enabled: true, Path: "mcp"}
			},
			wantErr: "mcp.path must start with '/'",
		},
		{
			name: "mcp path contains query",
			modify: func(c *config.Config) {
				c.MCP = config.MCP{Enabled: true, Path: "/mcp?key=val"}
			},
			wantErr: "mcp.path must not contain query or fragment",
		},

		// Dependencies
		{
			name: "dependency empty name",
			modify: func(c *config.Config) {
				c.Dependencies[" "] = config.Dependency{Path: "/path"}
			},
			wantErr: "dependencies contains an empty name",
		},
		{
			name: "dependency neither git nor path",
			modify: func(c *config.Config) {
				c.Dependencies["pkg"] = config.Dependency{}
			},
			wantErr: "dependencies.pkg must define exactly one of git or path",
		},
		{
			name: "dependency both git and path",
			modify: func(c *config.Config) {
				c.Dependencies["pkg"] = config.Dependency{Git: "repo", Path: "/pkg"}
			},
			wantErr: "dependencies.pkg must define exactly one of git or path",
		},
		{
			name: "dependency multiple git refs",
			modify: func(c *config.Config) {
				c.Dependencies["pkg"] = config.Dependency{Git: "repo", Tag: "v1.0", Branch: "main"}
			},
			wantErr: "dependencies.pkg tag, branch, and commit are mutually exclusive",
		},
		{
			name: "path dependency with git ref",
			modify: func(c *config.Config) {
				c.Dependencies["pkg"] = config.Dependency{Path: "/pkg", Tag: "v1.0"}
			},
			wantErr: "dependencies.pkg path dependencies cannot specify git refs",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			cfg := config.Default()
			tc.modify(cfg)

			err := cfg.Validate()
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tc.wantErr)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("expected error containing %q, got %q", tc.wantErr, err.Error())
			}
		})
	}
}
