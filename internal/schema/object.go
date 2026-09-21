package schema

import (
	"errors"
	"fmt"
)

// ObjectSchema implements [Schema] for key-value data structures.
// It defines a key-value data structure with declared properties, required fields,
// and optional component registration for OpenAPI #/components/schemas references.
type ObjectSchema struct {
	Name       string
	Desc       string
	Properties map[string]Schema
	Required   []string
}

// Kind implements [Schema].
func (s *ObjectSchema) Kind() Kind {
	return KindObject
}

// Description implements [Schema].
func (s *ObjectSchema) Description() string {
	return s.Desc
}

// SchemaName implements [NamedSchema].
func (s *ObjectSchema) SchemaName() string {
	return s.Name
}

// IsNamed implements [NamedSchema].
func (s *ObjectSchema) IsNamed() bool {
	return s.Name != ""
}

// Validate implements [Validator].
// It checks required fields and validates child properties recursively.
func (s *ObjectSchema) Validate(val any, path string) []InvalidParam {
	if val == nil {
		return []InvalidParam{violation(path, "validation.null")}
	}

	obj, ok := val.(map[string]any)
	if !ok {
		return []InvalidParam{violation(path, "validation.type.object", map[string]any{"received": fmt.Sprintf("%T", val)})}
	}

	var errs []InvalidParam

	for _, req := range s.Required {
		v, exists := obj[req]
		if !exists || v == nil {
			errs = append(errs, violation(JoinPath(path, req), "validation.required", map[string]any{"field": req}))
		}
	}

	for key, fieldSchema := range s.Properties {
		fieldVal, exists := obj[key]
		if !exists || fieldVal == nil {
			continue
		}
		fieldErrs := fieldSchema.Validate(fieldVal, JoinPath(path, key))
		errs = append(errs, fieldErrs...)
	}

	return errs
}

// Coerce implements [Coercer].
// It recursively applies default values to missing fields and coerces child properties.
func (s *ObjectSchema) Coerce(val any) (any, error) {
	if val == nil {
		return nil, errors.New("object is required")
	}

	obj, ok := val.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("cannot coerce type %T to object", val)
	}

	out := make(map[string]any, len(obj))
	for k, v := range obj {
		out[k] = v
	}

	for k, prop := range s.Properties {
		if curVal, exists := out[k]; exists {
			coerced, err := prop.Coerce(curVal)
			if err != nil {
				return nil, fmt.Errorf("property %q: %w", k, err)
			}
			out[k] = coerced
		} else {
			if defaulted, err := prop.Coerce(nil); err == nil && defaulted != nil {
				out[k] = defaulted
			}
		}
	}

	return out, nil
}

// Mask implements [Masker].
// It drops undeclared dictionary keys and applies child masking recursively.
func (s *ObjectSchema) Mask(val any) any {
	if val == nil {
		return nil
	}

	srcMap, ok := val.(map[string]any)
	if !ok {
		return val
	}

	out := make(map[string]any, len(s.Properties))
	for propName, propSchema := range s.Properties {
		if propVal, exists := srcMap[propName]; exists {
			out[propName] = propSchema.Mask(propVal)
		}
	}

	return out
}

// OpenAPISchema implements [OpenAPIExporter].
// It emits a $ref pointer if named, or inlines the definition if anonymous.
func (s *ObjectSchema) OpenAPISchema() map[string]any {
	if s.IsNamed() {
		return map[string]any{
			"$ref": "#/components/schemas/" + s.Name,
		}
	}
	return s.FullSchema()
}

// FullSchema generates the complete inline JSON Schema structure without $ref encapsulation.
func (s *ObjectSchema) FullSchema() map[string]any {
	props := make(map[string]any, len(s.Properties))
	for k, v := range s.Properties {
		props[k] = v.OpenAPISchema()
	}

	m := map[string]any{
		"type":       "object",
		"properties": props,
	}

	if s.Desc != "" {
		m["description"] = s.Desc
	}
	if len(s.Required) > 0 {
		m["required"] = s.Required
	}

	return m
}
