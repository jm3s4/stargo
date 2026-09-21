package schema

import "errors"

// UnionSchema implements [Schema] for polymorphic values.
// It defines a polymorphic value matching one of several schemas (OpenAPI oneOf).
type UnionSchema struct {
	Desc    string
	Schemas []Schema
}

// Kind implements [Schema].
func (s *UnionSchema) Kind() Kind {
	return KindUnion
}

// Description implements [Schema].
func (s *UnionSchema) Description() string {
	return s.Desc
}

// Validate implements [Validator].
// It verifies that the input satisfies at least one branch in the union.
func (s *UnionSchema) Validate(val any, path string) []InvalidParam {
	for _, branch := range s.Schemas {
		if errs := branch.Validate(val, path); len(errs) == 0 {
			return nil
		}
	}

	return []InvalidParam{violation(path, "validation.union.no_match")}
}

// Coerce implements [Coercer].
// It returns the result from the first branch that coerces without error.
func (s *UnionSchema) Coerce(val any) (any, error) {
	for _, branch := range s.Schemas {
		if coerced, err := branch.Coerce(val); err == nil {
			return coerced, nil
		}
	}

	return nil, errors.New("value could not be coerced by any union branch")
}

// Mask implements [Masker].
// It delegates masking to the first branch that passes validation.
func (s *UnionSchema) Mask(val any) any {
	for _, branch := range s.Schemas {
		if errs := branch.Validate(val, ""); len(errs) == 0 {
			return branch.Mask(val)
		}
	}

	return val
}

// OpenAPISchema implements [OpenAPIExporter].
func (s *UnionSchema) OpenAPISchema() map[string]any {
	branches := make([]map[string]any, len(s.Schemas))
	for i, branch := range s.Schemas {
		branches[i] = branch.OpenAPISchema()
	}

	m := map[string]any{
		"oneOf": branches,
	}

	if s.Desc != "" {
		m["description"] = s.Desc
	}

	return m
}
