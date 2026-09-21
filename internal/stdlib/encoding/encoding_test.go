package encoding_test

import (
	"fmt"
	"strings"
	"testing"

	"go.starlark.net/starlark"
	"go.starlark.net/starlarkstruct"

	"github.com/ju4n97/stargo/internal/runtime"
	"github.com/ju4n97/stargo/internal/stdlib/encoding"
)

// TestEncoding_Base64RoundTrip verifies standard Base64 encoding and decoding.
func TestEncoding_Base64RoundTrip(t *testing.T) {
	t.Parallel()

	mod := encoding.Module()
	thread := &starlark.Thread{Name: "test-thread"}
	encStruct := mod["encoding"].(*starlarkstruct.Struct)
	encFn, _ := encStruct.Attr("base64_encode")
	decFn, _ := encStruct.Attr("base64_decode")

	input := "Hello, StarGo!"
	encRes, err := encFn.(starlark.Callable).CallInternal(thread, starlark.Tuple{starlark.String(input)}, nil)
	if err != nil {
		t.Fatalf("base64_encode() error: %v", err)
	}

	b64 := encRes.(starlark.String).GoString()
	decRes, err := decFn.(starlark.Callable).CallInternal(thread, starlark.Tuple{starlark.String(b64)}, nil)
	if err != nil {
		t.Fatalf("base64_decode() error: %v", err)
	}

	if got := string(decRes.(starlark.Bytes)); got != input {
		t.Errorf("decoded = %q, want %q", got, input)
	}
}

// TestEncoding_Base64URL verifies unpadded URL-safe Base64 conversion.
func TestEncoding_Base64URL(t *testing.T) {
	t.Parallel()

	mod := encoding.Module()
	thread := &starlark.Thread{Name: "test-thread"}
	encStruct := mod["encoding"].(*starlarkstruct.Struct)
	encFn, _ := encStruct.Attr("base64_url_encode")
	decFn, _ := encStruct.Attr("base64_url_decode")

	input := []byte{0xfb, 0xff, 0xbf} // Standard: "+/+/"; URL-safe unpadded: "-_-_"
	encRes, err := encFn.(starlark.Callable).CallInternal(thread, starlark.Tuple{starlark.Bytes(string(input))}, nil)
	if err != nil {
		t.Fatalf("base64_url_encode() error: %v", err)
	}

	if got := encRes.(starlark.String).GoString(); got != "-_-_" {
		t.Errorf("base64_url_encode = %q, want %q", got, "-_-_")
	}

	decRes, err := decFn.(starlark.Callable).CallInternal(thread, starlark.Tuple{starlark.String("-_-_")}, nil)
	if err != nil {
		t.Fatalf("base64_url_decode() error: %v", err)
	}

	if got := string(decRes.(starlark.Bytes)); got != string(input) {
		t.Errorf("roundtrip failed: got %x, want %x", got, input)
	}
}

// TestEncoding_Hex verifies hex string encoding and decoding.
func TestEncoding_Hex(t *testing.T) {
	t.Parallel()

	mod := encoding.Module()
	thread := &starlark.Thread{Name: "test-thread"}
	encStruct := mod["encoding"].(*starlarkstruct.Struct)
	encFn, _ := encStruct.Attr("hex_encode")
	decFn, _ := encStruct.Attr("hex_decode")

	input := "abc"
	encRes, err := encFn.(starlark.Callable).CallInternal(thread, starlark.Tuple{starlark.String(input)}, nil)
	if err != nil {
		t.Fatalf("hex_encode() error: %v", err)
	}

	if got := encRes.(starlark.String).GoString(); got != "616263" {
		t.Errorf("hex_encode = %q, want '616263'", got)
	}

	decRes, err := decFn.(starlark.Callable).CallInternal(thread, starlark.Tuple{starlark.String("616263")}, nil)
	if err != nil {
		t.Fatalf("hex_decode() error: %v", err)
	}

	if got := string(decRes.(starlark.Bytes)); got != input {
		t.Errorf("hex_decode = %q, want %q", got, input)
	}
}

// TestEncoding_StarlarkIntegration verifies loading and invoking encoding via the runtime Engine.
func TestEncoding_StarlarkIntegration(t *testing.T) {
	t.Parallel()

	scripts := map[string]string{
		"main.star": `
load("@std//encoding.star", "encoding")

b64 = encoding.base64_encode("test")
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
		runtime.WithStdModule("encoding", encoding.Module()),
	)

	globals, err := engine.Load("//main.star")
	if err != nil {
		t.Fatalf("engine.Load() unexpected error: %v", err)
	}

	if b64, _ := globals["b64"].(starlark.String); b64.GoString() != "dGVzdA==" {
		t.Errorf("b64 = %q, want 'dGVzdA=='", b64.GoString())
	}
}
