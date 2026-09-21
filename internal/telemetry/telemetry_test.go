package telemetry_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"

	"github.com/ju4n97/stargo/internal/config"
	"github.com/ju4n97/stargo/internal/telemetry"
)

// TestLogger_Redaction verifies that declared sensitive keys are scrubbed regardless of case.
func TestLogger_Redaction(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	redactFields := []string{"password", "token", "authorization", "secret_key"}
	logger := telemetry.NewLogger(&buf, "info", "json", redactFields)

	logger.Info("user request",
		slog.String("username", "alice"),
		slog.String("password", "supersecret123"),
		slog.String("TOKEN", "jwt_token_abc"),
		slog.String("Authorization", "Bearer xyz"),
		slog.String("secret_key", "sk_live_1234"),
		slog.Int("attempts", 3),
	)

	var logged map[string]any
	if err := json.Unmarshal(buf.Bytes(), &logged); err != nil {
		t.Fatalf("failed to parse JSON log output: %v", err)
	}

	if logged["username"] != "alice" {
		t.Errorf("username = %v, want 'alice'", logged["username"])
	}
	if logged["attempts"] != float64(3) {
		t.Errorf("attempts = %v, want 3", logged["attempts"])
	}

	for _, field := range []string{"password", "TOKEN", "Authorization", "secret_key"} {
		if got := logged[field]; got != "[REDACTED]" {
			t.Errorf("expected field %q to be '[REDACTED]', got %v", field, got)
		}
	}
}

// TestLogger_Levels verifies log filtering according to minimum configured level.
func TestLogger_Levels(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		logLevel  string
		logFunc   func(*slog.Logger)
		wantMatch bool
	}{
		{
			name:      "info level ignores debug logs",
			logLevel:  "info",
			logFunc:   func(l *slog.Logger) { l.Debug("hidden detail") },
			wantMatch: false,
		},
		{
			name:      "debug level permits debug logs",
			logLevel:  "debug",
			logFunc:   func(l *slog.Logger) { l.Debug("visible detail") },
			wantMatch: true,
		},
		{
			name:      "warn level ignores info logs",
			logLevel:  "warn",
			logFunc:   func(l *slog.Logger) { l.Info("dropped info") },
			wantMatch: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var buf bytes.Buffer
			logger := telemetry.NewLogger(&buf, tc.logLevel, "text", nil)
			tc.logFunc(logger)

			hasOutput := buf.Len() > 0
			if hasOutput != tc.wantMatch {
				t.Errorf("hasOutput = %v, want %v (output: %q)", hasOutput, tc.wantMatch, buf.String())
			}
		})
	}
}

// TestSetup_NoOTLP verifies clean no-op initialization when OTLPEndpoint is omitted.
func TestSetup_NoOTLP(t *testing.T) {
	t.Parallel()

	cfg := config.Telemetry{
		ServiceName: "test-service",
		LogLevel:    "info",
		LogFormat:   "text",
	}

	shutdown, err := telemetry.Setup(context.Background(), cfg)
	if err != nil {
		t.Fatalf("Setup() unexpected error: %v", err)
	}

	// Shutdown should return clean nil
	if err := shutdown(context.Background()); err != nil {
		t.Errorf("shutdown() unexpected error: %v", err)
	}
}

// TestSetup_InvalidProtocol verifies error reporting when protocol is unknown.
func TestSetup_InvalidProtocol(t *testing.T) {
	t.Parallel()

	cfg := config.Telemetry{
		ServiceName:  "test-service",
		OTLPEndpoint: "localhost:4317",
		OTLPProtocol: "unsupported-protocol",
	}

	_, err := telemetry.Setup(context.Background(), cfg)
	if err == nil {
		t.Fatal("expected error on unsupported protocol, got nil")
	}

	if !strings.Contains(err.Error(), "unsupported protocol") {
		t.Errorf("error = %q, want 'unsupported protocol'", err.Error())
	}
}
