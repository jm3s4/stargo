package random_test

import (
	"fmt"
	"strings"
	"testing"

	"go.starlark.net/starlark"
	"go.starlark.net/starlarkstruct"

	"github.com/ju4n97/stargo/internal/runtime"
	"github.com/ju4n97/stargo/internal/stdlib/random"
)

// TestRandom_Int verifies inclusive bounds generation and boundary rejection.
func TestRandom_Int(t *testing.T) {
	t.Parallel()

	mod := random.Module()
	thread := &starlark.Thread{Name: "test-random"}
	randomStruct := mod["random"].(*starlarkstruct.Struct)
	intFn, _ := randomStruct.Attr("int")

	t.Run("generates within range", func(t *testing.T) {
		t.Parallel()

		args := starlark.Tuple{starlark.MakeInt(5), starlark.MakeInt(10)}
		for range 50 {
			res, err := intFn.(starlark.Callable).CallInternal(thread, args, nil)
			if err != nil {
				t.Fatalf("random.int error: %v", err)
			}
			val, _ := res.(starlark.Int).Int64()
			if val < 5 || val > 10 {
				t.Errorf("val = %d, want between 5 and 10", val)
			}
		}
	})

	t.Run("rejects min greater than max", func(t *testing.T) {
		t.Parallel()

		args := starlark.Tuple{starlark.MakeInt(10), starlark.MakeInt(5)}
		_, err := intFn.(starlark.Callable).CallInternal(thread, args, nil)
		if err == nil {
			t.Fatal("expected error when min > max, got nil")
		}
	})
}

// TestRandom_Float verifies generation within the half-open interval [0.0, 1.0).
func TestRandom_Float(t *testing.T) {
	t.Parallel()

	mod := random.Module()
	thread := &starlark.Thread{Name: "test-random"}
	randomStruct := mod["random"].(*starlarkstruct.Struct)
	floatFn, _ := randomStruct.Attr("float")

	for range 50 {
		res, err := floatFn.(starlark.Callable).CallInternal(thread, nil, nil)
		if err != nil {
			t.Fatalf("random.float error: %v", err)
		}
		val := float64(res.(starlark.Float))
		if val < 0.0 || val >= 1.0 {
			t.Errorf("val = %f, want 0.0 <= val < 1.0", val)
		}
	}
}

// TestRandom_Choice verifies item selection and empty sequence rejection.
func TestRandom_Choice(t *testing.T) {
	t.Parallel()

	mod := random.Module()
	thread := &starlark.Thread{Name: "test-random"}
	randomStruct := mod["random"].(*starlarkstruct.Struct)
	choiceFn, _ := randomStruct.Attr("choice")

	t.Run("selects from list", func(t *testing.T) {
		t.Parallel()

		items := starlark.NewList([]starlark.Value{starlark.String("a"), starlark.String("b")})
		res, err := choiceFn.(starlark.Callable).CallInternal(thread, starlark.Tuple{items}, nil)
		if err != nil {
			t.Fatalf("random.choice error: %v", err)
		}
		str := res.(starlark.String).GoString()
		if str != "a" && str != "b" {
			t.Errorf("choice = %q, want 'a' or 'b'", str)
		}
	})

	t.Run("rejects empty list", func(t *testing.T) {
		t.Parallel()

		empty := starlark.NewList(nil)
		_, err := choiceFn.(starlark.Callable).CallInternal(thread, starlark.Tuple{empty}, nil)
		if err == nil {
			t.Fatal("expected error choosing from empty list, got nil")
		}
	})
}

// TestRandom_Shuffle verifies list permutation without in-place mutation.
func TestRandom_Shuffle(t *testing.T) {
	t.Parallel()

	mod := random.Module()
	thread := &starlark.Thread{Name: "test-random"}
	randomStruct := mod["random"].(*starlarkstruct.Struct)
	shuffleFn, _ := randomStruct.Attr("shuffle")

	original := starlark.NewList([]starlark.Value{
		starlark.MakeInt(1),
		starlark.MakeInt(2),
		starlark.MakeInt(3),
		starlark.MakeInt(4),
	})

	res, err := shuffleFn.(starlark.Callable).CallInternal(thread, starlark.Tuple{original}, nil)
	if err != nil {
		t.Fatalf("random.shuffle error: %v", err)
	}

	shuffled, ok := res.(*starlark.List)
	if !ok || shuffled.Len() != 4 {
		t.Fatalf("expected list of length 4, got %v", res)
	}

	// Verify original list was not modified in-place
	firstVal, _ := original.Index(0).(starlark.Int).Int64()
	if firstVal != 1 {
		t.Errorf("original list mutated in-place: %v", original)
	}
}

// TestRandom_StarlarkIntegration verifies loading and invoking random via Engine.Load matching documentation.
func TestRandom_StarlarkIntegration(t *testing.T) {
	t.Parallel()

	scripts := map[string]string{
		"main.star": `
load("@std//random.star", "random")

die = random.int(1, 6)
flt = random.float()
choice = random.choice(["node-a", "node-b"])
shuffled = random.shuffle([1, 2, 3])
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
		runtime.WithStdModule("random", random.Module()),
	)

	globals, err := engine.Load("//main.star")
	if err != nil {
		t.Fatalf("engine.Load() unexpected error: %v", err)
	}

	dieVal, _ := globals["die"].(starlark.Int).Int64()
	if dieVal < 1 || dieVal > 6 {
		t.Errorf("die = %d, want between 1 and 6", dieVal)
	}
}
