package openapi_test

import (
	"strings"
	"testing"

	"go.starlark.net/starlark"
	"go.starlark.net/starlarkstruct"

	"github.com/ju4n97/stargo/internal/config"
	customopenapi "github.com/ju4n97/stargo/internal/stdlib/openapi"
)

// TestOpenAPI_SpecEndpoints verifies that openapi.json() and openapi.yaml() return executable handlers.
func TestOpenAPI_SpecEndpoints(t *testing.T) {
	t.Parallel()

	mod := customopenapi.Module(nil, config.OpenAPI{Title: "Test Spec"}, nil)
	openapiStruct := mod["openapi"].(*starlarkstruct.Struct)
	thread := &starlark.Thread{Name: "test"}

	t.Run("json spec handler", func(t *testing.T) {
		jsonFn, _ := openapiStruct.Attr("json")
		handlerVal, err := jsonFn.(starlark.Callable).CallInternal(thread, nil, nil)
		if err != nil {
			t.Fatalf("openapi.json() error: %v", err)
		}

		handler, ok := handlerVal.(starlark.Callable)
		if !ok {
			t.Fatalf("expected handler callable, got %T", handlerVal)
		}

		resVal, err := handler.CallInternal(thread, nil, nil)
		if err != nil {
			t.Fatalf("handler execution failed: %v", err)
		}

		tuple := resVal.(starlark.Tuple)
		status, _ := tuple[0].(starlark.Int).Int64()
		if status != 200 {
			t.Errorf("status = %d, want 200", status)
		}

		jsonBody := tuple[1].(starlark.String).GoString()
		if !strings.Contains(jsonBody, `"title": "Test Spec"`) {
			t.Errorf("expected spec to contain title, got: %s", jsonBody)
		}
	})

	t.Run("yaml spec handler", func(t *testing.T) {
		yamlFn, _ := openapiStruct.Attr("yaml")
		handlerVal, err := yamlFn.(starlark.Callable).CallInternal(thread, nil, nil)
		if err != nil {
			t.Fatalf("openapi.yaml() error: %v", err)
		}

		handler := handlerVal.(starlark.Callable)
		resVal, err := handler.CallInternal(thread, nil, nil)
		if err != nil {
			t.Fatalf("handler execution failed: %v", err)
		}

		tuple := resVal.(starlark.Tuple)
		yamlBody := tuple[1].(starlark.String).GoString()
		if !strings.Contains(yamlBody, "title: Test Spec") {
			t.Errorf("expected spec to contain title, got: %s", yamlBody)
		}
	})
}

// TestOpenAPI_UIPortals verifies that scalar, swagger, redoc, and elements render HTML templates.
func TestOpenAPI_UIPortals(t *testing.T) {
	t.Parallel()

	mod := customopenapi.Module(nil, config.OpenAPI{}, nil)
	openapiStruct := mod["openapi"].(*starlarkstruct.Struct)
	thread := &starlark.Thread{Name: "test"}

	tests := []struct {
		attr          string
		expectedMatch string
	}{
		{"scalar", `api-reference`},
		{"swagger", `swagger-ui`},
		{"redoc", `spec-url`},
		{"elements", `apiDescriptionUrl`},
	}

	for _, tc := range tests {
		t.Run(tc.attr, func(t *testing.T) {
			fn, err := openapiStruct.Attr(tc.attr)
			if err != nil || fn == nil {
				t.Fatalf("missing attribute %q", tc.attr)
			}

			handlerVal, err := fn.(starlark.Callable).CallInternal(thread, nil, nil)
			if err != nil {
				t.Fatalf("%s() constructor error: %v", tc.attr, err)
			}

			resVal, err := handlerVal.(starlark.Callable).CallInternal(thread, nil, nil)
			if err != nil {
				t.Fatalf("%s handler error: %v", tc.attr, err)
			}

			tuple := resVal.(starlark.Tuple)
			html := tuple[1].(starlark.String).GoString()
			if !strings.Contains(html, tc.expectedMatch) {
				t.Errorf("%s missing match %q in HTML: %s", tc.attr, tc.expectedMatch, html)
			}
		})
	}
}
