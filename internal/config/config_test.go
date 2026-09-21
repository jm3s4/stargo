package config_test

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/ju4n97/stargo/internal/config"
)

// TestDefault verifies that Default provides expected values, valid invariants, and isolated instances.
func TestDefault(t *testing.T) {
	t.Parallel()

	t.Run("pins expected values", func(t *testing.T) {
		t.Parallel()

		want := &config.Config{
			Server: config.Server{
				Host:              "127.0.0.1",
				Port:              8080,
				ReadHeaderTimeout: config.Duration(5 * time.Second),
				ReadTimeout:       config.Duration(60 * time.Second),
				WriteTimeout:      config.Duration(15 * time.Second),
				IdleTimeout:       config.Duration(120 * time.Second),
				ShutdownTimeout:   config.Duration(10 * time.Second),
				MaxBodySize:       config.ByteSize(10 * 1024 * 1024),
				CORS: config.CORS{
					Enabled: false,
					MaxAge:  config.Duration(time.Hour),
				},
			},
			Telemetry: config.Telemetry{
				ServiceName:    "stargo",
				Environment:    "development",
				LogLevel:       "info",
				LogFormat:      "text",
				OTLPProtocol:   "grpc",
				OTLPSampleRate: 1.0,
			},
			I18n: config.I18n{
				DefaultLocale: "en",
				LocalesDir:    "",
			},
			MCP: config.MCP{
				Path: "/mcp",
			},
			Dependencies: map[string]config.Dependency{},
		}

		got := config.Default()
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("Default() mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("is valid", func(t *testing.T) {
		t.Parallel()

		if err := config.Default().Validate(); err != nil {
			t.Fatalf("Default().Validate() returned unexpected error: %v", err)
		}
	})

	t.Run("returns independent instances", func(t *testing.T) {
		t.Parallel()

		first := config.Default()
		second := config.Default()

		first.Dependencies["example"] = config.Dependency{Path: "../example"}
		if len(second.Dependencies) != 0 {
			t.Errorf("mutating one Default() instance modified another: got %d items, want 0", len(second.Dependencies))
		}
	})
}
