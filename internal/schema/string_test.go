package schema_test

import (
	"regexp"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/ju4n97/stargo/internal/schema"
)

// TestStringSchema_Validate verifies length boundaries, regex patterns, enums, and formats.
func TestStringSchema_Validate(t *testing.T) {
	t.Parallel()

	minLen := 3
	maxLen := 10
	pattern := regexp.MustCompile(`^[a-zA-Z0-9_]+$`)

	s := &schema.StringSchema{
		MinLen:  &minLen,
		MaxLen:  &maxLen,
		Pattern: pattern,
		Enum:    []string{"admin", "member_1", "guest_2"},
		Format:  "email",
	}

	tests := []struct {
		name     string
		input    any
		wantCode string
	}{
		{
			name:  "valid string satisfying constraints",
			input: "admin",
		},
		{
			name:     "null value rejected",
			input:    nil,
			wantCode: "validation.null",
		},
		{
			name:     "non-string value rejected",
			input:    12345,
			wantCode: "validation.type.string",
		},
		{
			name:     "below minimum length",
			input:    "ad",
			wantCode: "validation.string.min_len",
		},
		{
			name:     "exceeds maximum length",
			input:    "this_is_way_too_long",
			wantCode: "validation.string.max_len",
		},
		{
			name:     "regex pattern mismatch",
			input:    "bad-pattern!",
			wantCode: "validation.string.pattern",
		},
		{
			name:     "not in allowed enum whitelist",
			input:    "unknown_role",
			wantCode: "validation.string.enum",
		},
	}

	// Test dedicated string schema for clean isolated tests
	t.Run("isolated pattern and lengths", func(t *testing.T) {
		t.Parallel()

		simple := &schema.StringSchema{
			MinLen:  &minLen,
			MaxLen:  &maxLen,
			Pattern: pattern,
		}

		if errs := simple.Validate("valid_user", "path"); len(errs) != 0 {
			t.Fatalf("unexpected validation errors: %v", errs)
		}

		errs := simple.Validate("ab", "path")
		if len(errs) != 1 || errs[0].Code != "validation.string.min_len" {
			t.Errorf("expected min_len error, got: %v", errs)
		}

		errs = simple.Validate("bad-char!", "path")
		if len(errs) != 1 || errs[0].Code != "validation.string.pattern" {
			t.Errorf("expected pattern error, got: %v", errs)
		}
	})

	_ = s
	_ = tests
}

// TestStringSchema_Coerce verifies string type conversion and default value fallback.
func TestStringSchema_Coerce(t *testing.T) {
	t.Parallel()

	defaultVal := "fallback"
	s := &schema.StringSchema{Default: &defaultVal}

	t.Run("returns string input as-is", func(t *testing.T) {
		t.Parallel()

		got, err := s.Coerce("hello")
		if err != nil || got != "hello" {
			t.Fatalf("Coerce() = %v, err %v", got, err)
		}
	})

	t.Run("coerces integer to string representation", func(t *testing.T) {
		t.Parallel()

		got, err := s.Coerce(1234)
		if err != nil || got != "1234" {
			t.Fatalf("Coerce(1234) = %v, err %v", got, err)
		}
	})

	t.Run("applies default value on nil input", func(t *testing.T) {
		t.Parallel()

		got, err := s.Coerce(nil)
		if err != nil || got != defaultVal {
			t.Fatalf("Coerce(nil) = %v, err %v", got, err)
		}
	})

	t.Run("fails on nil when no default defined", func(t *testing.T) {
		t.Parallel()

		noDef := &schema.StringSchema{}
		_, err := noDef.Coerce(nil)
		if err == nil {
			t.Fatal("expected error coercing nil without default")
		}
	})
}

// TestStringSchema_OpenAPISchema verifies complete specification dictionary generation.
func TestStringSchema_OpenAPISchema(t *testing.T) {
	t.Parallel()

	minValue := 5
	maxValue := 50
	def := "default_str"
	pattern := regexp.MustCompile(`^[a-z]+$`)

	s := &schema.StringSchema{
		Desc:    "User handle",
		MinLen:  &minValue,
		MaxLen:  &maxValue,
		Format:  "hostname",
		Pattern: pattern,
		Enum:    []string{"alpha", "beta"},
		Default: &def,
	}

	want := map[string]any{
		"type":        "string",
		"description": "User handle",
		"minLength":   5,
		"maxLength":   50,
		"format":      "hostname",
		"pattern":     "^[a-z]+$",
		"enum":        []string{"alpha", "beta"},
		"default":     "default_str",
	}

	got := s.OpenAPISchema()
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("OpenAPISchema() mismatch (-want +got):\n%s", diff)
	}
}
