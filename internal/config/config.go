// Package config loads, parses, and validates StarAPI configuration.
package config

import (
	"time"
)

// Config represents the root operational configuration of a StarAPI node.
type Config struct {
	Server       Server                `toml:"server"`
	Telemetry    Telemetry             `toml:"telemetry"`
	OpenAPI      OpenAPI               `toml:"openapi"`
	I18n         I18n                  `toml:"i18n"`
	MCP          MCP                   `toml:"mcp"`
	Dependencies map[string]Dependency `toml:"dependencies"`
}

// Server configures the HTTP server.
type Server struct {
	Host              string   `toml:"host"`
	Port              int      `toml:"port"`
	ReadHeaderTimeout Duration `toml:"read_header_timeout"`
	ReadTimeout       Duration `toml:"read_timeout"`
	WriteTimeout      Duration `toml:"write_timeout"`
	IdleTimeout       Duration `toml:"idle_timeout"`
	ShutdownTimeout   Duration `toml:"shutdown_timeout"`
	MaxBodySize       ByteSize `toml:"max_body_size"`
	TLS               TLS      `toml:"tls"`
	CORS              CORS     `toml:"cors"`
}

// TLS configures TLS for the HTTP server.
type TLS struct {
	Enabled  bool   `toml:"enabled"`
	CertFile string `toml:"cert_file"`
	KeyFile  string `toml:"key_file"`
}

// CORS configures cross-origin resource sharing.
type CORS struct {
	Enabled          bool     `toml:"enabled"`
	AllowedOrigins   []string `toml:"allowed_origins"`
	AllowedMethods   []string `toml:"allowed_methods"`
	AllowedHeaders   []string `toml:"allowed_headers"`
	ExposedHeaders   []string `toml:"exposed_headers"`
	AllowCredentials bool     `toml:"allow_credentials"`
	MaxAge           Duration `toml:"max_age"`
}

// Telemetry configures logging and OpenTelemetry export.
type Telemetry struct {
	ServiceName    string  `toml:"service_name"`
	Environment    string  `toml:"environment"`
	LogLevel       string  `toml:"log_level"`
	LogFormat      string  `toml:"log_format"`
	OTLPEndpoint   string  `toml:"otlp_endpoint"`
	OTLPProtocol   string  `toml:"otlp_protocol"`
	OTLPSampleRate float64 `toml:"otlp_sample_rate"`
	Redact         Redact  `toml:"redact"`
}

// Redact configures telemetry field redaction.
type Redact struct {
	Fields []string `toml:"fields"`
}

// OpenAPI configures global OpenAPI 3.2 document metadata and security contracts.
type OpenAPI struct {
	Title           string                           `toml:"title"`
	Version         string                           `toml:"version"`
	Description     string                           `toml:"description"`
	TermsOfService  string                           `toml:"terms_of_service"`
	Contact         OpenAPIContact                   `toml:"contact"`
	License         OpenAPILicense                   `toml:"license"`
	Servers         []OpenAPIServer                  `toml:"servers"`
	SecuritySchemes map[string]OpenAPISecurityScheme `toml:"security_schemes"`
}

// OpenAPIContact configures a contact for the OpenAPI document.
type OpenAPIContact struct {
	Name  string `toml:"name"`
	Email string `toml:"email"`
	URL   string `toml:"url"`
}

// OpenAPILicense configures a license for the OpenAPI document.
type OpenAPILicense struct {
	Name string `toml:"name"`
	URL  string `toml:"url"`
}

// OpenAPIServer configures a server for the OpenAPI document.
type OpenAPIServer struct {
	URL         string `toml:"url"`
	Description string `toml:"description"`
}

// OpenAPISecurityScheme configures a security scheme for the OpenAPI document.
type OpenAPISecurityScheme struct {
	Type         string `toml:"type"`
	Scheme       string `toml:"scheme"`
	BearerFormat string `toml:"bearer_format"`
	Description  string `toml:"description"`
}

// I18n configures translation and locale options.
type I18n struct {
	DefaultLocale string `toml:"default_locale"`
	LocalesDir    string `toml:"locales_dir"`
}

// MCP configures the Model Context Protocol endpoint.
type MCP struct {
	Enabled bool   `toml:"enabled"`
	Path    string `toml:"path"`
}

// Dependency describes an external Starlark package.
type Dependency struct {
	Git    string `toml:"git"`
	Tag    string `toml:"tag"`
	Branch string `toml:"branch"`
	Commit string `toml:"commit"`
	Path   string `toml:"path"`
}

// Default returns a Config initialized with conservative defaults.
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
		Dependencies: map[string]Dependency{},
	}
}
