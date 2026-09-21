package runtime_test

import (
	"math"
	"math/big"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"go.starlark.net/starlark"

	"github.com/ju4n97/stargo/internal/runtime"
)

// TestToStarlarkValue verifies Go-to-Starlark conversions in the exact declaration order of the switch statement.
func TestToStarlarkValue(t *testing.T) {
	t.Parallel()

	refTime := time.Date(2026, 9, 19, 12, 0, 0, 123456789, time.UTC)
	refDuration := 15*time.Minute + 30*time.Second

	tests := []struct {
		name     string
		input    any
		want     starlark.Value
		wantType string
	}{
		// 1. nil
		{"1_nil", nil, starlark.None, "NoneType"},
		// 2. starlark.Value passthrough
		{"2_starlark_value", starlark.String("already_star"), starlark.String("already_star"), "string"},
		// 3. bool
		{"3_bool_true", true, starlark.Bool(true), "bool"},
		{"3_bool_false", false, starlark.Bool(false), "bool"},
		// 4. string
		{"4_string", "stargo", starlark.String("stargo"), "string"},
		// 5. int
		{"5_int", int(42), starlark.MakeInt(42), "int"},
		// 6. int8
		{"6_int8", int8(8), starlark.MakeInt(8), "int"},
		// 7. int16
		{"7_int16", int16(16), starlark.MakeInt(16), "int"},
		// 8. int32
		{"8_int32", int32(32), starlark.MakeInt64(32), "int"},
		// 9. int64
		{"9_int64", int64(64), starlark.MakeInt64(64), "int"},
		// 10. uint
		{"10_uint", uint(100), starlark.MakeUint(100), "int"},
		// 11. uint8
		{"11_uint8", uint8(80), starlark.MakeUint(80), "int"},
		// 12. uint16
		{"12_uint16", uint16(160), starlark.MakeUint(160), "int"},
		// 13. uint32
		{"13_uint32", uint32(320), starlark.MakeUint64(320), "int"},
		// 14. uint64
		{"14_uint64", uint64(640), starlark.MakeUint64(640), "int"},
		// 15. float32
		{"15_float32", float32(3.14), starlark.Float(float64(float32(3.14))), "float"},
		// 16. float64
		{"16_float64", float64(2.71828), starlark.Float(2.71828), "float"},
		// 17. time.Time
		{"17_time", refTime, starlark.String("2026-09-19T12:00:00.123456789Z"), "string"},
		// 18. time.Duration
		{"18_duration", refDuration, starlark.String("15m30s"), "string"},
		// 19. []byte
		{"19_bytes", []byte("payload"), starlark.Bytes("payload"), "bytes"},
		// 20. []any
		{
			"20_slice_any",
			[]any{"a", 1, true},
			starlark.NewList([]starlark.Value{starlark.String("a"), starlark.MakeInt(1), starlark.Bool(true)}),
			"list",
		},
		// 21. []string
		{
			"21_slice_string",
			[]string{"x", "y"},
			starlark.NewList([]starlark.Value{starlark.String("x"), starlark.String("y")}),
			"list",
		},
		// 22. map[string]any
		{
			"22_map_string_any",
			map[string]any{"key": 10},
			dictOf("key", starlark.MakeInt(10)),
			"dict",
		},
		// 23. map[string]string
		{
			"23_map_string_string",
			map[string]string{"env": "prod"},
			dictOf("env", starlark.String("prod")),
			"dict",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := runtime.ToStarlarkValue(tc.input)
			if err != nil {
				t.Fatalf("ToStarlarkValue(%v) unexpected error: %v", tc.input, err)
			}

			if got.Type() != tc.wantType {
				t.Errorf("Type() = %q, want %q", got.Type(), tc.wantType)
			}

			equal, err := starlark.Equal(got, tc.want)
			if err != nil {
				t.Fatalf("starlark.Equal error: %v", err)
			}
			if !equal {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

// TestToStarlarkValue_Errors verifies rejection of non-finite floats, nested conversion failures, and unsupported types.
func TestToStarlarkValue_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   any
		wantErr string
	}{
		{"float64_nan", math.NaN(), "cannot convert NaN or Infinity"},
		{"float64_pos_inf", math.Inf(1), "cannot convert NaN or Infinity"},
		{"float64_neg_inf", math.Inf(-1), "cannot convert NaN or Infinity"},
		{"float32_nan", float32(math.NaN()), "cannot convert NaN or Infinity"},
		{"nested_slice_error", []any{make(chan int)}, "unsupported type for Starlark conversion: chan int"},
		{"nested_map_error", map[string]any{"bad": make(chan int)}, "unsupported type for Starlark conversion: chan int"},
		{"unsupported_channel", make(chan struct{}), "unsupported type for Starlark conversion"},
		{"unsupported_struct", struct{ ID int }{ID: 1}, "unsupported type for Starlark conversion"},
		{"unsupported_func", func() {}, "unsupported type for Starlark conversion"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := runtime.ToStarlarkValue(tc.input)
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tc.wantErr)
			}
			if !contains(err.Error(), tc.wantErr) {
				t.Errorf("error = %q, want substring %q", err.Error(), tc.wantErr)
			}
		})
	}
}

// TestToGoValue verifies Starlark-to-Go conversions in the exact declaration order of the switch statement.
func TestToGoValue(t *testing.T) {
	t.Parallel()

	bigVal, _ := new(big.Int).SetString("1000000000000000000000000000000", 10)
	bigInt := starlark.MakeBigInt(bigVal)

	tests := []struct {
		name  string
		input starlark.Value
		want  any
	}{
		// 1. nil
		{"1_nil", nil, nil},
		// 2. None
		{"2_none", starlark.None, nil},
		// 3. Bool
		{"3_bool_true", starlark.Bool(true), true},
		{"3_bool_false", starlark.Bool(false), false},
		// 4. String
		{"4_string", starlark.String("stargo"), "stargo"},
		// 5. Bytes
		{"5_bytes", starlark.Bytes("binary"), []byte("binary")},
		// 6. Int (signed int64 range)
		{"6_int_signed", starlark.MakeInt64(12345), int64(12345)},
		// 7. Int (unsigned uint64 range > MaxInt64)
		{"7_int_unsigned", starlark.MakeUint64(math.MaxInt64 + 100), uint64(math.MaxInt64 + 100)},
		// 8. Int (big.Int range > MaxUint64)
		{"8_int_big", bigInt, bigVal},
		// 9. Float
		{"9_float", starlark.Float(3.14159), float64(3.14159)},
		// 10. List
		{
			"10_list",
			starlark.NewList([]starlark.Value{starlark.String("a"), starlark.MakeInt(1)}),
			[]any{"a", int64(1)},
		},
		// 11. Tuple
		{
			"11_tuple",
			starlark.Tuple{starlark.String("status"), starlark.MakeInt(200)},
			[]any{"status", int64(200)},
		},
		// 12. Dict
		{
			"12_dict",
			dictOf("id", starlark.MakeInt(10), "name", starlark.String("Alice")),
			map[string]any{"id": int64(10), "name": "Alice"},
		},
		// 13. Set
		{
			"13_set",
			setOf(starlark.String("unique_entry")),
			[]any{"unique_entry"},
		},
	}

	cmpOpts := cmp.Comparer(func(x, y *big.Int) bool {
		if x == nil && y == nil {
			return true
		}
		if x == nil || y == nil {
			return false
		}
		return x.Cmp(y) == 0
	})

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := runtime.ToGoValue(tc.input)
			if err != nil {
				t.Fatalf("ToGoValue(%v) unexpected error: %v", tc.input, err)
			}

			if diff := cmp.Diff(tc.want, got, cmpOpts); diff != "" {
				t.Errorf("ToGoValue() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

// TestToGoValue_Errors verifies rejection of non-string dictionary keys, unconvertible elements, and unsupported types.
func TestToGoValue_Errors(t *testing.T) {
	t.Parallel()

	unconvertible := starlark.NewBuiltin(
		"bad_fn",
		func(_ *starlark.Thread, _ *starlark.Builtin, _ starlark.Tuple, _ []starlark.Tuple) (starlark.Value, error) {
			return starlark.None, nil
		},
	)

	// Dict with non-string key (int key)
	badKeyDict := starlark.NewDict(1)
	_ = badKeyDict.SetKey(starlark.MakeInt(10), starlark.String("val"))

	// Dict with unconvertible value
	badValDict := starlark.NewDict(1)
	_ = badValDict.SetKey(starlark.String("fn"), unconvertible)

	tests := []struct {
		name    string
		input   starlark.Value
		wantErr string
	}{
		{
			"list_with_unconvertible_element",
			starlark.NewList([]starlark.Value{unconvertible}),
			"cannot convert Starlark type builtin_function_or_method",
		},
		{"tuple_with_unconvertible_element", starlark.Tuple{unconvertible}, "cannot convert Starlark type builtin_function_or_method"},
		{"dict_with_non_string_key", badKeyDict, "dictionary key must be string, got int"},
		{"dict_with_unconvertible_value", badValDict, "cannot convert Starlark type builtin_function_or_method"},
		{"unsupported_builtin_type", unconvertible, "cannot convert Starlark type builtin_function_or_method"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := runtime.ToGoValue(tc.input)
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tc.wantErr)
			}
			if !contains(err.Error(), tc.wantErr) {
				t.Errorf("error = %q, want substring %q", err.Error(), tc.wantErr)
			}
		})
	}
}

// TestValue_RoundTrip verifies symmetric Go -> Starlark -> Go conversions on composite payloads.
func TestValue_RoundTrip(t *testing.T) {
	t.Parallel()

	original := map[string]any{
		"id":       int64(42),
		"title":    "RoundTrip Test",
		"price":    19.99,
		"in_stock": true,
		"tags":     []any{"books", "sale"},
		"metadata": map[string]any{
			"warehouse": "central",
			"tier":      int64(1),
		},
	}

	starVal, err := runtime.ToStarlarkValue(original)
	if err != nil {
		t.Fatalf("ToStarlarkValue() failed: %v", err)
	}

	reconstructed, err := runtime.ToGoValue(starVal)
	if err != nil {
		t.Fatalf("ToGoValue() failed: %v", err)
	}

	if diff := cmp.Diff(original, reconstructed); diff != "" {
		t.Errorf("RoundTrip mismatch (-want +got):\n%s", diff)
	}
}

// dictOf constructs a Starlark dictionary from alternating keys and values.
func dictOf(pairs ...any) *starlark.Dict {
	d := starlark.NewDict(len(pairs) / 2)
	for i := 0; i < len(pairs); i += 2 {
		k := pairs[i].(string)
		v := pairs[i+1].(starlark.Value)
		_ = d.SetKey(starlark.String(k), v)
	}
	return d
}

// setOf constructs a Starlark set from a list of elements.
func setOf(elems ...starlark.Value) *starlark.Set {
	s := starlark.NewSet(len(elems))
	for _, elem := range elems {
		_ = s.Insert(elem)
	}
	return s
}

// contains reports whether a string contains a substring.
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || (len(substr) > 0 && searchSubstr(s, substr)))
}

// searchSubstr reports whether a string contains a substring.
func searchSubstr(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
