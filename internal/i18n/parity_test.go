package i18n_test

import (
	"regexp"
	"slices"
	"testing"

	"github.com/ju4n97/stargo/internal/i18n"
)

var placeholderRegex = regexp.MustCompile(`\{([a-zA-Z0-9_]+)\}`)

// TestTranslations_Parity verifies that all built-in languages have 100% key parity and matching variables with English.
func TestTranslations_Parity(t *testing.T) {
	t.Parallel()

	bundle := i18n.DefaultBundle()
	enMessages := bundle.Messages("en")
	if len(enMessages) == 0 {
		t.Fatal("English reference dictionary is empty or missing")
	}

	locales := bundle.Locales()

	for _, locale := range locales {
		if locale == "en" {
			continue
		}

		t.Run(locale, func(t *testing.T) {
			t.Parallel()

			targetMessages := bundle.Messages(locale)
			if len(targetMessages) == 0 {
				t.Fatalf("locale %q has no messages loaded", locale)
			}

			// Check for missing keys and placeholder variable parity
			for key, enText := range enMessages {
				targetText, exists := targetMessages[key]
				if !exists {
					t.Errorf("missing key %q", key)
					continue
				}

				wantVars := extractPlaceholders(enText)
				gotVars := extractPlaceholders(targetText)

				for _, v := range wantVars {
					if !slices.Contains(gotVars, v) {
						t.Errorf("key %q missing variable {%s} (en: %q, %s: %q)", key, v, enText, locale, targetText)
					}
				}

				for _, v := range gotVars {
					if !slices.Contains(wantVars, v) {
						t.Errorf("key %q contains unexpected variable {%s} not in English reference", key, v)
					}
				}
			}

			// Check for stale keys not defined in English
			for key := range targetMessages {
				if _, exists := enMessages[key]; !exists {
					t.Errorf("stale/unknown key %q not present in en.toml", key)
				}
			}
		})
	}
}

func extractPlaceholders(tmpl string) []string {
	matches := placeholderRegex.FindAllStringSubmatch(tmpl, -1)
	vars := make([]string, 0, len(matches))
	for _, m := range matches {
		if len(m) > 1 {
			vars = append(vars, m[1])
		}
	}
	return vars
}
