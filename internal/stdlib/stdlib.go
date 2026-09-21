package stdlib

import (
	"go.starlark.net/starlark"

	"github.com/ju4n97/stargo/internal/config"
	"github.com/ju4n97/stargo/internal/runtime"
	"github.com/ju4n97/stargo/internal/stdlib/app"
	"github.com/ju4n97/stargo/internal/stdlib/crypto"
	"github.com/ju4n97/stargo/internal/stdlib/encoding"
	"github.com/ju4n97/stargo/internal/stdlib/env"
	"github.com/ju4n97/stargo/internal/stdlib/http"
	"github.com/ju4n97/stargo/internal/stdlib/json"
	"github.com/ju4n97/stargo/internal/stdlib/math"
	"github.com/ju4n97/stargo/internal/stdlib/openapi"
	"github.com/ju4n97/stargo/internal/stdlib/problem"
	"github.com/ju4n97/stargo/internal/stdlib/random"
	"github.com/ju4n97/stargo/internal/stdlib/regex"
	"github.com/ju4n97/stargo/internal/stdlib/schema"
	"github.com/ju4n97/stargo/internal/stdlib/sql"
	"github.com/ju4n97/stargo/internal/stdlib/stream"
	"github.com/ju4n97/stargo/internal/stdlib/time"
	"github.com/ju4n97/stargo/internal/stdlib/uuid"
)

// All returns a map of all official @std// modules ready for engine registration.
func All() map[string]starlark.StringDict {
	return map[string]starlark.StringDict{
		"app":      app.Module(),
		"crypto":   crypto.Module(),
		"encoding": encoding.Module(),
		"env":      env.Module(),
		"http":     http.Module(),
		"json":     json.Module(),
		"math":     math.Module(),
		"openapi":  openapi.Module(nil, config.OpenAPI{}, nil),
		"problem":  problem.Module(),
		"random":   random.Module(),
		"regex":    regex.Module(),
		"schema":   schema.Module(),
		"sql":      sql.Module(),
		"stream":   stream.Module(),
		"time":     time.Module(),
		"uuid":     uuid.Module(),
	}
}

// Register attaches all standard library modules to the provided runtime Engine.
func Register(engine *runtime.Engine) {
	for name, module := range All() {
		runtime.WithStdModule(name, module)(engine)
	}
}
