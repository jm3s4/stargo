package stargo_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.starlark.net/starlark"

	"github.com/ju4n97/stargo"
)

// TestApp_Embed verifies mounting an App as an http.Handler with an in-memory script.
func TestApp_Embed(t *testing.T) {
	t.Parallel()

	scripts := map[string]string{
		"main.star": `
load("@std//app.star", "app")
load("@native//calculator", "add")

api = app.new()

def handle_sum(ctx):
    val = add(ctx.query["a"], ctx.query["b"])
    return 200, {"result": val}

api.get("/sum", handler = handle_sum)
`,
	}

	calcModule := starlark.StringDict{
		"add": starlark.NewBuiltin(
			"add",
			func(_ *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
				var aStr, bStr string
				if err := starlark.UnpackArgs(b.Name(), args, kwargs, "a", &aStr, "b", &bStr); err != nil {
					return nil, err
				}
				return starlark.String(aStr + bStr), nil
			},
		),
	}

	app, err := stargo.New("main.star",
		stargo.WithFileReader(func(path string) ([]byte, error) {
			clean := strings.TrimPrefix(path, "/")
			return []byte(scripts[clean]), nil
		}),
		stargo.WithNativeModule("calculator", calcModule),
	)
	if err != nil {
		t.Fatalf("stargo.New failed: %v", err)
	}
	defer app.Close()

	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/sum?a=hello_&b=world", nil)

	app.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}

	var res map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if res["result"] != "hello_world" {
		t.Errorf("result = %v, want 'hello_world'", res["result"])
	}

	if len(app.Endpoints()) != 1 {
		t.Errorf("expected 1 endpoint, got %d", len(app.Endpoints()))
	}
}

// TestApp_Close verifies clean shutdown without panics.
func TestApp_Close(t *testing.T) {
	t.Parallel()

	scripts := map[string]string{
		"main.star": `
load("@std//app.star", "app")
api = app.new()
`,
	}
	app, err := stargo.New("main.star",
		stargo.WithFileReader(func(path string) ([]byte, error) {
			return []byte(scripts[strings.TrimPrefix(path, "/")]), nil
		}),
	)
	if err != nil {
		t.Fatalf("stargo.New failed: %v", err)
	}

	if err := app.Close(); err != nil {
		t.Errorf("app.Close() unexpected error: %v", err)
	}
}
