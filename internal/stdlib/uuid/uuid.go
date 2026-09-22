package uuid

import (
	"strings"
	"uuid"

	"go.starlark.net/starlark"
	"go.starlark.net/starlarkstruct"
)

// Module exports the Starlark environment for @std//uuid.star.
func Module() starlark.StringDict {
	return starlark.StringDict{
		"uuid": starlarkstruct.FromStringDict(starlark.String("uuid"), starlark.StringDict{
			"v4":       starlark.NewBuiltin("uuid.v4", builtinV4),
			"v7":       starlark.NewBuiltin("uuid.v7", builtinV7),
			"is_valid": starlark.NewBuiltin("uuid.is_valid", builtinIsValid),
		}),
	}
}

// builtinV4 generates a cryptographically secure random RFC 9562 UUIDv4 string.
func builtinV4(thread *starlark.Thread, builtin *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	if err := starlark.UnpackArgs(builtin.Name(), args, kwargs); err != nil {
		return nil, err
	}
	return starlark.String(uuid.NewV4().String()), nil
}

// builtinV7 generates a millisecond time-ordered RFC 9562 UUIDv7 string.
func builtinV7(thread *starlark.Thread, builtin *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	if err := starlark.UnpackArgs(builtin.Name(), args, kwargs); err != nil {
		return nil, err
	}
	return starlark.String(uuid.NewV7().String()), nil
}

// builtinIsValid reports whether a candidate string conforms to canonical UUID syntax.
func builtinIsValid(
	thread *starlark.Thread,
	builtin *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var candidate string
	if err := starlark.UnpackArgs(builtin.Name(), args, kwargs, "value", &candidate); err != nil {
		return nil, err
	}

	parsed, err := uuid.Parse(candidate)
	if err != nil {
		return starlark.False, nil //nolint:nilerr // UUID parse errors are represented as False, not propagated
	}

	return starlark.Bool(strings.EqualFold(parsed.String(), candidate)), nil
}
