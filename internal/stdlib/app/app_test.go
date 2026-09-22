package app_test

import (
	"testing"

	"go.starlark.net/starlark"
	"go.starlark.net/starlarkstruct"

	stdlibapp "github.com/ju4n97/stargo/internal/stdlib/app"
)

// TestModule_Exports verifies presence of app and router structs on the module dictionary.
func TestModule_Exports(t *testing.T) {
	t.Parallel()

	mod := stdlibapp.Module()

	appVal, ok := mod["app"]
	if !ok {
		t.Fatal("missing 'app' export in module")
	}
	appStruct, ok := appVal.(*starlarkstruct.Struct)
	if !ok {
		t.Fatalf("expected *starlarkstruct.Struct, got %T", appVal)
	}
	if _, err := appStruct.Attr("new"); err != nil {
		t.Errorf("missing 'new' constructor on app: %v", err)
	}

	routerVal, ok := mod["router"]
	if !ok {
		t.Fatal("missing 'router' export in module")
	}
	routerStruct, ok := routerVal.(*starlarkstruct.Struct)
	if !ok {
		t.Fatalf("expected *starlarkstruct.Struct, got %T", routerVal)
	}
	if _, err := routerStruct.Attr("new"); err != nil {
		t.Errorf("missing 'new' constructor on router: %v", err)
	}
}

// TestApp_ConstructorsAndMethods verifies App and Router creation and method resolution.
func TestApp_ConstructorsAndMethods(t *testing.T) {
	t.Parallel()

	mod := stdlibapp.Module()
	appStruct := mod["app"].(*starlarkstruct.Struct)
	newAppFn, _ := appStruct.Attr("new")
	thread := &starlark.Thread{Name: "test"}

	kwargs := []starlark.Tuple{
		{starlark.String("title"), starlark.String("Inventory Service")},
		{starlark.String("port"), starlark.MakeInt(9000)},
	}

	resVal, err := newAppFn.(starlark.Callable).CallInternal(thread, nil, kwargs)
	if err != nil {
		t.Fatalf("app.new() error: %v", err)
	}

	appVal, ok := resVal.(*stdlibapp.Value)
	if !ok {
		t.Fatalf("expected *stdlibapp.Value, got %T", resVal)
	}

	coreApp := appVal.Unwrap()
	if coreApp.Config == nil || coreApp.Config.Server.Port != 9000 {
		t.Errorf("expected port 9000, got %v", coreApp.Config.Server.Port)
	}
	if coreApp.Config.OpenAPI.Title != "Inventory Service" {
		t.Errorf("expected title 'Inventory Service', got %q", coreApp.Config.OpenAPI.Title)
	}

	expectedMethods := []string{"get", "post", "put", "patch", "delete", "use", "mount"}
	for methodIdx := 0; methodIdx < len(expectedMethods); methodIdx++ {
		method := expectedMethods[methodIdx]
		attr, err := appVal.Attr(method)
		if err != nil || attr == nil {
			t.Errorf("missing expected method %q on app: %v", method, err)
		}
	}
}
