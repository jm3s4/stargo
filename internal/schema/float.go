package schema

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// FloatSchema implements [Schema] for floating-point numbers.
type FloatSchema struct {
	Desc       string
	Min        *float64
	Max        *float64
	MultipleOf *float64
	Default    *float64
}

// Kind implements [Schema].
func (s *FloatSchema) Kind() Kind {
	return KindFloat
}

// Description implements [Schema].
func (s *FloatSchema) Description() string {
	return s.Desc
}

// Validate implements [Validator].
func (s *FloatSchema) Validate(val any, path string) []InvalidParam {
	if val == nil {
		return []InvalidParam{violation(path, "validation.null")}
	}

	var num float64
	switch v := val.(type) {
	case float64:
		num = v
	case float32:
		num = float64(v)
	case int:
		num = float64(v)
	case int64:
		num = float64(v)
	case json.Number:
		parsed, err := v.Float64()
		if err != nil {
			return []InvalidParam{violation(path, "validation.type.number", map[string]any{"received": fmt.Sprintf("%T", val)})}
		}
		num = parsed
	default:
		return []InvalidParam{violation(path, "validation.type.number", map[string]any{"received": fmt.Sprintf("%T", val)})}
	}

	var errs []InvalidParam

	if s.Min != nil && num < *s.Min {
		errs = append(errs, violation(path, "validation.number.min", map[string]any{"min": *s.Min, "actual": num}))
	}

	if s.Max != nil && num > *s.Max {
		errs = append(errs, violation(path, "validation.number.max", map[string]any{"max": *s.Max, "actual": num}))
	}

	if s.MultipleOf != nil && *s.MultipleOf > 0 {
		div := num / *s.MultipleOf
		rounded := math.Round(div)
		if math.Abs(div-rounded) > 1e-9 {
			errs = append(errs, violation(path, "validation.number.multiple_of", map[string]any{"multiple": *s.MultipleOf, "actual": num}))
		}
	}

	return errs
}

// Coerce implements [Coercer].
func (s *FloatSchema) Coerce(val any) (any, error) {
	if val == nil {
		if s.Default != nil {
			return *s.Default, nil
		}
		return nil, errors.New("number value is required")
	}

	switch v := val.(type) {
	case float64:
		return v, nil
	case float32:
		return float64(v), nil
	case int:
		return float64(v), nil
	case int64:
		return float64(v), nil
	case json.Number:
		return v.Float64()
	case string:
		clean := strings.TrimSpace(v)
		parsed, err := strconv.ParseFloat(clean, 64)
		if err != nil {
			return nil, fmt.Errorf("cannot parse %q as number: %w", v, err)
		}
		return parsed, nil
	default:
		return nil, fmt.Errorf("cannot coerce type %T to number", val)
	}
}

// Mask implements [Masker].
func (s *FloatSchema) Mask(val any) any {
	return val
}

// OpenAPISchema implements [OpenAPIExporter].
func (s *FloatSchema) OpenAPISchema() map[string]any {
	m := map[string]any{
		"type": "number",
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
	if s.Default != nil {
		m["default"] = *s.Default
	}

	return m
}
