package i18n

import (
	"math"
	"slices"
	"strconv"
	"strings"
)

// Defense-in-depth limits preventing algorithmic complexity attacks on untrusted headers.
const (
	maxHeaderLength = 1024
	maxLanguageTags = 32
)

// LanguagePreference represents a parsed RFC 9110 language tag with its quality value.
type LanguagePreference struct {
	Tag string
	Q   float64
}

// Negotiate selects the optimal registered locale from an HTTP Accept-Language header.
func (b *Bundle) Negotiate(header string) string {
	return Negotiate(header, b.Locales(), b.DefaultLocale())
}

// Negotiate matches an Accept-Language header against available locales with fallback handling.
func Negotiate(header string, available []string, defaultLocale string) string {
	if len(available) == 0 {
		return defaultLocale
	}

	prefs, rejected := ParseAcceptLanguage(header)
	if len(prefs) == 0 {
		return defaultLocale
	}

	type candidate struct {
		original  string
		canonical string
		base      string
	}

	candidates := make([]candidate, len(available))
	for i, loc := range available {
		canon := canonicalize(loc)
		base, _, _ := strings.Cut(canon, "-")
		candidates[i] = candidate{
			original:  loc,
			canonical: canon,
			base:      base,
		}
	}

	// Iterate through client preferences ordered by weight (q) descending
	for _, pref := range prefs {
		prefCanon := canonicalize(pref.Tag)

		// Wildcard matching: select the first candidate not explicitly refused
		if prefCanon == "*" {
			for _, c := range candidates {
				if !isRejected(c.canonical, c.base, rejected) {
					return c.original
				}
			}
			continue
		}

		// Exact match (e.g. "zh-cn" matches "zh_cn" or "zh-CN")
		for _, c := range candidates {
			if c.canonical == prefCanon {
				return c.original
			}
		}

		prefBase, _, hasSubtag := strings.Cut(prefCanon, "-")

		// Subtag prefix fallback (e.g. client requested "es-CO", catalog has "es")
		if hasSubtag {
			for _, c := range candidates {
				if c.canonical == prefBase {
					return c.original
				}
			}
		}

		// Base language to regional variant (e.g. client requested "pt", catalog has "pt_br")
		for _, c := range candidates {
			if c.base == prefCanon {
				return c.original
			}
		}

		// Sibling regional variant fallback (e.g. client requested "es-CO", catalog has "es_mx")
		if hasSubtag {
			for _, c := range candidates {
				if c.base == prefBase {
					return c.original
				}
			}
		}
	}

	return defaultLocale
}

// ParseAcceptLanguage parses an RFC 9110 Accept-Language header into ordered preferences.
func ParseAcceptLanguage(header string) ([]LanguagePreference, map[string]struct{}) {
	header = strings.TrimSpace(header)
	if header == "" {
		return nil, nil
	}

	if len(header) > maxHeaderLength {
		header = header[:maxHeaderLength]
	}

	rawParts := strings.Split(header, ",")
	prefs := make([]LanguagePreference, 0, min(len(rawParts), maxLanguageTags))
	rejected := make(map[string]struct{})

	for _, part := range rawParts {
		if len(prefs) >= maxLanguageTags {
			break
		}

		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		tagPart, qPart, hasQ := strings.Cut(part, ";")
		tag := strings.TrimSpace(tagPart)
		if tag == "" || len(tag) > 35 { // Standard RFC 5646 tag length upper bound
			continue
		}

		q := 1.0
		if hasQ {
			q = parseQuality(qPart)
		}

		canon := canonicalize(tag)
		if q <= 0.0 {
			rejected[canon] = struct{}{}
			base, _, _ := strings.Cut(canon, "-")
			rejected[base] = struct{}{}
			continue
		}

		prefs = append(prefs, LanguagePreference{Tag: tag, Q: q})
	}

	// Sort preferences descending by weight (q), preserving client order on ties
	slices.SortStableFunc(prefs, func(a, b LanguagePreference) int {
		if a.Q > b.Q {
			return -1
		}
		if a.Q < b.Q {
			return 1
		}
		return 0
	})

	return prefs, rejected
}

// parseQuality parses a quality value from an Accept-Language header.
func parseQuality(qPart string) float64 {
	_, val, ok := strings.Cut(qPart, "=")
	if !ok {
		return 1.0
	}

	val = strings.TrimSpace(val)
	parsed, err := strconv.ParseFloat(val, 64)
	if err != nil || math.IsNaN(parsed) || math.IsInf(parsed, 0) {
		return 1.0
	}

	if parsed < 0.0 {
		return 0.0
	}
	if parsed > 1.0 {
		return 1.0
	}

	return parsed
}

// canonicalize bridges RFC BCP 47 hyphens and Go package filename underscores (e.g. "pt_BR" -> "pt-br").
func canonicalize(tag string) string {
	return strings.ToLower(strings.ReplaceAll(tag, "_", "-"))
}

// isRejected reports whether a tag is explicitly rejected by the catalog.
func isRejected(canonical, base string, rejected map[string]struct{}) bool {
	if _, ok := rejected[canonical]; ok {
		return true
	}
	if _, ok := rejected[base]; ok {
		return true
	}
	return false
}
