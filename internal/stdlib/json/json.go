package json

import (
	starlarkjson "go.starlark.net/lib/json"
	"go.starlark.net/starlark"
)

// Module exports the strict Starlark environment for @std//json.star.
func Module() starlark.StringDict {
	return starlark.StringDict{
		"json": starlarkjson.Module,
	}
}
