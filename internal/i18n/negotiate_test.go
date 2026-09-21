package i18n_test

import (
	"strings"
	"testing"

	"github.com/ju4n97/stargo/internal/i18n"
)

// TestNegotiate verifies matching against registered language files including regional subtags and wildcards.
func TestNegotiate(t *testing.T) {
	t.Parallel()

	available := []string{"de", "en", "es", "fr", "it", "ja", "pt_br", "zh_cn"}
	defaultLocale := "en"

	tests := []struct {
		name           string
		acceptLanguage string
		want           string
	}{
		{
			name:           "exact match simple",
			acceptLanguage: "fr,en;q=0.8",
			want:           "fr",
		},
		{
			name:           "hyphenated tag maps to underscore filename (pt-BR to pt_br)",
			acceptLanguage: "pt-BR,pt;q=0.9,en;q=0.8",
			want:           "pt_br",
		},
		{
			name:           "hyphenated tag maps to underscore filename (zh-CN to zh_cn)",
			acceptLanguage: "zh-CN,zh;q=0.9",
			want:           "zh_cn",
		},
		{
			name:           "regional dialect falls back to base language (es-CO to es)",
			acceptLanguage: "es-CO,es;q=0.9,en;q=0.8",
			want:           "es",
		},
		{
			name:           "base language matches regional target (pt matches pt_br)",
			acceptLanguage: "pt,en;q=0.8",
			want:           "pt_br",
		},
		{
			name:           "quality weights select preferred language",
			acceptLanguage: "de;q=0.7,ja;q=0.9,en;q=0.8",
			want:           "ja",
		},
		{
			name:           "explicit rejection with q=0 skips language",
			acceptLanguage: "es;q=0,en;q=0.8",
			want:           "en",
		},
		{
			name:           "wildcard selects first available valid locale",
			acceptLanguage: "*;q=0.5",
			want:           "de",
		},
		{
			name:           "unsupported locale falls back to default",
			acceptLanguage: "ru-RU,ru;q=0.9",
			want:           "en",
		},
		{
			name:           "empty header returns default",
			acceptLanguage: "",
			want:           "en",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := i18n.Negotiate(tc.acceptLanguage, available, defaultLocale)
			if got != tc.want {
				t.Errorf("Negotiate(%q) = %q, want %q", tc.acceptLanguage, got, tc.want)
			}
		})
	}
}

// TestParseAcceptLanguage_MalformedGuards verifies safety bounds against malformed or oversized inputs.
func TestParseAcceptLanguage_MalformedGuards(t *testing.T) {
	t.Parallel()

	t.Run("handles oversized headers without panic", func(t *testing.T) {
		t.Parallel()

		oversized := "en," + strings.Repeat("x-test-long-tag,", 500)
		prefs, _ := i18n.ParseAcceptLanguage(oversized)

		if len(prefs) > 32 {
			t.Errorf("expected max tags limit 32, got %d", len(prefs))
		}
	})

	t.Run("clamps invalid q values", func(t *testing.T) {
		t.Parallel()

		header := "en;q=999,es;q=invalid,fr;q=-5"
		prefs, rejected := i18n.ParseAcceptLanguage(header)

		if len(prefs) != 2 {
			t.Fatalf("expected 2 valid prefs, got %d", len(prefs))
		}
		if prefs[0].Tag != "en" || prefs[0].Q != 1.0 {
			t.Errorf("expected en with q clamped to 1.0, got %v", prefs[0])
		}
		if _, ok := rejected["fr"]; !ok {
			t.Errorf("expected negative q to be marked rejected")
		}
	})
}
