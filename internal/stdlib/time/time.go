package time

import (
	starlarktime "go.starlark.net/lib/time"
	"go.starlark.net/starlark"
)

// Module exports the strict Starlark environment for @std//time.star.
func Module() starlark.StringDict {
	return starlark.StringDict{
		"time": starlarktime.Module,
	}
}
