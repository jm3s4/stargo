package crypto_test

import (
	"fmt"
	"strings"
	"testing"

	"go.starlark.net/starlark"
	"go.starlark.net/starlarkstruct"

	"github.com/ju4n97/stargo/internal/runtime"
	"github.com/ju4n97/stargo/internal/stdlib/crypto"
)

// TestCrypto_SHA256 verifies standard SHA-256 hexadecimal digests.
func TestCrypto_SHA256(t *testing.T) {
	t.Parallel()

	mod := crypto.Module()
	thread := &starlark.Thread{Name: "test-thread"}
	cryptoStruct := mod["crypto"].(*starlarkstruct.Struct)
	fn, _ := cryptoStruct.Attr("sha256")

	res, err := fn.(starlark.Callable).CallInternal(thread, starlark.Tuple{starlark.String("password")}, nil)
	if err != nil {
		t.Fatalf("sha256() error: %v", err)
	}

	want := "5e884898da28047151d0e56f8dc6292773603d0d6aabbdd62a11ef721d1542d8"
	if got := res.(starlark.String).GoString(); got != want {
		t.Errorf("sha256 = %q, want %q", got, want)
	}
}

// TestCrypto_HMACSHA256 verifies RFC 2104 HMAC-SHA256 signature generation.
func TestCrypto_HMACSHA256(t *testing.T) {
	t.Parallel()

	mod := crypto.Module()
	thread := &starlark.Thread{Name: "test-thread"}
	cryptoStruct := mod["crypto"].(*starlarkstruct.Struct)
	fn, _ := cryptoStruct.Attr("hmac_sha256")

	args := starlark.Tuple{starlark.String("secret_key"), starlark.String("message_payload")}
	res, err := fn.(starlark.Callable).CallInternal(thread, args, nil)
	if err != nil {
		t.Fatalf("hmac_sha256() error: %v", err)
	}

	want := "13c014478ff9817c723e10a6f40472165a03a63dc4e00371ecf7f35579d2b8e8"
	if got := res.(starlark.String).GoString(); got != want {
		t.Errorf("hmac_sha256 = %q, want %q", got, want)
	}
}

// TestCrypto_TimingSafeEqual verifies constant-time comparison against equality and differences.
func TestCrypto_TimingSafeEqual(t *testing.T) {
	t.Parallel()

	mod := crypto.Module()
	thread := &starlark.Thread{Name: "test-thread"}
	cryptoStruct := mod["crypto"].(*starlarkstruct.Struct)
	fn, _ := cryptoStruct.Attr("timing_safe_equal")

	tests := []struct {
		name string
		a    string
		b    string
		want bool
	}{
		{"equal signatures", "sig_hash_abc", "sig_hash_abc", true},
		{"different characters", "sig_hash_abc", "sig_hash_xyz", false},
		{"different lengths", "short", "longer_sig", false},
		{"empty strings", "", "", true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			args := starlark.Tuple{starlark.String(tc.a), starlark.String(tc.b)}
			res, err := fn.(starlark.Callable).CallInternal(thread, args, nil)
			if err != nil {
				t.Fatalf("timing_safe_equal error: %v", err)
			}
			if got := bool(res.(starlark.Bool)); got != tc.want {
				t.Errorf("timing_safe_equal(%q, %q) = %v, want %v", tc.a, tc.b, got, tc.want)
			}
		})
	}
}

// TestCrypto_RandomBytes verifies byte generation length and bounds.
func TestCrypto_RandomBytes(t *testing.T) {
	t.Parallel()

	mod := crypto.Module()
	thread := &starlark.Thread{Name: "test-thread"}
	cryptoStruct := mod["crypto"].(*starlarkstruct.Struct)
	fn, _ := cryptoStruct.Attr("random_bytes")

	t.Run("generates requested length", func(t *testing.T) {
		t.Parallel()

		res, err := fn.(starlark.Callable).CallInternal(thread, starlark.Tuple{starlark.MakeInt(32)}, nil)
		if err != nil {
			t.Fatalf("random_bytes(32) error: %v", err)
		}
		if len(string(res.(starlark.Bytes))) != 32 {
			t.Errorf("expected 32 bytes, got %d", len(string(res.(starlark.Bytes))))
		}
	})

	t.Run("rejects negative length", func(t *testing.T) {
		t.Parallel()

		_, err := fn.(starlark.Callable).CallInternal(thread, starlark.Tuple{starlark.MakeInt(-5)}, nil)
		if err == nil {
			t.Fatal("expected error for negative length, got nil")
		}
	})
}

// TestCrypto_StarlarkIntegration verifies loading and invoking crypto via the runtime Engine.
func TestCrypto_StarlarkIntegration(t *testing.T) {
	t.Parallel()

	scripts := map[string]string{
		"main.star": `
load("@std//crypto.star", "crypto")

h = crypto.sha256("hello")
match = crypto.timing_safe_equal(h, h)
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
		runtime.WithStdModule("crypto", crypto.Module()),
	)

	globals, err := engine.Load("//main.star")
	if err != nil {
		t.Fatalf("engine.Load() unexpected error: %v", err)
	}

	match, ok := globals["match"].(starlark.Bool)
	if !ok || !bool(match) {
		t.Errorf("expected match to be True, got %v", globals["match"])
	}
}
