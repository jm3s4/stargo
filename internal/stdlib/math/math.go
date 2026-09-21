package math

import (
	starlarkmath "go.starlark.net/lib/math"
	"go.starlark.net/starlark"
)

// Module exports the strict Starlark environment for @std//math.star.
func Module() starlark.StringDict {
	return starlark.StringDict{
		"math": starlarkmath.Module,
	}
}
