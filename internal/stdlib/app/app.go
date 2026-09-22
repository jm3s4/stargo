// Package app provides Starlark standard library bindings for @std//app.star,
// adapting Starlark calls into core application routing primitives.
package app

import (
	"errors"
	"fmt"
	"path"
	"strings"
	"time"

	"go.starlark.net/starlark"
	"go.starlark.net/starlarkstruct"

	coreapp "github.com/ju4n97/stargo/internal/app"
	"github.com/ju4n97/stargo/internal/config"
	"github.com/ju4n97/stargo/internal/schema"
	libschema "github.com/ju4n97/stargo/internal/stdlib/schema"
)

// Value wraps a core [coreapp.App] as an attribute-accessible Starlark value.
type Value struct {
	app *coreapp.App
}

// Unwrap exposes the underlying core App instance.
func (v *Value) Unwrap() *coreapp.App {
	return v.app
}

// String implements [starlark.Value].
func (v *Value) String() string {
	if v.app.Config != nil {
		return "<app (root)>"
	}
	return "<router (group)>"
}

// Type implements [starlark.Value].
func (v *Value) Type() string {
	return "App"
}

// Freeze implements [starlark.Value].
func (v *Value) Freeze() {}

// Truth implements [starlark.Value].
func (v *Value) Truth() starlark.Bool {
	return starlark.True
}

// Hash implements [starlark.Value].
func (v *Value) Hash() (uint32, error) {
	return 0, errors.New("unhashable type: App")
}

// Attr resolves callable methods on App and Router instances.
func (v *Value) Attr(name string) (starlark.Value, error) {
	switch name {
	case "get", "post", "put", "patch", "delete":
		return newVerbBuiltin(strings.ToUpper(name), v.app), nil
	case "use":
		return starlark.NewBuiltin(
			"App.use",
			func(thread *starlark.Thread, builtin *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
				var fn starlark.Callable
				if err := starlark.UnpackArgs(builtin.Name(), args, kwargs, "middleware", &fn); err != nil {
					return nil, err
				}
				v.app.Use(fn)
				return starlark.None, nil
			},
		), nil
	case "mount":
		return starlark.NewBuiltin(
			"App.mount",
			func(thread *starlark.Thread, builtin *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
				var prefix string
				var subVal starlark.Value
				if err := starlark.UnpackArgs(builtin.Name(), args, kwargs, "prefix", &prefix, "router", &subVal); err != nil {
					return nil, err
				}
				subAppVal, ok := subVal.(*Value)
				if !ok {
					return nil, fmt.Errorf("expected router/app instance, got %s", subVal.Type())
				}
				v.app.Mount(prefix, subAppVal.app)
				return starlark.None, nil
			},
		), nil
	default:
		return nil, nil
	}
}

// AttrNames returns the supported method names on App.
func (v *Value) AttrNames() []string {
	return []string{"get", "post", "put", "patch", "delete", "mount", "use"}
}

// Module exports the Starlark environment for @std//app.star.
func Module() starlark.StringDict {
	return starlark.StringDict{
		"app": starlarkstruct.FromStringDict(starlark.String("app"), starlark.StringDict{
			"new": starlark.NewBuiltin("app.new", builtinAppNew),
		}),
		"router": starlarkstruct.FromStringDict(starlark.String("router"), starlark.StringDict{
			"new": starlark.NewBuiltin(
				"router.new",
				func(thread *starlark.Thread, builtin *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
					return &Value{app: coreapp.New(nil)}, nil
				},
			),
		}),
	}
}

// builtinAppNew initializes a configured root App instance with operational boundaries.
func builtinAppNew(
	thread *starlark.Thread,
	builtin *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	cfg := config.Default()

	var title, version, description, host string
	var port int
	var maxBodySizeVal starlark.Value
	var readHeaderTimeout, readTimeout, writeTimeout, idleTimeout, shutdownTimeout string
	var corsDict, telemetryDict, openapiDict, i18nDict, tlsDict *starlark.Dict

	if err := starlark.UnpackArgs(builtin.Name(), args, kwargs,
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
		durationVal, err := time.ParseDuration(readHeaderTimeout)
		if err != nil {
			return nil, fmt.Errorf("app.new: invalid read_header_timeout: %w", err)
		}
		cfg.Server.ReadHeaderTimeout = config.Duration(durationVal)
	}
	if readTimeout != "" {
		durationVal, err := time.ParseDuration(readTimeout)
		if err != nil {
			return nil, fmt.Errorf("app.new: invalid read_timeout: %w", err)
		}
		cfg.Server.ReadTimeout = config.Duration(durationVal)
	}
	if writeTimeout != "" {
		durationVal, err := time.ParseDuration(writeTimeout)
		if err != nil {
			return nil, fmt.Errorf("app.new: invalid write_timeout: %w", err)
		}
		cfg.Server.WriteTimeout = config.Duration(durationVal)
	}
	if idleTimeout != "" {
		durationVal, err := time.ParseDuration(idleTimeout)
		if err != nil {
			return nil, fmt.Errorf("app.new: invalid idle_timeout: %w", err)
		}
		cfg.Server.IdleTimeout = config.Duration(durationVal)
	}
	if shutdownTimeout != "" {
		durationVal, err := time.ParseDuration(shutdownTimeout)
		if err != nil {
			return nil, fmt.Errorf("app.new: invalid shutdown_timeout: %w", err)
		}
		cfg.Server.ShutdownTimeout = config.Duration(durationVal)
	}

	if maxBodySizeVal != nil && maxBodySizeVal != starlark.None {
		switch sizeValue := maxBodySizeVal.(type) {
		case starlark.String:
			var byteSize config.ByteSize
			if err := byteSize.UnmarshalText([]byte(sizeValue.GoString())); err != nil {
				return nil, fmt.Errorf("app.new: invalid max_body_size %q: %w", sizeValue.GoString(), err)
			}
			cfg.Server.MaxBodySize = byteSize
		case starlark.Int:
			intVal, ok := sizeValue.Int64()
			if !ok {
				return nil, errors.New("app.new: max_body_size integer overflow")
			}
			cfg.Server.MaxBodySize = config.ByteSize(intVal)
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

	return &Value{app: coreapp.New(cfg)}, nil
}

// parseTLS extracts TLS configuration options from a Starlark dictionary.
func parseTLS(dict *starlark.Dict, target *config.TLS) {
	target.Enabled = true
	items := dict.Items()
	for itemIndex := 0; itemIndex < len(items); itemIndex++ {
		item := items[itemIndex]
		key := item.Index(0).(starlark.String).GoString()
		val := item.Index(1)
		switch key {
		case "enabled":
			if boolVal, ok := val.(starlark.Bool); ok {
				target.Enabled = bool(boolVal)
			}
		case "cert_file", "cert":
			if strVal, ok := val.(starlark.String); ok {
				target.CertFile = strVal.GoString()
			}
		case "key_file", "key":
			if strVal, ok := val.(starlark.String); ok {
				target.KeyFile = strVal.GoString()
			}
		}
	}
}

// parseCORS extracts Cross-Origin Resource Sharing policies from a Starlark dictionary.
func parseCORS(dict *starlark.Dict, target *config.CORS) {
	target.Enabled = true
	items := dict.Items()
	for itemIndex := 0; itemIndex < len(items); itemIndex++ {
		item := items[itemIndex]
		key := item.Index(0).(starlark.String).GoString()
		val := item.Index(1)
		switch key {
		case "enabled":
			if boolVal, ok := val.(starlark.Bool); ok {
				target.Enabled = bool(boolVal)
			}
		case "origins", "allowed_origins":
			target.AllowedOrigins = toStringSlice(val)
		case "methods", "allowed_methods":
			target.AllowedMethods = toStringSlice(val)
		case "headers", "allowed_headers":
			target.AllowedHeaders = toStringSlice(val)
		case "exposed_headers":
			target.ExposedHeaders = toStringSlice(val)
		case "credentials", "allow_credentials":
			if boolVal, ok := val.(starlark.Bool); ok {
				target.AllowCredentials = bool(boolVal)
			}
		case "max_age":
			if strVal, ok := val.(starlark.String); ok {
				var durationVal config.Duration
				if err := durationVal.UnmarshalText([]byte(strVal.GoString())); err == nil {
					target.MaxAge = durationVal
				}
			}
		}
	}
}

// parseTelemetry extracts structured logging and OpenTelemetry exporter parameters.
func parseTelemetry(dict *starlark.Dict, target *config.Telemetry) {
	items := dict.Items()
	for itemIndex := range items {
		item := items[itemIndex]
		key := item.Index(0).(starlark.String).GoString()
		val := item.Index(1)
		switch key {
		case "service_name":
			if strVal, ok := val.(starlark.String); ok {
				target.ServiceName = strVal.GoString()
			}
		case "environment":
			if strVal, ok := val.(starlark.String); ok {
				target.Environment = strVal.GoString()
			}
		case "log_level":
			if strVal, ok := val.(starlark.String); ok {
				target.LogLevel = strVal.GoString()
			}
		case "log_format":
			if strVal, ok := val.(starlark.String); ok {
				target.LogFormat = strVal.GoString()
			}
		case "otlp_endpoint":
			if strVal, ok := val.(starlark.String); ok {
				target.OTLPEndpoint = strVal.GoString()
			}
		case "otlp_protocol":
			if strVal, ok := val.(starlark.String); ok {
				target.OTLPProtocol = strVal.GoString()
			}
		case "otlp_sample_rate":
			if floatVal, ok := starlark.AsFloat(val); ok {
				target.OTLPSampleRate = floatVal
			}
		case "redact":
			target.Redact.Fields = toStringSlice(val)
		}
	}
}

// parseI18n extracts translation catalogs and locale preferences.
func parseI18n(dict *starlark.Dict, target *config.I18n) {
	items := dict.Items()
	for itemIndex := range items {
		item := items[itemIndex]
		key := item.Index(0).(starlark.String).GoString()
		val := item.Index(1)
		switch key {
		case "default_locale":
			if strVal, ok := val.(starlark.String); ok {
				target.DefaultLocale = strVal.GoString()
			}
		case "locales_dir":
			if strVal, ok := val.(starlark.String); ok {
				target.LocalesDir = strVal.GoString()
			}
		}
	}
}

// parseOpenAPI extracts specification metadata and security schemes.
func parseOpenAPI(dict *starlark.Dict, target *config.OpenAPI) {
	items := dict.Items()
	for itemIndex := 0; itemIndex < len(items); itemIndex++ {
		item := items[itemIndex]
		key := item.Index(0).(starlark.String).GoString()
		val := item.Index(1)
		switch key {
		case "title":
			if strVal, ok := val.(starlark.String); ok {
				target.Title = strVal.GoString()
			}
		case "version":
			if strVal, ok := val.(starlark.String); ok {
				target.Version = strVal.GoString()
			}
		case "description":
			if strVal, ok := val.(starlark.String); ok {
				target.Description = strVal.GoString()
			}
		case "terms_of_service":
			if strVal, ok := val.(starlark.String); ok {
				target.TermsOfService = strVal.GoString()
			}
		case "contact":
			if contactDict, ok := val.(*starlark.Dict); ok {
				contactItems := contactDict.Items()
				for contactIndex := 0; contactIndex < len(contactItems); contactIndex++ {
					cItem := contactItems[contactIndex]
					contactKey := cItem.Index(0).(starlark.String).GoString()
					contactVal := cItem.Index(1).(starlark.String).GoString()
					switch contactKey {
					case "name":
						target.Contact.Name = contactVal
					case "email":
						target.Contact.Email = contactVal
					case "url":
						target.Contact.URL = contactVal
					}
				}
			}
		case "license":
			if licenseDict, ok := val.(*starlark.Dict); ok {
				licenseItems := licenseDict.Items()
				for licenseIndex := 0; licenseIndex < len(licenseItems); licenseIndex++ {
					lItem := licenseItems[licenseIndex]
					licenseKey := lItem.Index(0).(starlark.String).GoString()
					licenseVal := lItem.Index(1).(starlark.String).GoString()
					switch licenseKey {
					case "name":
						target.License.Name = licenseVal
					case "url":
						target.License.URL = licenseVal
					}
				}
			}
		case "servers":
			if seq, ok := val.(starlark.Sequence); ok {
				iter := seq.Iterate()
				defer iter.Done()
				var serverVal starlark.Value
				for iter.Next(&serverVal) {
					if serverDict, ok := serverVal.(*starlark.Dict); ok {
						var srv config.OpenAPIServer
						serverItems := serverDict.Items()
						for serverIndex := range serverItems {
							sItem := serverItems[serverIndex]
							sKey := sItem.Index(0).(starlark.String).GoString()
							sVal := sItem.Index(1).(starlark.String).GoString()
							switch sKey {
							case "url":
								srv.URL = sVal
							case "description":
								srv.Description = sVal
							}
						}
						target.Servers = append(target.Servers, srv)
					}
				}
			}
		case "security_schemes":
			if securityDict, ok := val.(*starlark.Dict); ok {
				if target.SecuritySchemes == nil {
					target.SecuritySchemes = make(map[string]config.OpenAPISecurityScheme)
				}
				secItems := securityDict.Items()
				for secIndex := range secItems {
					schemeItem := secItems[secIndex]
					schemeName := schemeItem.Index(0).(starlark.String).GoString()
					if schemeDict, ok := schemeItem.Index(1).(*starlark.Dict); ok {
						var scheme config.OpenAPISecurityScheme
						subItems := schemeDict.Items()
						for subIndex := range subItems {
							subItem := subItems[subIndex]
							subKey := subItem.Index(0).(starlark.String).GoString()
							subVal := subItem.Index(1).(starlark.String).GoString()
							switch subKey {
							case "type":
								scheme.Type = subVal
							case "scheme":
								scheme.Scheme = subVal
							case "bearer_format":
								scheme.BearerFormat = subVal
							case "description":
								scheme.Description = subVal
							}
						}
						target.SecuritySchemes[schemeName] = scheme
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
		if strVal, ok := item.(starlark.String); ok {
			out = append(out, strVal.GoString())
		}
	}
	return out
}

// newVerbBuiltin constructs an HTTP route registration method for an App.
func newVerbBuiltin(method string, target *coreapp.App) *starlark.Builtin {
	return starlark.NewBuiltin(
		"App."+strings.ToLower(method),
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

			target.AddEndpoint(&coreapp.Endpoint{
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
			})

			return starlark.None, nil
		},
	)
}

// parseInputContract extracts schema definitions for path, query, header, and body parameters.
func parseInputContract(val starlark.Value) (*coreapp.IngressContract, error) {
	if val == nil || val == starlark.None {
		return nil, nil
	}

	dict, ok := val.(*starlark.Dict)
	if !ok {
		return nil, errors.New("must be a dictionary")
	}

	contract := &coreapp.IngressContract{}
	items := dict.Items()
	for itemIndex := range items {
		item := items[itemIndex]
		coord := item.Index(0).(starlark.String).GoString()
		schemaVal := item.Index(1)

		coordSchema, err := extractCoordinateSchema(schemaVal)
		if err != nil {
			return nil, fmt.Errorf("coordinate %q: %w", coord, err)
		}

		switch coord {
		case "path":
			contract.Path = coordSchema
		case "query":
			contract.Query = coordSchema
		case "header":
			contract.Header = coordSchema
		case "body":
			contract.Body = coordSchema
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
		items := dict.Items()
		for itemIndex := range items {
			item := items[itemIndex]
			propKey, ok := item.Index(0).(starlark.String)
			if !ok {
				return nil, errors.New("key must be string")
			}
			childSchema, err := libschema.ExtractSchema(item.Index(1))
			if err != nil {
				return nil, err
			}
			props[propKey.GoString()] = childSchema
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

	items := dict.Items()
	out := make(map[int]starlark.Value, len(items))
	for itemIndex := range items {
		item := items[itemIndex]
		statusVal, ok := item.Index(0).(starlark.Int)
		if !ok {
			return nil, errors.New("output status code must be integer")
		}
		statusInt, ok := statusVal.Int64()
		if !ok {
			return nil, errors.New("status code integer overflow")
		}
		out[int(statusInt)] = item.Index(1)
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
			items := dict.Items()
			rule := make(map[string][]string, len(items))
			for itemIndex := range items {
				entry := items[itemIndex]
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
