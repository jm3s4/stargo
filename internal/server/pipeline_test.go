package server_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/ju4n97/stargo/internal/i18n"
	"github.com/ju4n97/stargo/internal/runtime"
	core "github.com/ju4n97/stargo/internal/schema"
	"github.com/ju4n97/stargo/internal/server"
	"github.com/ju4n97/stargo/internal/stdlib/problem"
	"github.com/ju4n97/stargo/internal/stdlib/route"
	stdlibschema "github.com/ju4n97/stargo/internal/stdlib/schema"
)

// TestPipeline_HappyPathAndEgressMasking verifies ingress flow, handler execution, and output schema masking.
func TestPipeline_HappyPathAndEgressMasking(t *testing.T) {
	t.Parallel()

	scripts := map[string]string{
		"main.star": `
load("@std//route.star", "route")
load("@std//schema.star", "s")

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

route.post(
    "/users",
    input = {"body": User},
    output = {201: User},
    handler = create_user,
)
`,
	}

	router := route.NewRouter()
	engine := runtime.NewEngine(
		runtime.WithProjectRoot("/"),
		runtime.WithFileReader(func(path string) ([]byte, error) {
			clean := strings.TrimPrefix(path, "/")
			return []byte(scripts[clean]), nil
		}),
		runtime.WithStdModule("route", route.Module(router)),
		runtime.WithStdModule("schema", stdlibschema.Module()),
	)

	_, err := engine.Load("//main.star")
	if err != nil {
		t.Fatalf("engine.Load() error: %v", err)
	}

	endpoint := router.Endpoints()[0]
	pipeline := server.NewPipeline(engine, i18n.DefaultBundle(), 1024*1024)

	req := httptest.NewRequest("POST", "/users", strings.NewReader(`{"id": 42, "name": "Alice"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	pipeline.ServeEndpoint(rec, req, endpoint, nil)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201", rec.Code)
	}

	var resBody map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &resBody)

	// Verify password_hash was stripped by egress schema masking
	want := map[string]any{
		"id":   float64(42),
		"name": "Alice",
	}

	if diff := cmp.Diff(want, resBody); diff != "" {
		t.Errorf("Egress masking mismatch (-want +got):\n%s", diff)
	}
}

// TestPipeline_PayloadTooLarge verifies immediate HTTP 413 rejection when request body exceeds limits.
func TestPipeline_PayloadTooLarge(t *testing.T) {
	t.Parallel()

	pipeline := server.NewPipeline(runtime.NewEngine(), i18n.DefaultBundle(), 100) // 100-byte limit
	endpoint := &route.Endpoint{}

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

// TestPipeline_ValidationFailure verifies schema constraint enforcement returning localized HTTP 422 Problem Details.
func TestPipeline_ValidationFailure(t *testing.T) {
	t.Parallel()

	minVal := int64(18)
	userSchema := &core.ObjectSchema{
		Properties: map[string]core.Schema{
			"age": &core.IntSchema{Min: &minVal},
		},
		Required: []string{"age"},
	}

	endpoint := &route.Endpoint{
		Input: &route.IngressContract{
			Body: userSchema,
		},
	}

	pipeline := server.NewPipeline(runtime.NewEngine(), i18n.DefaultBundle(), 1024*1024)

	// Send invalid payload: age 15 is below min 18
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

	// Verify Spanish localization via Accept-Language negotiation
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
load("@std//route.star", "route")
load("@std//problem.star", "problem")

def not_found_handler(ctx):
    return problem.new(404, "Item does not exist")

route.get("/items/{id}", handler = not_found_handler)
`,
	}

	router := route.NewRouter()
	engine := runtime.NewEngine(
		runtime.WithProjectRoot("/"),
		runtime.WithFileReader(func(path string) ([]byte, error) {
			clean := strings.TrimPrefix(path, "/")
			return []byte(scripts[clean]), nil
		}),
		runtime.WithStdModule("route", route.Module(router)),
		runtime.WithStdModule("problem", problem.Module()),
	)

	_, err := engine.Load("//main.star")
	if err != nil {
		t.Fatalf("engine.Load() error: %v", err)
	}

	endpoint := router.Endpoints()[0]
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
load("@std//route.star", "route")
load("@std//schema.star", "s")

def get_item(ctx):
    # ctx.path["id"] must arrive as integer, not string!
    if type(ctx.path["id"]) != "int":
        fail("path.id is not integer")
    return 200, {"received_id": ctx.path["id"]}

route.get("/items/{id}", input = {"path": {"id": s.int(min = 1)}}, handler = get_item)
`,
	}

	router := route.NewRouter()
	engine := runtime.NewEngine(
		runtime.WithProjectRoot("/"),
		runtime.WithFileReader(func(path string) ([]byte, error) {
			clean := strings.TrimPrefix(path, "/")
			return []byte(scripts[clean]), nil
		}),
		runtime.WithStdModule("route", route.Module(router)),
		runtime.WithStdModule("schema", stdlibschema.Module()),
	)

	_, err := engine.Load("//main.star")
	if err != nil {
		t.Fatalf("engine.Load() error: %v", err)
	}

	endpoint := router.Endpoints()[0]
	pipeline := server.NewPipeline(engine, i18n.DefaultBundle(), 1024*1024)

	// Router provides string "42", which must coerce to int64(42)
	req := httptest.NewRequest("GET", "/items/42", nil)
	rec := httptest.NewRecorder()

	pipeline.ServeEndpoint(rec, req, endpoint, map[string]any{"id": "42"})

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body: %s)", rec.Code, rec.Body.String())
	}
}
