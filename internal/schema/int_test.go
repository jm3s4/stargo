package schema_test

import (
	"encoding/json"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/ju4n97/stargo/internal/schema"
)

// TestIntSchema_Validate verifies boundaries, step multiples, float rejection, and json.Number support.
func TestIntSchema_Validate(t *testing.T) {
	t.Parallel()

	minValue := int64(10)
	maxValue := int64(100)
	multiple := int64(5)

	s := &schema.IntSchema{
		Min:        &minValue,
		Max:        &maxValue,
		MultipleOf: &multiple,
		Enum:       []int64{15, 20, 25, 30},
	}

	tests := []struct {
		name     string
		input    any
		wantCode string
	}{
		{"valid int", 20, ""},
		{"valid int64", int64(25), ""},
		{"valid float64 whole number", 30.0, ""},
		{"valid json.Number", json.Number("20"), ""},
		{"null rejected", nil, "validation.null"},
		{"reject float-as-int", 20.5, "validation.type.float_as_int"},
		{"below minimum", 5, "validation.number.min"},
		{"above maximum", 105, "validation.number.max"},
		{"not multiple of step", 22, "validation.number.multiple_of"},
		{"not in allowed enum", 35, "validation.string.enum"},
		{"invalid type", "twenty", "validation.type.integer"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			errs := s.Validate(tc.input, "query.step")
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

// TestIntSchema_Coerce verifies string parsing, json.Number parsing, and default fallback.
func TestIntSchema_Coerce(t *testing.T) {
	t.Parallel()

	def := int64(42)
	s := &schema.IntSchema{Default: &def}

	t.Run("coerces numeric string with spaces", func(t *testing.T) {
		t.Parallel()

		got, err := s.Coerce("  128  ")
		if err != nil || got != int64(128) {
			t.Fatalf("Coerce() = %v, err %v", got, err)
		}
	})

	t.Run("coerces json.Number", func(t *testing.T) {
		t.Parallel()

		got, err := s.Coerce(json.Number("256"))
		if err != nil || got != int64(256) {
			t.Fatalf("Coerce() = %v, err %v", got, err)
		}
	})

	t.Run("rejects fractional float string", func(t *testing.T) {
		t.Parallel()

		_, err := s.Coerce("12.34")
		if err == nil {
			t.Fatal("expected error coercing float string to int")
		}
	})

	t.Run("applies default on nil input", func(t *testing.T) {
		t.Parallel()

		got, err := s.Coerce(nil)
		if err != nil || got != def {
			t.Fatalf("Coerce(nil) = %v, err %v", got, err)
		}
	})
}

// TestIntSchema_OpenAPISchema verifies integer specification output.
func TestIntSchema_OpenAPISchema(t *testing.T) {
	t.Parallel()

	minValue := int64(1)
	maxValue := int64(10)
	step := int64(2)
	def := int64(4)

	s := &schema.IntSchema{
		Desc:       "Page limit",
		Min:        &minValue,
		Max:        &maxValue,
		MultipleOf: &step,
		Default:    &def,
		Enum:       []int64{2, 4, 6, 8, 10},
	}

	want := map[string]any{
		"type":        "integer",
		"description": "Page limit",
		"minimum":     int64(1),
		"maximum":     int64(10),
		"multipleOf":  int64(2),
		"default":     int64(4),
		"enum":        []int64{2, 4, 6, 8, 10},
	}

	got := s.OpenAPISchema()
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("OpenAPISchema() mismatch (-want +got):\n%s", diff)
	}
}
