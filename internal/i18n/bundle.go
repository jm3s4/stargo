package i18n

import (
	"fmt"
	"maps"
	"strings"
	"sync"
)

// Bundle stores message dictionaries indexed by BCP 47 language tag.
type Bundle struct {
	mu            sync.RWMutex
	defaultLocale string
	locales       map[string]map[string]string // locale -> code -> template
}

// NewBundle initializes an empty message bundle with a fallback default locale.
func NewBundle(defaultLocale string) *Bundle {
	if defaultLocale == "" {
		defaultLocale = "en"
	}
	return &Bundle{
		defaultLocale: defaultLocale,
		locales:       make(map[string]map[string]string),
	}
}

// DefaultLocale returns the configured fallback language tag.
func (b *Bundle) DefaultLocale() string {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.defaultLocale
}

// Locales returns a list of all registered locale tags.
func (b *Bundle) Locales() []string {
	b.mu.RLock()
	defer b.mu.RUnlock()

	tags := make([]string, 0, len(b.locales))
	for tag := range b.locales {
		tags = append(tags, tag)
	}
	return tags
}

// Messages returns a copy of all loaded translations for a given locale.
func (b *Bundle) Messages(locale string) map[string]string {
	b.mu.RLock()
	defer b.mu.RUnlock()

	dict, ok := b.locales[strings.ToLower(locale)]
	if !ok {
		return nil
	}

	out := make(map[string]string, len(dict))
	maps.Copy(out, dict)
	return out
}

// AddMessages registers translation keys for a specific locale tag.
func (b *Bundle) AddMessages(locale string, messages map[string]string) {
	b.mu.Lock()
	defer b.mu.Unlock()

	loc := strings.ToLower(locale)
	if _, exists := b.locales[loc]; !exists {
		b.locales[loc] = make(map[string]string)
	}

	maps.Copy(b.locales[loc], messages)
}

// Translate formats a message key using the requested locale and parameters.
func (b *Bundle) Translate(locale, key string, params map[string]any, fallback string) string {
	b.mu.RLock()
	defer b.mu.RUnlock()

	target := strings.ToLower(locale)
	var template string

	// Exact match ("en-US", "es", etc.)
	if dict, exists := b.locales[target]; exists {
		template = dict[key]
	}

	// Language prefix match ("en-US" -> "en")
	if template == "" && strings.Contains(target, "-") {
		base, _, _ := strings.Cut(target, "-")
		if dict, exists := b.locales[base]; exists {
			template = dict[key]
		}
	}

	// Fallback to bundle default locale
	if template == "" && target != b.defaultLocale {
		if dict, exists := b.locales[b.defaultLocale]; exists {
			template = dict[key]
		}
	}

	// Fallback string if provided, otherwise the key itself
	if template == "" {
		if fallback != "" {
			template = fallback
		} else {
			return key
		}
	}

	if len(params) == 0 {
		return template
	}

	res := template
	for k, v := range params {
		placeholder := "{" + k + "}"
		res = strings.ReplaceAll(res, placeholder, fmt.Sprintf("%v", v))
	}
	return res
}

// DefaultBundle creates a bundle populated with all built-in embedded TOML translations.
func DefaultBundle() *Bundle {
	b := NewBundle("en")
	if err := LoadEmbedded(b); err != nil {
		panic(fmt.Sprintf("failed to load embedded locales: %v", err))
	}
	return b
}
