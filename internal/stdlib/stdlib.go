package stdlib

import (
	"go.starlark.net/starlark"

	"github.com/ju4n97/stargo/internal/runtime"
	"github.com/ju4n97/stargo/internal/stdlib/crypto"
	"github.com/ju4n97/stargo/internal/stdlib/encoding"
	"github.com/ju4n97/stargo/internal/stdlib/env"
	"github.com/ju4n97/stargo/internal/stdlib/http"
	"github.com/ju4n97/stargo/internal/stdlib/json"
	"github.com/ju4n97/stargo/internal/stdlib/math"
	"github.com/ju4n97/stargo/internal/stdlib/problem"
	"github.com/ju4n97/stargo/internal/stdlib/random"
	"github.com/ju4n97/stargo/internal/stdlib/regex"
	"github.com/ju4n97/stargo/internal/stdlib/route"
	"github.com/ju4n97/stargo/internal/stdlib/schema"
	"github.com/ju4n97/stargo/internal/stdlib/sql"
	"github.com/ju4n97/stargo/internal/stdlib/stream"
	"github.com/ju4n97/stargo/internal/stdlib/time"
	"github.com/ju4n97/stargo/internal/stdlib/uuid"
)

// All returns a map of all official @std// modules ready for engine registration.
func All() map[string]starlark.StringDict {
	return map[string]starlark.StringDict{
		"uuid":     uuid.Module(),
		"crypto":   crypto.Module(),
		"encoding": encoding.Module(),
		"random":   random.Module(),
		"regex":    regex.Module(),
		"env":      env.Module(),
		"time":     time.Module(),
		"math":     math.Module(),
		"json":     json.Module(),
		"schema":   schema.Module(),
		"problem":  problem.Module(),
		"route":    route.Module(),
		"sql":      sql.Module(),
		"stream":   stream.Module(),
		"http":     http.Module(),
	}
}

// Register attaches all standard library modules to the provided runtime Engine.
func Register(engine *runtime.Engine) {
	for name, module := range All() {
		runtime.WithStdModule(name, module)(engine)
	}
}
