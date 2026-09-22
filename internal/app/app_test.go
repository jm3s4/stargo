package app_test

import (
	"testing"

	"go.starlark.net/starlark"

	coreapp "github.com/ju4n97/stargo/internal/app"
	"github.com/ju4n97/stargo/internal/config"
)

// TestApp_MountHierarchy verifies prefix path normalization and endpoint inheritance.
func TestApp_MountHierarchy(t *testing.T) {
	t.Parallel()

	root := coreapp.New(config.Default())
	sub := coreapp.New(nil)

	sub.AddEndpoint(&coreapp.Endpoint{
		Method: "GET",
		Path:   "/items",
	})
	sub.AddEndpoint(&coreapp.Endpoint{
		Method: "POST",
		Path:   "/items/{id}",
	})

	root.Mount("/api/v1", sub)

	endpoints := root.Endpoints()
	if len(endpoints) != 2 {
		t.Fatalf("expected 2 mounted endpoints, got %d", len(endpoints))
	}

	if endpoints[0].Path != "/api/v1/items" {
		t.Errorf("endpoint 0 path = %q, want '/api/v1/items'", endpoints[0].Path)
	}
	if endpoints[1].Path != "/api/v1/items/{id}" {
		t.Errorf("endpoint 1 path = %q, want '/api/v1/items/{id}'", endpoints[1].Path)
	}
}

// TestApp_Find verifies searching evaluated globals for the single exported root App.
func TestApp_Find(t *testing.T) {
	t.Parallel()

	rootConfig := config.Default()
	rootApp := coreapp.New(rootConfig)

	mockVal := &mockAppVal{app: rootApp}

	globals := starlark.StringDict{
		"api": mockVal,
	}

	found, err := coreapp.Find(globals)
	if err != nil {
		t.Fatalf("unexpected Find error: %v", err)
	}

	if found != rootApp {
		t.Errorf("found app mismatch")
	}
}

// TestApp_FindMissingError verifies reporting an error when no root application is exported.
func TestApp_FindMissingError(t *testing.T) {
	t.Parallel()

	globals := starlark.StringDict{
		"x": starlark.MakeInt(42),
	}

	found, err := coreapp.Find(globals)
	if err == nil {
		t.Fatal("expected error finding missing app, got nil")
	}
	if found != nil {
		t.Errorf("expected nil app, got %v", found)
	}
}

// mockAppVal wraps an App to satisfy the Starlark Value interface in tests.
type mockAppVal struct {
	app *coreapp.App
}

// Unwrap exposes the wrapped App instance.
func (m *mockAppVal) Unwrap() *coreapp.App {
	return m.app
}

// String implements [starlark.Value].
func (m *mockAppVal) String() string { return "<mockAppVal>" }

// Type implements [starlark.Value].
func (m *mockAppVal) Type() string { return "mockAppVal" }

// Freeze implements [starlark.Value].
func (m *mockAppVal) Freeze() {}

// Truth implements [starlark.Value].
func (m *mockAppVal) Truth() starlark.Bool { return starlark.True }

// Hash implements [starlark.Value].
func (m *mockAppVal) Hash() (uint32, error) { return 0, nil }
