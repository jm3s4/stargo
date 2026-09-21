package http_test

import (
	"encoding/json"
	"fmt"
	"io"
	stdhttp "net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.starlark.net/starlark"
	"go.starlark.net/starlarkstruct"

	"github.com/ju4n97/stargo/internal/runtime"
	"github.com/ju4n97/stargo/internal/stdlib/http"
)

// TestHTTP_Verbs verifies outbound GET with query parameters and POST with serialized JSON payloads.
func TestHTTP_Verbs(t *testing.T) {
	t.Parallel()

	mod := http.Module()
	thread := &starlark.Thread{Name: "test-http"}
	httpStruct := mod["http"].(*starlarkstruct.Struct)
	getFn, _ := httpStruct.Attr("get")
	postFn, _ := httpStruct.Attr("post")

	t.Run("get with query", func(t *testing.T) {
		t.Parallel()

		ts := httptest.NewServer(stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
			if r.Method != "GET" || r.URL.Query().Get("filter") != "active" {
				w.WriteHeader(400)
				return
			}
			w.Header().Set("X-Custom", "test-header")
			w.WriteHeader(200)
			_, _ = w.Write([]byte(`{"count": 42}`))
		}))
		defer ts.Close()

		qDict := starlark.NewDict(1)
		_ = qDict.SetKey(starlark.String("filter"), starlark.String("active"))

		args := starlark.Tuple{starlark.String(ts.URL)}
		kwargs := []starlark.Tuple{{starlark.String("query"), qDict}}

		resVal, err := getFn.(starlark.Callable).CallInternal(thread, args, kwargs)
		if err != nil {
			t.Fatalf("http.get error: %v", err)
		}

		resp := resVal.(*http.ResponseValue)
		status, _ := resp.Attr("status")
		if int(status.(starlark.Int).BigInt().Int64()) != 200 {
			t.Errorf("status = %v, want 200", status)
		}

		jsonFn, _ := resp.Attr("json")
		jsonRes, err := jsonFn.(starlark.Callable).CallInternal(thread, nil, nil)
		if err != nil {
			t.Fatalf("res.json() error: %v", err)
		}

		countVal, ok, _ := jsonRes.(*starlark.Dict).Get(starlark.String("count"))
		if !ok || countVal.(starlark.Int).BigInt().Int64() != 42 {
			t.Errorf("expected count = 42, got %v", countVal)
		}
	})

	t.Run("post with auto json serialization", func(t *testing.T) {
		t.Parallel()

		ts := httptest.NewServer(stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
			if r.Method != "POST" || r.Header.Get("Content-Type") != "application/json" {
				w.WriteHeader(415)
				return
			}
			body, _ := io.ReadAll(r.Body)
			var payload map[string]any
			_ = json.Unmarshal(body, &payload)
			w.WriteHeader(201)
			_, _ = w.Write([]byte(`{"created": true}`))
		}))
		defer ts.Close()

		bodyDict := starlark.NewDict(1)
		_ = bodyDict.SetKey(starlark.String("title"), starlark.String("Task"))

		args := starlark.Tuple{starlark.String(ts.URL)}
		kwargs := []starlark.Tuple{{starlark.String("body"), bodyDict}}

		resVal, err := postFn.(starlark.Callable).CallInternal(thread, args, kwargs)
		if err != nil {
			t.Fatalf("http.post error: %v", err)
		}

		resp := resVal.(*http.ResponseValue)
		status, _ := resp.Attr("status")
		if int(status.(starlark.Int).BigInt().Int64()) != 201 {
			t.Errorf("status = %v, want 201", status)
		}
	})
}

// TestHTTP_Client verifies client base URL resolution, default headers, and relative path calls.
func TestHTTP_Client(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
		if r.Header.Get("Authorization") != "Bearer secret_token" {
			w.WriteHeader(401)
			return
		}
		if r.URL.Path != "/v1/items" {
			w.WriteHeader(404)
			return
		}
		w.WriteHeader(200)
		_, _ = w.Write([]byte("ok"))
	}))
	defer ts.Close()

	mod := http.Module()
	thread := &starlark.Thread{Name: "test-http"}
	httpStruct := mod["http"].(*starlarkstruct.Struct)
	clientFn, _ := httpStruct.Attr("client")

	headersDict := starlark.NewDict(1)
	_ = headersDict.SetKey(starlark.String("Authorization"), starlark.String("Bearer secret_token"))

	clientKwargs := []starlark.Tuple{
		{starlark.String("base_url"), starlark.String(ts.URL)},
		{starlark.String("headers"), headersDict},
	}

	clientVal, err := clientFn.(starlark.Callable).CallInternal(thread, nil, clientKwargs)
	if err != nil {
		t.Fatalf("http.client() error: %v", err)
	}

	client := clientVal.(*http.ClientValue)
	getFn, _ := client.Attr("get")

	resVal, err := getFn.(starlark.Callable).CallInternal(thread, starlark.Tuple{starlark.String("/v1/items")}, nil)
	if err != nil {
		t.Fatalf("client.get() error: %v", err)
	}

	resp := resVal.(*http.ResponseValue)
	okVal, _ := resp.Attr("ok")
	if !bool(okVal.(starlark.Bool)) {
		t.Errorf("expected res.ok = true")
	}
}

// TestHTTP_ConstantsAndStatusText verifies IANA status code mappings and status text resolution.
func TestHTTP_ConstantsAndStatusText(t *testing.T) {
	t.Parallel()

	mod := http.Module()
	thread := &starlark.Thread{Name: "test-http"}
	httpStruct := mod["http"].(*starlarkstruct.Struct)

	okVal, _ := httpStruct.Attr("STATUS_OK")
	if int(okVal.(starlark.Int).BigInt().Int64()) != 200 {
		t.Errorf("STATUS_OK = %v, want 200", okVal)
	}

	statusTextFn, _ := httpStruct.Attr("status_text")
	res, err := statusTextFn.(starlark.Callable).CallInternal(thread, starlark.Tuple{starlark.MakeInt(404)}, nil)
	if err != nil {
		t.Fatalf("status_text() error: %v", err)
	}

	if got := res.(starlark.String).GoString(); got != "Not Found" {
		t.Errorf("status_text(404) = %q, want 'Not Found'", got)
	}
}

// TestHTTP_StarlarkIntegration verifies script loading and outbound execution through Engine.Load.
func TestHTTP_StarlarkIntegration(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"message": "success"}`))
	}))
	defer ts.Close()

	scripts := map[string]string{
		"main.star": strings.ReplaceAll(`
load("@std//http.star", "http")

res = http.get("SERVER_URL")
status_code = res.status
data = res.json()
msg = data["message"]
is_ok = res.ok
`, "SERVER_URL", ts.URL),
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
		runtime.WithStdModule("http", http.Module()),
	)

	globals, err := engine.Load("//main.star")
	if err != nil {
		t.Fatalf("engine.Load() error: %v", err)
	}

	if val, _ := globals["status_code"].(starlark.Int).Int64(); val != 200 {
		t.Errorf("status_code = %d, want 200", val)
	}
	if val := globals["msg"].(starlark.String).GoString(); val != "success" {
		t.Errorf("msg = %q, want 'success'", val)
	}
	if val := bool(globals["is_ok"].(starlark.Bool)); !val {
		t.Error("is_ok = false, want true")
	}
}
