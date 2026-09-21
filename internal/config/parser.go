package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

// Parse parses TOML configuration data into a validated Config.
func Parse(data []byte) (*Config, error) {
	cfg := Default()

	expanded := os.Expand(string(data), expandVariable)
	decoder := toml.NewDecoder(strings.NewReader(expanded))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(cfg); err != nil {
		return nil, fmt.Errorf("decode config: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("validate config: %w", err)
	}

	return cfg, nil
}

func expandVariable(expr string) string {
	name, fallback, ok := strings.Cut(expr, ":-")
	if !ok {
		return os.Getenv(name)
	}

	if value, exists := os.LookupEnv(name); exists && value != "" {
		return value
	}

	return fallback
}
