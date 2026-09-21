package schema_test

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sync"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/ju4n97/stargo/internal/schema"
)

// TestHelpers verifies Kind strings, path concatenation, and RFC format validations.
func TestHelpers(t *testing.T) {
	t.Parallel()

	t.Run("kind string representations", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			kind schema.Kind
			want string
		}{
			{schema.KindString, "string"},
			{schema.KindInt, "integer"},
			{schema.KindFloat, "number"},
			{schema.KindBool, "boolean"},
			{schema.KindAny, "any"},
			{schema.KindObject, "object"},
			{schema.KindList, "array"},
			{schema.KindRecord, "record"},
			{schema.KindUnion, "union"},
			{schema.KindFile, "file"},
			{schema.KindInvalid, "invalid"},
			{schema.Kind(999), "invalid"},
		}

		for _, tc := range tests {
			t.Run(tc.want, func(t *testing.T) {
				t.Parallel()
				if got := tc.kind.String(); got != tc.want {
					t.Errorf("String() = %q, want %q", got, tc.want)
				}
			})
		}
	})

	t.Run("join path dot notation", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			base string
			elem string
			want string
		}{
			{"", "body", "body"},
			{"body", "user", "body.user"},
			{"body.user", "email", "body.user.email"},
			{"query", "page", "query.page"},
		}

		for _, tc := range tests {
			t.Run(tc.want, func(t *testing.T) {
				t.Parallel()
				if got := schema.JoinPath(tc.base, tc.elem); got != tc.want {
					t.Errorf("JoinPath(%q, %q) = %q, want %q", tc.base, tc.elem, got, tc.want)
				}
			})
		}
	})

	t.Run("validate format RFC compliance", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			format   string
			value    string
			wantCode string
		}{
			{"email", "user@example.com", ""},
			{"email", "not-an-email", "validation.format.email"},
			{"uuid", "0191eb5a-7360-7a09-9fd8-fa76b2512f6b", ""},
			{"uuid", "00000000-0000-0000-0000-000000000000", ""},
			{"uuid", "not-a-valid-uuid", "validation.format.uuid"},
			{"uri", "https://api.example.com/v1", ""},
			{"uri", "/relative/path", "validation.format.uri"},
			{"date-time", "2026-09-19T05:30:00Z", ""},
			{"date-time", "invalid-date", "validation.format.date_time"},
			{"date", "2026-09-19", ""},
			{"date", "2026-13-40", "validation.format.date"},
			{"ipv4", "127.0.0.1", ""},
			{"ipv4", "256.0.0.1", "validation.format.ipv4"},
			{"ipv6", "::1", ""},
			{"ipv6", "192.168.1.1", "validation.format.ipv6"},
			{"hostname", "api.service.internal", ""},
			{"hostname", "-bad-.com", "validation.format.hostname"},
		}

		for _, tc := range tests {
			t.Run(tc.format+"_"+tc.value, func(t *testing.T) {
				t.Parallel()
				code, _ := schema.ValidateFormat(tc.format, tc.value)
				if code != tc.wantCode {
					t.Errorf("ValidateFormat(%q, %q) code = %q, want %q", tc.format, tc.value, code, tc.wantCode)
				}
			})
		}
	})
}

// TestStringSchema tests validation, coercion, masking, and OpenAPI generation for strings.
func TestStringSchema(t *testing.T) {
	t.Parallel()

	minLen := 3
	maxLen := 10
	pattern := regexp.MustCompile(`^[a-z0-9_]+$`)

	s := &schema.StringSchema{
		MinLen:  &minLen,
		MaxLen:  &maxLen,
		Pattern: pattern,
		Enum:    []string{"admin", "member_1", "guest_2"},
	}

	t.Run("validate", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name     string
			input    any
			wantCode string
		}{
			{"valid string", "admin", ""},
			{"null rejected", nil, "validation.null"},
			{"wrong type integer rejected", 12345, "validation.type.string"},
			{"below min_len", "ad", "validation.string.min_len"},
			{"above max_len", "this_is_too_long", "validation.string.max_len"},
			{"pattern mismatch", "bad-char!", "validation.string.pattern"},
			{"enum mismatch", "unknown", "validation.string.enum"},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				errs := s.Validate(tc.input, "body.username")
				if tc.wantCode == "" {
					if len(errs) != 0 {
						t.Fatalf("expected 0 violations, got: %v", errs)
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
	})

	t.Run("coerce", func(t *testing.T) {
		t.Parallel()

		def := "fallback_val"
		withDefault := &schema.StringSchema{Default: &def}

		tests := []struct {
			name    string
			schema  *schema.StringSchema
			input   any
			want    string
			wantErr bool
		}{
			{"string passthrough", withDefault, "hello", "hello", false},
			{"integer to string", withDefault, 42, "42", false},
			{"boolean to string", withDefault, true, "true", false},
			{"nil uses default", withDefault, nil, def, false},
			{"nil without default returns error", &schema.StringSchema{}, nil, "", true},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				got, err := tc.schema.Coerce(tc.input)
				if (err != nil) != tc.wantErr {
					t.Fatalf("Coerce(%v) err = %v, wantErr %v", tc.input, err, tc.wantErr)
				}
				if !tc.wantErr && got != tc.want {
					t.Errorf("Coerce(%v) = %v, want %v", tc.input, got, tc.want)
				}
			})
		}
	})

	t.Run("mask", func(t *testing.T) {
		t.Parallel()
		if got := s.Mask("secret_text"); got != "secret_text" {
			t.Errorf("Mask() = %v, want 'secret_text'", got)
		}
	})

	t.Run("openapi", func(t *testing.T) {
		t.Parallel()
		def := "guest_2"
		documented := &schema.StringSchema{
			Desc:    "User handle",
			MinLen:  &minLen,
			MaxLen:  &maxLen,
			Format:  "hostname",
			Pattern: pattern,
			Enum:    []string{"admin", "guest_2"},
			Default: &def,
		}

		want := map[string]any{
			"type":        "string",
			"description": "User handle",
			"minLength":   3,
			"maxLength":   10,
			"format":      "hostname",
			"pattern":     "^[a-z0-9_]+$",
			"enum":        []string{"admin", "guest_2"},
			"default":     "guest_2",
		}

		got := documented.OpenAPISchema()
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("OpenAPISchema() mismatch (-want +got):\n%s", diff)
		}
	})
}

// TestIntSchema tests validation, coercion, masking, and OpenAPI generation for integers.
func TestIntSchema(t *testing.T) {
	t.Parallel()

	minValue := int64(10)
	maxValue := int64(100)
	step := int64(5)

	s := &schema.IntSchema{
		Min:        &minValue,
		Max:        &maxValue,
		MultipleOf: &step,
		Enum:       []int64{15, 20, 25, 30},
	}

	t.Run("validate", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name     string
			input    any
			wantCode string
		}{
			{"valid int", 20, ""},
			{"valid int64", int64(25), ""},
			{"valid whole float", 30.0, ""},
			{"valid json.Number", json.Number("20"), ""},
			{"null rejected", nil, "validation.null"},
			{"fractional float rejected", 20.5, "validation.type.float_as_int"},
			{"below min", 5, "validation.number.min"},
			{"above max", 105, "validation.number.max"},
			{"step violation", 22, "validation.number.multiple_of"},
			{"enum mismatch", 35, "validation.string.enum"},
			{"wrong type string rejected", "twenty", "validation.type.integer"},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				errs := s.Validate(tc.input, "query.step")
				if tc.wantCode == "" {
					if len(errs) != 0 {
						t.Fatalf("expected 0 violations, got: %v", errs)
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
	})

	t.Run("coerce", func(t *testing.T) {
		t.Parallel()

		def := int64(42)
		withDefault := &schema.IntSchema{Default: &def}

		tests := []struct {
			name    string
			schema  *schema.IntSchema
			input   any
			want    int64
			wantErr bool
		}{
			{"int passthrough", withDefault, 10, 10, false},
			{"int64 passthrough", withDefault, int64(20), 20, false},
			{"numeric string with spaces", withDefault, "  128  ", 128, false},
			{"json.Number", withDefault, json.Number("256"), 256, false},
			{"whole float to int", withDefault, 50.0, 50, false},
			{"nil uses default", withDefault, nil, def, false},
			{"fractional float string rejected", withDefault, "12.34", 0, true},
			{"non-numeric string rejected", withDefault, "abc", 0, true},
			{"nil without default returns error", &schema.IntSchema{}, nil, 0, true},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				got, err := tc.schema.Coerce(tc.input)
				if (err != nil) != tc.wantErr {
					t.Fatalf("Coerce(%v) err = %v, wantErr %v", tc.input, err, tc.wantErr)
				}
				if !tc.wantErr && got != tc.want {
					t.Errorf("Coerce(%v) = %v, want %v", tc.input, got, tc.want)
				}
			})
		}
	})

	t.Run("mask", func(t *testing.T) {
		t.Parallel()
		if got := s.Mask(int64(42)); got != int64(42) {
			t.Errorf("Mask() = %v, want 42", got)
		}
	})

	t.Run("openapi", func(t *testing.T) {
		t.Parallel()
		def := int64(20)
		documented := &schema.IntSchema{
			Desc:       "Page limit",
			Min:        &minValue,
			Max:        &maxValue,
			MultipleOf: &step,
			Default:    &def,
			Enum:       []int64{15, 20, 25, 30},
		}

		want := map[string]any{
			"type":        "integer",
			"description": "Page limit",
			"minimum":     int64(10),
			"maximum":     int64(100),
			"multipleOf":  int64(5),
			"default":     int64(20),
			"enum":        []int64{15, 20, 25, 30},
		}

		got := documented.OpenAPISchema()
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("OpenAPISchema() mismatch (-want +got):\n%s", diff)
		}
	})
}

// TestFloatSchema tests validation, coercion, masking, and OpenAPI generation for floating-point numbers.
func TestFloatSchema(t *testing.T) {
	t.Parallel()

	minValue := 0.01
	maxValue := 1000.0
	step := 0.01

	s := &schema.FloatSchema{
		Min:        &minValue,
		Max:        &maxValue,
		MultipleOf: &step,
	}

	t.Run("validate", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name     string
			input    any
			wantCode string
		}{
			{"valid float64", 19.99, ""},
			{"valid int promoted", 50, ""},
			{"valid json.Number", json.Number("10.50"), ""},
			{"null rejected", nil, "validation.null"},
			{"below min", 0.005, "validation.number.min"},
			{"above max", 1000.01, "validation.number.max"},
			{"fractional precision violation", 10.555, "validation.number.multiple_of"},
			{"wrong type string rejected", "free", "validation.type.number"},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				errs := s.Validate(tc.input, "body.price")
				if tc.wantCode == "" {
					if len(errs) != 0 {
						t.Fatalf("expected 0 violations, got: %v", errs)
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
	})

	t.Run("coerce", func(t *testing.T) {
		t.Parallel()

		def := 9.99
		withDefault := &schema.FloatSchema{Default: &def}

		tests := []struct {
			name    string
			schema  *schema.FloatSchema
			input   any
			want    float64
			wantErr bool
		}{
			{"float64 passthrough", withDefault, 19.99, 19.99, false},
			{"float string with spaces", withDefault, "  12.345  ", 12.345, false},
			{"int promoted to float", withDefault, 100, 100.0, false},
			{"json.Number", withDefault, json.Number("2.5"), 2.5, false},
			{"nil uses default", withDefault, nil, def, false},
			{"non-numeric string rejected", withDefault, "invalid", 0, true},
			{"nil without default returns error", &schema.FloatSchema{}, nil, 0, true},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				got, err := tc.schema.Coerce(tc.input)
				if (err != nil) != tc.wantErr {
					t.Fatalf("Coerce(%v) err = %v, wantErr %v", tc.input, err, tc.wantErr)
				}
				if !tc.wantErr && got != tc.want {
					t.Errorf("Coerce(%v) = %v, want %v", tc.input, got, tc.want)
				}
			})
		}
	})

	t.Run("mask", func(t *testing.T) {
		t.Parallel()
		if got := s.Mask(3.14); got != 3.14 {
			t.Errorf("Mask() = %v, want 3.14", got)
		}
	})

	t.Run("openapi", func(t *testing.T) {
		t.Parallel()
		def := 2.5
		documented := &schema.FloatSchema{
			Desc:       "Rating",
			Min:        &minValue,
			Max:        &maxValue,
			MultipleOf: &step,
			Default:    &def,
		}

		want := map[string]any{
			"type":        "number",
			"description": "Rating",
			"minimum":     0.01,
			"maximum":     1000.0,
			"multipleOf":  0.01,
			"default":     2.5,
		}

		got := documented.OpenAPISchema()
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("OpenAPISchema() mismatch (-want +got):\n%s", diff)
		}
	})
}

// TestBoolSchema tests validation, coercion, masking, and OpenAPI generation for booleans.
func TestBoolSchema(t *testing.T) {
	t.Parallel()

	s := &schema.BoolSchema{}

	t.Run("validate", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name     string
			input    any
			wantCode string
		}{
			{"true passes", true, ""},
			{"false passes", false, ""},
			{"null rejected", nil, "validation.null"},
			{"string true rejected", "true", "validation.type.boolean"},
			{"integer 1 rejected", 1, "validation.type.boolean"},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				errs := s.Validate(tc.input, "body.active")
				if tc.wantCode == "" {
					if len(errs) != 0 {
						t.Fatalf("expected 0 violations, got: %v", errs)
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
	})

	t.Run("coerce", func(t *testing.T) {
		t.Parallel()

		def := true
		withDefault := &schema.BoolSchema{Default: &def}

		tests := []struct {
			name    string
			schema  *schema.BoolSchema
			input   any
			want    bool
			wantErr bool
		}{
			{"bool passthrough", withDefault, false, false, false},
			{"string true", withDefault, "true", true, false},
			{"string TRUE", withDefault, "TRUE", true, false},
			{"string 1", withDefault, "1", true, false},
			{"string yes", withDefault, "yes", true, false},
			{"string false", withDefault, "false", false, false},
			{"string 0", withDefault, "0", false, false},
			{"string no", withDefault, "no", false, false},
			{"int 1", withDefault, 1, true, false},
			{"int 0", withDefault, 0, false, false},
			{"nil uses default", withDefault, nil, def, false},
			{"invalid string rejected", withDefault, "not_a_bool", false, true},
			{"nil without default returns error", &schema.BoolSchema{}, nil, false, true},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				got, err := tc.schema.Coerce(tc.input)
				if (err != nil) != tc.wantErr {
					t.Fatalf("Coerce(%v) err = %v, wantErr %v", tc.input, err, tc.wantErr)
				}
				if !tc.wantErr && got != tc.want {
					t.Errorf("Coerce(%v) = %v, want %v", tc.input, got, tc.want)
				}
			})
		}
	})

	t.Run("mask", func(t *testing.T) {
		t.Parallel()
		if got := s.Mask(true); got != true {
			t.Errorf("Mask() = %v, want true", got)
		}
	})

	t.Run("openapi", func(t *testing.T) {
		t.Parallel()
		def := false
		documented := &schema.BoolSchema{
			Desc:    "Archive flag",
			Default: &def,
		}

		want := map[string]any{
			"type":        "boolean",
			"description": "Archive flag",
			"default":     false,
		}

		got := documented.OpenAPISchema()
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("OpenAPISchema() mismatch (-want +got):\n%s", diff)
		}
	})
}

// TestAnySchema tests unrestricted passthrough for freeform JSON payloads.
func TestAnySchema(t *testing.T) {
	t.Parallel()

	s := &schema.AnySchema{Desc: "Freeform payload"}

	t.Run("validate accepts anything", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name  string
			input any
		}{
			{"string", "text"},
			{"int", 123},
			{"map", map[string]any{"key": "value"}},
			{"slice", []any{1, 2, 3}},
			{"nil", nil},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				if errs := s.Validate(tc.input, "body.meta"); len(errs) != 0 {
					t.Errorf("expected 0 violations, got: %v", errs)
				}
			})
		}
	})

	t.Run("coerce and mask preserve untouched", func(t *testing.T) {
		t.Parallel()

		payload := map[string]any{"internal_key": "data"}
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

	t.Run("openapi", func(t *testing.T) {
		t.Parallel()
		want := map[string]any{"description": "Freeform payload"}
		got := s.OpenAPISchema()
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("OpenAPISchema() mismatch (-want +got):\n%s", diff)
		}
	})
}

// TestObjectSchema tests validation, defaults injection, egress column stripping, and OpenAPI schema generation.
func TestObjectSchema(t *testing.T) {
	t.Parallel()

	minLen := 2
	defaultRole := "member"

	userSchema := &schema.ObjectSchema{
		Name: "User",
		Properties: map[string]schema.Schema{
			"id":   &schema.IntSchema{},
			"name": &schema.StringSchema{MinLen: &minLen},
			"role": &schema.StringSchema{Default: &defaultRole},
		},
		Required: []string{"id", "name"},
	}

	t.Run("validate", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name     string
			input    any
			wantCode string
			wantPath string
		}{
			{
				name:  "valid object",
				input: map[string]any{"id": 1, "name": "Alice"},
			},
			{
				name:     "null rejected",
				input:    nil,
				wantCode: "validation.null",
				wantPath: "body",
			},
			{
				name:     "non-map rejected",
				input:    "not_a_map",
				wantCode: "validation.type.object",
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
					t.Fatalf("expected violation %q, got none", tc.wantCode)
				}
				if errs[0].Code != tc.wantCode {
					t.Errorf("Code = %q, want %q", errs[0].Code, tc.wantCode)
				}
				if errs[0].Name != tc.wantPath {
					t.Errorf("Name = %q, want %q", errs[0].Name, tc.wantPath)
				}
			})
		}
	})

	t.Run("coerce injects defaults and coerces children", func(t *testing.T) {
		t.Parallel()

		input := map[string]any{"id": "100", "name": "Alice"}
		coerced, err := userSchema.Coerce(input)
		if err != nil {
			t.Fatalf("Coerce() unexpected error: %v", err)
		}

		res := coerced.(map[string]any)
		if res["id"] != int64(100) {
			t.Errorf("id = %v, want int64(100)", res["id"])
		}
		if res["role"] != "member" {
			t.Errorf("role = %v, want 'member'", res["role"])
		}

		if _, err := userSchema.Coerce(nil); err == nil {
			t.Fatal("expected error coercing nil object")
		}
	})

	t.Run("mask strips undeclared columns recursively", func(t *testing.T) {
		t.Parallel()

		addressSchema := &schema.ObjectSchema{
			Properties: map[string]schema.Schema{
				"city": &schema.StringSchema{},
			},
		}

		parentSchema := &schema.ObjectSchema{
			Properties: map[string]schema.Schema{
				"id":      &schema.IntSchema{},
				"address": addressSchema,
			},
		}

		input := map[string]any{
			"id":            1,
			"password_hash": "secret",
			"address": map[string]any{
				"city":        "Berlin",
				"internal_id": 999,
			},
		}

		want := map[string]any{
			"id": 1,
			"address": map[string]any{
				"city": "Berlin",
			},
		}

		got := parentSchema.Mask(input)
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("Mask() mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("openapi reference and inlined", func(t *testing.T) {
		t.Parallel()

		// Named schema emits $ref
		named := &schema.ObjectSchema{Name: "Profile"}
		wantRef := map[string]any{"$ref": "#/components/schemas/Profile"}
		if diff := cmp.Diff(wantRef, named.OpenAPISchema()); diff != "" {
			t.Errorf("named OpenAPISchema() mismatch (-want +got):\n%s", diff)
		}

		// Anonymous schema inlines
		anon := &schema.ObjectSchema{
			Properties: map[string]schema.Schema{"id": &schema.IntSchema{}},
			Required:   []string{"id"},
		}
		wantInline := map[string]any{
			"type": "object",
			"properties": map[string]any{
				"id": map[string]any{"type": "integer"},
			},
			"required": []string{"id"},
		}
		if diff := cmp.Diff(wantInline, anon.OpenAPISchema()); diff != "" {
			t.Errorf("anonymous OpenAPISchema() mismatch (-want +got):\n%s", diff)
		}
	})
}

// TestListSchema tests validation, uniqueness duplicate index detection, coercion, and masking for arrays.
func TestListSchema(t *testing.T) {
	t.Parallel()

	minItems := 2
	maxItems := 4
	listSchema := &schema.ListSchema{
		Item:        &schema.StringSchema{},
		MinItems:    &minItems,
		MaxItems:    &maxItems,
		UniqueItems: true,
	}

	t.Run("validate", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name     string
			input    any
			wantCode string
			wantPath string
		}{
			{"valid array", []any{"apple", "banana", "cherry"}, "", ""},
			{"null rejected", nil, "validation.null", "body.tags"},
			{"under min items", []any{"single"}, "validation.array.min_items", "body.tags"},
			{"exceeds max items", []any{"a", "b", "c", "d", "e"}, "validation.array.max_items", "body.tags"},
			{"duplicate item violation", []any{"apple", "banana", "apple"}, "validation.array.unique_items", "body.tags[2]"},
			{"child element violation path", []any{"apple", 123}, "validation.type.string", "body.tags[1]"},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				errs := listSchema.Validate(tc.input, "body.tags")
				if tc.wantCode == "" {
					if len(errs) != 0 {
						t.Fatalf("expected 0 violations, got: %v", errs)
					}
					return
				}
				if len(errs) == 0 {
					t.Fatalf("expected violation %q, got none", tc.wantCode)
				}
				if errs[0].Code != tc.wantCode {
					t.Errorf("Code = %q, want %q", errs[0].Code, tc.wantCode)
				}
				if errs[0].Name != tc.wantPath {
					t.Errorf("Name = %q, want %q", errs[0].Name, tc.wantPath)
				}
			})
		}
	})

	t.Run("coerce child items", func(t *testing.T) {
		t.Parallel()

		intList := &schema.ListSchema{Item: &schema.IntSchema{}}
		coerced, err := intList.Coerce([]any{"10", "20"})
		if err != nil {
			t.Fatalf("Coerce() unexpected error: %v", err)
		}
		want := []any{int64(10), int64(20)}
		if diff := cmp.Diff(want, coerced); diff != "" {
			t.Errorf("Coerce() mismatch (-want +got):\n%s", diff)
		}

		if _, err := intList.Coerce(nil); err == nil {
			t.Fatal("expected error coercing nil list")
		}
	})

	t.Run("mask recursive array items", func(t *testing.T) {
		t.Parallel()

		userSchema := &schema.ObjectSchema{
			Properties: map[string]schema.Schema{
				"id": &schema.IntSchema{},
			},
		}
		list := &schema.ListSchema{Item: userSchema}

		input := []any{
			map[string]any{"id": 1, "secret": "drop"},
			map[string]any{"id": 2, "secret": "drop"},
		}
		want := []any{
			map[string]any{"id": 1},
			map[string]any{"id": 2},
		}

		got := list.Mask(input)
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("Mask() mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("openapi", func(t *testing.T) {
		t.Parallel()

		want := map[string]any{
			"type": "array",
			"items": map[string]any{
				"type": "string",
			},
			"minItems":    2,
			"maxItems":    4,
			"uniqueItems": true,
		}

		got := listSchema.OpenAPISchema()
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("OpenAPISchema() mismatch (-want +got):\n%s", diff)
		}
	})
}

// TestRecordSchema tests validation, coercion, masking, and additionalProperties for dynamic key records.
func TestRecordSchema(t *testing.T) {
	t.Parallel()

	minValue := int64(0)
	record := &schema.RecordSchema{
		Value: &schema.IntSchema{Min: &minValue},
	}

	t.Run("validate", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name     string
			input    any
			wantCode string
			wantPath string
		}{
			{"valid mapping", map[string]any{"cpu": 10, "mem": 20}, "", ""},
			{"null rejected", nil, "validation.null", "query.metrics"},
			{"wrong type string", "not_a_map", "validation.type.record", "query.metrics"},
			{"child violation", map[string]any{"cpu": -5}, "validation.number.min", "query.metrics.cpu"},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				errs := record.Validate(tc.input, "query.metrics")
				if tc.wantCode == "" {
					if len(errs) != 0 {
						t.Fatalf("expected 0 violations, got: %v", errs)
					}
					return
				}
				if len(errs) == 0 {
					t.Fatalf("expected violation %q, got none", tc.wantCode)
				}
				if errs[0].Code != tc.wantCode {
					t.Errorf("Code = %q, want %q", errs[0].Code, tc.wantCode)
				}
				if errs[0].Name != tc.wantPath {
					t.Errorf("Name = %q, want %q", errs[0].Name, tc.wantPath)
				}
			})
		}
	})

	t.Run("coerce and mask", func(t *testing.T) {
		t.Parallel()

		input := map[string]any{"val": "100"}
		coerced, err := record.Coerce(input)
		if err != nil {
			t.Fatalf("Coerce() error: %v", err)
		}
		if coerced.(map[string]any)["val"] != int64(100) {
			t.Errorf("Coerce() = %v, want int64(100)", coerced)
		}

		if got := record.Mask(map[string]any{"a": 1}); got.(map[string]any)["a"] != 1 {
			t.Errorf("Mask() did not preserve record entry: %v", got)
		}
	})

	t.Run("openapi", func(t *testing.T) {
		t.Parallel()

		want := map[string]any{
			"type": "object",
			"additionalProperties": map[string]any{
				"type":    "integer",
				"minimum": int64(0),
			},
		}

		got := record.OpenAPISchema()
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("OpenAPISchema() mismatch (-want +got):\n%s", diff)
		}
	})
}

// TestUnionSchema tests polymorphic oneOf validation, branch coercion, and masking.
func TestUnionSchema(t *testing.T) {
	t.Parallel()

	union := &schema.UnionSchema{
		Schemas: []schema.Schema{
			&schema.IntSchema{},
			&schema.StringSchema{},
		},
	}

	t.Run("validate branches", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name     string
			input    any
			wantCode string
		}{
			{"accepts int", 42, ""},
			{"accepts string", "order_123", ""},
			{"rejects boolean unsupported", true, "validation.union.no_match"},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				errs := union.Validate(tc.input, "body.id")
				if tc.wantCode == "" {
					if len(errs) != 0 {
						t.Fatalf("expected 0 violations, got: %v", errs)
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
	})

	t.Run("coerce and mask", func(t *testing.T) {
		t.Parallel()

		// String "42" coerces to int on first branch
		got, err := union.Coerce("42")
		if err != nil || got != int64(42) {
			t.Errorf("Coerce() = %v (err: %v), want int64(42)", got, err)
		}

		if masked := union.Mask(int64(42)); masked != int64(42) {
			t.Errorf("Mask() = %v, want 42", masked)
		}
	})

	t.Run("openapi", func(t *testing.T) {
		t.Parallel()

		want := map[string]any{
			"oneOf": []map[string]any{
				{"type": "integer"},
				{"type": "string"},
			},
		}

		got := union.OpenAPISchema()
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("OpenAPISchema() mismatch (-want +got):\n%s", diff)
		}
	})
}

// TestFileSchema tests validation, descriptor checking, and binary specification generation for multipart files.
func TestFileSchema(t *testing.T) {
	t.Parallel()

	s := &schema.FileSchema{
		MaxSize:      1024 * 1024,
		AllowedTypes: []string{"image/png", "image/jpeg"},
	}

	t.Run("validate", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name     string
			input    any
			wantCode string
		}{
			{
				name: "valid upload descriptor",
				input: &schema.FileDescriptor{
					Filename: "avatar.png",
					Size:     512,
					MIMEType: "image/png",
				},
				wantCode: "",
			},
			{
				name:     "null rejected",
				input:    nil,
				wantCode: "validation.null",
			},
			{
				name:     "wrong type string rejected",
				input:    "path/to/file.png",
				wantCode: "validation.type.file",
			},
			{
				name: "oversized file rejected",
				input: &schema.FileDescriptor{
					Filename: "huge.png",
					Size:     2 * 1024 * 1024,
					MIMEType: "image/png",
				},
				wantCode: "validation.file.max_size",
			},
			{
				name: "disallowed mime type rejected",
				input: &schema.FileDescriptor{
					Filename: "doc.pdf",
					Size:     1024,
					MIMEType: "application/pdf",
				},
				wantCode: "validation.file.mime_type",
			},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				errs := s.Validate(tc.input, "body.avatar")
				if tc.wantCode == "" {
					if len(errs) != 0 {
						t.Fatalf("expected 0 violations, got: %v", errs)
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
	})

	t.Run("coerce and mask", func(t *testing.T) {
		t.Parallel()

		desc := &schema.FileDescriptor{Filename: "avatar.png"}
		got, err := s.Coerce(desc)
		if err != nil || got != desc {
			t.Fatalf("Coerce() failed: %v", err)
		}
		if masked := s.Mask(desc); masked != desc {
			t.Errorf("Mask() did not preserve file descriptor: %v", masked)
		}

		if _, err := s.Coerce("bad_type"); err == nil {
			t.Fatal("expected error coercing non-descriptor string")
		}
	})

	t.Run("openapi", func(t *testing.T) {
		t.Parallel()

		s := &schema.FileSchema{Desc: "Avatar upload"}
		want := map[string]any{
			"type":        "string",
			"format":      "binary",
			"description": "Avatar upload",
		}

		got := s.OpenAPISchema()
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("OpenAPISchema() mismatch (-want +got):\n%s", diff)
		}
	})
}

// TestRegistry verifies component registration, nested references, recursion termination, and thread safety.
func TestRegistry(t *testing.T) {
	t.Parallel()

	t.Run("nil and anonymous guards", func(t *testing.T) {
		t.Parallel()

		reg := schema.NewRegistry()
		reg.Register(nil)
		reg.Register(&schema.ObjectSchema{})
		reg.Register(&schema.ObjectSchema{Name: ""})

		if got := reg.ExportComponents(); len(got) != 0 {
			t.Fatalf("expected 0 components, got %d", len(got))
		}
		if _, ok := reg.Get(""); ok {
			t.Fatal("expected empty name lookup to return false")
		}
	})

	t.Run("deeply nested component references", func(t *testing.T) {
		t.Parallel()

		reg := schema.NewRegistry()

		coordinates := &schema.ObjectSchema{
			Name: "Coordinates",
			Properties: map[string]schema.Schema{
				"lat": &schema.FloatSchema{},
				"lng": &schema.FloatSchema{},
			},
			Required: []string{"lat", "lng"},
		}

		address := &schema.ObjectSchema{
			Name: "Address",
			Properties: map[string]schema.Schema{
				"street": &schema.StringSchema{},
				"geo":    coordinates,
			},
			Required: []string{"street", "geo"},
		}

		company := &schema.ObjectSchema{
			Name: "Company",
			Properties: map[string]schema.Schema{
				"name":            &schema.StringSchema{},
				"primary_address": address,
				"branches":        &schema.ListSchema{Item: address},
			},
			Required: []string{"name", "primary_address"},
		}

		reg.Register(coordinates)
		reg.Register(address)
		reg.Register(company)

		components := reg.ExportComponents()
		if len(components) != 3 {
			t.Fatalf("expected 3 registered components, got %d", len(components))
		}

		compProps := components["Company"].(map[string]any)["properties"].(map[string]any)
		if want := "#/components/schemas/Address"; compProps["primary_address"].(map[string]any)["$ref"] != want {
			t.Errorf("primary_address $ref = %v, want %v", compProps["primary_address"], want)
		}

		branchesItems := compProps["branches"].(map[string]any)["items"].(map[string]any)
		if want := "#/components/schemas/Address"; branchesItems["$ref"] != want {
			t.Errorf("branches.items $ref = %v, want %v", branchesItems, want)
		}
	})

	t.Run("recursive self reference generates ref", func(t *testing.T) {
		t.Parallel()

		reg := schema.NewRegistry()
		category := &schema.ObjectSchema{
			Name: "Category",
			Properties: map[string]schema.Schema{
				"id": &schema.IntSchema{},
			},
		}
		category.Properties["subcategories"] = &schema.ListSchema{Item: category}

		reg.Register(category)

		components := reg.ExportComponents()
		catProps := components["Category"].(map[string]any)["properties"].(map[string]any)
		itemsRef := catProps["subcategories"].(map[string]any)["items"].(map[string]any)

		want := map[string]any{"$ref": "#/components/schemas/Category"}
		if diff := cmp.Diff(want, itemsRef); diff != "" {
			t.Errorf("recursive items $ref mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("concurrent access thread safety", func(t *testing.T) {
		t.Parallel()

		reg := schema.NewRegistry()
		const workers = 50
		var wg sync.WaitGroup
		wg.Add(workers * 3)

		for i := 0; i < workers; i++ {
			go func(id int) {
				defer wg.Done()
				name := fmt.Sprintf("Model_%d", id)
				reg.Register(&schema.ObjectSchema{
					Name: name,
					Properties: map[string]schema.Schema{
						"id": &schema.IntSchema{},
					},
				})
			}(i)
		}

		for i := 0; i < workers; i++ {
			go func(id int) {
				defer wg.Done()
				name := fmt.Sprintf("Model_%d", id)
				_, _ = reg.Get(name)
			}(i)
		}

		for i := 0; i < workers; i++ {
			go func() {
				defer wg.Done()
				_ = reg.ExportComponents()
			}()
		}

		wg.Wait()
	})
}
