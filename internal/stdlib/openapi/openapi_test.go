package openapi_test

import (
	"testing"

	"go.starlark.net/starlark"
	"go.starlark.net/starlarkstruct"

	coreopenapi "github.com/ju4n97/stargo/internal/openapi"
	stdlibopenapi "github.com/ju4n97/stargo/internal/stdlib/openapi"
)

// TestOpenAPI_ModuleExports verifies the presence of all constructor methods on the openapi struct.
func TestOpenAPI_ModuleExports(t *testing.T) {
	t.Parallel()

	mod := stdlibopenapi.Module()
	openapiVal, exists := mod["openapi"]
	if !exists {
		t.Fatal("expected 'openapi' key in module dictionary")
	}

	openapiStruct, ok := openapiVal.(*starlarkstruct.Struct)
	if !ok {
		t.Fatalf("expected *starlarkstruct.Struct, got %T", openapiVal)
	}

	expectedMethods := []string{"json", "yaml", "scalar", "swagger", "redoc", "elements", "custom"}
	for _, method := range expectedMethods {
		attr, err := openapiStruct.Attr(method)
		if err != nil || attr == nil {
			t.Errorf("missing expected method %q on openapi module", method)
		}
	}
}

// TestOpenAPI_SpecConstructors verifies that openapi.json() and openapi.yaml() instantiate SpecHandlers.
func TestOpenAPI_SpecConstructors(t *testing.T) {
	t.Parallel()

	mod := stdlibopenapi.Module()
	openapiStruct := mod["openapi"].(*starlarkstruct.Struct)
	thread := &starlark.Thread{Name: "test"}

	t.Run("json constructor", func(t *testing.T) {
		t.Parallel()

		fnVal, _ := openapiStruct.Attr("json")
		res, err := fnVal.(starlark.Callable).CallInternal(thread, nil, nil)
		if err != nil {
			t.Fatalf("openapi.json() error: %v", err)
		}

		handler, ok := res.(*coreopenapi.SpecHandler)
		if !ok {
			t.Fatalf("expected *openapi.SpecHandler, got %T", res)
		}
		if handler.Format != coreopenapi.FormatJSON {
			t.Errorf("Format = %v, want FormatJSON", handler.Format)
		}
	})

	t.Run("yaml constructor", func(t *testing.T) {
		t.Parallel()

		fnVal, _ := openapiStruct.Attr("yaml")
		res, err := fnVal.(starlark.Callable).CallInternal(thread, nil, nil)
		if err != nil {
			t.Fatalf("openapi.yaml() error: %v", err)
		}

		handler, ok := res.(*coreopenapi.SpecHandler)
		if !ok {
			t.Fatalf("expected *openapi.SpecHandler, got %T", res)
		}
		if handler.Format != coreopenapi.FormatYAML {
			t.Errorf("Format = %v, want FormatYAML", handler.Format)
		}
	})
}

// TestOpenAPI_UIConstructors verifies parameter unpacking on UI portal constructors.
func TestOpenAPI_UIConstructors(t *testing.T) {
	t.Parallel()

	mod := stdlibopenapi.Module()
	openapiStruct := mod["openapi"].(*starlarkstruct.Struct)
	thread := &starlark.Thread{Name: "test"}

	tests := []struct {
		attr       string
		wantPortal coreopenapi.PortalType
	}{
		{"scalar", coreopenapi.PortalScalar},
		{"swagger", coreopenapi.PortalSwagger},
		{"redoc", coreopenapi.PortalRedoc},
		{"elements", coreopenapi.PortalElements},
	}

	for _, tc := range tests {
		t.Run(tc.attr, func(t *testing.T) {
			t.Parallel()

			fnVal, _ := openapiStruct.Attr(tc.attr)
			kwargs := []starlark.Tuple{
				{starlark.String("spec_url"), starlark.String("/v1/spec.json")},
				{starlark.String("title"), starlark.String("Custom Title")},
			}

			res, err := fnVal.(starlark.Callable).CallInternal(thread, nil, kwargs)
			if err != nil {
				t.Fatalf("%s() error: %v", tc.attr, err)
			}

			uiHandler, ok := res.(*coreopenapi.UIHandler)
			if !ok {
				t.Fatalf("expected *openapi.UIHandler, got %T", res)
			}
			if uiHandler.Portal != tc.wantPortal {
				t.Errorf("Portal = %v, want %v", uiHandler.Portal, tc.wantPortal)
			}
			if uiHandler.SpecURL != "/v1/spec.json" {
				t.Errorf("SpecURL = %q, want '/v1/spec.json'", uiHandler.SpecURL)
			}
			if uiHandler.Title != "Custom Title" {
				t.Errorf("Title = %q, want 'Custom Title'", uiHandler.Title)
			}
		})
	}
}

// TestOpenAPI_CustomConstructor verifies custom HTML template argument unpacking.
func TestOpenAPI_CustomConstructor(t *testing.T) {
	t.Parallel()

	mod := stdlibopenapi.Module()
	openapiStruct := mod["openapi"].(*starlarkstruct.Struct)
	thread := &starlark.Thread{Name: "test"}

	fnVal, _ := openapiStruct.Attr("custom")
	kwargs := []starlark.Tuple{
		{starlark.String("template"), starlark.String("<div>{{ .Title }}</div>")},
		{starlark.String("spec_url"), starlark.String("/custom.json")},
		{starlark.String("title"), starlark.String("Internal Portal")},
	}

	res, err := fnVal.(starlark.Callable).CallInternal(thread, nil, kwargs)
	if err != nil {
		t.Fatalf("openapi.custom() error: %v", err)
	}

	uiHandler, ok := res.(*coreopenapi.UIHandler)
	if !ok {
		t.Fatalf("expected *openapi.UIHandler, got %T", res)
	}
	if uiHandler.Portal != coreopenapi.PortalCustom {
		t.Errorf("Portal = %v, want PortalCustom", uiHandler.Portal)
	}
	if uiHandler.Template != "<div>{{ .Title }}</div>" {
		t.Errorf("Template mismatch: %q", uiHandler.Template)
	}
}
