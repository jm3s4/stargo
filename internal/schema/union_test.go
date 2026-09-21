package schema_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/ju4n97/stargo/internal/schema"
)

// TestUnionSchema_Validate verifies polymorphic oneOf evaluation.
func TestUnionSchema_Validate(t *testing.T) {
	t.Parallel()

	union := &schema.UnionSchema{
		Schemas: []schema.Schema{
			&schema.IntSchema{},
			&schema.StringSchema{},
		},
	}

	t.Run("accepts integer branch", func(t *testing.T) {
		t.Parallel()

		if errs := union.Validate(42, "body.id"); len(errs) != 0 {
			t.Fatalf("unexpected violations: %v", errs)
		}
	})

	t.Run("accepts string branch", func(t *testing.T) {
		t.Parallel()

		if errs := union.Validate("order_123", "body.id"); len(errs) != 0 {
			t.Fatalf("unexpected violations: %v", errs)
		}
	})

	t.Run("rejects unsupported type across all branches", func(t *testing.T) {
		t.Parallel()

		errs := union.Validate(true, "body.id")
		if len(errs) != 1 {
			t.Fatalf("expected 1 violation, got %d", len(errs))
		}
		if errs[0].Code != "validation.union.no_match" {
			t.Errorf("Code = %q, want validation.union.no_match", errs[0].Code)
		}
	})
}

// TestUnionSchema_OpenAPISchema verifies oneOf specification emission.
func TestUnionSchema_OpenAPISchema(t *testing.T) {
	t.Parallel()

	union := &schema.UnionSchema{
		Schemas: []schema.Schema{
			&schema.IntSchema{},
			&schema.StringSchema{},
		},
	}

	got := union.OpenAPISchema()
	want := map[string]any{
		"oneOf": []map[string]any{
			{"type": "integer"},
			{"type": "string"},
		},
	}

	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("OpenAPISchema() mismatch (-want +got):\n%s", diff)
	}
}
