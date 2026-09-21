// Package stargo provides an embeddable HTTP API engine executed via Starlark.
package stargo

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"strings"

	"go.starlark.net/starlark"

	"github.com/ju4n97/stargo/internal/config"
	"github.com/ju4n97/stargo/internal/i18n"
	"github.com/ju4n97/stargo/internal/runtime"
	"github.com/ju4n97/stargo/internal/server"
	"github.com/ju4n97/stargo/internal/stdlib"
	"github.com/ju4n97/stargo/internal/stdlib/route"
	customsql "github.com/ju4n97/stargo/internal/stdlib/sql"
	"github.com/ju4n97/stargo/internal/telemetry"
)

// App is a compiled StarGo application that implements http.Handler.
type App struct {
	cfg        *config.Config
	engine     *runtime.Engine
	router     *route.Router
	server     *server.Server
	entrypoint string
	globals    starlark.StringDict
	shutdownFn func(context.Context) error
}

// Option configures an App during initialization.
type Option func(*options)

type options struct {
	configPath    string
	cfg           *config.Config
	projectRoot   string
	fileReader    runtime.FileReader
	nativeModules map[string]starlark.StringDict
	localesDir    string
}

// WithConfigFile specifies a path to a stargo.toml file.
func WithConfigFile(path string) Option {
	return func(o *options) {
		o.configPath = path
	}
}

// WithConfig provides a pre-parsed Config struct.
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

// WithFileReader overrides the file loader (useful for testing or embedded filesystems).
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

// WithLocalesDir configures a directory with custom translation files.
func WithLocalesDir(dir string) Option {
	return func(o *options) {
		o.localesDir = dir
	}
}

// New compiles a Starlark entrypoint manifest and returns an initialized App.
func New(entrypoint string, opts ...Option) (*App, error) {
	var o options
	for _, opt := range opts {
		opt(&o)
	}

	cfg := config.Default()
	if o.cfg != nil {
		cfg = o.cfg
	} else if o.configPath != "" {
		data, err := os.ReadFile(o.configPath)
		if err != nil {
			return nil, fmt.Errorf("read config file: %w", err)
		}
		parsed, err := config.Parse(data)
		if err != nil {
			return nil, fmt.Errorf("parse config file: %w", err)
		}
		cfg = parsed
	}

	shutdownTelemetry, err := telemetry.Setup(context.Background(), cfg.Telemetry)
	if err != nil {
		return nil, fmt.Errorf("setup telemetry: %w", err)
	}

	appRouter := route.NewRouter()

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
	runtime.WithStdModule("route", route.Module(appRouter))(engine)

	bundle := i18n.DefaultBundle()
	localesDir := cfg.I18n.LocalesDir
	if o.localesDir != "" {
		localesDir = o.localesDir
	}
	if localesDir != "" {
		_ = i18n.LoadDir(bundle, localesDir)
	}

	canonical := entrypoint
	if !strings.HasPrefix(canonical, "//") && !strings.HasPrefix(canonical, "@") {
		canonical = "//" + strings.TrimPrefix(canonical, "./")
	}

	globals, err := engine.Load(canonical)
	if err != nil {
		_ = shutdownTelemetry(context.Background())
		return nil, fmt.Errorf("load entrypoint: %w", err)
	}

	srv := server.NewServer(cfg.Server, engine, bundle, appRouter.Endpoints())

	return &App{
		cfg:        cfg,
		engine:     engine,
		router:     appRouter,
		server:     srv,
		entrypoint: canonical,
		globals:    globals,
		shutdownFn: shutdownTelemetry,
	}, nil
}

// ServeHTTP delegates HTTP requests directly to the StarGo router and pipeline.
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

	dbVal, ok := val.(*customsql.Value)
	if !ok {
		return nil, false
	}

	return dbVal.DB(), true
}

// Endpoints returns all compiled route endpoints registered across the app.
func (a *App) Endpoints() []*route.Endpoint {
	return a.router.Endpoints()
}

// Config returns the active application configuration.
func (a *App) Config() *config.Config {
	return a.cfg
}
