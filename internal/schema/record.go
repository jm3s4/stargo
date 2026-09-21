package schema

import (
	"errors"
	"fmt"
)

// RecordSchema implements [Schema] for dictionaries.
// It defines a dictionary with arbitrary string keys and uniform value types (additionalProperties).
type RecordSchema struct {
	Desc  string
	Value Schema
}

// Kind implements [Schema].
func (s *RecordSchema) Kind() Kind {
	return KindRecord
}

// Description implements [Schema].
func (s *RecordSchema) Description() string {
	return s.Desc
}

// Validate implements [Validator].
// It checks that all dictionary values satisfy the Value schema.
func (s *RecordSchema) Validate(val any, path string) []InvalidParam {
	if val == nil {
		return []InvalidParam{violation(path, "validation.null")}
	}

	obj, ok := val.(map[string]any)
	if !ok {
		return []InvalidParam{violation(path, "validation.type.record", map[string]any{"received": fmt.Sprintf("%T", val)})}
	}

	var errs []InvalidParam
	for k, v := range obj {
		itemErrs := s.Value.Validate(v, JoinPath(path, k))
		errs = append(errs, itemErrs...)
	}

	return errs
}

// Coerce implements [Coercer].
// It validates that the input is a dictionary and coerces child values.
func (s *RecordSchema) Coerce(val any) (any, error) {
	if val == nil {
		return nil, errors.New("record value is required")
	}

	obj, ok := val.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("cannot coerce type %T to map record", val)
	}

	out := make(map[string]any, len(obj))
	for k, v := range obj {
		coerced, err := s.Value.Coerce(v)
		if err != nil {
			return nil, fmt.Errorf("key %q: %w", k, err)
		}
		out[k] = coerced
	}

	return out, nil
}

// Mask implements [Masker].
// It applies value-level field stripping across all dictionary entries.
func (s *RecordSchema) Mask(val any) any {
	if val == nil {
		return nil
	}

	srcMap, ok := val.(map[string]any)
	if !ok {
		return val
	}

	out := make(map[string]any, len(srcMap))
	for k, v := range srcMap {
		out[k] = s.Value.Mask(v)
	}

	return out
}

// OpenAPISchema implements [OpenAPIExporter].
func (s *RecordSchema) OpenAPISchema() map[string]any {
	m := map[string]any{
		"type":                 "object",
		"additionalProperties": s.Value.OpenAPISchema(),
	}

	if s.Desc != "" {
		m["description"] = s.Desc
	}

	return m
}
