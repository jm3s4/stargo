package time_test

import (
	"fmt"
	"strings"
	"testing"

	"go.starlark.net/starlark"

	"github.com/ju4n97/stargo/internal/runtime"
	"github.com/ju4n97/stargo/internal/stdlib/time"
)

// TestTime_StarlarkIntegration verifies time arithmetic and comparisons in Starlark scripts.
func TestTime_StarlarkIntegration(t *testing.T) {
	t.Parallel()

	scripts := map[string]string{
		"main.star": `
load("@std//time.star", "time")

t0 = time.parse_time("2026-09-19T05:30:00Z")
dur = time.parse_duration("24h")
t1 = t0 + dur
diff = t1 - t0
is_future = t1 > t0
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
		runtime.WithStdModule("time", time.Module()),
	)

	globals, err := engine.Load("//main.star")
	if err != nil {
		t.Fatalf("engine.Load() unexpected error: %v", err)
	}

	diffVal := globals["diff"].String()
	if diffVal != "24h0m0s" {
		t.Errorf("diff = %q, want '24h0m0s'", diffVal)
	}

	if isFuture := bool(globals["is_future"].(starlark.Bool)); !isFuture {
		t.Error("expected is_future to be True")
	}
}
