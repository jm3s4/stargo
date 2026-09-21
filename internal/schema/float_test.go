package schema_test

import (
	"encoding/json"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/ju4n97/stargo/internal/schema"
)

// TestFloatSchema_Validate verifies fractional step increments, limits, and numeric types.
func TestFloatSchema_Validate(t *testing.T) {
	t.Parallel()

	minValue := 0.01
	maxValue := 1000.0
	multiple := 0.01 // Standard currency step

	s := &schema.FloatSchema{
		Min:        &minValue,
		Max:        &maxValue,
		MultipleOf: &multiple,
	}

	tests := []struct {
		name     string
		input    any
		wantCode string
	}{
		{"valid float64 price", 19.99, ""},
		{"valid int promoted to float", 50, ""},
		{"valid json.Number", json.Number("10.50"), ""},
		{"null rejected", nil, "validation.null"},
		{"below minimum price", 0.005, "validation.number.min"},
		{"exceeds max limit", 1000.01, "validation.number.max"},
		{"fractional precision violation", 10.555, "validation.number.multiple_of"},
		{"invalid type", "free", "validation.type.number"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			errs := s.Validate(tc.input, "body.price")
			if tc.wantCode == "" {
				if len(errs) != 0 {
					t.Fatalf("unexpected validation errors: %v", errs)
				}
				return
			}

			if len(errs) == 0 {
				t.Fatalf("expected violation %q, got none", tc.wantCode)
			}
			if errs[0].Code != tc.wantCode {
				t.Errorf("Code = %q, want %q", errs[0].Code, tc.wantCode)
			}
		})
	}
}

// TestFloatSchema_Coerce verifies string parsing into float64 values.
func TestFloatSchema_Coerce(t *testing.T) {
	t.Parallel()

	s := &schema.FloatSchema{}

	t.Run("parses float string", func(t *testing.T) {
		t.Parallel()

		got, err := s.Coerce("  12.345  ")
		if err != nil || got != 12.345 {
			t.Fatalf("Coerce() = %v, err %v", got, err)
		}
	})

	t.Run("coerces integer input", func(t *testing.T) {
		t.Parallel()

		got, err := s.Coerce(100)
		if err != nil || got != 100.0 {
			t.Fatalf("Coerce(100) = %v, err %v", got, err)
		}
	})
}

// TestFloatSchema_OpenAPISchema verifies OpenAPI number definition mapping.
func TestFloatSchema_OpenAPISchema(t *testing.T) {
	t.Parallel()

	minValue := 0.5
	maxValue := 5.0
	step := 0.5
	def := 2.5

	s := &schema.FloatSchema{
		Desc:       "Product rating",
		Min:        &minValue,
		Max:        &maxValue,
		MultipleOf: &step,
		Default:    &def,
	}

	want := map[string]any{
		"type":        "number",
		"description": "Product rating",
		"minimum":     0.5,
		"maximum":     5.0,
		"multipleOf":  0.5,
		"default":     2.5,
	}

	got := s.OpenAPISchema()
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("OpenAPISchema() mismatch (-want +got):\n%s", diff)
	}
}
