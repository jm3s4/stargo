package runtime_test

import (
	"testing"

	"github.com/ju4n97/stargo/internal/runtime"
)

// TestResolver_UniversalGrammar verifies strict resolution across all 5 domain prefixes.
func TestResolver_UniversalGrammar(t *testing.T) {
	t.Parallel()

	r := runtime.NewResolver("/workspace/app")

	tests := []struct {
		name          string
		importPath    string
		currentFile   string
		wantCategory  runtime.ModuleCategory
		wantName      string
		wantPath      string
		wantCanonical string
		wantErr       bool
	}{
		// Standard library (@std//<name>.star)
		{
			name:          "std_valid",
			importPath:    "@std//route.star",
			wantCategory:  runtime.CategoryStd,
			wantName:      "route",
			wantPath:      "route.star",
			wantCanonical: "@std//route.star",
		},
		{
			name:       "std_missing_star_extension",
			importPath: "@std//route",
			wantErr:    true,
		},
		{
			name:       "std_nested_forbidden",
			importPath: "@std//foo/bar.star",
			wantErr:    true,
		},

		// Native Go modules (@native//<name>)
		{
			name:          "native_valid",
			importPath:    "@native//stripe",
			wantCategory:  runtime.CategoryNative,
			wantName:      "stripe",
			wantPath:      "stripe",
			wantCanonical: "@native//stripe",
		},
		{
			name:       "native_with_star_rejected",
			importPath: "@native//stripe.star",
			wantErr:    true,
		},

		// Root relative (//<path>.star)
		{
			name:          "project_root_valid",
			importPath:    "//routes/users.star",
			wantCategory:  runtime.CategoryRootRelative,
			wantPath:      "routes/users.star",
			wantCanonical: "//routes/users.star",
		},
		{
			name:       "project_missing_star_rejected",
			importPath: "//routes/users",
			wantErr:    true,
		},
		{
			name:       "project_escape_rejected",
			importPath: "//../secret.star",
			wantErr:    true,
		},

		// Relative (./ and ../)
		{
			name:          "relative_valid",
			importPath:    "./helper.star",
			currentFile:   "routes/auth.star",
			wantCategory:  runtime.CategoryRelative,
			wantPath:      "routes/helper.star",
			wantCanonical: "routes/helper.star",
		},
		{
			name:        "relative_without_caller_rejected",
			importPath:  "./helper.star",
			currentFile: "",
			wantErr:     true,
		},

		// External package (@<pkg>//<file>.star)
		{
			name:          "package_entrypoint_valid",
			importPath:    "@dice//mod.star",
			wantCategory:  runtime.CategoryPackage,
			wantName:      "dice",
			wantPath:      "mod.star",
			wantCanonical: "@dice//mod.star",
		},
		{
			name:          "package_public_submodule_valid",
			importPath:    "@auth//jwt.star",
			wantCategory:  runtime.CategoryPackage,
			wantName:      "auth",
			wantPath:      "jwt.star",
			wantCanonical: "@auth//jwt.star",
		},
		{
			name:       "package_internal_directory_blocked",
			importPath: "@dice//internal/generator.star",
			wantErr:    true,
		},
		{
			name:       "package_underscore_file_blocked",
			importPath: "@dice//_hidden.star",
			wantErr:    true,
		},
		{
			name:       "package_shorthand_without_double_slash_rejected",
			importPath: "@dice",
			wantErr:    true,
		},
		{
			name:       "bare_import_rejected",
			importPath: "random.star",
			wantErr:    true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := r.Resolve(tc.importPath, tc.currentFile)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("Resolve(%q) expected error, got nil", tc.importPath)
				}
				return
			}

			if err != nil {
				t.Fatalf("Resolve(%q) unexpected error: %v", tc.importPath, err)
			}

			if got.Category != tc.wantCategory {
				t.Errorf("Category = %v, want %v", got.Category, tc.wantCategory)
			}
			if got.Name != tc.wantName {
				t.Errorf("Name = %q, want %q", got.Name, tc.wantName)
			}
			if got.Path != tc.wantPath {
				t.Errorf("Path = %q, want %q", got.Path, tc.wantPath)
			}
			if got.Canonical != tc.wantCanonical {
				t.Errorf("Canonical = %q, want %q", got.Canonical, tc.wantCanonical)
			}
		})
	}
}
