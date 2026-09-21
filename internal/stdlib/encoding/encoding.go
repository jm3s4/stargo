package encoding

import (
	"encoding/base64"
	"encoding/hex"
	"fmt"

	"go.starlark.net/starlark"
	"go.starlark.net/starlarkstruct"
)

// Module exports the strict Starlark environment for @std//encoding.star.
func Module() starlark.StringDict {
	return starlark.StringDict{
		"encoding": starlarkstruct.FromStringDict(starlark.String("encoding"), starlark.StringDict{
			"base64_encode":     starlark.NewBuiltin("encoding.base64_encode", builtinBase64Encode),
			"base64_decode":     starlark.NewBuiltin("encoding.base64_decode", builtinBase64Decode),
			"base64_url_encode": starlark.NewBuiltin("encoding.base64_url_encode", builtinBase64URLEncode),
			"base64_url_decode": starlark.NewBuiltin("encoding.base64_url_decode", builtinBase64URLDecode),
			"hex_encode":        starlark.NewBuiltin("encoding.hex_encode", builtinHexEncode),
			"hex_decode":        starlark.NewBuiltin("encoding.hex_decode", builtinHexDecode),
		}),
	}
}

// builtinBase64Encode converts a string or byte sequence into standard RFC 4648 Base64 text.
func builtinBase64Encode(
	thread *starlark.Thread,
	builtin *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	data, err := extractBytes(builtin.Name(), args, kwargs)
	if err != nil {
		return nil, err
	}
	return starlark.String(base64.StdEncoding.EncodeToString(data)), nil
}

// builtinBase64Decode decodes standard RFC 4648 Base64 text into raw bytes.
func builtinBase64Decode(
	thread *starlark.Thread,
	builtin *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var s string
	if err := starlark.UnpackArgs(builtin.Name(), args, kwargs, "string", &s); err != nil {
		return nil, err
	}
	raw, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return nil, fmt.Errorf("encoding.base64_decode: %w", err)
	}
	return starlark.Bytes(raw), nil
}

// builtinBase64URLEncode converts a string or byte sequence into unpadded URL-safe Base64 text.
func builtinBase64URLEncode(
	thread *starlark.Thread,
	builtin *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	data, err := extractBytes(builtin.Name(), args, kwargs)
	if err != nil {
		return nil, err
	}
	return starlark.String(base64.RawURLEncoding.EncodeToString(data)), nil
}

// builtinBase64URLDecode decodes unpadded URL-safe Base64 text into raw bytes.
func builtinBase64URLDecode(
	thread *starlark.Thread,
	builtin *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var s string
	if err := starlark.UnpackArgs(builtin.Name(), args, kwargs, "string", &s); err != nil {
		return nil, err
	}
	raw, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return nil, fmt.Errorf("encoding.base64_url_decode: %w", err)
	}
	return starlark.Bytes(string(raw)), nil
}

// builtinHexEncode converts a string or byte sequence into a lowercase hexadecimal string.
func builtinHexEncode(
	thread *starlark.Thread,
	builtin *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	data, err := extractBytes(builtin.Name(), args, kwargs)
	if err != nil {
		return nil, err
	}
	return starlark.String(hex.EncodeToString(data)), nil
}

// builtinHexDecode decodes a hexadecimal string into raw bytes.
func builtinHexDecode(
	thread *starlark.Thread,
	builtin *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var s string
	if err := starlark.UnpackArgs(builtin.Name(), args, kwargs, "string", &s); err != nil {
		return nil, err
	}
	raw, err := hex.DecodeString(s)
	if err != nil {
		return nil, fmt.Errorf("encoding.hex_decode: %w", err)
	}
	return starlark.Bytes(raw), nil
}

// extractBytes unpacks a single "data" argument that may be provided as either a Starlark string or bytes.
func extractBytes(funcName string, args starlark.Tuple, kwargs []starlark.Tuple) ([]byte, error) {
	var val starlark.Value
	if err := starlark.UnpackArgs(funcName, args, kwargs, "data", &val); err != nil {
		return nil, err
	}
	switch v := val.(type) {
	case starlark.String:
		return []byte(v.GoString()), nil
	case starlark.Bytes:
		return []byte(v), nil
	default:
		return nil, fmt.Errorf("%s: data must be string or bytes, got %s", funcName, val.Type())
	}
}
