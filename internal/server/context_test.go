package server_test

import (
	"net/http/httptest"
	"testing"
	"time"

	"go.starlark.net/starlark"

	"github.com/ju4n97/stargo/internal/server"
)

// TestContext_Coordinates verifies access to request path, query, headers, body, and frozen timestamps.
func TestContext_Coordinates(t *testing.T) {
	t.Parallel()

	req := httptest.NewRequest("POST", "/users/42?filter=active", nil)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Request-ID", "req_abc123")

	frozen := time.Date(2026, 9, 19, 5, 30, 0, 0, time.UTC)
	bodyDict := starlark.NewDict(1)
	_ = bodyDict.SetKey(starlark.String("name"), starlark.String("Alice"))

	ctxVal, err := server.NewContextValue(
		req,
		map[string]any{"id": int64(42)},
		map[string]any{"filter": "active"},
		bodyDict,
		nil,
		frozen,
	)
	if err != nil {
		t.Fatalf("NewContextValue() error: %v", err)
	}

	t.Run("method and timestamps", func(t *testing.T) {
		t.Parallel()

		method, _ := ctxVal.Attr("method")
		if method.(starlark.String).GoString() != "POST" {
			t.Errorf("method = %v, want POST", method)
		}

		now, _ := ctxVal.Attr("now")
		if now.(starlark.String).GoString() != "2026-09-19T05:30:00Z" {
			t.Errorf("now = %v, want '2026-09-19T05:30:00Z'", now)
		}

		timestamp, _ := ctxVal.Attr("timestamp")
		if ts, _ := timestamp.(starlark.Int).Int64(); ts != frozen.Unix() {
			t.Errorf("timestamp = %d, want %d", ts, frozen.Unix())
		}
	})

	t.Run("lowercased headers", func(t *testing.T) {
		t.Parallel()

		headersVal, _ := ctxVal.Attr("headers")
		dict := headersVal.(*starlark.Dict)

		reqID, found, _ := dict.Get(starlark.String("x-request-id"))
		if !found || reqID.(starlark.String).GoString() != "req_abc123" {
			t.Errorf("x-request-id header = %v, want 'req_abc123'", reqID)
		}
	})

	t.Run("path and query dicts", func(t *testing.T) {
		t.Parallel()

		pathVal, _ := ctxVal.Attr("path")
		idVal, found, _ := pathVal.(*starlark.Dict).Get(starlark.String("id"))
		if !found || idVal.(starlark.Int).BigInt().Int64() != 42 {
			t.Errorf("path.id = %v, want 42", idVal)
		}

		queryVal, _ := ctxVal.Attr("query")
		filterVal, found, _ := queryVal.(*starlark.Dict).Get(starlark.String("filter"))
		if !found || filterVal.(starlark.String).GoString() != "active" {
			t.Errorf("query.filter = %v, want 'active'", filterVal)
		}
	})
}

// TestContext_BearerToken verifies Bearer token extraction and whitespace trimming.
func TestContext_BearerToken(t *testing.T) {
	t.Parallel()

	thread := &starlark.Thread{Name: "test-thread"}

	tests := []struct {
		name       string
		headerVal  string
		wantToken  string
		wantIsNone bool
	}{
		{"valid token", "Bearer eyJhbGciOiJIUzI1NiJ9", "eyJhbGciOiJIUzI1NiJ9", false},
		{"lowercase bearer prefix", "bearer secret_123", "secret_123", false},
		{"whitespace padded token", "Bearer   trimmed_token   ", "trimmed_token", false},
		{"empty token", "Bearer ", "", true},
		{"missing header", "", "", true},
		{"basic auth header", "Basic YWxpY2U6c2VjcmV0", "", true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequest("GET", "/test", nil)
			if tc.headerVal != "" {
				req.Header.Set("Authorization", tc.headerVal)
			}

			ctxVal, err := server.NewContextValue(req, nil, nil, nil, nil, time.Time{})
			if err != nil {
				t.Fatalf("NewContextValue() error: %v", err)
			}

			fn, _ := ctxVal.Attr("bearer_token")
			res, err := fn.(starlark.Callable).CallInternal(thread, nil, nil)
			if err != nil {
				t.Fatalf("bearer_token() error: %v", err)
			}

			if tc.wantIsNone {
				if res != starlark.None {
					t.Errorf("expected None, got %v", res)
				}
				return
			}

			strVal, ok := res.(starlark.String)
			if !ok || strVal.GoString() != tc.wantToken {
				t.Errorf("bearer_token() = %v, want %q", res, tc.wantToken)
			}
		})
	}
}

// TestContext_BasicAuth verifies RFC 7617 Basic Authentication decoding.
func TestContext_BasicAuth(t *testing.T) {
	t.Parallel()

	thread := &starlark.Thread{Name: "test-thread"}

	tests := []struct {
		name      string
		headerVal string
		wantUser  string
		wantPass  string
		wantOk    bool
	}{
		{"valid credentials", "Basic YWxpY2U6cGFzc3dvcmQxMjM=", "alice", "password123", true},
		{"empty password", "Basic YWxpY2U6", "alice", "", true},
		{"invalid base64", "Basic %%%invalid%%%", "", "", false},
		{"missing colon separator", "Basic YWxpY2VwYXNzd29yZA==", "", "", false},
		{"missing header", "", "", "", false},
		{"bearer header", "Bearer token123", "", "", false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequest("GET", "/test", nil)
			if tc.headerVal != "" {
				req.Header.Set("Authorization", tc.headerVal)
			}

			ctxVal, err := server.NewContextValue(req, nil, nil, nil, nil, time.Time{})
			if err != nil {
				t.Fatalf("NewContextValue() error: %v", err)
			}

			fn, _ := ctxVal.Attr("basic_auth")
			res, err := fn.(starlark.Callable).CallInternal(thread, nil, nil)
			if err != nil {
				t.Fatalf("basic_auth() error: %v", err)
			}

			tuple := res.(starlark.Tuple)
			if len(tuple) != 3 {
				t.Fatalf("expected 3-element tuple, got %d", len(tuple))
			}

			user := tuple[0].(starlark.String).GoString()
			pass := tuple[1].(starlark.String).GoString()
			ok := bool(tuple[2].(starlark.Bool))

			if user != tc.wantUser || pass != tc.wantPass || ok != tc.wantOk {
				t.Errorf("basic_auth() = (%q, %q, %v), want (%q, %q, %v)", user, pass, ok, tc.wantUser, tc.wantPass, tc.wantOk)
			}
		})
	}
}
