package runtime_test

import (
	"testing"

	"github.com/ju4n97/stargo/internal/runtime"
)

// TestResolver_HappyPaths verifies canonical resolution across all module categories.
func TestResolver_HappyPaths(t *testing.T) {
	t.Parallel()

	r := runtime.NewResolver("/app")

	tests := []struct {
		name          string
		importPath    string
		callerPath    string
		wantCategory  runtime.ModuleCategory
		wantPath      string
		wantCanonical string
	}{
		{
			name:          "standard library",
			importPath:    "@std//sql.star",
			callerPath:    "main.star",
			wantCategory:  runtime.CategoryStd,
			wantPath:      "sql.star",
			wantCanonical: "@std//sql.star",
		},
		{
			name:          "native module",
			importPath:    "@native//crypto",
			callerPath:    "main.star",
			wantCategory:  runtime.CategoryNative,
			wantPath:      "crypto",
			wantCanonical: "@native//crypto",
		},
		{
			name:          "root-relative module",
			importPath:    "//connections.star",
			callerPath:    "routes/citas.star",
			wantCategory:  runtime.CategoryRootRelative,
			wantPath:      "connections.star",
			wantCanonical: "//connections.star",
		},
		{
			name:          "sibling relative import",
			importPath:    "./citas.star",
			callerPath:    "routes/main.star",
			wantCategory:  runtime.CategoryRelative,
			wantPath:      "routes/citas.star",
			wantCanonical: "//routes/citas.star",
		},
		{
			name:          "parent relative import",
			importPath:    "../connections.star",
			callerPath:    "routes/citas.star",
			wantCategory:  runtime.CategoryRelative,
			wantPath:      "connections.star",
			wantCanonical: "//connections.star",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mod, err := r.Resolve(tc.importPath, tc.callerPath)
			if err != nil {
				t.Fatalf("unexpected Resolve() error: %v", err)
			}

			if mod.Category != tc.wantCategory {
				t.Errorf("Category = %v, want %v", mod.Category, tc.wantCategory)
			}
			if mod.Path != tc.wantPath {
				t.Errorf("Path = %q, want %q", mod.Path, tc.wantPath)
			}
			if mod.Canonical != tc.wantCanonical {
				t.Errorf("Canonical = %q, want %q", mod.Canonical, tc.wantCanonical)
			}
		})
	}
}

// TestResolver_EdgeCases verifies error conditions and directory escape protections.
func TestResolver_EdgeCases(t *testing.T) {
	t.Parallel()

	r := runtime.NewResolver("/app")

	tests := []struct {
		name       string
		importPath string
		callerPath string
	}{
		{"empty import path", "", "main.star"},
		{"escapes workspace via root", "//../secret.star", "main.star"},
		{"escapes workspace via relative", "../../secret.star", "routes/citas.star"},
		{"relative import without caller", "./citas.star", ""},
		{"missing star extension on std", "@std//sql", "main.star"},
		{"missing star extension on root", "//connections", "main.star"},
		{"native module with star extension", "@native//crypto.star", "main.star"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := r.Resolve(tc.importPath, tc.callerPath)
			if err == nil {
				t.Errorf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

// TestResolver_CanonicalEquivalence verifies that relative and root imports share the same cache key.
func TestResolver_CanonicalEquivalence(t *testing.T) {
	t.Parallel()

	r := runtime.NewResolver("/app")

	relMod, err := r.Resolve("../connections.star", "routes/citas.star")
	if err != nil {
		t.Fatalf("Resolve(../connections.star) error: %v", err)
	}

	rootMod, err := r.Resolve("//connections.star", "routes/agenda.star")
	if err != nil {
		t.Fatalf("Resolve(//connections.star) error: %v", err)
	}

	if relMod.Canonical != rootMod.Canonical {
		t.Errorf("expected matching canonical keys: %q != %q", relMod.Canonical, rootMod.Canonical)
	}
}
