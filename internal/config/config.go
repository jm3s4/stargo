// Package config provides operational configuration boundaries for server socket timeouts,
// telemetry exporters, and OpenAPI specification metadata.
package config

import (
	"time"
)

// Config represents the root operational configuration of a stargo application.
type Config struct {
	Server    Server
	Telemetry Telemetry
	OpenAPI   OpenAPI
	I18n      I18n
	MCP       MCP
}

// Server configures HTTP boundaries, network socket timeouts, and TLS options.
type Server struct {
	Host              string
	Port              int
	ReadHeaderTimeout Duration
	ReadTimeout       Duration
	WriteTimeout      Duration
	IdleTimeout       Duration
	ShutdownTimeout   Duration
	MaxBodySize       ByteSize
	TLS               TLS
	CORS              CORS
}

// TLS configures Transport Layer Security for the network listener.
type TLS struct {
	Enabled  bool
	CertFile string
	KeyFile  string
}

// CORS configures Cross-Origin Resource Sharing response boundaries.
type CORS struct {
	Enabled          bool
	AllowedOrigins   []string
	AllowedMethods   []string
	AllowedHeaders   []string
	ExposedHeaders   []string
	AllowCredentials bool
	MaxAge           Duration
}

// Telemetry configures structured logging and OpenTelemetry OTLP tracing export.
type Telemetry struct {
	ServiceName    string
	Environment    string
	LogLevel       string
	LogFormat      string
	OTLPEndpoint   string
	OTLPProtocol   string
	OTLPSampleRate float64
	Redact         Redact
}

// Redact configures field name masking in log streams and tracing metadata.
type Redact struct {
	Fields []string
}

// OpenAPI configures global OpenAPI 3.2 document metadata and security contracts.
type OpenAPI struct {
	Title           string
	Version         string
	Description     string
	TermsOfService  string
	Contact         OpenAPIContact
	License         OpenAPILicense
	Servers         []OpenAPIServer
	SecuritySchemes map[string]OpenAPISecurityScheme
}

// OpenAPIContact configures maintainer contact information.
type OpenAPIContact struct {
	Name  string
	Email string
	URL   string
}

// OpenAPILicense configures the open source or proprietary license.
type OpenAPILicense struct {
	Name string
	URL  string
}

// OpenAPIServer configures an environment gateway URL.
type OpenAPIServer struct {
	URL         string
	Description string
}

// OpenAPISecurityScheme configures authentication contracts.
type OpenAPISecurityScheme struct {
	Type         string
	Scheme       string
	BearerFormat string
	Description  string
}

// I18n configures translation dictionaries and fallback locales.
type I18n struct {
	DefaultLocale string
	LocalesDir    string
}

// MCP configures the Model Context Protocol endpoint.
type MCP struct {
	Enabled bool
	Path    string
}

// Default returns a Config initialized with conservative operational limits.
func Default() *Config {
	return &Config{
		Server: Server{
			Host:              "127.0.0.1",
			Port:              8080,
			ReadHeaderTimeout: Duration(5 * time.Second),
			ReadTimeout:       Duration(60 * time.Second),
			WriteTimeout:      Duration(15 * time.Second),
			IdleTimeout:       Duration(120 * time.Second),
			ShutdownTimeout:   Duration(10 * time.Second),
			MaxBodySize:       ByteSize(10 * 1024 * 1024),
			CORS: CORS{
				Enabled: false,
				MaxAge:  Duration(time.Hour),
			},
		},
		Telemetry: Telemetry{
			ServiceName:    "stargo",
			Environment:    "development",
			LogLevel:       "info",
			LogFormat:      "text",
			OTLPProtocol:   "grpc",
			OTLPSampleRate: 1.0,
		},
		I18n: I18n{
			DefaultLocale: "en",
			LocalesDir:    "",
		},
		MCP: MCP{
			Path: "/mcp",
		},
	}
}
