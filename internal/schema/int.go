package schema

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

// IntSchema implements [Schema] for integer values.
type IntSchema struct {
	Desc       string
	Min        *int64
	Max        *int64
	MultipleOf *int64
	Enum       []int64
	Default    *int64
}

// Kind implements [Schema].
func (s *IntSchema) Kind() Kind {
	return KindInt
}

// Description implements [Schema].
func (s *IntSchema) Description() string {
	return s.Desc
}

// Validate implements [Validator].
func (s *IntSchema) Validate(val any, path string) []InvalidParam {
	if val == nil {
		return []InvalidParam{violation(path, "validation.null")}
	}

	var num int64
	switch v := val.(type) {
	case int:
		num = int64(v)
	case int64:
		num = v
	case float64:
		if math.Floor(v) != v {
			return []InvalidParam{violation(path, "validation.type.float_as_int")}
		}
		num = int64(v)
	case json.Number:
		parsed, err := v.Int64()
		if err != nil {
			return []InvalidParam{violation(path, "validation.type.integer", map[string]any{"received": fmt.Sprintf("%T", val)})}
		}
		num = parsed
	default:
		return []InvalidParam{violation(path, "validation.type.integer", map[string]any{"received": fmt.Sprintf("%T", val)})}
	}

	var errs []InvalidParam

	if s.Min != nil && num < *s.Min {
		errs = append(errs, violation(path, "validation.number.min", map[string]any{"min": *s.Min, "actual": num}))
	}

	if s.Max != nil && num > *s.Max {
		errs = append(errs, violation(path, "validation.number.max", map[string]any{"max": *s.Max, "actual": num}))
	}

	if s.MultipleOf != nil && *s.MultipleOf > 0 && num%*s.MultipleOf != 0 {
		errs = append(errs, violation(path, "validation.number.multiple_of", map[string]any{"multiple": *s.MultipleOf, "actual": num}))
	}

	if len(s.Enum) > 0 && !slices.Contains(s.Enum, num) {
		errs = append(errs, violation(path, "validation.string.enum", map[string]any{"choices": fmt.Sprintf("%v", s.Enum)}))
	}

	return errs
}

// Coerce implements [Coercer].
func (s *IntSchema) Coerce(val any) (any, error) {
	if val == nil {
		if s.Default != nil {
			return *s.Default, nil
		}
		return nil, errors.New("integer value is required")
	}

	switch v := val.(type) {
	case int:
		return int64(v), nil
	case int64:
		return v, nil
	case float64:
		if math.Floor(v) != v {
			return nil, fmt.Errorf("cannot coerce non-integer float %g to int64", v)
		}
		return int64(v), nil
	case json.Number:
		return v.Int64()
	case string:
		clean := strings.TrimSpace(v)
		parsed, err := strconv.ParseInt(clean, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("cannot parse %q as integer: %w", v, err)
		}
		return parsed, nil
	default:
		return nil, fmt.Errorf("cannot coerce type %T to integer", val)
	}
}

// Mask implements [Masker].
func (s *IntSchema) Mask(val any) any {
	return val
}

// OpenAPISchema implements [OpenAPIExporter].
func (s *IntSchema) OpenAPISchema() map[string]any {
	m := map[string]any{
		"type": "integer",
	}

	if s.Desc != "" {
		m["description"] = s.Desc
	}
	if s.Min != nil {
		m["minimum"] = *s.Min
	}
	if s.Max != nil {
		m["maximum"] = *s.Max
	}
	if s.MultipleOf != nil {
		m["multipleOf"] = *s.MultipleOf
	}
	if len(s.Enum) > 0 {
		m["enum"] = s.Enum
	}
	if s.Default != nil {
		m["default"] = *s.Default
	}

	return m
}
