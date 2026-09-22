package env_test

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"go.starlark.net/starlark"
	"go.starlark.net/syntax"

	"github.com/ju4n97/stargo/internal/runtime"
	"github.com/ju4n97/stargo/internal/stdlib/env"
)

// TestEnv_MappingAccess verifies dictionary indexing and KeyError behavior.
func TestEnv_MappingAccess(t *testing.T) {
	t.Setenv("PORT", "9000")

	mod := env.Module()
	envVal := mod["env"].(*env.Value)

	t.Run("returns value for existing key", func(t *testing.T) {
		res, ok, err := envVal.Get(starlark.String("PORT"))
		if err != nil || !ok {
			t.Fatalf("expected key PORT to exist: ok=%v, err=%v", ok, err)
		}
		if res.(starlark.String).GoString() != "9000" {
			t.Errorf("got %v, want '9000'", res)
		}
	})

	t.Run("returns false for missing key", func(t *testing.T) {
		_, ok, err := envVal.Get(starlark.String("UNSET_SECRET"))
		if err != nil || ok {
			t.Fatalf("expected ok=false for missing key, got ok=%v, err=%v", ok, err)
		}
	})
}

// TestEnv_TypedGetters verifies int, bool, float, and list parsing with defaults.
func TestEnv_TypedGetters(t *testing.T) {
	t.Setenv("APP_PORT", "8080")
	t.Setenv("DEBUG", "true")
	t.Setenv("RATIO", "0.75")
	t.Setenv("CORS_ORIGINS", "https://example.com, http://localhost:3000")

	mod := env.Module()
	thread := &starlark.Thread{Name: "test-env"}
	envVal := mod["env"].(*env.Value)

	t.Run("parses int", func(t *testing.T) {
		fn, _ := envVal.Attr("int")
		res, err := fn.(starlark.Callable).CallInternal(thread, starlark.Tuple{starlark.String("APP_PORT")}, nil)
		if err != nil {
			t.Fatalf("env.int error: %v", err)
		}
		v, _ := res.(starlark.Int).Int64()
		if v != 8080 {
			t.Errorf("got %d, want 8080", v)
		}
	})

	t.Run("parses bool", func(t *testing.T) {
		fn, _ := envVal.Attr("bool")
		res, err := fn.(starlark.Callable).CallInternal(thread, starlark.Tuple{starlark.String("DEBUG")}, nil)
		if err != nil {
			t.Fatalf("env.bool error: %v", err)
		}
		if !bool(res.(starlark.Bool)) {
			t.Error("expected true, got false")
		}
	})

	t.Run("parses float", func(t *testing.T) {
		fn, _ := envVal.Attr("float")
		res, err := fn.(starlark.Callable).CallInternal(thread, starlark.Tuple{starlark.String("RATIO")}, nil)
		if err != nil {
			t.Fatalf("env.float error: %v", err)
		}
		if float64(res.(starlark.Float)) != 0.75 {
			t.Errorf("got %v, want 0.75", res)
		}
	})

	t.Run("parses list with whitespace trimming", func(t *testing.T) {
		fn, _ := envVal.Attr("list")
		res, err := fn.(starlark.Callable).CallInternal(thread, starlark.Tuple{starlark.String("CORS_ORIGINS")}, nil)
		if err != nil {
			t.Fatalf("env.list error: %v", err)
		}
		list := res.(*starlark.List)
		if list.Len() != 2 {
			t.Fatalf("expected 2 elements, got %d", list.Len())
		}
		if list.Index(0).(starlark.String).GoString() != "https://example.com" {
			t.Errorf("element 0 = %v, want 'https://example.com'", list.Index(0))
		}
	})

	t.Run("fallback on missing key", func(t *testing.T) {
		fn, _ := envVal.Attr("int")
		res, err := fn.(starlark.Callable).CallInternal(thread, starlark.Tuple{
			starlark.String("UNSET_PORT"),
			starlark.MakeInt(3000),
		}, nil)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		v, _ := res.(starlark.Int).Int64()
		if v != 3000 {
			t.Errorf("got %d, want fallback 3000", v)
		}
	})
}

// TestEnv_InOperator verifies membership checking using Starlark's 'in' operator.
func TestEnv_InOperator(t *testing.T) {
	_ = os.Setenv("TEST_STARGO_KEY", "active")
	defer os.Unsetenv("TEST_STARGO_KEY")

	mod := env.Module()
	envVal := mod["env"]
	thread := &starlark.Thread{Name: "test"}

	// Evaluate: "TEST_STARGO_KEY" in env
	script := `
def check(e):
    return "TEST_STARGO_KEY" in e, "NON_EXISTENT_KEY_123" in e
`
	globals, err := starlark.ExecFileOptions(&syntax.FileOptions{}, thread, "test.star", script, nil)
	if err != nil {
		t.Fatalf("script compile error: %v", err)
	}

	checkFn := globals["check"].(starlark.Callable)
	res, err := starlark.Call(thread, checkFn, starlark.Tuple{envVal}, nil)
	if err != nil {
		t.Fatalf("eval 'in' operator error: %v", err)
	}

	tuple := res.(starlark.Tuple)
	hasKey := bool(tuple[0].(starlark.Bool))
	hasFakeKey := bool(tuple[1].(starlark.Bool))

	if !hasKey {
		t.Errorf("expected 'TEST_STARGO_KEY' in env to be True")
	}
	if hasFakeKey {
		t.Errorf("expected 'NON_EXISTENT_KEY_123' in env to be False")
	}
}

// TestEnv_StarlarkIntegration verifies Python-style mapping access inside Starlark scripts.
func TestEnv_StarlarkIntegration(t *testing.T) {
	t.Setenv("HOST", "127.0.0.1")
	t.Setenv("LIMIT", "50")

	scripts := map[string]string{
		"main.star": `
load("@std//env.star", "env")

# Direct dict-like access
host = env["HOST"]

# Typed getters with defaults
limit = env.int("LIMIT", default = 10)
debug = env.bool("DEBUG_MODE", default = False)
tags = env.list("TAGS", default = ["default"])
has_host = "HOST" in env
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
		runtime.WithStdModule("env", env.Module()),
	)

	globals, err := engine.Load("//main.star")
	if err != nil {
		t.Fatalf("engine.Load() error: %v", err)
	}

	if got := globals["host"].(starlark.String).GoString(); got != "127.0.0.1" {
		t.Errorf("host = %q, want '127.0.0.1'", got)
	}
	if got, _ := globals["limit"].(starlark.Int).Int64(); got != 50 {
		t.Errorf("limit = %d, want 50", got)
	}
	if got := bool(globals["has_host"].(starlark.Bool)); !got {
		t.Error("expected has_host = True")
	}
}
