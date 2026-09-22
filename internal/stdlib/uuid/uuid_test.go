package uuid_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"go.starlark.net/starlark"
	"go.starlark.net/starlarkstruct"

	"github.com/ju4n97/stargo/internal/runtime"
	"github.com/ju4n97/stargo/internal/stdlib/uuid"
)

// TestUUID_V4 verifies version-4 format, length, and generation uniqueness.
func TestUUID_V4(t *testing.T) {
	t.Parallel()

	mod := uuid.Module()
	thread := &starlark.Thread{Name: "test-thread"}
	uuidStruct := mod["uuid"].(*starlarkstruct.Struct)
	v4Fn, _ := uuidStruct.Attr("v4")

	res1, err := v4Fn.(starlark.Callable).CallInternal(thread, nil, nil)
	if err != nil {
		t.Fatalf("v4() unexpected error: %v", err)
	}
	res2, err := v4Fn.(starlark.Callable).CallInternal(thread, nil, nil)
	if err != nil {
		t.Fatalf("v4() unexpected error: %v", err)
	}

	id1 := res1.(starlark.String).GoString()
	id2 := res2.(starlark.String).GoString()

	if id1 == id2 {
		t.Errorf("expected unique IDs, got duplicate %s", id1)
	}
	if len(id1) != 36 || id1[14] != '4' {
		t.Errorf("expected RFC 9562 UUIDv4, got %s", id1)
	}
}

// TestUUID_V7 verifies millisecond time-ordering and version-7 format.
func TestUUID_V7(t *testing.T) {
	t.Parallel()

	mod := uuid.Module()
	thread := &starlark.Thread{Name: "test-thread"}
	uuidStruct := mod["uuid"].(*starlarkstruct.Struct)
	v7Fn, _ := uuidStruct.Attr("v7")

	res1, err := v7Fn.(starlark.Callable).CallInternal(thread, nil, nil)
	if err != nil {
		t.Fatalf("v7() unexpected error: %v", err)
	}

	time.Sleep(2 * time.Millisecond)

	res2, err := v7Fn.(starlark.Callable).CallInternal(thread, nil, nil)
	if err != nil {
		t.Fatalf("v7() unexpected error: %v", err)
	}

	id1 := res1.(starlark.String).GoString()
	id2 := res2.(starlark.String).GoString()

	if strings.Compare(id1, id2) >= 0 {
		t.Errorf("expected time-ordered id1 < id2: id1=%s, id2=%s", id1, id2)
	}
	if len(id1) != 36 || id1[14] != '7' {
		t.Errorf("expected RFC 9562 UUIDv7, got %s", id1)
	}
}

// TestUUID_IsValid verifies validation table across valid and invalid candidates.
func TestUUID_IsValid(t *testing.T) {
	t.Run("verify edge-cases", func(t *testing.T) {
		t.Parallel()

		mod := uuid.Module()
		thread := &starlark.Thread{Name: "test-thread"}
		uuidStruct := mod["uuid"].(*starlarkstruct.Struct)
		isValidFn, _ := uuidStruct.Attr("is_valid")

		tests := []struct {
			candidate string
			want      bool
		}{
			{"0191eb5a-7360-7a09-9fd8-fa76b2512f6b", true},
			{"00000000-0000-0000-0000-000000000000", true},
			{"not-a-uuid", false},
			{"0191eb5a73607a099fd8fa76b2512f6b", false},
			{"", false},
		}

		for _, tc := range tests {
			t.Run(tc.candidate, func(t *testing.T) {
				t.Parallel()

				res, err := isValidFn.(starlark.Callable).CallInternal(thread, starlark.Tuple{starlark.String(tc.candidate)}, nil)
				if err != nil {
					t.Fatalf("is_valid(%q) error: %v", tc.candidate, err)
				}
				if got := bool(res.(starlark.Bool)); got != tc.want {
					t.Errorf("is_valid(%q) = %v, want %v", tc.candidate, got, tc.want)
				}
			})
		}
	})

	t.Run("verify case-insensitive", func(t *testing.T) {
		t.Parallel()

		mod := uuid.Module()
		uuidStruct := mod["uuid"].(*starlarkstruct.Struct)
		isValidFn, _ := uuidStruct.Attr("is_valid")
		thread := &starlark.Thread{Name: "test"}

		tests := []struct {
			candidate string
			wantValid bool
		}{
			{"550e8400-e29b-41d4-a716-446655440000", true}, // standard lowercase
			{"550E8400-E29B-41D4-A716-446655440000", true}, // uppercase
			{"0191eb5a-7360-7a09-9fd8-fa76b2512f6b", true}, // v7
			{"not-a-uuid", false},
			{"", false},
		}

		for _, tc := range tests {
			res, err := isValidFn.(starlark.Callable).CallInternal(
				thread,
				starlark.Tuple{starlark.String(tc.candidate)},
				nil,
			)
			if err != nil {
				t.Fatalf("unexpected error validating %q: %v", tc.candidate, err)
			}

			if got := bool(res.(starlark.Bool)); got != tc.wantValid {
				t.Errorf("is_valid(%q) = %v, want %v", tc.candidate, got, tc.wantValid)
			}
		}
	})
}

// TestUUID_StarlarkIntegration verifies script loading through the runtime Engine matching docs.
func TestUUID_StarlarkIntegration(t *testing.T) {
	t.Parallel()

	scripts := map[string]string{
		"main.star": `
load("@std//uuid.star", "uuid")

order_id = uuid.v7()
valid = uuid.is_valid(order_id)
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
		runtime.WithStdModule("uuid", uuid.Module()),
	)

	globals, err := engine.Load("//main.star")
	if err != nil {
		t.Fatalf("engine.Load() unexpected error: %v", err)
	}

	orderID, ok := globals["order_id"].(starlark.String)
	if !ok || len(orderID.GoString()) != 36 {
		t.Errorf("expected valid 36-char order_id, got %v", globals["order_id"])
	}

	valid, ok := globals["valid"].(starlark.Bool)
	if !ok || !bool(valid) {
		t.Errorf("expected valid to be true, got %v", globals["valid"])
	}
}
