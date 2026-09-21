package i18n

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

type localeFile struct {
	Messages map[string]string `toml:"messages"`
}

// LoadEmbedded parses all built-in .toml files embedded inside the binary into the bundle.
func LoadEmbedded(bundle *Bundle) error {
	entries, err := defaultMessagesFS.ReadDir("messages")
	if err != nil {
		return err
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".toml") {
			continue
		}

		data, err := defaultMessagesFS.ReadFile("messages/" + entry.Name())
		if err != nil {
			return fmt.Errorf("read embedded file %s: %w", entry.Name(), err)
		}

		locale := strings.TrimSuffix(entry.Name(), ".toml")
		if err := parseAndMerge(bundle, locale, data); err != nil {
			return fmt.Errorf("parse embedded file %s: %w", entry.Name(), err)
		}
	}

	return nil
}

// LoadDir loads custom user .toml files from a directory on disk, merging them into the bundle.
func LoadDir(bundle *Bundle, dir string) error {
	if dir == "" {
		return nil
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("read locales_dir: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".toml") {
			continue
		}

		filePath := filepath.Join(dir, entry.Name())
		data, err := os.ReadFile(filePath)
		if err != nil {
			return fmt.Errorf("read locale file %s: %w", filePath, err)
		}

		locale := strings.TrimSuffix(entry.Name(), ".toml")
		if err := parseAndMerge(bundle, locale, data); err != nil {
			return fmt.Errorf("parse locale file %s: %w", filePath, err)
		}
	}

	return nil
}

func parseAndMerge(bundle *Bundle, locale string, data []byte) error {
	var file localeFile
	if err := toml.Unmarshal(data, &file); err != nil {
		return err
	}

	if len(file.Messages) > 0 {
		bundle.AddMessages(locale, file.Messages)
	}

	return nil
}
