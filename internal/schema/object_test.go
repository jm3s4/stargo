package schema_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/ju4n97/stargo/internal/schema"
)

// TestObjectSchema_Validate verifies required field enforcement and nested coordinate error paths.
func TestObjectSchema_Validate(t *testing.T) {
	t.Parallel()

	minLen := 2
	userSchema := &schema.ObjectSchema{
		Name: "User",
		Properties: map[string]schema.Schema{
			"id":   &schema.IntSchema{},
			"name": &schema.StringSchema{MinLen: &minLen},
		},
		Required: []string{"id", "name"},
	}

	tests := []struct {
		name     string
		input    any
		wantCode string
		wantPath string
	}{
		{
			name:  "valid payload passes",
			input: map[string]any{"id": 1, "name": "Jane"},
		},
		{
			name:     "null object rejected",
			input:    nil,
			wantCode: "validation.null",
			wantPath: "body",
		},
		{
			name:     "missing required field",
			input:    map[string]any{"id": 1},
			wantCode: "validation.required",
			wantPath: "body.name",
		},
		{
			name:     "nested property constraint violation",
			input:    map[string]any{"id": 1, "name": "A"},
			wantCode: "validation.string.min_len",
			wantPath: "body.name",
		},
		{
			name:     "invalid primitive type",
			input:    "not_a_map",
			wantCode: "validation.type.object",
			wantPath: "body",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			errs := userSchema.Validate(tc.input, "body")
			if tc.wantCode == "" {
				if len(errs) != 0 {
					t.Fatalf("expected 0 violations, got: %v", errs)
				}
				return
			}

			if len(errs) == 0 {
				t.Fatalf("expected error %q, got none", tc.wantCode)
			}
			if errs[0].Code != tc.wantCode {
				t.Errorf("Code = %q, want %q", errs[0].Code, tc.wantCode)
			}
			if errs[0].Name != tc.wantPath {
				t.Errorf("Name = %q, want %q", errs[0].Name, tc.wantPath)
			}
		})
	}
}

// TestObjectSchema_Coerce verifies default value injection and recursive child property coercion.
func TestObjectSchema_Coerce(t *testing.T) {
	t.Parallel()

	defaultRole := "member"
	userSchema := &schema.ObjectSchema{
		Properties: map[string]schema.Schema{
			"id":   &schema.IntSchema{},
			"role": &schema.StringSchema{Default: &defaultRole},
		},
	}

	t.Run("injects default on missing field", func(t *testing.T) {
		t.Parallel()

		coerced, err := userSchema.Coerce(map[string]any{"id": "100"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		res, ok := coerced.(map[string]any)
		if !ok {
			t.Fatalf("expected map[string]any, got %T", coerced)
		}
		if res["role"] != "member" {
			t.Errorf("role = %v, want %v", res["role"], defaultRole)
		}
		if res["id"] != int64(100) {
			t.Errorf("id = %v, want int64(100)", res["id"])
		}
	})
}

// TestObjectSchema_Mask verifies recursive stripping of undeclared database columns.
func TestObjectSchema_Mask(t *testing.T) {
	t.Parallel()

	addressSchema := &schema.ObjectSchema{
		Properties: map[string]schema.Schema{
			"city": &schema.StringSchema{},
		},
	}

	userSchema := &schema.ObjectSchema{
		Properties: map[string]schema.Schema{
			"id":      &schema.IntSchema{},
			"name":    &schema.StringSchema{},
			"address": addressSchema,
		},
	}

	input := map[string]any{
		"id":                  1,
		"name":                "Jane",
		"password_hash":       "secret_hash_123",
		"internal_tenant_key": 999,
		"address": map[string]any{
			"city":         "Berlin",
			"internal_gps": "52.5200,13.4050",
		},
	}

	want := map[string]any{
		"id":   1,
		"name": "Jane",
		"address": map[string]any{
			"city": "Berlin",
		},
	}

	got := userSchema.Mask(input)
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Mask() mismatch (-want +got):\n%s", diff)
	}
}

// TestObjectSchema_OpenAPISchema verifies reference generation for named schemas and inlining for anonymous ones.
func TestObjectSchema_OpenAPISchema(t *testing.T) {
	t.Parallel()

	t.Run("named schema emits ref", func(t *testing.T) {
		t.Parallel()

		s := &schema.ObjectSchema{Name: "Profile"}
		got := s.OpenAPISchema()
		want := map[string]any{
			"$ref": "#/components/schemas/Profile",
		}
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("OpenAPISchema() mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("anonymous schema inlines full properties", func(t *testing.T) {
		t.Parallel()

		s := &schema.ObjectSchema{
			Properties: map[string]schema.Schema{
				"id": &schema.IntSchema{},
			},
			Required: []string{"id"},
		}
		got := s.OpenAPISchema()
		want := map[string]any{
			"type": "object",
			"properties": map[string]any{
				"id": map[string]any{"type": "integer"},
			},
			"required": []string{"id"},
		}
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("OpenAPISchema() mismatch (-want +got):\n%s", diff)
		}
	})
}
