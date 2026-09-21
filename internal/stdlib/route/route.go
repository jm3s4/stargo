package route

import (
	"errors"
	"fmt"
	"path"
	"strings"
	"sync"

	"go.starlark.net/starlark"
	"go.starlark.net/starlarkstruct"

	core "github.com/ju4n97/stargo/internal/schema"
	stdlibschema "github.com/ju4n97/stargo/internal/stdlib/schema"
)

// IngressContract defines validation contracts across HTTP coordinates.
type IngressContract struct {
	Path   core.Schema
	Query  core.Schema
	Header core.Schema
	Body   core.Schema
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

// Router manages a collection of endpoints and middleware functions.
type Router struct {
	mu          sync.Mutex
	endpoints   []*Endpoint
	middlewares []starlark.Callable
}

// NewRouter creates an empty, isolated router.
func NewRouter() *Router {
	return &Router{}
}

// Endpoints returns a copy of all registered endpoints.
func (r *Router) Endpoints() []*Endpoint {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]*Endpoint, len(r.endpoints))
	copy(out, r.endpoints)
	return out
}

// Use appends middleware callables to the router.
func (r *Router) Use(mw ...starlark.Callable) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.middlewares = append(r.middlewares, mw...)
}

// AddEndpoint registers a compiled endpoint onto the router.
func (r *Router) AddEndpoint(ep *Endpoint) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.endpoints = append(r.endpoints, ep)
}

// App manages root application routes, global middleware, and sub-router mounts.
type App struct {
	rootRouter *Router
}

// NewApp creates a root application router.
func NewApp() *App {
	return &App{rootRouter: NewRouter()}
}

// Endpoints returns all compiled endpoints across the application.
func (a *App) Endpoints() []*Endpoint {
	return a.rootRouter.Endpoints()
}

// RouterValue wraps a Router as a Starlark value.
type RouterValue struct {
	Router *Router
}

// String implements [Starlark.Value].
func (rv *RouterValue) String() string {
	return "<router>"
}

// Type implements [Starlark.Value].
func (rv *RouterValue) Type() string {
	return "Router"
}

// Freeze implements [Starlark.Value].
func (rv *RouterValue) Freeze() {
}

// Truth implements [Starlark.Value].
func (rv *RouterValue) Truth() starlark.Bool {
	return starlark.True
}

// Hash implements [Starlark.Value].
func (rv *RouterValue) Hash() (uint32, error) {
	return 0, errors.New("unhashable type: Router")
}

// Attr implements [Starlark.Value].
func (rv *RouterValue) Attr(name string) (starlark.Value, error) {
	switch name {
	case "get", "post", "put", "patch", "delete":
		return newVerbBuiltin(strings.ToUpper(name), rv.Router), nil
	case "use":
		return starlark.NewBuiltin(
			"Router.use",
			func(thread *starlark.Thread, builtin *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
				var fn starlark.Callable
				if err := starlark.UnpackArgs(builtin.Name(), args, kwargs, "middleware", &fn); err != nil {
					return nil, err
				}
				rv.Router.Use(fn)
				return starlark.None, nil
			},
		), nil
	default:
		return nil, nil
	}
}

// AttrNames implements [Starlark.Value].
func (rv *RouterValue) AttrNames() []string {
	return []string{"get", "post", "put", "patch", "delete", "use"}
}

// AppValue wraps an App as a Starlark value.
type AppValue struct {
	App *App
}

// String implements [Starlark.Value].
func (av *AppValue) String() string {
	return "<app>"
}

// Type implements [Starlark.Value].
func (av *AppValue) Type() string {
	return "App"
}

// Freeze implements [Starlark.Value].
func (av *AppValue) Freeze() {
}

// Truth implements [Starlark.Value].
func (av *AppValue) Truth() starlark.Bool {
	return starlark.True
}

// Hash implements [Starlark.Value].
func (av *AppValue) Hash() (uint32, error) {
	return 0, errors.New("unhashable type: App")
}

// Attr implements [Starlark.Value].
func (av *AppValue) Attr(name string) (starlark.Value, error) {
	switch name {
	case "mount":
		return starlark.NewBuiltin(
			"App.mount",
			func(thread *starlark.Thread, builtin *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
				var prefix string
				var subRouterVal starlark.Value
				if err := starlark.UnpackArgs(builtin.Name(), args, kwargs, "prefix", &prefix, "router", &subRouterVal); err != nil {
					return nil, err
				}
				rv, ok := subRouterVal.(*RouterValue)
				if !ok {
					return nil, fmt.Errorf("expected Router instance, got %s", subRouterVal.Type())
				}

				prefix = path.Clean("/" + strings.Trim(prefix, "/"))

				for _, ep := range rv.Router.Endpoints() {
					mountedPath := path.Clean(prefix + "/" + strings.TrimPrefix(ep.Path, "/"))
					allMW := append(append([]starlark.Callable(nil), av.App.rootRouter.middlewares...), ep.Middlewares...)

					av.App.rootRouter.AddEndpoint(&Endpoint{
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
				}
				return starlark.None, nil
			},
		), nil
	case "use":
		return starlark.NewBuiltin(
			"App.use",
			func(thread *starlark.Thread, builtin *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
				var fn starlark.Callable
				if err := starlark.UnpackArgs(builtin.Name(), args, kwargs, "middleware", &fn); err != nil {
					return nil, err
				}
				av.App.rootRouter.Use(fn)
				return starlark.None, nil
			},
		), nil
	default:
		return (&RouterValue{Router: av.App.rootRouter}).Attr(name)
	}
}

// AttrNames implements [Starlark.Value].
func (av *AppValue) AttrNames() []string {
	return []string{"get", "post", "put", "patch", "delete", "use", "mount"}
}

// Module exports the strict Starlark environment for @std//route.star.
// An optional Router can be provided to capture top-level route.get/post verbs.
func Module(target ...*Router) starlark.StringDict {
	var targetRouter *Router
	if len(target) > 0 && target[0] != nil {
		targetRouter = target[0]
	} else {
		targetRouter = NewRouter()
	}

	routeMembers := starlark.StringDict{
		"get":    newVerbBuiltin("GET", targetRouter),
		"post":   newVerbBuiltin("POST", targetRouter),
		"put":    newVerbBuiltin("PUT", targetRouter),
		"patch":  newVerbBuiltin("PATCH", targetRouter),
		"delete": newVerbBuiltin("DELETE", targetRouter),
	}

	routerMembers := starlark.StringDict{
		"new": starlark.NewBuiltin(
			"router.new",
			func(thread *starlark.Thread, builtin *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
				return &RouterValue{Router: NewRouter()}, nil
			},
		),
	}

	appMembers := starlark.StringDict{
		"new": starlark.NewBuiltin(
			"app.new",
			func(thread *starlark.Thread, builtin *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
				return &AppValue{App: NewApp()}, nil
			},
		),
	}

	return starlark.StringDict{
		"route":  starlarkstruct.FromStringDict(starlark.String("route"), routeMembers),
		"router": starlarkstruct.FromStringDict(starlark.String("router"), routerMembers),
		"app":    starlarkstruct.FromStringDict(starlark.String("app"), appMembers),
	}
}

func newVerbBuiltin(method string, targetRouter *Router) *starlark.Builtin {
	return starlark.NewBuiltin(
		"route."+strings.ToLower(method),
		func(thread *starlark.Thread, builtin *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
			var rawPath string
			var handler starlark.Callable
			var inputVal, outputVal, securityVal, mcpVal starlark.Value
			var summary, opID, tag string

			if err := starlark.UnpackArgs(builtin.Name(), args, kwargs,
				"path", &rawPath,
				"handler", &handler,
				"input?", &inputVal,
				"output?", &outputVal,
				"summary?", &summary,
				"operation_id?", &opID,
				"tag?", &tag,
				"security?", &securityVal,
				"mcp?", &mcpVal,
			); err != nil {
				return nil, err
			}

			// Auto-derive operationId from handler function name if not explicitly set
			if opID == "" && handler != nil && handler.Name() != "" && handler.Name() != "lambda" {
				opID = handler.Name()
			}

			if !strings.HasPrefix(rawPath, "/") {
				return nil, fmt.Errorf("%s: path must start with '/'", builtin.Name())
			}

			cleanPath := path.Clean(rawPath)
			inputContract, err := parseInputContract(inputVal)
			if err != nil {
				return nil, fmt.Errorf("%s %s input: %w", method, cleanPath, err)
			}

			outputMap, err := parseOutputContract(outputVal)
			if err != nil {
				return nil, fmt.Errorf("%s %s output: %w", method, cleanPath, err)
			}

			var mcpName, mcpDesc string
			if mcpVal != nil && mcpVal != starlark.None {
				if ms, ok := mcpVal.(*starlarkstruct.Struct); ok {
					if nameVal, err := ms.Attr("name"); err == nil {
						mcpName, _ = starlark.AsString(nameVal)
					}
					if descVal, err := ms.Attr("description"); err == nil {
						mcpDesc, _ = starlark.AsString(descVal)
					}
				}
			}

			securityRules := parseSecurity(securityVal)

			targetRouter.AddEndpoint(&Endpoint{
				Method:      method,
				Path:        cleanPath,
				Handler:     handler,
				Input:       inputContract,
				Output:      outputMap,
				Summary:     summary,
				Tag:         tag,
				Security:    securityRules,
				MCPToolName: mcpName,
				MCPToolDesc: mcpDesc,
				Middlewares: targetRouter.middlewares,
			})

			return starlark.None, nil
		},
	)
}

func parseInputContract(val starlark.Value) (*IngressContract, error) {
	if val == nil || val == starlark.None {
		return nil, nil
	}

	dict, ok := val.(*starlark.Dict)
	if !ok {
		return nil, errors.New("must be a dictionary")
	}

	contract := &IngressContract{}
	for _, item := range dict.Items() {
		coord := item.Index(0).(starlark.String).GoString()
		schemaVal := item.Index(1)

		s, err := extractCoordinateSchema(schemaVal)
		if err != nil {
			return nil, fmt.Errorf("coordinate %q: %w", coord, err)
		}

		switch coord {
		case "path":
			contract.Path = s
		case "query":
			contract.Query = s
		case "header":
			contract.Header = s
		case "body":
			contract.Body = s
		default:
			return nil, fmt.Errorf("invalid coordinate %q (must be path, query, header, or body)", coord)
		}
	}
	return contract, nil
}

func extractCoordinateSchema(val starlark.Value) (core.Schema, error) {
	if s, err := stdlibschema.ExtractSchema(val); err == nil {
		return s, nil
	}

	if dict, ok := val.(*starlark.Dict); ok {
		props := make(map[string]core.Schema, dict.Len())
		for _, item := range dict.Items() {
			k, ok := item.Index(0).(starlark.String)
			if !ok {
				return nil, errors.New("key must be string")
			}
			childSchema, err := stdlibschema.ExtractSchema(item.Index(1))
			if err != nil {
				return nil, err
			}
			props[k.GoString()] = childSchema
		}
		return &core.ObjectSchema{Properties: props}, nil
	}

	return nil, fmt.Errorf("expected schema or properties dict, got %s", val.Type())
}

func parseOutputContract(val starlark.Value) (map[int]starlark.Value, error) {
	if val == nil || val == starlark.None {
		return nil, nil
	}

	dict, ok := val.(*starlark.Dict)
	if !ok {
		return nil, errors.New("must be a dictionary")
	}

	out := make(map[int]starlark.Value, dict.Len())
	for _, item := range dict.Items() {
		statusVal, ok := item.Index(0).(starlark.Int)
		if !ok {
			return nil, errors.New("output status code must be integer")
		}
		status, _ := statusVal.Int64()
		out[int(status)] = item.Index(1)
	}
	return out, nil
}

func parseSecurity(val starlark.Value) []map[string][]string {
	if val == nil || val == starlark.None {
		return nil
	}

	seq, ok := val.(starlark.Sequence)
	if !ok {
		return nil
	}

	var rules []map[string][]string
	iter := seq.Iterate()
	defer iter.Done()
	var item starlark.Value
	for iter.Next(&item) {
		if dict, ok := item.(*starlark.Dict); ok {
			rule := make(map[string][]string, dict.Len())
			for _, entry := range dict.Items() {
				name := entry.Index(0).(starlark.String).GoString()
				var scopes []string
				if scSeq, ok := entry.Index(1).(starlark.Sequence); ok {
					sIter := scSeq.Iterate()
					defer sIter.Done()
					var scVal starlark.Value
					for sIter.Next(&scVal) {
						scopes = append(scopes, scVal.(starlark.String).GoString())
					}
				}
				rule[name] = scopes
			}
			rules = append(rules, rule)
		}
	}
	return rules
}
