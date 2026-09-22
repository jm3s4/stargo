package problem_test

import (
	"testing"

	"go.starlark.net/starlark"
	"go.starlark.net/starlarkstruct"

	stdlibproblem "github.com/ju4n97/stargo/internal/stdlib/problem"
)

// TestProblem_BuiltinNew verifies Starlark instantiation and attribute extraction.
func TestProblem_BuiltinNew(t *testing.T) {
	t.Parallel()

	mod := stdlibproblem.Module()
	probStruct := mod["problem"].(*starlarkstruct.Struct)
	newFn, _ := probStruct.Attr("new")
	thread := &starlark.Thread{Name: "test"}

	args := starlark.Tuple{starlark.MakeInt(404), starlark.String("Item not found")}
	kwargs := []starlark.Tuple{
		{starlark.String("item_id"), starlark.MakeInt(123)},
	}

	resVal, err := newFn.(starlark.Callable).CallInternal(thread, args, kwargs)
	if err != nil {
		t.Fatalf("problem.new() error: %v", err)
	}

	prob, ok := stdlibproblem.ExtractProblem(resVal)
	if !ok {
		t.Fatalf("expected ExtractProblem to succeed on %T", resVal)
	}

	if prob.Status != 404 {
		t.Errorf("Status = %d, want 404", prob.Status)
	}
	if prob.Detail != "Item not found" {
		t.Errorf("Detail = %q, want 'Item not found'", prob.Detail)
	}
	if val, exists := prob.Extensions["item_id"]; !exists || val.(int64) != 123 {
		t.Errorf("expected extension item_id = 123, got %v", val)
	}
}

// TestProblem_InvalidStatus verifies error reporting on out-of-range status codes.
func TestProblem_InvalidStatus(t *testing.T) {
	t.Parallel()

	mod := stdlibproblem.Module()
	probStruct := mod["problem"].(*starlarkstruct.Struct)
	newFn, _ := probStruct.Attr("new")
	thread := &starlark.Thread{Name: "test"}

	args := starlark.Tuple{starlark.MakeInt(99)}
	_, err := newFn.(starlark.Callable).CallInternal(thread, args, nil)
	if err == nil {
		t.Fatal("expected error on status 99, got nil")
	}
}
