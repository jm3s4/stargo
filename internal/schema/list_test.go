package schema_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/ju4n97/stargo/internal/schema"
)

// TestListSchema_Validate verifies bounds checking, duplicate item rejection, and index pathing.
func TestListSchema_Validate(t *testing.T) {
	t.Parallel()

	minItems := 2
	maxItems := 4
	listSchema := &schema.ListSchema{
		Item:        &schema.StringSchema{},
		MinItems:    &minItems,
		MaxItems:    &maxItems,
		UniqueItems: true,
	}

	tests := []struct {
		name     string
		input    any
		wantCode string
		wantPath string
	}{
		{
			name:  "valid array",
			input: []any{"apple", "banana", "cherry"},
		},
		{
			name:     "under minimum items",
			input:    []any{"single"},
			wantCode: "validation.array.min_items",
			wantPath: "body.tags",
		},
		{
			name:     "exceeds maximum items",
			input:    []any{"a", "b", "c", "d", "e"},
			wantCode: "validation.array.max_items",
			wantPath: "body.tags",
		},
		{
			name:     "duplicate item violation",
			input:    []any{"apple", "banana", "apple"},
			wantCode: "validation.array.unique_items",
			wantPath: "body.tags[2]",
		},
		{
			name:     "element constraint violation pathing",
			input:    []any{"apple", 123},
			wantCode: "validation.type.string",
			wantPath: "body.tags[1]",
		},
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
}

// TestListSchema_Mask verifies that egress masking applies recursively to every item in the slice.
func TestListSchema_Mask(t *testing.T) {
	t.Parallel()

	userSchema := &schema.ObjectSchema{
		Properties: map[string]schema.Schema{
			"id": &schema.IntSchema{},
		},
	}
	list := &schema.ListSchema{Item: userSchema}

	input := []any{
		map[string]any{"id": 1, "secret": "drop_me"},
		map[string]any{"id": 2, "secret": "drop_me"},
	}
	want := []any{
		map[string]any{"id": 1},
		map[string]any{"id": 2},
	}

	got := list.Mask(input)
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Mask() mismatch (-want +got):\n%s", diff)
	}
}
