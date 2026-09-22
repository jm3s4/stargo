package openapi_test

import (
	stdhttp "net/http"
	"strings"
	"testing"

	"go.starlark.net/starlark"

	"github.com/ju4n97/stargo/internal/openapi"
)

// TestSpecHandler_Attributes verifies Starlark Value and Callable protocol conformance for SpecHandler.
func TestSpecHandler_Attributes(t *testing.T) {
	t.Parallel()

	handler := &openapi.SpecHandler{Format: openapi.FormatJSON}

	if got := handler.Type(); got != "SpecHandler" {
		t.Errorf("Type() = %q, want 'SpecHandler'", got)
	}
	if got := handler.String(); got != "<openapi.spec_handler>" {
		t.Errorf("String() = %q, want '<openapi.spec_handler>'", got)
	}
	if got := handler.Name(); got != "openapi.spec_handler" {
		t.Errorf("Name() = %q, want 'openapi.spec_handler'", got)
	}
	if got := handler.Truth(); bool(!got) {
		t.Errorf("Truth() = false, want true")
	}

	handler.Freeze()

	if _, err := handler.Hash(); err == nil {
		t.Error("expected error calling Hash() on unhashable SpecHandler")
	}

	thread := &starlark.Thread{Name: "test"}
	res, err := handler.CallInternal(thread, nil, nil)
	if err != nil {
		t.Fatalf("unexpected CallInternal error: %v", err)
	}
	if res != starlark.None {
		t.Errorf("CallInternal() = %v, want None", res)
	}
}

// TestUIHandler_Attributes verifies Starlark Value and Callable protocol conformance for UIHandler.
func TestUIHandler_Attributes(t *testing.T) {
	t.Parallel()

	handler := &openapi.UIHandler{
		Portal:  openapi.PortalScalar,
		SpecURL: "/openapi.json",
		Title:   "Catalog API",
	}

	if got := handler.Type(); got != "UIHandler" {
		t.Errorf("Type() = %q, want 'UIHandler'", got)
	}
	if got := handler.String(); got != "<openapi.ui_handler>" {
		t.Errorf("String() = %q, want '<openapi.ui_handler>'", got)
	}
	if got := handler.Name(); got != "openapi.ui_handler" {
		t.Errorf("Name() = %q, want 'openapi.ui_handler'", got)
	}
	if got := handler.Truth(); bool(!got) {
		t.Errorf("Truth() = false, want true")
	}

	handler.Freeze()

	if _, err := handler.Hash(); err == nil {
		t.Error("expected error calling Hash() on unhashable UIHandler")
	}
}

// TestUIHandler_HTTPHandler verifies HTTP handler construction across all portal types.
func TestUIHandler_HTTPHandler(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		portal        openapi.PortalType
		template      string
		expectErr     bool
		expectedMatch string
	}{
		{
			name:          "scalar portal",
			portal:        openapi.PortalScalar,
			expectedMatch: "api-reference",
		},
		{
			name:          "swagger portal",
			portal:        openapi.PortalSwagger,
			expectedMatch: "swagger-ui",
		},
		{
			name:          "redoc portal",
			portal:        openapi.PortalRedoc,
			expectedMatch: "spec-url",
		},
		{
			name:          "elements portal",
			portal:        openapi.PortalElements,
			expectedMatch: "apiDescriptionUrl",
		},
		{
			name:          "custom portal valid",
			portal:        openapi.PortalCustom,
			template:      "<html>{{ .Title }} - {{ .SpecURL }}</html>",
			expectedMatch: "Catalog API - /openapi.json",
		},
		{
			name:      "custom portal invalid template",
			portal:    openapi.PortalCustom,
			template:  "<html>{{ .Unclosed",
			expectErr: true,
		},
		{
			name:      "unknown portal type",
			portal:    openapi.PortalType(999),
			expectErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			uiHandler := &openapi.UIHandler{
				Portal:   tc.portal,
				SpecURL:  "/openapi.json",
				Title:    "Catalog API",
				Template: tc.template,
			}

			httpHandler, err := uiHandler.HTTPHandler()
			if tc.expectErr {
				if err == nil {
					t.Fatalf("expected error constructing HTTP handler, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error constructing HTTP handler: %v", err)
			}
			if httpHandler == nil {
				t.Fatalf("constructed HTTP handler is nil")
			}
		})
	}
}

// TestUIHandler_CallInternal verifies template execution when invoked as a Starlark callable.
func TestUIHandler_CallInternal(t *testing.T) {
	t.Parallel()

	handler := &openapi.UIHandler{
		Portal:  openapi.PortalScalar,
		SpecURL: "/openapi.json",
		Title:   "Catalog API",
	}

	thread := &starlark.Thread{Name: "test"}
	res, err := handler.CallInternal(thread, nil, nil)
	if err != nil {
		t.Fatalf("CallInternal error: %v", err)
	}

	tuple, ok := res.(starlark.Tuple)
	if !ok || tuple.Len() != 3 {
		t.Fatalf("expected 3-element tuple (status, body, headers), got %v", res)
	}

	statusInt, ok := tuple.Index(0).(starlark.Int)
	if !ok {
		t.Fatalf("expected status int, got %T", tuple.Index(0))
	}
	statusCode, _ := statusInt.Int64()
	if statusCode != stdhttp.StatusOK {
		t.Errorf("status = %d, want 200", statusCode)
	}

	bodyStr, ok := tuple.Index(1).(starlark.String)
	if !ok {
		t.Fatalf("expected body string, got %T", tuple.Index(1))
	}
	html := bodyStr.GoString()
	if !strings.Contains(html, "api-reference") {
		t.Errorf("rendered HTML missing 'api-reference': %s", html)
	}
}
