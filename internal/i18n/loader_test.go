package i18n_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/ju4n97/stargo/internal/i18n"
)

// TestLoadEmbedded verifies that all embedded TOML locale files load successfully and register standard languages.
func TestLoadEmbedded(t *testing.T) {
	t.Parallel()

	b := i18n.NewBundle("en")
	if err := i18n.LoadEmbedded(b); err != nil {
		t.Fatalf("LoadEmbedded() unexpected error: %v", err)
	}

	locales := b.Locales()
	expectedLocales := []string{"de", "en", "es", "fr", "it", "ja", "pt_br", "zh_cn"}

	for _, expected := range expectedLocales {
		if !slices.Contains(locales, expected) {
			t.Errorf("missing expected built-in locale %q (found: %v)", expected, locales)
		}
	}

	// Verify that critical standard keys resolve to non-empty strings
	for _, loc := range expectedLocales {
		msg := b.Translate(loc, "validation.required", nil, "")
		if msg == "" || msg == "validation.required" {
			t.Errorf("locale %q failed to resolve validation.required", loc)
		}
	}
}

// TestLoadDir verifies loading, merging, overriding, and edge-case handling of filesystem translation files.
func TestLoadDir(t *testing.T) {
	t.Parallel()

	t.Run("loads custom locale and overrides existing keys", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()

		// Add a brand new language (Dutch)
		nlContent := `
[messages]
"custom.greeting" = "Hallo {name}"
"validation.required" = "dit veld is verplicht"
`
		if err := os.WriteFile(filepath.Join(dir, "nl.toml"), []byte(nlContent), 0o644); err != nil {
			t.Fatalf("failed to write nl.toml: %v", err)
		}

		// Override an existing message in Spanish
		esOverride := `
[messages]
"validation.required" = "este campo es estrictamente obligatorio"
`
		if err := os.WriteFile(filepath.Join(dir, "es.toml"), []byte(esOverride), 0o644); err != nil {
			t.Fatalf("failed to write es.toml: %v", err)
		}

		// Initialize bundle with embedded defaults, then merge disk directory
		b := i18n.DefaultBundle()
		if err := i18n.LoadDir(b, dir); err != nil {
			t.Fatalf("LoadDir() unexpected error: %v", err)
		}

		// Verify custom language was registered
		if got := b.Translate("nl", "custom.greeting", map[string]any{"name": "World"}, ""); got != "Hallo World" {
			t.Errorf("custom greeting = %q, want 'Hallo World'", got)
		}

		// Verify override took precedence over built-in Spanish
		if got := b.Translate("es", "validation.required", nil, ""); got != "este campo es estrictamente obligatorio" {
			t.Errorf("overridden message = %q, want 'este campo es estrictamente obligatorio'", got)
		}

		// Verify untouched Spanish keys still work
		if got := b.Translate("es", "problem.not_found.title", nil, ""); got == "" || got == "problem.not_found.title" {
			t.Errorf("untouched key failed to resolve: %q", got)
		}
	})

	t.Run("ignores non-toml files and subdirectories", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()

		// Write non-toml files and a nested folder
		_ = os.WriteFile(filepath.Join(dir, "README.md"), []byte("# Notes"), 0o644)
		_ = os.WriteFile(filepath.Join(dir, "config.json"), []byte("{}"), 0o644)
		_ = os.Mkdir(filepath.Join(dir, "subfolder"), 0o755)

		b := i18n.NewBundle("en")
		if err := i18n.LoadDir(b, dir); err != nil {
			t.Fatalf("LoadDir() failed on non-toml items: %v", err)
		}

		if len(b.Locales()) != 0 {
			t.Errorf("expected 0 locales loaded, got %d", len(b.Locales()))
		}
	})

	t.Run("handles empty path and missing directory as safe no-op", func(t *testing.T) {
		t.Parallel()

		b := i18n.NewBundle("en")

		if err := i18n.LoadDir(b, ""); err != nil {
			t.Errorf("expected nil error on empty dir path, got: %v", err)
		}

		if err := i18n.LoadDir(b, filepath.Join(t.TempDir(), "non_existent_folder")); err != nil {
			t.Errorf("expected nil error on missing dir path, got: %v", err)
		}
	})

	t.Run("fails on malformed toml syntax", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		badContent := `
[messages
invalid_toml = 
`
		if err := os.WriteFile(filepath.Join(dir, "broken.toml"), []byte(badContent), 0o644); err != nil {
			t.Fatalf("failed to write broken.toml: %v", err)
		}

		b := i18n.NewBundle("en")
		if err := i18n.LoadDir(b, dir); err == nil {
			t.Fatal("expected error on invalid TOML syntax, got nil")
		}
	})
}
