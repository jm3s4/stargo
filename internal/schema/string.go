package schema

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
)

// StringSchema implements [Schema] for string values.
type StringSchema struct {
	Desc    string
	MinLen  *int
	MaxLen  *int
	Format  string
	Pattern *regexp.Regexp
	Enum    []string
	Default *string
}

// Kind implements [Schema].
func (s *StringSchema) Kind() Kind {
	return KindString
}

// Description implements [Schema].
func (s *StringSchema) Description() string {
	return s.Desc
}

// Validate implements [Validator].
func (s *StringSchema) Validate(val any, path string) []InvalidParam {
	if val == nil {
		return []InvalidParam{violation(path, "validation.null")}
	}

	str, ok := val.(string)
	if !ok {
		return []InvalidParam{violation(path, "validation.type.string", map[string]any{"received": fmt.Sprintf("%T", val)})}
	}

	var errs []InvalidParam
	runes := []rune(str)
	length := len(runes)

	if s.MinLen != nil && length < *s.MinLen {
		errs = append(errs, violation(path, "validation.string.min_len", map[string]any{"min": *s.MinLen, "actual": length}))
	}

	if s.MaxLen != nil && length > *s.MaxLen {
		errs = append(errs, violation(path, "validation.string.max_len", map[string]any{"max": *s.MaxLen, "actual": length}))
	}

	if s.Pattern != nil && !s.Pattern.MatchString(str) {
		errs = append(errs, violation(path, "validation.string.pattern", map[string]any{"pattern": s.Pattern.String()}))
	}

	if len(s.Enum) > 0 && !slices.Contains(s.Enum, str) {
		errs = append(errs, violation(path, "validation.string.enum", map[string]any{"choices": fmt.Sprintf("%v", s.Enum)}))
	}

	if s.Format != "" {
		if code, _ := ValidateFormat(s.Format, str); code != "" {
			errs = append(errs, violation(path, code, map[string]any{"format": s.Format}))
		}
	}

	return errs
}

// Coerce implements [Coercer].
func (s *StringSchema) Coerce(val any) (any, error) {
	if val == nil {
		if s.Default != nil {
			return *s.Default, nil
		}
		return nil, errors.New("string value is required")
	}

	if str, ok := val.(string); ok {
		return str, nil
	}

	return fmt.Sprintf("%v", val), nil
}

// Mask implements [Masker].
func (s *StringSchema) Mask(val any) any {
	return val
}

// OpenAPISchema implements [OpenAPIExporter].
func (s *StringSchema) OpenAPISchema() map[string]any {
	m := map[string]any{
		"type": "string",
	}

	if s.Desc != "" {
		m["description"] = s.Desc
	}
	if s.MinLen != nil {
		m["minLength"] = *s.MinLen
	}
	if s.MaxLen != nil {
		m["maxLength"] = *s.MaxLen
	}
	if s.Format != "" {
		m["format"] = s.Format
	}
	if s.Pattern != nil {
		m["pattern"] = s.Pattern.String()
	}
	if len(s.Enum) > 0 {
		m["enum"] = s.Enum
	}
	if s.Default != nil {
		m["default"] = *s.Default
	}

	return m
}
