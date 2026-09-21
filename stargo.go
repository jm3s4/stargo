package stargo

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"strings"

	"go.starlark.net/starlark"

	"github.com/ju4n97/stargo/internal/config"
	"github.com/ju4n97/stargo/internal/i18n"
	"github.com/ju4n97/stargo/internal/runtime"
	"github.com/ju4n97/stargo/internal/server"
	"github.com/ju4n97/stargo/internal/stdlib"
	"github.com/ju4n97/stargo/internal/stdlib/app"
	"github.com/ju4n97/stargo/internal/stdlib/openapi"
	libsql "github.com/ju4n97/stargo/internal/stdlib/sql"
	"github.com/ju4n97/stargo/internal/telemetry"
)

// App wraps a compiled StarGo application as an http.Handler.
type App struct {
	appInstance *app.App
	engine      *runtime.Engine
	server      *server.Server
	globals     starlark.StringDict
	shutdownFn  func(context.Context) error
}

// Option configures an App during initialization.
type Option func(*options)

type options struct {
	cfg           *config.Config
	projectRoot   string
	fileReader    runtime.FileReader
	nativeModules map[string]starlark.StringDict
}

// WithConfig overrides application settings with an explicit Config struct.
func WithConfig(cfg *config.Config) Option {
	return func(o *options) {
		o.cfg = cfg
	}
}

// WithProjectRoot sets the directory used for root-relative imports.
func WithProjectRoot(root string) Option {
	return func(o *options) {
		o.projectRoot = root
	}
}

// WithFileReader overrides the file loader.
func WithFileReader(reader runtime.FileReader) Option {
	return func(o *options) {
		o.fileReader = reader
	}
}

// WithNativeModule registers a compiled Go plugin accessible under @native//.
func WithNativeModule(name string, exports starlark.StringDict) Option {
	return func(o *options) {
		if o.nativeModules == nil {
			o.nativeModules = make(map[string]starlark.StringDict)
		}
		o.nativeModules[name] = exports
	}
}

// New compiles a Starlark entrypoint manifest and returns an initialized App.
func New(entrypoint string, opts ...Option) (*App, error) {
	var o options
	for _, opt := range opts {
		opt(&o)
	}

	var engineOpts []runtime.EngineOption
	if o.projectRoot != "" {
		engineOpts = append(engineOpts, runtime.WithProjectRoot(o.projectRoot))
	}
	if o.fileReader != nil {
		engineOpts = append(engineOpts, runtime.WithFileReader(o.fileReader))
	}
	for name, exports := range o.nativeModules {
		engineOpts = append(engineOpts, runtime.WithNativeModule(name, exports))
	}

	engine := runtime.NewEngine(engineOpts...)
	stdlib.Register(engine)

	canonical := entrypoint
	if !strings.HasPrefix(canonical, "//") && !strings.HasPrefix(canonical, "@") {
		canonical = "//" + strings.TrimPrefix(canonical, "./")
	}

	globals, err := engine.Load(canonical)
	if err != nil {
		return nil, fmt.Errorf("load entrypoint: %w", err)
	}

	appInstance, err := app.Find(globals)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", canonical, err)
	}

	if o.cfg != nil {
		appInstance.Config = o.cfg
	}
	cfg := appInstance.Config

	shutdownTelemetry, err := telemetry.Setup(context.Background(), cfg.Telemetry)
	if err != nil {
		return nil, fmt.Errorf("setup telemetry: %w", err)
	}

	runtime.WithStdModule("openapi", openapi.Module(appInstance, cfg.OpenAPI, nil))(engine)

	bundle := i18n.DefaultBundle()
	if cfg.I18n.LocalesDir != "" {
		_ = i18n.LoadDir(bundle, cfg.I18n.LocalesDir)
	}

	srv := server.NewServer(cfg.Server, engine, bundle, appInstance.Endpoints())

	return &App{
		appInstance: appInstance,
		engine:      engine,
		server:      srv,
		globals:     globals,
		shutdownFn:  shutdownTelemetry,
	}, nil
}

// ServeHTTP delegates HTTP requests to the StarGo router and pipeline.
func (a *App) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	a.server.Handler().ServeHTTP(w, r)
}

// Close flushes telemetry and releases pool resources.
func (a *App) Close() error {
	if a.shutdownFn != nil {
		return a.shutdownFn(context.Background())
	}
	return nil
}

// SQL returns the active database connection pool registered under a global variable.
func (a *App) SQL(globalName string) (*sql.DB, bool) {
	val, exists := a.globals[globalName]
	if !exists {
		return nil, false
	}

	dbVal, ok := val.(*libsql.Value)
	if !ok {
		return nil, false
	}

	return dbVal.DB(), true
}

// Endpoints returns all compiled route endpoints registered across the app.
func (a *App) Endpoints() []*app.Endpoint {
	return a.appInstance.Endpoints()
}

// Config returns the active application configuration.
func (a *App) Config() *config.Config {
	return a.appInstance.Config
}

// Engine returns the underlying Starlark execution engine.
func (a *App) Engine() *runtime.Engine {
	return a.engine
}
