package regex_test

import (
	"fmt"
	"strings"
	"testing"

	"go.starlark.net/starlark"
	"go.starlark.net/starlarkstruct"

	"github.com/ju4n97/stargo/internal/runtime"
	"github.com/ju4n97/stargo/internal/stdlib/regex"
)

// TestRegex_Match verifies regular expression matching and invalid pattern rejection.
func TestRegex_Match(t *testing.T) {
	t.Parallel()

	mod := regex.Module()
	thread := &starlark.Thread{Name: "test-regex"}
	regexStruct := mod["regex"].(*starlarkstruct.Struct)
	matchFn, _ := regexStruct.Attr("match")

	tests := []struct {
		name    string
		pattern string
		text    string
		want    bool
		wantErr bool
	}{
		{"exact match", `^user_[a-z0-9]+$`, "user_123", true, false},
		{"no match", `^user_[a-z0-9]+$`, "admin_!", false, false},
		{"partial substring", `\d+`, "code 404 error", true, false},
		{"malformed pattern", `[a-z`, "test", false, true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			args := starlark.Tuple{starlark.String(tc.pattern), starlark.String(tc.text)}
			res, err := matchFn.(starlark.Callable).CallInternal(thread, args, nil)
			if (err != nil) != tc.wantErr {
				t.Fatalf("regex.match error = %v, wantErr %v", err, tc.wantErr)
			}
			if !tc.wantErr && bool(res.(starlark.Bool)) != tc.want {
				t.Errorf("regex.match = %v, want %v", res, tc.want)
			}
		})
	}
}

// TestRegex_Find verifies extraction of the first matching substring or None.
func TestRegex_Find(t *testing.T) {
	t.Parallel()

	mod := regex.Module()
	thread := &starlark.Thread{Name: "test-regex"}
	regexStruct := mod["regex"].(*starlarkstruct.Struct)
	findFn, _ := regexStruct.Attr("find")

	t.Run("finds first digit group", func(t *testing.T) {
		t.Parallel()

		args := starlark.Tuple{starlark.String(`\d+`), starlark.String("error code 404 found")}
		res, err := findFn.(starlark.Callable).CallInternal(thread, args, nil)
		if err != nil {
			t.Fatalf("regex.find error: %v", err)
		}
		if got := res.(starlark.String).GoString(); got != "404" {
			t.Errorf("find = %q, want '404'", got)
		}
	})

	t.Run("returns None when not found", func(t *testing.T) {
		t.Parallel()

		args := starlark.Tuple{starlark.String(`\d+`), starlark.String("no numbers here")}
		res, err := findFn.(starlark.Callable).CallInternal(thread, args, nil)
		if err != nil {
			t.Fatalf("regex.find error: %v", err)
		}
		if res != starlark.None {
			t.Errorf("find = %v, want None", res)
		}
	})
}

// TestRegex_Replace verifies substring replacement against patterns.
func TestRegex_Replace(t *testing.T) {
	t.Parallel()

	mod := regex.Module()
	thread := &starlark.Thread{Name: "test-regex"}
	regexStruct := mod["regex"].(*starlarkstruct.Struct)
	replaceFn, _ := regexStruct.Attr("replace")

	args := starlark.Tuple{
		starlark.String(`[^a-zA-Z0-9]+`),
		starlark.String("-"),
		starlark.String("Hello World!"),
	}
	res, err := replaceFn.(starlark.Callable).CallInternal(thread, args, nil)
	if err != nil {
		t.Fatalf("regex.replace error: %v", err)
	}

	want := "Hello-World-"
	if got := res.(starlark.String).GoString(); got != want {
		t.Errorf("replace = %q, want %q", got, want)
	}
}

// TestRegex_StarlarkIntegration verifies loading and invoking regex via Engine.Load matching documentation.
func TestRegex_StarlarkIntegration(t *testing.T) {
	t.Parallel()

	scripts := map[string]string{
		"main.star": `
load("@std//regex.star", "regex")

matched = regex.match(r"^user_[a-z0-9]+$", "user_123")
code = regex.find(r"\d+", "error code 404")
slug = regex.replace(r"[^a-zA-Z0-9]+", "-", "Hello World")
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
		runtime.WithStdModule("regex", regex.Module()),
	)

	globals, err := engine.Load("//main.star")
	if err != nil {
		t.Fatalf("engine.Load() unexpected error: %v", err)
	}

	if val := bool(globals["matched"].(starlark.Bool)); !val {
		t.Error("expected matched to be True")
	}
	if val := globals["code"].(starlark.String).GoString(); val != "404" {
		t.Errorf("code = %q, want '404'", val)
	}
	if val := globals["slug"].(starlark.String).GoString(); val != "Hello-World" {
		t.Errorf("slug = %q, want 'Hello-World'", val)
	}
}
