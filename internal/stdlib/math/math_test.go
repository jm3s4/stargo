package math_test

import (
	"fmt"
	"strings"
	"testing"

	"go.starlark.net/starlark"

	"github.com/ju4n97/stargo/internal/runtime"
	"github.com/ju4n97/stargo/internal/stdlib/math"
)

// TestMath_StarlarkIntegration verifies math calculations and constants in a Starlark script.
func TestMath_StarlarkIntegration(t *testing.T) {
	t.Parallel()

	scripts := map[string]string{
		"main.star": `
load("@std//math.star", "math")

total_count = 95.0
page_size = 10.0
pages = math.ceil(total_count / page_size)
floor_val = math.floor(3.9)
round_val = math.round(3.5)
squared = math.pow(2.0, 8.0)
root = math.sqrt(49.0)
pi = math.pi
e = math.e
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
		runtime.WithStdModule("math", math.Module()),
	)

	globals, err := engine.Load("//main.star")
	if err != nil {
		t.Fatalf("engine.Load() unexpected error: %v", err)
	}

	pagesVal, ok := globals["pages"].(starlark.Int)
	if !ok {
		t.Fatalf("pages is %T, want starlark.Int", globals["pages"])
	}
	if val, _ := pagesVal.Int64(); val != 10 {
		t.Errorf("pages = %d, want 10", val)
	}

	floorVal, ok := globals["floor_val"].(starlark.Int)
	if !ok {
		t.Fatalf("floor_val is %T, want starlark.Int", globals["floor_val"])
	}
	if val, _ := floorVal.Int64(); val != 3 {
		t.Errorf("floor_val = %d, want 3", val)
	}

	if val := float64(globals["round_val"].(starlark.Float)); val != 4.0 {
		t.Errorf("round_val = %f, want 4", val)
	}
	if val := float64(globals["squared"].(starlark.Float)); val != 256.0 {
		t.Errorf("squared = %f, want 256.0", val)
	}
	if val := float64(globals["root"].(starlark.Float)); val != 7.0 {
		t.Errorf("root = %f, want 7.0", val)
	}
	if val := float64(globals["pi"].(starlark.Float)); val < 3.14 || val > 3.15 {
		t.Errorf("pi = %f, want ~3.14159", val)
	}
	if val := float64(globals["e"].(starlark.Float)); val < 2.71 || val > 2.72 {
		t.Errorf("e = %f, want ~2.71828", val)
	}
}
