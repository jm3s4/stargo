package i18n_test

import (
	"testing"

	"github.com/ju4n97/stargo/internal/i18n"
)

// TestBundle_Translate verifies translation retrieval, fallback resolution, and parameter substitution.
func TestBundle_Translate(t *testing.T) {
	t.Parallel()

	b := i18n.DefaultBundle()
	b.AddMessages("en", map[string]string{
		"test.only_in_en": "value does not match any allowed polymorphic union branch",
	})

	tests := []struct {
		name     string
		locale   string
		key      string
		params   map[string]any
		fallback string
		want     string
	}{
		{
			name:   "english standard translation",
			locale: "en",
			key:    "validation.string.min_len",
			params: map[string]any{"min": 5},
			want:   "length must be at least 5 characters",
		},
		{
			name:   "spanish standard translation",
			locale: "es",
			key:    "validation.string.min_len",
			params: map[string]any{"min": 5},
			want:   "la longitud debe ser de al menos 5 caracteres",
		},
		{
			name:   "regional subtag fallback to base language",
			locale: "es-CO",
			key:    "validation.required",
			want:   "el campo es obligatorio",
		},
		{
			name:   "missing key falls back to default locale",
			locale: "es",
			key:    "test.only_in_en",
			want:   "value does not match any allowed polymorphic union branch",
		},
		{
			name:     "unknown key uses provided fallback",
			locale:   "fr",
			key:      "custom.unknown",
			fallback: "Default fallback message",
			want:     "Default fallback message",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := b.Translate(tc.locale, tc.key, tc.params, tc.fallback)
			if got != tc.want {
				t.Errorf("Translate() = %q, want %q", got, tc.want)
			}
		})
	}
}
