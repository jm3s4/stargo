package schema

// AnySchema implements [Schema] for any type.
type AnySchema struct {
	Desc string
}

// Kind implements [Kind].
func (s *AnySchema) Kind() Kind {
	return KindAny
}

// Description implements [Description].
func (s *AnySchema) Description() string {
	return s.Desc
}

// Validate implements [Validator].
func (s *AnySchema) Validate(val any, path string) []InvalidParam {
	return nil
}

// Coerce implements [Coercer].
func (s *AnySchema) Coerce(val any) (any, error) {
	return val, nil
}

// Mask implements [Masker].
func (s *AnySchema) Mask(val any) any {
	return val
}

// OpenAPISchema implements [OpenAPIExporter].
func (s *AnySchema) OpenAPISchema() map[string]any {
	m := make(map[string]any)
	if s.Desc != "" {
		m["description"] = s.Desc
	}
	return m
}
