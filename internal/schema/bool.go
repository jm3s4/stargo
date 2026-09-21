package schema

import (
	"errors"
	"fmt"
	"strings"
)

// BoolSchema implements [Schema] for boolean values.
type BoolSchema struct {
	Desc    string
	Default *bool
}

// Kind implements [Kind].
func (s *BoolSchema) Kind() Kind {
	return KindBool
}

// Description implements [Description].
func (s *BoolSchema) Description() string {
	return s.Desc
}

// Validate implements [Validator].
func (s *BoolSchema) Validate(val any, path string) []InvalidParam {
	if val == nil {
		return []InvalidParam{violation(path, "validation.null")}
	}

	if _, ok := val.(bool); !ok {
		return []InvalidParam{violation(path, "validation.type.boolean", map[string]any{"received": fmt.Sprintf("%T", val)})}
	}

	return nil
}

// Coerce implements [Coercer].
func (s *BoolSchema) Coerce(val any) (any, error) {
	if val == nil {
		if s.Default != nil {
			return *s.Default, nil
		}
		return nil, errors.New("boolean value is required")
	}

	switch v := val.(type) {
	case bool:
		return v, nil
	case int:
		return v != 0, nil
	case int64:
		return v != 0, nil
	case string:
		clean := strings.ToLower(strings.TrimSpace(v))
		switch clean {
		case "true", "1", "t", "yes":
			return true, nil
		case "false", "0", "f", "no":
			return false, nil
		default:
			return nil, fmt.Errorf("cannot coerce string %q to boolean", v)
		}
	default:
		return nil, fmt.Errorf("cannot coerce type %T to boolean", val)
	}
}

// Mask implements [Masker].
func (s *BoolSchema) Mask(val any) any {
	return val
}

// OpenAPISchema implements [OpenAPIExporter].
func (s *BoolSchema) OpenAPISchema() map[string]any {
	m := map[string]any{
		"type": "boolean",
	}

	if s.Desc != "" {
		m["description"] = s.Desc
	}
	if s.Default != nil {
		m["default"] = *s.Default
	}

	return m
}
