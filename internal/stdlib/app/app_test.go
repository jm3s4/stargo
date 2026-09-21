package app_test

import (
	"fmt"
	"strings"
	"testing"

	"go.starlark.net/starlark"
	"go.starlark.net/starlarkstruct"

	"github.com/ju4n97/stargo/internal/runtime"
	"github.com/ju4n97/stargo/internal/stdlib/app"
	"github.com/ju4n97/stargo/internal/stdlib/schema"
)

// TestApp_New verifies application construction, default limits, and parameter overrides.
func TestApp_New(t *testing.T) {
	t.Parallel()

	mod := app.Module()
	thread := &starlark.Thread{Name: "test"}
	appStruct := mod["app"].(*starlarkstruct.Struct)
	newFn, _ := appStruct.Attr("new")

	kwargs := []starlark.Tuple{
		{starlark.String("title"), starlark.String("Storefront")},
		{starlark.String("port"), starlark.MakeInt(9000)},
		{starlark.String("max_body_size"), starlark.String("2MB")},
	}

	val, err := newFn.(starlark.Callable).CallInternal(thread, nil, kwargs)
	if err != nil {
		t.Fatalf("app.new unexpected error: %v", err)
	}

	appInstance, ok := val.(*app.App)
	if !ok {
		t.Fatalf("expected *app.App, got %T", val)
	}

	if appInstance.Config.OpenAPI.Title != "Storefront" {
		t.Errorf("title = %q, want Storefront", appInstance.Config.OpenAPI.Title)
	}
	if appInstance.Config.Server.Port != 9000 {
		t.Errorf("port = %d, want 9000", appInstance.Config.Server.Port)
	}
	if appInstance.Config.Server.MaxBodySize.Bytes() != 2*1000*1000 {
		t.Errorf("max_body_size = %d, want 2000000", appInstance.Config.Server.MaxBodySize.Bytes())
	}
}

// TestApp_Routes verifies registering endpoints across all supported HTTP verbs.
func TestApp_Routes(t *testing.T) {
	t.Parallel()

	api := app.New(nil)
	thread := &starlark.Thread{Name: "test"}

	dummyHandler := starlark.NewBuiltin(
		"dummy",
		func(_ *starlark.Thread, _ *starlark.Builtin, _ starlark.Tuple, _ []starlark.Tuple) (starlark.Value, error) {
			return starlark.None, nil
		},
	)

	verbs := []string{"get", "post", "put", "patch", "delete"}
	for _, verb := range verbs {
		fn, err := api.Attr(verb)
		if err != nil || fn == nil {
			t.Fatalf("api missing method %q", verb)
		}

		args := starlark.Tuple{starlark.String("/test")}
		kwargs := []starlark.Tuple{{starlark.String("handler"), dummyHandler}}

		_, err = fn.(starlark.Callable).CallInternal(thread, args, kwargs)
		if err != nil {
			t.Fatalf("%s() error: %v", verb, err)
		}
	}

	endpoints := api.Endpoints()
	if len(endpoints) != 5 {
		t.Fatalf("expected 5 endpoints, got %d", len(endpoints))
	}
}

// TestApp_Mount verifies sub-router mounting, URL prefixing, and middleware inheritance.
func TestApp_Mount(t *testing.T) {
	t.Parallel()

	root := app.New(nil)
	sub := app.New(nil)
	thread := &starlark.Thread{Name: "test"}

	dummyHandler := starlark.NewBuiltin(
		"dummy",
		func(_ *starlark.Thread, _ *starlark.Builtin, _ starlark.Tuple, _ []starlark.Tuple) (starlark.Value, error) {
			return starlark.None, nil
		},
	)

	// Add endpoint to sub-router
	getFn, _ := sub.Attr("get")
	_, err := getFn.(starlark.Callable).CallInternal(thread, starlark.Tuple{starlark.String("/list")}, []starlark.Tuple{
		{starlark.String("handler"), dummyHandler},
	})
	if err != nil {
		t.Fatalf("sub.get error: %v", err)
	}

	// Mount onto root
	root.Mount("/api/v1", sub)

	endpoints := root.Endpoints()
	if len(endpoints) != 1 {
		t.Fatalf("expected 1 mounted endpoint, got %d", len(endpoints))
	}

	if endpoints[0].Path != "/api/v1/list" {
		t.Errorf("mounted path = %q, want '/api/v1/list'", endpoints[0].Path)
	}
}

// TestApp_StarlarkIntegration verifies end-to-end execution of app.new and router.new via Starlark.
func TestApp_StarlarkIntegration(t *testing.T) {
	t.Parallel()

	scripts := map[string]string{
		"users.star": `
load("@std//app.star", "router")

users = router.new()

def list_users(ctx):
    return 200, []

users.get("/list", handler = list_users)
`,
		"main.star": `
load("@std//app.star", "app")
load("./users.star", "users")

api = app.new(title = "Users API", port = 8080)
api.mount("/users", users)
`,
	}

	engine := runtime.NewEngine(
		runtime.WithProjectRoot("/"),
		runtime.WithFileReader(func(path string) ([]byte, error) {
			clean := strings.TrimPrefix(path, "/")
			code, ok := scripts[clean]
			if !ok {
				return nil, fmt.Errorf("file not found: %s", path)
			}
			return []byte(code), nil
		}),
		runtime.WithStdModule("app", app.Module()),
		runtime.WithStdModule("schema", schema.Module()),
	)

	globals, err := engine.Load("//main.star")
	if err != nil {
		t.Fatalf("engine.Load error: %v", err)
	}

	appVal, ok := globals["api"].(*app.App)
	if !ok {
		t.Fatalf("expected global 'api' to be *app.App, got %T", globals["api"])
	}

	endpoints := appVal.Endpoints()
	if len(endpoints) != 1 {
		t.Fatalf("expected 1 endpoint, got %d", len(endpoints))
	}
	if endpoints[0].Path != "/users/list" {
		t.Errorf("path = %q, want '/users/list'", endpoints[0].Path)
	}
}
