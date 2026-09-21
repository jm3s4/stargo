package json_test

import (
	"fmt"
	"strings"
	"testing"

	"go.starlark.net/starlark"

	"github.com/ju4n97/stargo/internal/runtime"
	"github.com/ju4n97/stargo/internal/stdlib/json"
)

// TestJSON_StarlarkIntegration verifies encoding, decoding, and indentation in Starlark scripts.
func TestJSON_StarlarkIntegration(t *testing.T) {
	t.Parallel()

	scripts := map[string]string{
		"main.star": `
load("@std//json.star", "json")

# Decode JSON text into Starlark dictionary
data = json.decode('{"id": 42, "valid": true, "tags": ["a", "b"]}')
id_val = data["id"]
valid_val = data["valid"]

# Encode Starlark structures into compact JSON
compact = json.encode({"name": "Alice", "count": 3})

# Pretty print formatted JSON text
pretty = json.indent('{"a":1}', indent = "  ")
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
		runtime.WithStdModule("json", json.Module()),
	)

	globals, err := engine.Load("//main.star")
	if err != nil {
		t.Fatalf("engine.Load() unexpected error: %v", err)
	}

	if id, _ := globals["id_val"].(starlark.Int).Int64(); id != 42 {
		t.Errorf("id_val = %d, want 42", id)
	}
	if valid := bool(globals["valid_val"].(starlark.Bool)); !valid {
		t.Error("valid_val = false, want true")
	}

	compact := globals["compact"].(starlark.String).GoString()
	if !strings.Contains(compact, `"name":"Alice"`) || !strings.Contains(compact, `"count":3`) {
		t.Errorf("compact json unexpected format: %s", compact)
	}

	pretty := globals["pretty"].(starlark.String).GoString()
	if !strings.Contains(pretty, "\n  \"a\": 1\n") {
		t.Errorf("pretty json missing indentation: %q", pretty)
	}
}
