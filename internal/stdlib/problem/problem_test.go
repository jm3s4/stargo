package problem_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"go.starlark.net/starlark"
	"go.starlark.net/starlarkstruct"

	"github.com/ju4n97/stargo/internal/runtime"
	"github.com/ju4n97/stargo/internal/stdlib/problem"
)

// TestProblem_New verifies title inference, URN generation, and extension serialization.
func TestProblem_New(t *testing.T) {
	t.Parallel()

	mod := problem.Module()
	thread := &starlark.Thread{Name: "test-thread"}
	probStruct := mod["problem"].(*starlarkstruct.Struct)
	newFn, _ := probStruct.Attr("new")

	t.Run("defaults and IANA title inference", func(t *testing.T) {
		t.Parallel()

		args := starlark.Tuple{starlark.MakeInt(404), starlark.String("User does not exist")}
		res, err := newFn.(starlark.Callable).CallInternal(thread, args, nil)
		if err != nil {
			t.Fatalf("problem.new() error: %v", err)
		}

		prob, ok := problem.ExtractProblem(res)
		if !ok {
			t.Fatalf("expected ProblemValue, got %T", res)
		}

		want := map[string]any{
			"status": 404,
			"title":  "Not Found",
			"detail": "User does not exist",
			"type":   "urn:stargo:error:not-found",
		}

		if diff := cmp.Diff(want, prob.ToMap()); diff != "" {
			t.Errorf("ToMap() mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("custom extensions and attributes", func(t *testing.T) {
		t.Parallel()

		args := starlark.Tuple{starlark.MakeInt(422)}
		kwargs := []starlark.Tuple{
			{starlark.String("detail"), starlark.String("Invalid input")},
			{starlark.String("invalid_params"), starlark.NewList([]starlark.Value{
				starlark.String("email"),
			})},
		}

		res, err := newFn.(starlark.Callable).CallInternal(thread, args, kwargs)
		if err != nil {
			t.Fatalf("problem.new() error: %v", err)
		}

		prob, _ := problem.ExtractProblem(res)
		if prob.Title != "Unprocessable Entity" {
			t.Errorf("title = %q, want 'Unprocessable Entity'", prob.Title)
		}

		want := map[string]any{
			"status":         422,
			"title":          "Unprocessable Entity",
			"detail":         "Invalid input",
			"type":           "urn:stargo:error:unprocessable-entity",
			"invalid_params": []any{"email"},
		}

		if diff := cmp.Diff(want, prob.ToMap()); diff != "" {
			t.Errorf("ToMap() mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("rejects invalid status range", func(t *testing.T) {
		t.Parallel()

		args := starlark.Tuple{starlark.MakeInt(99)}
		_, err := newFn.(starlark.Callable).CallInternal(thread, args, nil)
		if err == nil {
			t.Fatal("expected error for status 99, got nil")
		}
	})
}

// TestProblem_StarlarkIntegration verifies loading and invoking problem inside Starlark scripts.
func TestProblem_StarlarkIntegration(t *testing.T) {
	t.Parallel()

	scripts := map[string]string{
		"main.star": `
load("@std//problem.star", "problem")

err_404 = problem.new(404, "Not found")
err_500 = problem.new(500, title = "Database Down", type_uri = "urn:custom:db-error")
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
		runtime.WithStdModule("problem", problem.Module()),
	)

	globals, err := engine.Load("//main.star")
	if err != nil {
		t.Fatalf("engine.Load() error: %v", err)
	}

	prob404, ok := problem.ExtractProblem(globals["err_404"])
	if !ok || prob404.Status != 404 || prob404.TypeURI != "urn:stargo:error:not-found" {
		t.Errorf("err_404 unexpected: %+v", prob404)
	}

	prob500, ok := problem.ExtractProblem(globals["err_500"])
	if !ok || prob500.Title != "Database Down" || prob500.TypeURI != "urn:custom:db-error" {
		t.Errorf("err_500 unexpected: %+v", prob500)
	}
}
