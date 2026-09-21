package config_test

import (
	"strings"
	"testing"
	"time"

	"github.com/ju4n97/stargo/internal/config"
)

// TestParse_Valid verifies parsing valid TOML data with defaults and custom overrides.
func TestParse_Valid(t *testing.T) {
	t.Parallel()

	input := `
[server]
port = 9000
max_body_size = "50MB"

[telemetry]
log_level = "debug"

[dependencies.starlib]
git = "https://github.com/example/starlib"
tag = "v1.2.3"
`
	cfg, err := config.Parse([]byte(input))
	if err != nil {
		t.Fatalf("unexpected error parsing valid config: %v", err)
	}

	if got, want := cfg.Server.Port, 9000; got != want {
		t.Errorf("Server.Port = %d, want %d", got, want)
	}
	if got, want := cfg.Server.MaxBodySize.Bytes(), int64(50*1000*1000); got != want {
		t.Errorf("Server.MaxBodySize = %d, want %d", got, want)
	}
	// Check that default values remain for omitted fields
	if got, want := cfg.Server.ShutdownTimeout.Duration(), 10*time.Second; got != want {
		t.Errorf("Server.ShutdownTimeout = %v, want %v", got, want)
	}
	if got, want := cfg.Telemetry.LogLevel, "debug"; got != want {
		t.Errorf("Telemetry.LogLevel = %q, want %q", got, want)
	}
	if dep, ok := cfg.Dependencies["starlib"]; !ok || dep.Tag != "v1.2.3" {
		t.Errorf("Dependencies[starlib] = %+v, expected tag v1.2.3", dep)
	}
}

// TestParse_Errors verifies rejection of syntax errors, unknown fields, and invalid invariants.
func TestParse_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		wantErr string
	}{
		{
			name:    "syntax error",
			input:   `port = invalid`,
			wantErr: "decode config",
		},
		{
			name: "unknown field rejected",
			input: `
[server]
non_existent_key = "value"
`,
			wantErr: "decode config",
		},
		{
			name: "validation error on invalid field",
			input: `
[server]
port = 70000
`,
			wantErr: "validate config",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := config.Parse([]byte(tc.input))
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tc.wantErr)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("expected error containing %q, got %q", tc.wantErr, err.Error())
			}
		})
	}
}

// TestParse_EnvironmentExpansion verifies environment variable interpolation and fallback values.
func TestParse_EnvironmentExpansion(t *testing.T) {
	t.Setenv("SRV_PORT", "9090")
	t.Setenv("LOG_LVL", "warn")
	t.Setenv("EMPTY_ENV", "")

	input := `
[server]
port = ${SRV_PORT:-8080}

[telemetry]
log_level = "$LOG_LVL"
environment = "${UNSET_ENV:-production}"
service_name = "${EMPTY_ENV:-fallback-svc}"
`
	cfg, err := config.Parse([]byte(input))
	if err != nil {
		t.Fatalf("unexpected error parsing expanded config: %v", err)
	}

	if got, want := cfg.Server.Port, 9090; got != want {
		t.Errorf("Server.Port = %d, want %d", got, want)
	}
	if got, want := cfg.Telemetry.LogLevel, "warn"; got != want {
		t.Errorf("Telemetry.LogLevel = %q, want %q", got, want)
	}
	if got, want := cfg.Telemetry.Environment, "production"; got != want {
		t.Errorf("Telemetry.Environment = %q, want %q", got, want)
	}
	if got, want := cfg.Telemetry.ServiceName, "fallback-svc"; got != want {
		t.Errorf("Telemetry.ServiceName = %q, want %q", got, want)
	}
}
