package app

import (
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"
	"sync"
	"time"

	"go.starlark.net/starlark"
	"go.starlark.net/starlarkstruct"

	"github.com/ju4n97/stargo/internal/config"
	"github.com/ju4n97/stargo/internal/schema"
	libschema "github.com/ju4n97/stargo/internal/stdlib/schema"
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

// App represents an application root or sub-router. If Config is nil, it acts as a route group.
type App struct {
	mu          sync.Mutex
	Config      *config.Config
	endpoints   []*Endpoint
	middlewares []starlark.Callable
}

// New constructs an App. Passing a Config makes it a root application; nil makes it a sub-router.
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
	for _, ep := range sub.Endpoints() {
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
	}
}

// String returns the string representation of the app in Starlark.
func (a *App) String() string {
	if a.Config != nil {
		return "<app (root)>"
	}
	return "<router (group)>"
}

// Type returns the Starlark type name.
func (a *App) Type() string {
	return "App"
}

// Freeze marks the app immutable.
func (a *App) Freeze() {
}

// Truth returns True since app objects are truthy.
func (a *App) Truth() starlark.Bool {
	return starlark.True
}

// Hash returns an error because app objects cannot be hashed.
func (a *App) Hash() (uint32, error) {
	return 0, errors.New("unhashable type: App")
}

// Attr resolves methods on App. Both root apps and sub-routers share this method table.
func (a *App) Attr(name string) (starlark.Value, error) {
	switch name {
	case "get", "post", "put", "patch", "delete":
		return newVerbBuiltin(strings.ToUpper(name), a), nil
	case "use":
		return starlark.NewBuiltin(
			"App.use",
			func(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
				var fn starlark.Callable
				if err := starlark.UnpackArgs(b.Name(), args, kwargs, "middleware", &fn); err != nil {
					return nil, err
				}
				a.Use(fn)
				return starlark.None, nil
			},
		), nil
	case "mount":
		return starlark.NewBuiltin(
			"App.mount",
			func(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
				var prefix string
				var subVal starlark.Value
				if err := starlark.UnpackArgs(b.Name(), args, kwargs, "prefix", &prefix, "router", &subVal); err != nil {
					return nil, err
				}
				sub, ok := subVal.(*App)
				if !ok {
					return nil, fmt.Errorf("expected router/app instance, got %s", subVal.Type())
				}
				a.Mount(prefix, sub)
				return starlark.None, nil
			},
		), nil
	default:
		return nil, nil
	}
}

// AttrNames returns the list of callable attributes on App.
func (a *App) AttrNames() []string {
	return []string{"delete", "get", "mount", "patch", "post", "put", "use"}
}

// Find searches evaluated module globals for the single exported root App instance.
func Find(globals starlark.StringDict) (*App, error) {
	var rootApp *App
	var rootName string

	for name, val := range globals {
		a, ok := val.(*App)
		if !ok || a.Config == nil {
			continue
		}

		if rootApp != nil {
			return nil, fmt.Errorf(
				"multiple root apps exported (%q and %q): an entrypoint must export exactly one app.new()",
				rootName,
				name,
			)
		}

		rootApp = a
		rootName = name
	}

	if rootApp == nil {
		return nil, errors.New("no app exported: an explicit application is required (e.g. 'api = app.new()')")
	}

	return rootApp, nil
}

// Module exports @std//app.star providing app.new(...) and router.new().
func Module() starlark.StringDict {
	return starlark.StringDict{
		"app": starlarkstruct.FromStringDict(starlark.String("app"), starlark.StringDict{
			"new": starlark.NewBuiltin("app.new", builtinAppNew),
		}),
		"router": starlarkstruct.FromStringDict(starlark.String("router"), starlark.StringDict{
			"new": starlark.NewBuiltin(
				"router.new",
				func(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
					return New(nil), nil
				},
			),
		}),
	}
}

// builtinAppNew initializes a configured root App instance with 100% config coverage.
func builtinAppNew(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	cfg := config.Default()

	var title, version, description, host string
	var port int
	var maxBodySizeVal starlark.Value
	var readHeaderTimeout, readTimeout, writeTimeout, idleTimeout, shutdownTimeout string
	var corsDict, telemetryDict, openapiDict, i18nDict, tlsDict *starlark.Dict

	if err := starlark.UnpackArgs(b.Name(), args, kwargs,
		"title?", &title,
		"version?", &version,
		"description?", &description,
		"host?", &host,
		"port?", &port,
		"max_body_size?", &maxBodySizeVal,
		"read_header_timeout?", &readHeaderTimeout,
		"read_timeout?", &readTimeout,
		"write_timeout?", &writeTimeout,
		"idle_timeout?", &idleTimeout,
		"shutdown_timeout?", &shutdownTimeout,
		"tls?", &tlsDict,
		"cors?", &corsDict,
		"telemetry?", &telemetryDict,
		"openapi?", &openapiDict,
		"i18n?", &i18nDict,
	); err != nil {
		return nil, err
	}

	if title != "" {
		cfg.OpenAPI.Title = title
	}
	if version != "" {
		cfg.OpenAPI.Version = version
	}
	if description != "" {
		cfg.OpenAPI.Description = description
	}
	if host != "" {
		cfg.Server.Host = host
	}
	if port > 0 {
		cfg.Server.Port = port
	}

	if readHeaderTimeout != "" {
		d, err := time.ParseDuration(readHeaderTimeout)
		if err != nil {
			return nil, fmt.Errorf("app.new: invalid read_header_timeout: %w", err)
		}
		cfg.Server.ReadHeaderTimeout = config.Duration(d)
	}
	if readTimeout != "" {
		d, err := time.ParseDuration(readTimeout)
		if err != nil {
			return nil, fmt.Errorf("app.new: invalid read_timeout: %w", err)
		}
		cfg.Server.ReadTimeout = config.Duration(d)
	}
	if writeTimeout != "" {
		d, err := time.ParseDuration(writeTimeout)
		if err != nil {
			return nil, fmt.Errorf("app.new: invalid write_timeout: %w", err)
		}
		cfg.Server.WriteTimeout = config.Duration(d)
	}
	if idleTimeout != "" {
		d, err := time.ParseDuration(idleTimeout)
		if err != nil {
			return nil, fmt.Errorf("app.new: invalid idle_timeout: %w", err)
		}
		cfg.Server.IdleTimeout = config.Duration(d)
	}
	if shutdownTimeout != "" {
		d, err := time.ParseDuration(shutdownTimeout)
		if err != nil {
			return nil, fmt.Errorf("app.new: invalid shutdown_timeout: %w", err)
		}
		cfg.Server.ShutdownTimeout = config.Duration(d)
	}
	if maxBodySizeVal != nil && maxBodySizeVal != starlark.None {
		switch v := maxBodySizeVal.(type) {
		case starlark.String:
			var bs config.ByteSize
			if err := bs.UnmarshalText([]byte(v.GoString())); err != nil {
				return nil, fmt.Errorf("app.new: invalid max_body_size %q: %w", v.GoString(), err)
			}
			cfg.Server.MaxBodySize = bs
		case starlark.Int:
			i, _ := v.Int64()
			cfg.Server.MaxBodySize = config.ByteSize(i)
		}
	}

	if tlsDict != nil {
		parseTLS(tlsDict, &cfg.Server.TLS)
	}

	if corsDict != nil {
		parseCORS(corsDict, &cfg.Server.CORS)
	}

	if telemetryDict != nil {
		parseTelemetry(telemetryDict, &cfg.Telemetry)
	}

	if i18nDict != nil {
		parseI18n(i18nDict, &cfg.I18n)
	}

	if openapiDict != nil {
		parseOpenAPI(openapiDict, &cfg.OpenAPI)
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("app.new: invalid configuration: %w", err)
	}

	return New(cfg), nil
}

// parseTLS extracts TLS configuration options from a Starlark dictionary.
func parseTLS(dict *starlark.Dict, t *config.TLS) {
	t.Enabled = true
	for _, item := range dict.Items() {
		k := item.Index(0).(starlark.String).GoString()
		val := item.Index(1)
		switch k {
		case "enabled":
			if b, ok := val.(starlark.Bool); ok {
				t.Enabled = bool(b)
			}
		case "cert_file", "cert":
			if s, ok := val.(starlark.String); ok {
				t.CertFile = s.GoString()
			}
		case "key_file", "key":
			if s, ok := val.(starlark.String); ok {
				t.KeyFile = s.GoString()
			}
		}
	}
}

// parseCORS extracts CORS policies from a Starlark dictionary.
func parseCORS(dict *starlark.Dict, c *config.CORS) {
	c.Enabled = true
	for _, item := range dict.Items() {
		k := item.Index(0).(starlark.String).GoString()
		val := item.Index(1)
		switch k {
		case "enabled":
			if b, ok := val.(starlark.Bool); ok {
				c.Enabled = bool(b)
			}
		case "origins", "allowed_origins":
			c.AllowedOrigins = toStringSlice(val)
		case "methods", "allowed_methods":
			c.AllowedMethods = toStringSlice(val)
		case "headers", "allowed_headers":
			c.AllowedHeaders = toStringSlice(val)
		case "exposed_headers":
			c.ExposedHeaders = toStringSlice(val)
		case "credentials", "allow_credentials":
			if b, ok := val.(starlark.Bool); ok {
				c.AllowCredentials = bool(b)
			}
		case "max_age":
			if s, ok := val.(starlark.String); ok {
				var d config.Duration
				if err := d.UnmarshalText([]byte(s.GoString())); err == nil {
					c.MaxAge = d
				}
			}
		}
	}
}

// parseTelemetry extracts logging and OpenTelemetry exporter configurations.
func parseTelemetry(dict *starlark.Dict, t *config.Telemetry) {
	for _, item := range dict.Items() {
		k := item.Index(0).(starlark.String).GoString()
		val := item.Index(1)
		switch k {
		case "service_name":
			if s, ok := val.(starlark.String); ok {
				t.ServiceName = s.GoString()
			}
		case "environment":
			if s, ok := val.(starlark.String); ok {
				t.Environment = s.GoString()
			}
		case "log_level":
			if s, ok := val.(starlark.String); ok {
				t.LogLevel = s.GoString()
			}
		case "log_format":
			if s, ok := val.(starlark.String); ok {
				t.LogFormat = s.GoString()
			}
		case "otlp_endpoint":
			if s, ok := val.(starlark.String); ok {
				t.OTLPEndpoint = s.GoString()
			}
		case "otlp_protocol":
			if s, ok := val.(starlark.String); ok {
				t.OTLPProtocol = s.GoString()
			}
		case "otlp_sample_rate":
			if f, ok := starlark.AsFloat(val); ok {
				t.OTLPSampleRate = f
			}
		case "redact":
			t.Redact.Fields = toStringSlice(val)
		}
	}
}

// parseI18n extracts locale and directory options from a Starlark dictionary.
func parseI18n(dict *starlark.Dict, i *config.I18n) {
	for _, item := range dict.Items() {
		k := item.Index(0).(starlark.String).GoString()
		val := item.Index(1)
		switch k {
		case "default_locale":
			if s, ok := val.(starlark.String); ok {
				i.DefaultLocale = s.GoString()
			}
		case "locales_dir":
			if s, ok := val.(starlark.String); ok {
				i.LocalesDir = s.GoString()
			}
		}
	}
}

// parseOpenAPI extracts specification metadata and security schemes.
func parseOpenAPI(dict *starlark.Dict, o *config.OpenAPI) {
	for _, item := range dict.Items() {
		k := item.Index(0).(starlark.String).GoString()
		val := item.Index(1)
		switch k {
		case "title":
			if s, ok := val.(starlark.String); ok {
				o.Title = s.GoString()
			}
		case "version":
			if s, ok := val.(starlark.String); ok {
				o.Version = s.GoString()
			}
		case "description":
			if s, ok := val.(starlark.String); ok {
				o.Description = s.GoString()
			}
		case "terms_of_service":
			if s, ok := val.(starlark.String); ok {
				o.TermsOfService = s.GoString()
			}
		case "contact":
			if cd, ok := val.(*starlark.Dict); ok {
				for _, ci := range cd.Items() {
					ck := ci.Index(0).(starlark.String).GoString()
					cv := ci.Index(1).(starlark.String).GoString()
					switch ck {
					case "name":
						o.Contact.Name = cv
					case "email":
						o.Contact.Email = cv
					case "url":
						o.Contact.URL = cv
					}
				}
			}
		case "license":
			if ld, ok := val.(*starlark.Dict); ok {
				for _, li := range ld.Items() {
					lk := li.Index(0).(starlark.String).GoString()
					lv := li.Index(1).(starlark.String).GoString()
					switch lk {
					case "name":
						o.License.Name = lv
					case "url":
						o.License.URL = lv
					}
				}
			}
		case "servers":
			if seq, ok := val.(starlark.Sequence); ok {
				iter := seq.Iterate()
				defer iter.Done()
				var sVal starlark.Value
				for iter.Next(&sVal) {
					if sd, ok := sVal.(*starlark.Dict); ok {
						var srv config.OpenAPIServer
						for _, item := range sd.Items() {
							sk := item.Index(0).(starlark.String).GoString()
							sv := item.Index(1).(starlark.String).GoString()
							switch sk {
							case "url":
								srv.URL = sv
							case "description":
								srv.Description = sv
							}
						}
						o.Servers = append(o.Servers, srv)
					}
				}
			}
		case "security_schemes":
			if ssd, ok := val.(*starlark.Dict); ok {
				if o.SecuritySchemes == nil {
					o.SecuritySchemes = make(map[string]config.OpenAPISecurityScheme)
				}
				for _, item := range ssd.Items() {
					schemeName := item.Index(0).(starlark.String).GoString()
					if sd, ok := item.Index(1).(*starlark.Dict); ok {
						var scheme config.OpenAPISecurityScheme
						for _, sItem := range sd.Items() {
							k := sItem.Index(0).(starlark.String).GoString()
							v := sItem.Index(1).(starlark.String).GoString()
							switch k {
							case "type":
								scheme.Type = v
							case "scheme":
								scheme.Scheme = v
							case "bearer_format":
								scheme.BearerFormat = v
							case "description":
								scheme.Description = v
							}
						}
						o.SecuritySchemes[schemeName] = scheme
					}
				}
			}
		}
	}
}

// toStringSlice extracts string elements from a Starlark sequence.
func toStringSlice(val starlark.Value) []string {
	seq, ok := val.(starlark.Sequence)
	if !ok {
		return nil
	}
	var out []string
	iter := seq.Iterate()
	defer iter.Done()
	var item starlark.Value
	for iter.Next(&item) {
		if s, ok := item.(starlark.String); ok {
			out = append(out, s.GoString())
		}
	}
	return out
}

// newVerbBuiltin constructs an HTTP route registration method for an App.
func newVerbBuiltin(method string, target *App) *starlark.Builtin {
	return starlark.NewBuiltin(
		"App."+strings.ToLower(method),
		func(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
			var rawPath string
			var handler starlark.Callable
			var inputVal, outputVal, securityVal, mcpVal starlark.Value
			var summary, opID, tag string

			if err := starlark.UnpackArgs(b.Name(), args, kwargs,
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

			if opID == "" && handler != nil && handler.Name() != "" && handler.Name() != "lambda" {
				opID = handler.Name()
			}

			if !strings.HasPrefix(rawPath, "/") {
				return nil, fmt.Errorf("%s: path must start with '/'", b.Name())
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

			target.AddEndpoint(&Endpoint{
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
				Middlewares: target.middlewares,
			})

			return starlark.None, nil
		},
	)
}

// parseInputContract extracts schema definitions for path, query, header, and body parameters.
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

// extractCoordinateSchema extracts a core Schema instance from a Starlark value.
func extractCoordinateSchema(val starlark.Value) (schema.Schema, error) {
	if s, err := libschema.ExtractSchema(val); err == nil {
		return s, nil
	}

	if dict, ok := val.(*starlark.Dict); ok {
		props := make(map[string]schema.Schema, dict.Len())
		for _, item := range dict.Items() {
			k, ok := item.Index(0).(starlark.String)
			if !ok {
				return nil, errors.New("key must be string")
			}
			childSchema, err := libschema.ExtractSchema(item.Index(1))
			if err != nil {
				return nil, err
			}
			props[k.GoString()] = childSchema
		}
		return &schema.ObjectSchema{Properties: props}, nil
	}

	return nil, fmt.Errorf("expected schema or properties dict, got %s", val.Type())
}

// parseOutputContract extracts response schemas mapped by HTTP status code integer.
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

// parseSecurity converts Starlark security rules into structured scope maps.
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
