package runtime_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"go.starlark.net/starlark"

	"github.com/ju4n97/stargo/internal/runtime"
)

// memoryFS provides an in-memory file loader for isolated test execution.
type memoryFS map[string]string

func (m memoryFS) Read(path string) ([]byte, error) {
	clean := strings.TrimPrefix(path, "/")
	content, ok := m[clean]
	if !ok {
		return nil, fmt.Errorf("file not found: %s", path)
	}
	return []byte(content), nil
}

// TestEngine_BasicLoad verifies single module execution and global export extraction.
func TestEngine_BasicLoad(t *testing.T) {
	t.Parallel()

	fs := memoryFS{
		"main.star": `
PI = 3.14159
def get_greeting(name):
    return "Hello, " + name
`,
	}

	engine := runtime.NewEngine(
		runtime.WithProjectRoot("/"),
		runtime.WithFileReader(fs.Read),
	)

	globals, err := engine.Load("//main.star")
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}

	if !globals.Has("PI") {
		t.Error("expected global 'PI' to exist")
	}

	fn, ok := globals["get_greeting"].(starlark.Callable)
	if !ok {
		t.Fatalf("expected 'get_greeting' to be a callable, got %T", globals["get_greeting"])
	}

	res, err := engine.Exec(context.Background(), fn, starlark.Tuple{starlark.String("Alice")}, nil)
	if err != nil {
		t.Fatalf("Exec() error: %v", err)
	}

	if got := res.(starlark.String).GoString(); got != "Hello, Alice" {
		t.Errorf("Exec() result = %q, want 'Hello, Alice'", got)
	}
}

// TestEngine_RecursiveImports verifies root-relative and relative imports across files.
func TestEngine_RecursiveImports(t *testing.T) {
	t.Parallel()

	fs := memoryFS{
		"connections.star": `
db_name = "production_db"
`,
		"routes/helper.star": `
def format_title(title):
    return title.upper()
`,
		"routes/users.star": `
load("//connections.star", "db_name")
load("./helper.star", "format_title")

endpoint = db_name + ":" + format_title("users")
`,
	}

	engine := runtime.NewEngine(
		runtime.WithProjectRoot("/"),
		runtime.WithFileReader(fs.Read),
	)

	globals, err := engine.Load("//routes/users.star")
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}

	want := "production_db:USERS"
	if got := globals["endpoint"].(starlark.String).GoString(); got != want {
		t.Errorf("endpoint = %q, want %q", got, want)
	}
}

// TestEngine_NativeAndStdModules verifies resolution and binding of @native// and @std// domains.
func TestEngine_NativeAndStdModules(t *testing.T) {
	t.Parallel()

	fs := memoryFS{
		"main.star": `
load("@std//math.star", "sqrt")
load("@native//auth", "verify_secret")

result = sqrt(16)
is_valid = verify_secret("token123")
`,
	}

	stdMath := starlark.StringDict{
		"sqrt": starlark.NewBuiltin(
			"sqrt",
			func(_ *starlark.Thread, _ *starlark.Builtin, args starlark.Tuple, _ []starlark.Tuple) (starlark.Value, error) {
				var n int
				if err := starlark.UnpackArgs("sqrt", args, nil, "n", &n); err != nil {
					return nil, err
				}
				return starlark.MakeInt(4), nil
			},
		),
	}

	nativeAuth := starlark.StringDict{
		"verify_secret": starlark.NewBuiltin(
			"verify_secret",
			func(_ *starlark.Thread, _ *starlark.Builtin, args starlark.Tuple, _ []starlark.Tuple) (starlark.Value, error) {
				return starlark.Bool(true), nil
			},
		),
	}

	engine := runtime.NewEngine(
		runtime.WithProjectRoot("/"),
		runtime.WithFileReader(fs.Read),
		runtime.WithStdModule("math", stdMath),
		runtime.WithNativeModule("auth", nativeAuth),
	)

	globals, err := engine.Load("//main.star")
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}

	if val, _ := globals["result"].(starlark.Int).Int64(); val != 4 {
		t.Errorf("result = %v, want 4", val)
	}
	if val := bool(globals["is_valid"].(starlark.Bool)); !val {
		t.Error("is_valid = false, want true")
	}
}

// TestEngine_CircularDependencyDetection verifies that cycle paths are reported without stack overflow.
func TestEngine_CircularDependencyDetection(t *testing.T) {
	t.Parallel()

	fs := memoryFS{
		"a.star": `load("//b.star", "b_val")
a_val = b_val
`,
		"b.star": `load("//c.star", "c_val")
b_val = c_val
`,
		"c.star": `load("//a.star", "a_val")
c_val = a_val
`,
	}

	engine := runtime.NewEngine(
		runtime.WithProjectRoot("/"),
		runtime.WithFileReader(fs.Read),
	)

	_, err := engine.Load("//a.star")
	if err == nil {
		t.Fatal("expected circular dependency error, got nil")
	}

	if !strings.Contains(err.Error(), "circular import detected") {
		t.Errorf("expected error to mention circular import, got: %v", err)
	}
}

// TestEngine_DiamondDependencyMemoization verifies that diamond imports evaluate shared dependencies exactly once.
func TestEngine_DiamondDependencyMemoization(t *testing.T) {
	t.Parallel()

	var counterExecutions int

	// Shared dependency increments a counter via Go builtin during evaluation
	fs := memoryFS{
		"base.star": `
load("@native//test", "record_step")
record_step()
val = "base"
`,
		"left.star": `
load("//base.star", "val")
left_val = val
`,
		"right.star": `
load("//base.star", "val")
right_val = val
`,
		"main.star": `
load("//left.star", "left_val")
load("//right.star", "right_val")
`,
	}

	nativeTest := starlark.StringDict{
		"record_step": starlark.NewBuiltin(
			"record_step",
			func(_ *starlark.Thread, _ *starlark.Builtin, _ starlark.Tuple, _ []starlark.Tuple) (starlark.Value, error) {
				counterExecutions++
				return starlark.None, nil
			},
		),
	}

	engine := runtime.NewEngine(
		runtime.WithProjectRoot("/"),
		runtime.WithFileReader(fs.Read),
		runtime.WithNativeModule("test", nativeTest),
	)

	_, err := engine.Load("//main.star")
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}

	if counterExecutions != 1 {
		t.Errorf("expected base.star to evaluate exactly 1 time, evaluated %d times", counterExecutions)
	}
}

// TestEngine_FreezingImmutability verifies that exported globals cannot be mutated inside request handlers.
func TestEngine_FreezingImmutability(t *testing.T) {
	t.Parallel()

	fs := memoryFS{
		"main.star": `
ALLOWED_METHODS = ["GET", "POST"]

def handler():
    ALLOWED_METHODS.append("DELETE") # Must raise runtime error
`,
	}

	engine := runtime.NewEngine(
		runtime.WithProjectRoot("/"),
		runtime.WithFileReader(fs.Read),
	)

	globals, err := engine.Load("//main.star")
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}

	handler := globals["handler"].(starlark.Callable)

	// Attempt to execute handler that mutates frozen list
	_, err = engine.Exec(context.Background(), handler, nil, nil)
	if err == nil {
		t.Fatal("expected error mutating frozen list, got nil")
	}

	if !strings.Contains(err.Error(), "cannot append to frozen list") && !strings.Contains(err.Error(), "cannot mutate frozen") {
		t.Errorf("expected frozen mutation error, got: %v", err)
	}
}

// TestEngine_PanicRecovery verifies that panics occurring inside native builtins are caught safely.
func TestEngine_PanicRecovery(t *testing.T) {
	t.Parallel()

	panicBuiltin := starlark.NewBuiltin(
		"trigger_panic",
		func(_ *starlark.Thread, _ *starlark.Builtin, _ starlark.Tuple, _ []starlark.Tuple) (starlark.Value, error) {
			panic("database driver memory corruption")
		},
	)

	engine := runtime.NewEngine()

	_, err := engine.Exec(context.Background(), panicBuiltin, nil, nil)
	if err == nil {
		t.Fatal("expected recovered panic error, got nil")
	}

	if !strings.Contains(err.Error(), "panic during Starlark execution") {
		t.Errorf("expected panic recovery error, got: %v", err)
	}
}
