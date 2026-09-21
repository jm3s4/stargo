package runtime

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"time"

	"go.starlark.net/starlark"
)

// ToStarlarkValue converts native Go primitives into Starlark runtime values.
func ToStarlarkValue(val any) (starlark.Value, error) {
	if val == nil {
		return starlark.None, nil
	}

	switch v := val.(type) {
	case starlark.Value:
		return v, nil

	case bool:
		return starlark.Bool(v), nil

	case string:
		return starlark.String(v), nil

	case int:
		return starlark.MakeInt(v), nil

	case int8:
		return starlark.MakeInt(int(v)), nil

	case int16:
		return starlark.MakeInt(int(v)), nil

	case int32:
		return starlark.MakeInt64(int64(v)), nil

	case int64:
		return starlark.MakeInt64(v), nil

	case uint:
		return starlark.MakeUint(v), nil

	case uint8:
		return starlark.MakeUint(uint(v)), nil

	case uint16:
		return starlark.MakeUint(uint(v)), nil

	case uint32:
		return starlark.MakeUint64(uint64(v)), nil

	case uint64:
		return starlark.MakeUint64(v), nil

	case float32:
		return ToStarlarkValue(float64(v))

	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return nil, errors.New("cannot convert NaN or Infinity to Starlark float")
		}
		return starlark.Float(v), nil

	case json.Number:
		if i64, err := v.Int64(); err == nil {
			return starlark.MakeInt64(i64), nil
		}
		f64, err := v.Float64()
		if err != nil {
			return nil, fmt.Errorf("cannot parse json.Number %q: %w", v.String(), err)
		}
		if math.IsNaN(f64) || math.IsInf(f64, 0) {
			return nil, errors.New("cannot convert NaN or Infinity to Starlark float")
		}
		return starlark.Float(f64), nil

	case time.Time:
		return starlark.String(v.Format(time.RFC3339Nano)), nil

	case time.Duration:
		return starlark.String(v.String()), nil

	case []byte:
		return starlark.Bytes(string(v)), nil

	case []any:
		elems := make([]starlark.Value, len(v))
		for i, item := range v {
			starVal, err := ToStarlarkValue(item)
			if err != nil {
				return nil, fmt.Errorf("index [%d]: %w", i, err)
			}
			elems[i] = starVal
		}
		return starlark.NewList(elems), nil

	case []string:
		elems := make([]starlark.Value, len(v))
		for i, item := range v {
			elems[i] = starlark.String(item)
		}
		return starlark.NewList(elems), nil

	case map[string]any:
		dict := starlark.NewDict(len(v))
		for k, item := range v {
			starVal, err := ToStarlarkValue(item)
			if err != nil {
				return nil, fmt.Errorf("key %q: %w", k, err)
			}
			if err := dict.SetKey(starlark.String(k), starVal); err != nil {
				return nil, fmt.Errorf("set key %q: %w", k, err)
			}
		}
		return dict, nil

	case map[string]string:
		dict := starlark.NewDict(len(v))
		for k, item := range v {
			if err := dict.SetKey(starlark.String(k), starlark.String(item)); err != nil {
				return nil, fmt.Errorf("set key %q: %w", k, err)
			}
		}
		return dict, nil

	default:
		return nil, fmt.Errorf("unsupported type for Starlark conversion: %T", val)
	}
}

// ToGoValue converts Starlark runtime values into native Go types.
func ToGoValue(val starlark.Value) (any, error) {
	if val == nil || val == starlark.None {
		return nil, nil
	}

	switch v := val.(type) {
	case starlark.Bool:
		return bool(v), nil

	case starlark.String:
		return v.GoString(), nil

	case starlark.Bytes:
		return []byte(v), nil

	case starlark.Int:
		if i64, ok := v.Int64(); ok {
			return i64, nil
		}
		if u64, ok := v.Uint64(); ok {
			return u64, nil
		}
		return v.BigInt(), nil

	case starlark.Float:
		return float64(v), nil

	case *starlark.List:
		count := v.Len()
		out := make([]any, count)
		for i := 0; i < count; i++ {
			goElem, err := ToGoValue(v.Index(i))
			if err != nil {
				return nil, fmt.Errorf("index [%d]: %w", i, err)
			}
			out[i] = goElem
		}
		return out, nil

	case starlark.Tuple:
		count := v.Len()
		out := make([]any, count)
		for i := 0; i < count; i++ {
			goElem, err := ToGoValue(v.Index(i))
			if err != nil {
				return nil, fmt.Errorf("index [%d]: %w", i, err)
			}
			out[i] = goElem
		}
		return out, nil

	case *starlark.Dict:
		out := make(map[string]any, v.Len())
		for _, item := range v.Items() {
			key, ok := item.Index(0).(starlark.String)
			if !ok {
				return nil, fmt.Errorf("dictionary key must be string, got %s", item.Index(0).Type())
			}
			goVal, err := ToGoValue(item.Index(1))
			if err != nil {
				return nil, fmt.Errorf("key %q: %w", key.GoString(), err)
			}
			out[key.GoString()] = goVal
		}
		return out, nil

	case *starlark.Set:
		out := make([]any, 0, v.Len())
		iter := v.Iterate()
		defer iter.Done()
		var elem starlark.Value
		for iter.Next(&elem) {
			goElem, err := ToGoValue(elem)
			if err != nil {
				return nil, err
			}
			out = append(out, goElem)
		}
		return out, nil

	default:
		return nil, fmt.Errorf("cannot convert Starlark type %s to Go value", v.Type())
	}
}
