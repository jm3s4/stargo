package schema_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/ju4n97/stargo/internal/schema"
)

// TestRecordSchema_Validate verifies validation of arbitrary string keys against a uniform value contract.
func TestRecordSchema_Validate(t *testing.T) {
	t.Parallel()

	minValue := int64(0)
	record := &schema.RecordSchema{
		Value: &schema.IntSchema{Min: &minValue},
	}

	t.Run("valid key-value mappings", func(t *testing.T) {
		t.Parallel()

		errs := record.Validate(map[string]any{"cpu": 10, "memory": 20}, "query.metrics")
		if len(errs) != 0 {
			t.Fatalf("expected 0 violations, got: %v", errs)
		}
	})

	t.Run("child path correctly reported", func(t *testing.T) {
		t.Parallel()

		errs := record.Validate(map[string]any{"cpu": -5}, "query.metrics")
		if len(errs) != 1 {
			t.Fatalf("expected 1 violation, got %d", len(errs))
		}
		if errs[0].Name != "query.metrics.cpu" {
			t.Errorf("Name = %q, want query.metrics.cpu", errs[0].Name)
		}
		if errs[0].Code != "validation.number.min" {
			t.Errorf("Code = %q, want validation.number.min", errs[0].Code)
		}
	})
}

// TestRecordSchema_OpenAPISchema verifies additionalProperties structure generation.
func TestRecordSchema_OpenAPISchema(t *testing.T) {
	t.Parallel()

	record := &schema.RecordSchema{Value: &schema.StringSchema{}}
	got := record.OpenAPISchema()
	want := map[string]any{
		"type": "object",
		"additionalProperties": map[string]any{
			"type": "string",
		},
	}

	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("OpenAPISchema() mismatch (-want +got):\n%s", diff)
	}
}
