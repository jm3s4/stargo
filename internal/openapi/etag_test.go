package openapi_test

import (
	stdhttp "net/http"
	"net/http/httptest"
	"testing"

	"github.com/ju4n97/stargo/internal/openapi"
)

// TestComputeETag verifies deterministic SHA-256 hash output with surrounding quotation marks.
func TestComputeETag(t *testing.T) {
	t.Parallel()

	dataA := []byte(`{"openapi":"3.2.0","info":{"title":"Test"}}`)
	dataB := []byte(`{"openapi":"3.2.0","info":{"title":"Different"}}`)

	etagA1 := openapi.ComputeETag(dataA)
	etagA2 := openapi.ComputeETag(dataA)
	etagB := openapi.ComputeETag(dataB)

	if etagA1 != etagA2 {
		t.Errorf("expected deterministic ETag: %s != %s", etagA1, etagA2)
	}
	if etagA1 == etagB {
		t.Errorf("expected different ETags for different content")
	}
	if !stringsHasSurroundingQuotes(etagA1) {
		t.Errorf("ETag %q missing double quotes", etagA1)
	}
}

// TestCheckETag verifies matching behavior across exact hashes, weak validators, and wildcards.
func TestCheckETag(t *testing.T) {
	t.Parallel()

	targetETag := `"abcdef123456"`

	tests := []struct {
		name        string
		ifNoneMatch string
		wantMatch   bool
	}{
		{"exact match", `"abcdef123456"`, true},
		{"weak validator match", `W/"abcdef123456"`, true},
		{"wildcard match", `*`, true},
		{"comma separated match", `"other", "abcdef123456"`, true},
		{"unmatched hash", `"999999999999"`, false},
		{"empty header", "", false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequest("GET", "/openapi.json", nil)
			if tc.ifNoneMatch != "" {
				req.Header.Set("If-None-Match", tc.ifNoneMatch)
			}

			if got := openapi.CheckETag(req, targetETag); got != tc.wantMatch {
				t.Errorf("CheckETag(%q) = %v, want %v", tc.ifNoneMatch, got, tc.wantMatch)
			}
		})
	}
}

// TestServeCachedData verifies standard HTTP 200 delivery and conditional HTTP 304 response.
func TestServeCachedData(t *testing.T) {
	t.Parallel()

	body := []byte(`{"openapi":"3.2.0"}`)
	etag := openapi.ComputeETag(body)

	t.Run("first request serves 200 with etag", func(t *testing.T) {
		t.Parallel()

		rec := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/openapi.json", nil)

		openapi.ServeCachedData(rec, req, "application/json", body, etag)

		if rec.Code != stdhttp.StatusOK {
			t.Errorf("status = %d, want 200", rec.Code)
		}
		if got := rec.Header().Get("ETag"); got != etag {
			t.Errorf("ETag = %q, want %q", got, etag)
		}
		if rec.Body.String() != string(body) {
			t.Errorf("body = %q, want %q", rec.Body.String(), string(body))
		}
	})

	t.Run("matching if-none-match returns 304 without body", func(t *testing.T) {
		t.Parallel()

		rec := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/openapi.json", nil)
		req.Header.Set("If-None-Match", etag)

		openapi.ServeCachedData(rec, req, "application/json", body, etag)

		if rec.Code != stdhttp.StatusNotModified {
			t.Errorf("status = %d, want 304", rec.Code)
		}
		if rec.Body.Len() != 0 {
			t.Errorf("expected empty body for 304, got %d bytes", rec.Body.Len())
		}
	})
}

func stringsHasSurroundingQuotes(s string) bool {
	return len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"'
}
