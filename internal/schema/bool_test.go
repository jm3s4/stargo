package schema_test

import (
	"fmt"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/ju4n97/stargo/internal/schema"
)

// TestBoolSchema_Validate verifies strict boolean validation.
func TestBoolSchema_Validate(t *testing.T) {
	t.Parallel()

	s := &schema.BoolSchema{}

	t.Run("accepts true and false", func(t *testing.T) {
		t.Parallel()

		if errs := s.Validate(true, "test"); len(errs) != 0 {
			t.Errorf("unexpected errors on true: %v", errs)
		}
		if errs := s.Validate(false, "test"); len(errs) != 0 {
			t.Errorf("unexpected errors on false: %v", errs)
		}
	})

	t.Run("rejects non-boolean primitives", func(t *testing.T) {
		t.Parallel()

		errs := s.Validate("true", "test")
		if len(errs) != 1 || errs[0].Code != "validation.type.boolean" {
			t.Errorf("expected validation.type.boolean, got: %v", errs)
		}
	})
}

// TestBoolSchema_Coerce verifies truthy string coercion and integer flag parsing.
func TestBoolSchema_Coerce(t *testing.T) {
	t.Parallel()

	s := &schema.BoolSchema{}

	tests := []struct {
		input   any
		want    bool
		wantErr bool
	}{
		{"true", true, false},
		{"TRUE", true, false},
		{"1", true, false},
		{"yes", true, false},
		{"t", true, false},
		{"false", false, false},
		{"0", false, false},
		{"no", false, false},
		{"f", false, false},
		{1, true, false},
		{0, false, false},
		{int64(1), true, false},
		{"invalid_bool", false, true},
		{struct{}{}, false, true},
	}

	for _, tc := range tests {
		t.Run(fmt.Sprintf("%v", tc.input), func(t *testing.T) {
			t.Parallel()

			got, err := s.Coerce(tc.input)
			if (err != nil) != tc.wantErr {
				t.Fatalf("Coerce(%v) err = %v, wantErr %v", tc.input, err, tc.wantErr)
			}
			if !tc.wantErr && got != tc.want {
				t.Errorf("Coerce(%v) = %v, want %v", tc.input, got, tc.want)
			}
		})
	}
}

// TestBoolSchema_OpenAPISchema verifies OpenAPI boolean schema output.
func TestBoolSchema_OpenAPISchema(t *testing.T) {
	t.Parallel()

	def := false
	s := &schema.BoolSchema{
		Desc:    "Archive flag",
		Default: &def,
	}

	want := map[string]any{
		"type":        "boolean",
		"description": "Archive flag",
		"default":     false,
	}

	got := s.OpenAPISchema()
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("OpenAPISchema() mismatch (-want +got):\n%s", diff)
	}
}
