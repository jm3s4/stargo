package env

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"go.starlark.net/starlark"
)

// Value implements a first-class Starlark mapping for environment variables.
type Value struct{}

// NewEnvValue constructs an EnvValue instance.
func NewEnvValue() *Value {
	return &Value{}
}

// String implements [Starlark.Value].
func (e *Value) String() string {
	return "<env>"
}

// Type implements [Starlark.Value].
func (e *Value) Type() string {
	return "env"
}

// Freeze implements [Starlark.Value].
func (e *Value) Freeze() {
}

// Truth implements [Starlark.Value].
func (e *Value) Truth() starlark.Bool {
	return starlark.True
}

// Hash implements [Starlark.Value].
func (e *Value) Hash() (uint32, error) {
	return 0, errors.New("unhashable type: env")
}

// Iterate implements [starlark.Iterable] to support the 'in' operator and iteration in Starlark.
func (e *Value) Iterate() starlark.Iterator {
	environ := os.Environ()
	keys := make([]starlark.Value, 0, len(environ))
	for _, item := range environ {
		if k, _, ok := strings.Cut(item, "="); ok {
			keys = append(keys, starlark.String(k))
		}
	}
	return starlark.NewList(keys).Iterate()
}

// Get retrieves an environment variable via dictionary indexing (env["VAR"]).
// If the variable is unset, it returns found=false, causing Starlark to raise a KeyError.
func (e *Value) Get(key starlark.Value) (starlark.Value, bool, error) {
	s, ok := key.(starlark.String)
	if !ok {
		return nil, false, fmt.Errorf("env key must be string, got %s", key.Type())
	}

	val, exists := os.LookupEnv(s.GoString())
	if !exists {
		return nil, false, nil
	}
	return starlark.String(val), true, nil
}

// Attr resolves method names on the env object.
func (e *Value) Attr(name string) (starlark.Value, error) {
	switch name {
	case "get":
		return starlark.NewBuiltin("env.get", e.builtinGet), nil
	case "int", "get_int":
		return starlark.NewBuiltin("env.int", e.builtinInt), nil
	case "bool", "get_bool":
		return starlark.NewBuiltin("env.bool", e.builtinBool), nil
	case "float":
		return starlark.NewBuiltin("env.float", e.builtinFloat), nil
	case "list":
		return starlark.NewBuiltin("env.list", e.builtinList), nil
	case "dict":
		return starlark.NewBuiltin("env.dict", e.builtinDict), nil
	default:
		return nil, nil
	}
}

// AttrNames returns the list of callable attributes on env.
func (e *Value) AttrNames() []string {
	return []string{"bool", "dict", "float", "get", "get_bool", "get_int", "int", "list"}
}

// builtinGet retrieves an environment variable or returns defaultVal if missing.
func (e *Value) builtinGet(
	thread *starlark.Thread,
	b *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var key string
	defaultVal := starlark.Value(starlark.None)
	if err := starlark.UnpackArgs(b.Name(), args, kwargs, "key", &key, "default?", &defaultVal); err != nil {
		return nil, err
	}

	val, exists := os.LookupEnv(key)
	if !exists {
		return defaultVal, nil
	}
	return starlark.String(val), nil
}

// builtinInt parses an environment variable as an integer.
func (e *Value) builtinInt(
	thread *starlark.Thread,
	b *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var key string
	var defVal starlark.Value
	if err := starlark.UnpackArgs(b.Name(), args, kwargs, "key", &key, "default?", &defVal); err != nil {
		return nil, err
	}

	val, exists := os.LookupEnv(key)
	if !exists {
		if defVal != nil {
			return defVal, nil
		}
		return nil, fmt.Errorf("env.%s: environment variable %q not set", b.Name(), key)
	}

	parsed, err := strconv.ParseInt(strings.TrimSpace(val), 10, 64)
	if err != nil {
		return nil, fmt.Errorf("env.%s: cannot parse %s=%q as integer: %w", b.Name(), key, val, err)
	}
	return starlark.MakeInt64(parsed), nil
}

// builtinBool parses an environment variable as a boolean.
func (e *Value) builtinBool(
	thread *starlark.Thread,
	b *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var key string
	var defVal starlark.Value
	if err := starlark.UnpackArgs(b.Name(), args, kwargs, "key", &key, "default?", &defVal); err != nil {
		return nil, err
	}

	val, exists := os.LookupEnv(key)
	if !exists {
		if defVal != nil {
			return defVal, nil
		}
		return nil, fmt.Errorf("env.%s: environment variable %q not set", b.Name(), key)
	}

	switch strings.ToLower(strings.TrimSpace(val)) {
	case "true", "1", "t", "yes", "on":
		return starlark.Bool(true), nil
	case "false", "0", "f", "no", "off":
		return starlark.Bool(false), nil
	default:
		return nil, fmt.Errorf("env.%s: cannot parse %s=%q as boolean", b.Name(), key, val)
	}
}

// builtinFloat parses an environment variable as a floating-point number.
func (e *Value) builtinFloat(
	thread *starlark.Thread,
	b *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var key string
	var defVal starlark.Value
	if err := starlark.UnpackArgs(b.Name(), args, kwargs, "key", &key, "default?", &defVal); err != nil {
		return nil, err
	}

	val, exists := os.LookupEnv(key)
	if !exists {
		if defVal != nil {
			return defVal, nil
		}
		return nil, fmt.Errorf("env.float: environment variable %q not set", key)
	}

	parsed, err := strconv.ParseFloat(strings.TrimSpace(val), 64)
	if err != nil {
		return nil, fmt.Errorf("env.float: cannot parse %s=%q as float: %w", key, val, err)
	}
	return starlark.Float(parsed), nil
}

// builtinList parses an environment variable as a list of strings by delimiter.
func (e *Value) builtinList(
	thread *starlark.Thread,
	b *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var key string
	var defVal starlark.Value
	sep := ","
	if err := starlark.UnpackArgs(b.Name(), args, kwargs, "key", &key, "default?", &defVal, "sep?", &sep); err != nil {
		return nil, err
	}

	val, exists := os.LookupEnv(key)
	if !exists {
		if defVal != nil {
			return defVal, nil
		}
		return starlark.NewList(nil), nil
	}

	parts := strings.Split(val, sep)
	var elems []starlark.Value
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" {
			elems = append(elems, starlark.String(trimmed))
		}
	}
	return starlark.NewList(elems), nil
}

// builtinDict returns a dictionary snapshot of all current process environment variables.
func (e *Value) builtinDict(
	thread *starlark.Thread,
	b *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	if err := starlark.UnpackArgs(b.Name(), args, kwargs); err != nil {
		return nil, err
	}

	environ := os.Environ()
	dict := starlark.NewDict(len(environ))
	for _, item := range environ {
		k, v, ok := strings.Cut(item, "=")
		if ok {
			_ = dict.SetKey(starlark.String(k), starlark.String(v))
		}
	}
	return dict, nil
}

// Module exports the Starlark environment for @std//env.star.
func Module() starlark.StringDict {
	return starlark.StringDict{
		"env": NewEnvValue(),
	}
}
