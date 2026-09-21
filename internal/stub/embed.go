// Package stub embeds the static Python type definitions for stargo's Starlark environment.
package stub

import (
	_ "embed"
)

// StargoPyi is the pyi stub for Stargo.
//
//go:embed stargo.pyi
var StargoPyi []byte
