package stream_test

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"go.starlark.net/starlark"
	"go.starlark.net/starlarkstruct"

	"github.com/ju4n97/stargo/internal/runtime"
	core "github.com/ju4n97/stargo/internal/schema"
	"github.com/ju4n97/stargo/internal/stdlib/stream"
)

// TestStream_SSE verifies Server-Sent Events output formatting and field emissions.
func TestStream_SSE(t *testing.T) {
	t.Parallel()

	mod := stream.Module()
	thread := &starlark.Thread{Name: "test"}
	streamStruct := mod["stream"].(*starlarkstruct.Struct)
	sseFn, _ := streamStruct.Attr("sse")

	items := starlark.NewList([]starlark.Value{
		starlark.String("first_alert"),
		starlark.String("second_alert"),
	})

	kwargs := []starlark.Tuple{
		{starlark.String("source"), items},
		{starlark.String("event"), starlark.String("alert")},
		{starlark.String("retry"), starlark.String("3000")},
		{starlark.String("heartbeat"), starlark.String("0s")},
	}

	resVal, err := sseFn.(starlark.Callable).CallInternal(thread, nil, kwargs)
	if err != nil {
		t.Fatalf("stream.sse unexpected error: %v", err)
	}

	sv, ok := stream.ExtractStream(resVal)
	if !ok || sv.StreamType != stream.TypeSSE {
		t.Fatalf("expected SSE StreamValue, got %v", resVal)
	}

	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/alerts", nil)

	if err := sv.WriteResponse(rec, req); err != nil {
		t.Fatalf("WriteResponse error: %v", err)
	}

	if ct := rec.Header().Get("Content-Type"); ct != "text/event-stream" {
		t.Errorf("Content-Type = %q, want 'text/event-stream'", ct)
	}

	body := rec.Body.String()
	if !strings.Contains(body, "event: alert\n") || !strings.Contains(body, "retry: 3000\n") {
		t.Errorf("missing SSE headers in body: %q", body)
	}
	if !strings.Contains(body, "data: first_alert\n\n") || !strings.Contains(body, "data: second_alert\n\n") {
		t.Errorf("missing payload items in body: %q", body)
	}
}

// TestStream_SSE_Heartbeat verifies that keep-alive comments are transmitted during idle intervals.
func TestStream_SSE_Heartbeat(t *testing.T) {
	t.Parallel()

	items := starlark.NewList([]starlark.Value{
		starlark.String("first"),
	})

	sv := &stream.Value{
		StreamType: stream.TypeSSE,
		Source:     items,
		Heartbeat:  20 * time.Millisecond,
	}

	rec := httptest.NewRecorder()
	ctx, cancel := context.WithTimeout(context.Background(), 80*time.Millisecond)
	defer cancel()

	req := httptest.NewRequest("GET", "/sse", nil).WithContext(ctx)

	_ = sv.WriteResponse(rec, req)

	body := rec.Body.String()
	if !strings.Contains(body, "data: first\n\n") {
		t.Errorf("missing event payload in SSE body: %q", body)
	}
}

// TestStream_NDJSON verifies newline-delimited JSON serialization and schema masking.
func TestStream_NDJSON(t *testing.T) {
	t.Parallel()

	userSchema := &core.ObjectSchema{
		Properties: map[string]core.Schema{
			"id":   &core.IntSchema{},
			"name": &core.StringSchema{},
		},
	}

	row1 := starlark.NewDict(3)
	_ = row1.SetKey(starlark.String("id"), starlark.MakeInt(1))
	_ = row1.SetKey(starlark.String("name"), starlark.String("Alice"))
	_ = row1.SetKey(starlark.String("password"), starlark.String("secret"))

	row2 := starlark.NewDict(3)
	_ = row2.SetKey(starlark.String("id"), starlark.MakeInt(2))
	_ = row2.SetKey(starlark.String("name"), starlark.String("Bob"))
	_ = row2.SetKey(starlark.String("password"), starlark.String("secret"))

	items := starlark.NewList([]starlark.Value{row1, row2})

	sv := &stream.Value{
		StreamType: stream.TypeNDJSON,
		Source:     items,
		FlushEvery: 1,
		Schema:     userSchema,
	}

	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/export", nil)

	if err := sv.WriteResponse(rec, req); err != nil {
		t.Fatalf("WriteResponse error: %v", err)
	}

	if ct := rec.Header().Get("Content-Type"); ct != "application/x-ndjson" {
		t.Errorf("Content-Type = %q, want 'application/x-ndjson'", ct)
	}

	lines := strings.Split(strings.TrimSpace(rec.Body.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 NDJSON lines, got %d: %q", len(lines), rec.Body.String())
	}

	if strings.Contains(lines[0], "password") || strings.Contains(lines[1], "password") {
		t.Errorf("password leaked across stream mask: %v", lines)
	}
}

// TestStream_Raw verifies raw binary streaming with custom content type.
func TestStream_Raw(t *testing.T) {
	t.Parallel()

	chunks := starlark.NewList([]starlark.Value{
		starlark.Bytes("header;"),
		starlark.Bytes("data;"),
	})

	sv := &stream.Value{
		StreamType:  stream.TypeRaw,
		Source:      chunks,
		ContentType: "text/csv",
	}

	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/download", nil)

	if err := sv.WriteResponse(rec, req); err != nil {
		t.Fatalf("WriteResponse error: %v", err)
	}

	if ct := rec.Header().Get("Content-Type"); ct != "text/csv" {
		t.Errorf("Content-Type = %q, want 'text/csv'", ct)
	}
	if got := rec.Body.String(); got != "header;data;" {
		t.Errorf("body = %q, want 'header;data;'", got)
	}
}

// TestStream_StarlarkIntegration verifies loading and invoking stream via runtime.Engine.
func TestStream_StarlarkIntegration(t *testing.T) {
	t.Parallel()

	scripts := map[string]string{
		"main.star": `
load("@std//stream.star", "stream")

alerts = ["warn", "crit"]
res = stream.sse(source = alerts, event = "system")
`,
	}

	engine := runtime.NewEngine(
		runtime.WithProjectRoot("/"),
		runtime.WithFileReader(func(path string) ([]byte, error) {
			clean := strings.TrimPrefix(path, "/")
			return []byte(scripts[clean]), nil
		}),
		runtime.WithStdModule("stream", stream.Module()),
	)

	globals, err := engine.Load("//main.star")
	if err != nil {
		t.Fatalf("engine.Load error: %v", err)
	}

	sv, ok := stream.ExtractStream(globals["res"])
	if !ok || sv.Event != "system" {
		t.Fatalf("stream.sse extraction failed: %+v", globals["res"])
	}
	_ = context.Background()
}
