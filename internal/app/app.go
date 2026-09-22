// Package app provides the core application lifecycle, routing topology,
// and endpoint registration graph for stargo.
package app

import (
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"
	"sync"

	"go.starlark.net/starlark"

	"github.com/ju4n97/stargo/internal/config"
	"github.com/ju4n97/stargo/internal/schema"
)

// IngressContract defines validation contracts across HTTP coordinates.
type IngressContract struct {
	Path   schema.Schema
	Query  schema.Schema
	Header schema.Schema
	Body   schema.Schema
}

// Endpoint represents a compiled HTTP route with schemas, security, and middleware.
type Endpoint struct {
	Method      string
	Path        string
	Handler     starlark.Callable
	Input       *IngressContract
	Output      map[int]starlark.Value
	Summary     string
	OperationID string
	Tag         string
	Security    []map[string][]string
	MCPToolName string
	MCPToolDesc string
	Middlewares []starlark.Callable
}

// App represents an application root or sub-router.
type App struct {
	mu          sync.Mutex
	Config      *config.Config
	endpoints   []*Endpoint
	middlewares []starlark.Callable
}

// New constructs an App instance. Passing a Config makes it a root application; passing nil makes it a sub-router.
func New(cfg *config.Config) *App {
	return &App{
		Config: cfg,
	}
}

// Endpoints returns a thread-safe copy of all registered endpoints.
func (a *App) Endpoints() []*Endpoint {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := make([]*Endpoint, len(a.endpoints))
	copy(out, a.endpoints)
	return out
}

// Use appends middleware functions to the app or sub-router.
func (a *App) Use(mw ...starlark.Callable) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.middlewares = append(a.middlewares, mw...)
}

// AddEndpoint appends a compiled endpoint to the app.
func (a *App) AddEndpoint(ep *Endpoint) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.endpoints = append(a.endpoints, ep)
}

// Mount attaches all endpoints and middlewares from a sub-router under a URL prefix.
func (a *App) Mount(prefix string, sub *App) {
	cleanPrefix := path.Clean("/" + strings.Trim(prefix, "/"))
	for endpointIndex, ep := range sub.Endpoints() {
		mountedPath := path.Clean(cleanPrefix + "/" + strings.TrimPrefix(ep.Path, "/"))
		allMW := append(slices.Clone(a.middlewares), ep.Middlewares...)

		a.AddEndpoint(&Endpoint{
			Method:      ep.Method,
			Path:        mountedPath,
			Handler:     ep.Handler,
			Input:       ep.Input,
			Output:      ep.Output,
			Summary:     ep.Summary,
			Tag:         ep.Tag,
			Security:    ep.Security,
			MCPToolName: ep.MCPToolName,
			MCPToolDesc: ep.MCPToolDesc,
			Middlewares: allMW,
		})
		_ = endpointIndex
	}
}

// Find searches evaluated module globals for the single exported root App instance.
func Find(globals starlark.StringDict) (*App, error) {
	var rootApp *App
	var rootName string

	for name, val := range globals {
		appVal, ok := val.(interface{ Unwrap() *App })
		if !ok {
			continue
		}

		candidate := appVal.Unwrap()
		if candidate.Config == nil {
			continue
		}

		if rootApp != nil {
			return nil, fmt.Errorf(
				"multiple root apps exported (%q and %q): an entrypoint must export exactly one app.new()",
				rootName,
				name,
			)
		}

		rootApp = candidate
		rootName = name
	}

	if rootApp == nil {
		return nil, errors.New("no app exported: an explicit application is required (e.g. 'api = app.new()')")
	}

	return rootApp, nil
}
