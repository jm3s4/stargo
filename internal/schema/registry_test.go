package schema_test

import (
	"fmt"
	"sync"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/ju4n97/stargo/internal/schema"
)

// TestRegistry_NilAndAnonymousGuards verifies that nil and unnamed schemas are safely ignored.
func TestRegistry_NilAndAnonymousGuards(t *testing.T) {
	t.Parallel()

	reg := schema.NewRegistry()

	// Neither nil nor anonymous schemas should be registered
	reg.Register(nil)
	reg.Register(&schema.ObjectSchema{})
	reg.Register(&schema.ObjectSchema{Name: ""})

	if got := reg.ExportComponents(); len(got) != 0 {
		t.Fatalf("expected 0 components, got %d", len(got))
	}

	if _, ok := reg.Get(""); ok {
		t.Fatal("expected empty name lookup to return false")
	}
}

// TestRegistry_DeeplyNestedReferences verifies multi-level component referencing from documentation (Company -> Address -> Coordinates).
func TestRegistry_DeeplyNestedReferences(t *testing.T) {
	t.Parallel()

	reg := schema.NewRegistry()

	// Level 3: Leaf named component
	coordinates := &schema.ObjectSchema{
		Name: "Coordinates",
		Properties: map[string]schema.Schema{
			"lat": &schema.FloatSchema{},
			"lng": &schema.FloatSchema{},
		},
		Required: []string{"lat", "lng"},
	}

	// Level 2: Intermediate named component referencing Coordinates
	address := &schema.ObjectSchema{
		Name: "Address",
		Properties: map[string]schema.Schema{
			"street": &schema.StringSchema{},
			"city":   &schema.StringSchema{},
			"geo":    coordinates,
		},
		Required: []string{"street", "city", "geo"},
	}

	// Level 1: Root named component referencing Address both directly and as an array of items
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

	// Verify that Company references Address via $ref rather than inlining it
	compMap := components["Company"].(map[string]any)
	props := compMap["properties"].(map[string]any)

	primaryAddrRef := props["primary_address"].(map[string]any)
	if want := "#/components/schemas/Address"; primaryAddrRef["$ref"] != want {
		t.Errorf("primary_address $ref = %v, want %v", primaryAddrRef["$ref"], want)
	}

	branchesList := props["branches"].(map[string]any)
	branchItemRef := branchesList["items"].(map[string]any)
	if want := "#/components/schemas/Address"; branchItemRef["$ref"] != want {
		t.Errorf("branches.items $ref = %v, want %v", branchItemRef["$ref"], want)
	}

	// Verify Address references Coordinates via $ref
	addrMap := components["Address"].(map[string]any)
	addrProps := addrMap["properties"].(map[string]any)
	geoRef := addrProps["geo"].(map[string]any)
	if want := "#/components/schemas/Coordinates"; geoRef["$ref"] != want {
		t.Errorf("geo $ref = %v, want %v", geoRef["$ref"], want)
	}
}

// TestRegistry_RecursiveSelfReference verifies that schemas referencing themselves generate $ref pointers without infinite recursion.
func TestRegistry_RecursiveSelfReference(t *testing.T) {
	t.Parallel()

	reg := schema.NewRegistry()

	// Recursive structure: Category containing sub-categories
	category := &schema.ObjectSchema{
		Name: "Category",
		Properties: map[string]schema.Schema{
			"id":   &schema.IntSchema{},
			"name": &schema.StringSchema{},
		},
	}
	// Self-referencing list:
	category.Properties["subcategories"] = &schema.ListSchema{Item: category}

	reg.Register(category)

	components := reg.ExportComponents()
	catComponent, ok := components["Category"].(map[string]any)
	if !ok {
		t.Fatalf("expected Category component map, got %T", components["Category"])
	}

	props := catComponent["properties"].(map[string]any)
	subcats := props["subcategories"].(map[string]any)
	itemsRef := subcats["items"].(map[string]any)

	// In recursive structures, item must be a $ref pointer, terminating recursion
	want := map[string]any{"$ref": "#/components/schemas/Category"}
	if diff := cmp.Diff(want, itemsRef); diff != "" {
		t.Errorf("recursive items $ref mismatch (-want +got):\n%s", diff)
	}
}

// TestRegistry_ThreadSafety verifies concurrent safe registration and retrieval under race conditions.
func TestRegistry_ThreadSafety(t *testing.T) {
	t.Parallel()

	reg := schema.NewRegistry()
	const workers = 64
	var wg sync.WaitGroup
	wg.Add(workers * 3)

	// Concurrent writers
	for i := range workers {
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

	// Concurrent single getters
	for i := range workers {
		go func(id int) {
			defer wg.Done()
			name := fmt.Sprintf("Model_%d", id)
			_, _ = reg.Get(name)
		}(i)
	}

	// Concurrent full exporters
	for range workers {
		go func() {
			defer wg.Done()
			_ = reg.ExportComponents()
		}()
	}

	wg.Wait()

	components := reg.ExportComponents()
	if len(components) != workers {
		t.Errorf("expected %d components registered, got %d", workers, len(components))
	}
}

// TestRegistry_IdempotentOverwrite verifies that re-registering an updated schema replaces the previous definition.
func TestRegistry_IdempotentOverwrite(t *testing.T) {
	t.Parallel()

	reg := schema.NewRegistry()

	v1 := &schema.ObjectSchema{
		Name: "Item",
		Properties: map[string]schema.Schema{
			"version": &schema.IntSchema{},
		},
	}

	v2 := &schema.ObjectSchema{
		Name: "Item",
		Properties: map[string]schema.Schema{
			"version": &schema.StringSchema{}, // Changed type
		},
	}

	reg.Register(v1)
	reg.Register(v2)

	item, ok := reg.Get("Item")
	if !ok {
		t.Fatal("expected Item to exist")
	}

	if item.Properties["version"].Kind() != schema.KindString {
		t.Errorf("expected updated version field to be string, got %v", item.Properties["version"].Kind())
	}
}
