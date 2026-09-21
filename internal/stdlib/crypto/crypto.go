package crypto

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/subtle"
	"encoding/hex"
	"fmt"

	"go.starlark.net/starlark"
	"go.starlark.net/starlarkstruct"
)

// Module exports the strict Starlark environment for @std//crypto.star.
func Module() starlark.StringDict {
	return starlark.StringDict{
		"crypto": starlarkstruct.FromStringDict(starlark.String("crypto"), starlark.StringDict{
			"sha256":            starlark.NewBuiltin("crypto.sha256", builtinSHA256),
			"sha512":            starlark.NewBuiltin("crypto.sha512", builtinSHA512),
			"hmac_sha256":       starlark.NewBuiltin("crypto.hmac_sha256", builtinHMACSHA256),
			"timing_safe_equal": starlark.NewBuiltin("crypto.timing_safe_equal", builtinTimingSafeEqual),
			"random_bytes":      starlark.NewBuiltin("crypto.random_bytes", builtinRandomBytes),
		}),
	}
}

// builtinSHA256 returns the lowercase hexadecimal SHA-256 digest of the input string.
func builtinSHA256(
	thread *starlark.Thread,
	builtin *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var data string
	if err := starlark.UnpackArgs(builtin.Name(), args, kwargs, "data", &data); err != nil {
		return nil, err
	}
	hash := sha256.Sum256([]byte(data))
	return starlark.String(hex.EncodeToString(hash[:])), nil
}

// builtinSHA512 returns the lowercase hexadecimal SHA-512 digest of the input string.
func builtinSHA512(
	thread *starlark.Thread,
	builtin *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var data string
	if err := starlark.UnpackArgs(builtin.Name(), args, kwargs, "data", &data); err != nil {
		return nil, err
	}
	hash := sha512.Sum512([]byte(data))
	return starlark.String(hex.EncodeToString(hash[:])), nil
}

// builtinHMACSHA256 computes an HMAC signature using SHA-256 and returns a lowercase hex string.
func builtinHMACSHA256(
	thread *starlark.Thread,
	builtin *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var key, data string
	if err := starlark.UnpackArgs(builtin.Name(), args, kwargs, "key", &key, "data", &data); err != nil {
		return nil, err
	}
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte(data))
	return starlark.String(hex.EncodeToString(mac.Sum(nil))), nil
}

// builtinTimingSafeEqual compares two strings in constant time to prevent side-channel timing attacks.
func builtinTimingSafeEqual(
	thread *starlark.Thread,
	builtin *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var a, b string
	if err := starlark.UnpackArgs(builtin.Name(), args, kwargs, "a", &a, "b", &b); err != nil {
		return nil, err
	}
	equal := subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
	return starlark.Bool(equal), nil
}

// builtinRandomBytes generates cryptographically secure random bytes of the requested length.
func builtinRandomBytes(
	thread *starlark.Thread,
	builtin *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var length int
	if err := starlark.UnpackArgs(builtin.Name(), args, kwargs, "length", &length); err != nil {
		return nil, err
	}
	if length < 0 {
		return nil, fmt.Errorf("length must be non-negative, got %d", length)
	}
	buf := make([]byte, length)
	if _, err := rand.Read(buf); err != nil {
		return nil, fmt.Errorf("crypto.random_bytes: %w", err)
	}
	return starlark.Bytes(string(buf)), nil
}
