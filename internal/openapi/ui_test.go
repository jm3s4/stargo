package openapi_test

import (
	stdhttp "net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ju4n97/stargo/internal/openapi"
)

// TestUI_Viewers verifies template execution and variable interpolation for all 4 embedded portals.
func TestUI_Viewers(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		handler       stdhttp.Handler
		expectedMatch string
	}{
		{
			name:    "scalar portal",
			handler: openapi.Scalar("/api/openapi.json", "Storefront API"),
			// Inside <script>, html/template escapes / as \/ to prevent </script> injection
			expectedMatch: `url: "\/api\/openapi.json"`,
		},
		{
			name:          "swagger portal",
			handler:       openapi.Swagger("/api/openapi.json", "Storefront API"),
			expectedMatch: `url: "\/api\/openapi.json"`,
		},
		{
			name:          "redoc portal",
			handler:       openapi.Redoc("/api/openapi.json", "Storefront API"),
			expectedMatch: `spec-url="/api/openapi.json"`,
		},
		{
			name:          "stoplight elements portal",
			handler:       openapi.Elements("/api/openapi.json", "Storefront API"),
			expectedMatch: `apiDescriptionUrl="/api/openapi.json"`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			rec := httptest.NewRecorder()
			req := httptest.NewRequest("GET", "/docs", nil)

			tc.handler.ServeHTTP(rec, req)

			if rec.Code != stdhttp.StatusOK {
				t.Fatalf("status = %d, want 200", rec.Code)
			}
			if ct := rec.Header().Get("Content-Type"); ct != "text/html; charset=utf-8" {
				t.Errorf("Content-Type = %q, want text/html; charset=utf-8", ct)
			}

			body := rec.Body.String()
			if !strings.Contains(body, "Storefront API") {
				t.Errorf("body missing title interpolation: %s", body)
			}
			if !strings.Contains(body, tc.expectedMatch) {
				t.Errorf("body missing spec url interpolation: %s", body)
			}
		})
	}
}

// TestUI_CustomTemplate verifies variable execution in user-defined HTML templates.
func TestUI_CustomTemplate(t *testing.T) {
	t.Parallel()

	customTmpl := `<html><title>{{ .Title }}</title><body>Custom Spec: {{ .SpecURL }}</body></html>`
	handler, err := openapi.Custom(customTmpl, "/spec.json", "Custom Portal")
	if err != nil {
		t.Fatalf("Custom() error: %v", err)
	}

	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/portal", nil)

	handler.ServeHTTP(rec, req)

	if rec.Code != stdhttp.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}

	body := rec.Body.String()
	if !strings.Contains(body, "<title>Custom Portal</title>") || !strings.Contains(body, "Custom Spec: /spec.json") {
		t.Errorf("custom template rendering failed: %s", body)
	}
}
