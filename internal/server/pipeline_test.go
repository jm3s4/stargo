package server_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"go.starlark.net/starlark"

	"github.com/ju4n97/stargo/internal/app"
	"github.com/ju4n97/stargo/internal/i18n"
	"github.com/ju4n97/stargo/internal/runtime"
	"github.com/ju4n97/stargo/internal/schema"
	"github.com/ju4n97/stargo/internal/server"
	libapp "github.com/ju4n97/stargo/internal/stdlib/app"
	"github.com/ju4n97/stargo/internal/stdlib/problem"
	libschema "github.com/ju4n97/stargo/internal/stdlib/schema"
)

// TestPipeline_HappyPathAndEgressMasking verifies ingress flow, handler execution, and output schema masking.
func TestPipeline_HappyPathAndEgressMasking(t *testing.T) {
	t.Parallel()

	scripts := map[string]string{
		"main.star": `
load("@std//app.star", "app")
load("@std//schema.star", "s")

api = app.new()

User = s.object({
    "id": s.int(),
    "name": s.string(),
})

def create_user(ctx):
    return 201, {
        "id": ctx.body["id"],
        "name": ctx.body["name"],
        "password_hash": "secret_123",
    }

api.post(
    "/users",
    input = {"body": User},
    output = {201: User},
    handler = create_user,
)
`,
	}

	engine := runtime.NewEngine(
		runtime.WithProjectRoot("/"),
		runtime.WithFileReader(func(path string) ([]byte, error) {
			clean := strings.TrimPrefix(path, "/")
			return []byte(scripts[clean]), nil
		}),
		runtime.WithStdModule("app", libapp.Module()),
		runtime.WithStdModule("schema", libschema.Module()),
	)

	globals, err := engine.Load("//main.star")
	if err != nil {
		t.Fatalf("engine.Load() error: %v", err)
	}

	appInstance, err := app.Find(globals)
	if err != nil {
		t.Fatalf("app.Find error: %v", err)
	}

	endpoint := appInstance.Endpoints()[0]
	pipeline := server.NewPipeline(engine, i18n.DefaultBundle(), 1024*1024)

	req := httptest.NewRequest("POST", "/users", strings.NewReader(`{"id": 42, "name": "Jane"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	pipeline.ServeEndpoint(rec, req, endpoint, nil)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201", rec.Code)
	}

	var resBody map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &resBody)

	want := map[string]any{
		"id":   float64(42),
		"name": "Jane",
	}

	if diff := cmp.Diff(want, resBody); diff != "" {
		t.Errorf("Egress masking mismatch (-want +got):\n%s", diff)
	}
}

// TestPipeline_PayloadTooLarge verifies immediate HTTP 413 rejection when request body exceeds limits.
func TestPipeline_PayloadTooLarge(t *testing.T) {
	t.Parallel()

	pipeline := server.NewPipeline(runtime.NewEngine(), i18n.DefaultBundle(), 100)
	endpoint := &app.Endpoint{}

	hugeBody := bytes.Repeat([]byte("a"), 200)
	req := httptest.NewRequest("POST", "/upload", bytes.NewReader(hugeBody))
	rec := httptest.NewRecorder()

	pipeline.ServeEndpoint(rec, req, endpoint, nil)

	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want 413", rec.Code)
	}

	var prob map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &prob)

	if prob["type"] != "urn:stargo:error:request-entity-too-large" {
		t.Errorf("type = %v, want request-entity-too-large", prob["type"])
	}
}

// TestPipeline_RawBytesBypassesDoubleEncoding verifies that raw JSON bytes are not escaped or quoted.
func TestPipeline_RawBytesBypassesDoubleEncoding(t *testing.T) {
	t.Parallel()

	engine := runtime.NewEngine()
	pipeline := server.NewPipeline(engine, nil, 10*1024*1024)

	rawJSON := `{"openapi":"3.2.0","info":{"title":"Quiron API"},"paths":{}}`

	handler := starlark.NewBuiltin(
		"spec_handler",
		func(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
			headers := starlark.NewDict(1)
			_ = headers.SetKey(starlark.String("content-type"), starlark.String("application/json"))
			return starlark.Tuple{
				starlark.MakeInt(http.StatusOK),
				starlark.Bytes(rawJSON),
				headers,
			}, nil
		},
	)

	ep := &app.Endpoint{
		Method:  "GET",
		Path:    "/openapi.json",
		Handler: handler,
	}

	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/openapi.json", nil)

	pipeline.ServeEndpoint(rec, req, ep, nil)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}

	// Verify that the body is valid JSON and not a quoted JSON string
	var parsed map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &parsed); err != nil {
		t.Fatalf("response body was not valid JSON object: %v (raw: %s)", err, rec.Body.String())
	}

	info := parsed["info"].(map[string]any)
	if info["title"] != "Quiron API" {
		t.Errorf("title = %v, want 'Quiron API'", info["title"])
	}
}

// TestPipeline_ValidationFailure verifies schema constraint enforcement returning localized HTTP 422 Problem Details.
func TestPipeline_ValidationFailure(t *testing.T) {
	t.Parallel()

	minVal := int64(18)
	userSchema := &schema.ObjectSchema{
		Properties: map[string]schema.Schema{
			"age": &schema.IntSchema{Min: &minVal},
		},
		Required: []string{"age"},
	}

	endpoint := &app.Endpoint{
		Input: &app.IngressContract{
			Body: userSchema,
		},
	}

	pipeline := server.NewPipeline(runtime.NewEngine(), i18n.DefaultBundle(), 1024*1024)

	req := httptest.NewRequest("POST", "/register", strings.NewReader(`{"age": 15}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept-Language", "es")
	rec := httptest.NewRecorder()

	pipeline.ServeEndpoint(rec, req, endpoint, nil)

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422", rec.Code)
	}

	var prob map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &prob)

	if prob["title"] != "Entidad no procesable" {
		t.Errorf("title = %v, want 'Entidad no procesable'", prob["title"])
	}

	invalidParams := prob["invalid_params"].([]any)
	if len(invalidParams) != 1 {
		t.Fatalf("expected 1 invalid param, got %d", len(invalidParams))
	}

	param := invalidParams[0].(map[string]any)
	if param["code"] != "validation.number.min" || param["name"] != "body.age" {
		t.Errorf("unexpected invalid_param: %v", param)
	}
}

// TestPipeline_ProblemReturn verifies that returning problem.new(...) from Starlark serializes Problem Details.
func TestPipeline_ProblemReturn(t *testing.T) {
	t.Parallel()

	scripts := map[string]string{
		"main.star": `
load("@std//app.star", "app")
load("@std//problem.star", "problem")

api = app.new()

def not_found_handler(ctx):
    return problem.new(404, "Item does not exist")

api.get("/items/{id}", handler = not_found_handler)
`,
	}

	engine := runtime.NewEngine(
		runtime.WithProjectRoot("/"),
		runtime.WithFileReader(func(path string) ([]byte, error) {
			clean := strings.TrimPrefix(path, "/")
			return []byte(scripts[clean]), nil
		}),
		runtime.WithStdModule("app", libapp.Module()),
		runtime.WithStdModule("problem", problem.Module()),
	)

	globals, err := engine.Load("//main.star")
	if err != nil {
		t.Fatalf("engine.Load() error: %v", err)
	}

	appInstance, err := app.Find(globals)
	if err != nil {
		t.Fatalf("app.Find error: %v", err)
	}

	endpoint := appInstance.Endpoints()[0]
	pipeline := server.NewPipeline(engine, i18n.DefaultBundle(), 1024*1024)

	req := httptest.NewRequest("GET", "/items/99", nil)
	rec := httptest.NewRecorder()

	pipeline.ServeEndpoint(rec, req, endpoint, nil)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
	if rec.Header().Get("Content-Type") != "application/problem+json" {
		t.Errorf("Content-Type = %q, want 'application/problem+json'", rec.Header().Get("Content-Type"))
	}
}

// TestPipeline_PathCoercion verifies that string path variables coerce into schema types before reaching Starlark.
func TestPipeline_PathCoercion(t *testing.T) {
	t.Parallel()

	scripts := map[string]string{
		"main.star": `
load("@std//app.star", "app")
load("@std//schema.star", "s")

api = app.new()

def get_item(ctx):
    if type(ctx.path["id"]) != "int":
        fail("path.id is not integer")
    return 200, {"received_id": ctx.path["id"]}

api.get("/items/{id}", input = {"path": {"id": s.int(min = 1)}}, handler = get_item)
`,
	}

	engine := runtime.NewEngine(
		runtime.WithProjectRoot("/"),
		runtime.WithFileReader(func(path string) ([]byte, error) {
			clean := strings.TrimPrefix(path, "/")
			return []byte(scripts[clean]), nil
		}),
		runtime.WithStdModule("app", libapp.Module()),
		runtime.WithStdModule("schema", libschema.Module()),
	)

	globals, err := engine.Load("//main.star")
	if err != nil {
		t.Fatalf("engine.Load() error: %v", err)
	}

	appInstance, err := app.Find(globals)
	if err != nil {
		t.Fatalf("app.Find error: %v", err)
	}

	endpoint := appInstance.Endpoints()[0]
	pipeline := server.NewPipeline(engine, i18n.DefaultBundle(), 1024*1024)

	req := httptest.NewRequest("GET", "/items/42", nil)
	rec := httptest.NewRecorder()

	pipeline.ServeEndpoint(rec, req, endpoint, map[string]any{"id": "42"})

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body: %s)", rec.Code, rec.Body.String())
	}
}
