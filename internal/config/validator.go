package config

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

// Validate verifies that operational limits and network boundaries are consistent.
func (c *Config) Validate() error {
	if c == nil {
		return errors.New("config is nil")
	}

	return errors.Join(
		c.Server.validate(),
		c.Telemetry.validate(),
		c.I18n.validate(),
		c.MCP.validate(),
	)
}

// validate checks server port ranges, timeout hierarchies, and sub-configs.
func (s Server) validate() error {
	var errs []error

	if s.Port < 1 || s.Port > 65535 {
		errs = append(errs, fmt.Errorf("server.port must be between 1 and 65535, got %d", s.Port))
	}

	if s.ReadHeaderTimeout <= 0 {
		errs = append(errs, errors.New("server.read_header_timeout must be greater than zero"))
	}

	if s.ReadTimeout < 0 {
		errs = append(errs, errors.New("server.read_timeout must not be negative"))
	}

	if s.ReadTimeout > 0 && s.ReadTimeout < s.ReadHeaderTimeout {
		errs = append(errs, errors.New("server.read_timeout must be zero or greater than read_header_timeout"))
	}

	if s.WriteTimeout < 0 {
		errs = append(errs, errors.New("server.write_timeout must not be negative"))
	}

	if s.IdleTimeout < 0 {
		errs = append(errs, errors.New("server.idle_timeout must not be negative"))
	}

	if s.ShutdownTimeout <= 0 {
		errs = append(errs, errors.New("server.shutdown_timeout must be greater than zero"))
	}

	if s.MaxBodySize <= 0 {
		errs = append(errs, errors.New("server.max_body_size must be greater than zero"))
	}

	if err := s.TLS.validate(); err != nil {
		errs = append(errs, err)
	}

	if err := s.CORS.validate(); err != nil {
		errs = append(errs, err)
	}

	return errors.Join(errs...)
}

// validate ensures TLS certificates and keys exist when enabled.
func (t TLS) validate() error {
	if !t.Enabled {
		return nil
	}

	var errs []error
	if strings.TrimSpace(t.CertFile) == "" {
		errs = append(errs, errors.New("server.tls.cert_file is required when TLS is enabled"))
	}
	if strings.TrimSpace(t.KeyFile) == "" {
		errs = append(errs, errors.New("server.tls.key_file is required when TLS is enabled"))
	}

	return errors.Join(errs...)
}

// validate checks origin rules and credential flags.
func (c CORS) validate() error {
	var errs []error

	if c.MaxAge < 0 {
		errs = append(errs, errors.New("server.cors.max_age must not be negative"))
	}

	if !c.Enabled {
		return errors.Join(errs...)
	}

	if len(c.AllowedOrigins) == 0 {
		errs = append(errs, errors.New("server.cors.allowed_origins must not be empty when CORS is enabled"))
	}

	if len(c.AllowedMethods) == 0 {
		errs = append(errs, errors.New("server.cors.allowed_methods must not be empty when CORS is enabled"))
	}

	for originIndex := 0; originIndex < len(c.AllowedOrigins); originIndex++ {
		origin := c.AllowedOrigins[originIndex]
		if origin == "" {
			errs = append(errs, errors.New("server.cors.allowed_origins must not contain empty values"))
			break
		}
	}

	if c.AllowCredentials {
		for originIndex := 0; originIndex < len(c.AllowedOrigins); originIndex++ {
			origin := c.AllowedOrigins[originIndex]
			if origin == "*" {
				errs = append(errs, errors.New("server.cors.allow_credentials cannot be used with wildcard origin"))
				break
			}
		}
	}

	return errors.Join(errs...)
}

// validate ensures telemetry identifiers and sampling ratios are within bounds.
func (t Telemetry) validate() error {
	var errs []error

	if t.ServiceName == "" {
		errs = append(errs, errors.New("telemetry.service_name must not be empty"))
	}

	if t.Environment == "" {
		errs = append(errs, errors.New("telemetry.environment must not be empty"))
	}

	switch t.LogLevel {
	case "debug", "info", "warn", "error":
	default:
		errs = append(errs, fmt.Errorf("telemetry.log_level must be one of debug, info, warn, or error, got %q", t.LogLevel))
	}

	switch t.LogFormat {
	case "text", "json":
	default:
		errs = append(errs, fmt.Errorf("telemetry.log_format must be one of text or json, got %q", t.LogFormat))
	}

	if math.IsNaN(t.OTLPSampleRate) || math.IsInf(t.OTLPSampleRate, 0) {
		errs = append(errs, errors.New("telemetry.otlp_sample_rate must be finite"))
	} else if t.OTLPSampleRate < 0 || t.OTLPSampleRate > 1 {
		errs = append(errs, fmt.Errorf("telemetry.otlp_sample_rate must be between 0 and 1, got %f", t.OTLPSampleRate))
	}

	switch t.OTLPProtocol {
	case "grpc", "http/protobuf", "http/json":
	default:
		errs = append(errs, fmt.Errorf("telemetry.otlp_protocol has unsupported value %q", t.OTLPProtocol))
	}

	for fieldIndex := 0; fieldIndex < len(t.Redact.Fields); fieldIndex++ {
		field := t.Redact.Fields[fieldIndex]
		if field == "" {
			errs = append(errs, fmt.Errorf("telemetry.redact.fields[%d] must not be empty", fieldIndex))
		}
	}

	return errors.Join(errs...)
}

// validate ensures a fallback default locale tag is configured.
func (i I18n) validate() error {
	if strings.TrimSpace(i.DefaultLocale) == "" {
		return errors.New("i18n.default_locale must not be empty")
	}
	return nil
}

// validate ensures the MCP route path starts with a slash.
func (m MCP) validate() error {
	if !m.Enabled {
		return nil
	}

	if m.Path == "" {
		return errors.New("mcp.path must not be empty when MCP is enabled")
	}

	if !strings.HasPrefix(m.Path, "/") {
		return errors.New("mcp.path must start with '/'")
	}

	if strings.ContainsAny(m.Path, "?#") {
		return errors.New("mcp.path must not contain query or fragment")
	}

	return nil
}
