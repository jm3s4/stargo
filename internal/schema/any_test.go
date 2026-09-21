package schema_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/ju4n97/stargo/internal/schema"
)

// TestAnySchema verifies unrestricted passthrough for freeform JSON payloads.
func TestAnySchema(t *testing.T) {
	t.Parallel()

	s := &schema.AnySchema{Desc: "Freeform metadata"}

	t.Run("validates any type without violations", func(t *testing.T) {
		t.Parallel()

		if errs := s.Validate("str", "meta"); len(errs) != 0 {
			t.Errorf("unexpected error: %v", errs)
		}
		if errs := s.Validate(map[string]any{"nested": 123}, "meta"); len(errs) != 0 {
			t.Errorf("unexpected error: %v", errs)
		}
		if errs := s.Validate(nil, "meta"); len(errs) != 0 {
			t.Errorf("unexpected error: %v", errs)
		}
	})

	t.Run("coerces and masks data untouched", func(t *testing.T) {
		t.Parallel()

		payload := map[string]any{"arbitrary_key": "data"}
		coerced, err := s.Coerce(payload)
		if err != nil {
			t.Fatalf("unexpected coercion error: %v", err)
		}
		if diff := cmp.Diff(payload, coerced); diff != "" {
			t.Errorf("Coerce() mismatch (-want +got):\n%s", diff)
		}

		masked := s.Mask(payload)
		if diff := cmp.Diff(payload, masked); diff != "" {
			t.Errorf("Mask() mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("exports empty OpenAPI schema", func(t *testing.T) {
		t.Parallel()

		got := s.OpenAPISchema()
		want := map[string]any{"description": "Freeform metadata"}
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("OpenAPISchema() mismatch (-want +got):\n%s", diff)
		}
	})
}
