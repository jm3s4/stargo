package server_test

import (
	"context"
	"encoding/json"
	"errors"
	stdhttp "net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"go.starlark.net/starlark"

	"github.com/ju4n97/stargo/internal/config"
	"github.com/ju4n97/stargo/internal/i18n"
	"github.com/ju4n97/stargo/internal/runtime"
	"github.com/ju4n97/stargo/internal/server"
	"github.com/ju4n97/stargo/internal/stdlib/route"
)

// TestServer_RoutingAndDispatch verifies parameter extraction and route execution via ServeMux.
func TestServer_RoutingAndDispatch(t *testing.T) {
	t.Parallel()

	scripts := map[string]string{
		"main.star": `
load("@std//route.star", "route")

def get_user(ctx):
    return 200, {"id": ctx.path["id"]}

route.get("/users/{id}", handler = get_user)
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
	)

	if _, err := engine.Load("//main.star"); err != nil {
		t.Fatalf("engine.Load error: %v", err)
	}

	cfg := config.Default().Server
	srv := server.NewServer(cfg, engine, i18n.DefaultBundle(), router.Endpoints())

	req := httptest.NewRequest("GET", "/users/101", nil)
	rec := httptest.NewRecorder()

	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != stdhttp.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}

	var res map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &res)
	if res["id"] != "101" {
		t.Errorf("id = %v, want '101'", res["id"])
	}
}

// TestServer_CORS verifies preflight OPTIONS handling, credentials, and allowed origins.
func TestServer_CORS(t *testing.T) {
	t.Parallel()

	cfg := config.Default().Server
	cfg.CORS = config.CORS{
		Enabled:          true,
		AllowedOrigins:   []string{"https://app.example.com"},
		AllowedMethods:   []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders:   []string{"Authorization", "Content-Type"},
		AllowCredentials: true,
		MaxAge:           config.Duration(time.Hour),
	}

	srv := server.NewServer(cfg, runtime.NewEngine(), i18n.DefaultBundle(), nil)
	handler := srv.Handler()

	t.Run("preflight options returns 204 with headers", func(t *testing.T) {
		t.Parallel()

		req := httptest.NewRequest("OPTIONS", "/users", nil)
		req.Header.Set("Origin", "https://app.example.com")
		req.Header.Set("Access-Control-Request-Method", "POST")
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		if rec.Code != stdhttp.StatusNoContent {
			t.Fatalf("status = %d, want 204", rec.Code)
		}
		if rec.Header().Get("Access-Control-Allow-Origin") != "https://app.example.com" {
			t.Errorf("Allow-Origin = %q", rec.Header().Get("Access-Control-Allow-Origin"))
		}
		if rec.Header().Get("Access-Control-Allow-Credentials") != "true" {
			t.Errorf("Allow-Credentials = %q", rec.Header().Get("Access-Control-Allow-Credentials"))
		}
		if rec.Header().Get("Access-Control-Max-Age") != "3600" {
			t.Errorf("Max-Age = %q, want 3600", rec.Header().Get("Access-Control-Max-Age"))
		}
	})

	t.Run("disallowed origin receives no cors headers", func(t *testing.T) {
		t.Parallel()

		req := httptest.NewRequest("OPTIONS", "/users", nil)
		req.Header.Set("Origin", "https://unauthorized.org")
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		if rec.Header().Get("Access-Control-Allow-Origin") != "" {
			t.Errorf("expected empty Allow-Origin for unauthorized origin")
		}
	})
}

// TestServer_NotFound verifies that unmatched routes return an RFC 9457 HTTP 404 Problem Details response.
func TestServer_NotFound(t *testing.T) {
	t.Parallel()

	cfg := config.Default().Server
	srv := server.NewServer(cfg, runtime.NewEngine(), i18n.DefaultBundle(), nil)

	req := httptest.NewRequest("GET", "/non_existent_path", nil)
	rec := httptest.NewRecorder()

	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != stdhttp.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}

	var prob map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &prob)
	if prob["type"] != "urn:stargo:error:not-found" {
		t.Errorf("type = %v, want not-found", prob["type"])
	}
}

// TestServer_MethodNotAllowed verifies that calling an endpoint with an invalid verb returns HTTP 405 with Allow header.
func TestServer_MethodNotAllowed(t *testing.T) {
	t.Parallel()

	dummyHandler := starlark.NewBuiltin(
		"dummy",
		func(thread *starlark.Thread, builtin *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
			return starlark.None, nil
		},
	)

	endpoint := &route.Endpoint{
		Method:  "POST",
		Path:    "/orders/{id}",
		Handler: dummyHandler,
	}

	cfg := config.Default().Server
	srv := server.NewServer(cfg, runtime.NewEngine(), i18n.DefaultBundle(), []*route.Endpoint{endpoint})

	req := httptest.NewRequest("GET", "/orders/123", nil)
	rec := httptest.NewRecorder()

	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != stdhttp.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", rec.Code)
	}

	allowHeader := rec.Header().Get("Allow")
	if allowHeader != "POST" {
		t.Errorf("Allow header = %q, want 'POST'", allowHeader)
	}

	var prob map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &prob)
	if prob["type"] != "urn:stargo:error:method-not-allowed" {
		t.Errorf("type = %v, want method-not-allowed", prob["type"])
	}
}

// TestServer_GracefulShutdown verifies clean connection draining on context cancellation.
func TestServer_GracefulShutdown(t *testing.T) {
	t.Parallel()

	cfg := config.Default().Server
	cfg.Port = 0 // Select dynamic port
	srv := server.NewServer(cfg, runtime.NewEngine(), i18n.DefaultBundle(), nil)

	ctx, cancel := context.WithCancel(context.Background())

	errChan := make(chan error, 1)
	go func() {
		errChan <- srv.Start(ctx)
	}()

	time.Sleep(50 * time.Millisecond)
	cancel()

	select {
	case err := <-errChan:
		if err != nil && !errors.Is(err, stdhttp.ErrServerClosed) {
			t.Fatalf("unexpected server shutdown error: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("server shutdown timed out")
	}
}
