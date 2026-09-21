package route_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/ju4n97/stargo/internal/runtime"
	"github.com/ju4n97/stargo/internal/stdlib/problem"
	"github.com/ju4n97/stargo/internal/stdlib/route"
	"github.com/ju4n97/stargo/internal/stdlib/schema"
)

// TestRoute_Registration verifies top-level route declarations, parameters, and input contract auto-wrapping.
func TestRoute_Registration(t *testing.T) {
	t.Parallel()

	scripts := map[string]string{
		"main.star": `
load("@std//route.star", "route")
load("@std//schema.star", "s")

def get_user(ctx):
    return 200, {"id": 1}

route.get(
    "/users/{id}",
    summary = "Retrieve user",
    tag = "users",
    input = {
        "path": {"id": s.int(min = 1)},
        "query": s.object({"include_details": s.bool(default = False)}),
    },
    handler = get_user,
)
`,
	}

	router := route.NewRouter()

	engine := runtime.NewEngine(
		runtime.WithProjectRoot("/"),
		runtime.WithFileReader(func(filePath string) ([]byte, error) {
			clean := strings.TrimPrefix(filePath, "/")
			code, ok := scripts[clean]
			if !ok {
				return nil, fmt.Errorf("file not found: %s", filePath)
			}
			return []byte(code), nil
		}),
		runtime.WithStdModule("route", route.Module(router)),
		runtime.WithStdModule("schema", schema.Module()),
	)

	_, err := engine.Load("//main.star")
	if err != nil {
		t.Fatalf("engine.Load() unexpected error: %v", err)
	}

	endpoints := router.Endpoints()
	if len(endpoints) != 1 {
		t.Fatalf("expected 1 endpoint, got %d", len(endpoints))
	}

	ep := endpoints[0]
	if ep.Method != "GET" || ep.Path != "/users/{id}" {
		t.Errorf("endpoint = %s %s, want GET /users/{id}", ep.Method, ep.Path)
	}
	if ep.Summary != "Retrieve user" || ep.Tag != "users" {
		t.Errorf("metadata mismatch: summary=%q, tag=%q", ep.Summary, ep.Tag)
	}
	if ep.Input == nil || ep.Input.Path == nil || ep.Input.Query == nil {
		t.Fatalf("input contract missing path or query schemas")
	}
}

// TestRoute_AppAndSubRouterMounting verifies sub-router prefixing and middleware inheritance.
func TestRoute_AppAndSubRouterMounting(t *testing.T) {
	t.Parallel()

	scripts := map[string]string{
		"main.star": `
load("@std//route.star", "route", "router", "app")

api = app.new()
users = router.new()

def auth_mw(ctx, next):
    return next(ctx)

def list_users(ctx):
    return 200, []

users.get("/", handler = list_users)
api.use(auth_mw)
api.mount("/v1/users", users)
`,
	}

	engine := runtime.NewEngine(
		runtime.WithProjectRoot("/"),
		runtime.WithFileReader(func(filePath string) ([]byte, error) {
			clean := strings.TrimPrefix(filePath, "/")
			code, ok := scripts[clean]
			if !ok {
				return nil, fmt.Errorf("file not found: %s", filePath)
			}
			return []byte(code), nil
		}),
		runtime.WithStdModule("route", route.Module()),
	)

	globals, err := engine.Load("//main.star")
	if err != nil {
		t.Fatalf("engine.Load() unexpected error: %v", err)
	}

	appVal, ok := globals["api"].(*route.AppValue)
	if !ok {
		t.Fatalf("expected AppValue, got %T", globals["api"])
	}

	endpoints := appVal.App.Endpoints()
	if len(endpoints) != 1 {
		t.Fatalf("expected 1 mounted endpoint, got %d", len(endpoints))
	}

	ep := endpoints[0]
	if ep.Path != "/v1/users" {
		t.Errorf("mounted path = %q, want '/v1/users'", ep.Path)
	}
	if len(ep.Middlewares) != 1 {
		t.Errorf("expected 1 inherited middleware, got %d", len(ep.Middlewares))
	}
}

// TestRoute_SecurityAndOutputContracts verifies parsing security schemes and status code responses.
func TestRoute_SecurityAndOutputContracts(t *testing.T) {
	t.Parallel()

	scripts := map[string]string{
		"main.star": `
load("@std//route.star", "route")
load("@std//schema.star", "s")
load("@std//problem.star", "problem")

def profile(ctx):
    return 200, {"id": 1}

route.get(
    "/me",
    security = [{"bearer_auth": ["read:profile"]}],
    output = {
        200: s.object({"id": s.int()}),
        401: problem.new(401),
    },
    handler = profile,
)
`,
	}

	router := route.NewRouter()

	engine := runtime.NewEngine(
		runtime.WithProjectRoot("/"),
		runtime.WithFileReader(func(filePath string) ([]byte, error) {
			clean := strings.TrimPrefix(filePath, "/")
			code, ok := scripts[clean]
			if !ok {
				return nil, fmt.Errorf("file not found: %s", filePath)
			}
			return []byte(code), nil
		}),
		runtime.WithStdModule("route", route.Module(router)),
		runtime.WithStdModule("schema", schema.Module()),
		runtime.WithStdModule("problem", problem.Module()),
	)

	_, err := engine.Load("//main.star")
	if err != nil {
		t.Fatalf("engine.Load() unexpected error: %v", err)
	}

	endpoints := router.Endpoints()
	if len(endpoints) != 1 {
		t.Fatalf("expected 1 endpoint, got %d", len(endpoints))
	}

	ep := endpoints[0]
	if len(ep.Security) != 1 || len(ep.Security[0]["bearer_auth"]) != 1 {
		t.Errorf("security parsing failed: %v", ep.Security)
	}
	if len(ep.Output) != 2 || ep.Output[200] == nil || ep.Output[401] == nil {
		t.Errorf("output contract missing responses: %v", ep.Output)
	}
}
