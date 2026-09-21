package openapi

import (
	"bytes"
	"fmt"
	"net/http"
	"sync"

	"go.starlark.net/starlark"
	"go.starlark.net/starlarkstruct"

	"github.com/ju4n97/stargo/internal/config"
	"github.com/ju4n97/stargo/internal/openapi"
	core "github.com/ju4n97/stargo/internal/schema"
	"github.com/ju4n97/stargo/internal/stdlib/app"
)

// Module exports the unified Starlark environment for @std//openapi.star.
func Module(targetApp *app.App, cfg config.OpenAPI, reg *core.Registry) starlark.StringDict {
	provider := &specProvider{
		targetApp: targetApp,
		cfg:       cfg,
		registry:  reg,
	}

	members := starlark.StringDict{
		"json":     starlark.NewBuiltin("openapi.json", provider.builtinJSON),
		"yaml":     starlark.NewBuiltin("openapi.yaml", provider.builtinYAML),
		"scalar":   starlark.NewBuiltin("openapi.scalar", builtinScalar),
		"swagger":  starlark.NewBuiltin("openapi.swagger", builtinSwagger),
		"redoc":    starlark.NewBuiltin("openapi.redoc", builtinRedoc),
		"elements": starlark.NewBuiltin("openapi.elements", builtinElements),
		"custom":   starlark.NewBuiltin("openapi.custom", builtinCustom),
	}

	return starlark.StringDict{
		"openapi": starlarkstruct.FromStringDict(starlark.String("openapi"), members),
	}
}

// specProvider coordinates compilation and ETag caching of the OpenAPI spec.
type specProvider struct {
	targetApp *app.App
	cfg       config.OpenAPI
	registry  *core.Registry

	once sync.Once
	doc  *openapi.Document
	err  error
}

// getDoc compiles the specification on first request after all routes are mounted.
func (p *specProvider) getDoc() (*openapi.Document, error) {
	p.once.Do(func() {
		var endpoints []*app.Endpoint
		if p.targetApp != nil {
			endpoints = p.targetApp.Endpoints()
		}
		comp := openapi.NewCompiler(p.cfg, p.registry)
		p.doc, p.err = comp.Compile(endpoints)
	})
	return p.doc, p.err
}

// builtinJSON serves the canonical OpenAPI 3.2 JSON document.
func (p *specProvider) builtinJSON(
	thread *starlark.Thread,
	b *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	return starlark.NewBuiltin(
		"openapi_json_handler",
		func(t *starlark.Thread, _ *starlark.Builtin, hArgs starlark.Tuple, _ []starlark.Tuple) (starlark.Value, error) {
			doc, err := p.getDoc()
			if err != nil {
				return nil, fmt.Errorf("compile openapi: %w", err)
			}

			headers := starlark.NewDict(2)
			_ = headers.SetKey(starlark.String("content-type"), starlark.String("application/json"))
			_ = headers.SetKey(starlark.String("etag"), starlark.String(doc.ETag()))

			return starlark.Tuple{
				starlark.MakeInt(http.StatusOK),
				starlark.String(string(doc.JSON())),
				headers,
			}, nil
		},
	), nil
}

// builtinYAML serves the formatted OpenAPI 3.2 YAML document.
func (p *specProvider) builtinYAML(
	thread *starlark.Thread,
	b *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	return starlark.NewBuiltin(
		"openapi_yaml_handler",
		func(t *starlark.Thread, _ *starlark.Builtin, hArgs starlark.Tuple, _ []starlark.Tuple) (starlark.Value, error) {
			doc, err := p.getDoc()
			if err != nil {
				return nil, fmt.Errorf("compile openapi: %w", err)
			}

			headers := starlark.NewDict(2)
			_ = headers.SetKey(starlark.String("content-type"), starlark.String("application/yaml"))
			_ = headers.SetKey(starlark.String("etag"), starlark.String(doc.ETag()))

			return starlark.Tuple{
				starlark.MakeInt(http.StatusOK),
				starlark.String(string(doc.YAML())),
				headers,
			}, nil
		},
	), nil
}

// builtinScalar renders the embedded Scalar interactive documentation portal.
func builtinScalar(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	specURL := "/openapi.json"
	title := "API Reference"
	if err := starlark.UnpackArgs(b.Name(), args, kwargs, "spec_url?", &specURL, "title?", &title); err != nil {
		return nil, err
	}
	return newHTMLHandler(openapi.Scalar(specURL, title)), nil
}

// builtinSwagger renders the embedded Swagger UI portal.
func builtinSwagger(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	specURL := "/openapi.json"
	title := "Swagger UI"
	if err := starlark.UnpackArgs(b.Name(), args, kwargs, "spec_url?", &specURL, "title?", &title); err != nil {
		return nil, err
	}
	return newHTMLHandler(openapi.Swagger(specURL, title)), nil
}

// builtinRedoc renders the embedded Redoc portal.
func builtinRedoc(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	specURL := "/openapi.json"
	title := "Redoc"
	if err := starlark.UnpackArgs(b.Name(), args, kwargs, "spec_url?", &specURL, "title?", &title); err != nil {
		return nil, err
	}
	return newHTMLHandler(openapi.Redoc(specURL, title)), nil
}

// builtinElements renders the embedded Stoplight Elements portal.
func builtinElements(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	specURL := "/openapi.json"
	title := "Elements"
	if err := starlark.UnpackArgs(b.Name(), args, kwargs, "spec_url?", &specURL, "title?", &title); err != nil {
		return nil, err
	}
	return newHTMLHandler(openapi.Elements(specURL, title)), nil
}

// builtinCustom renders a custom portal from a user-supplied HTML template.
func builtinCustom(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var tmplContent string
	specURL := "/openapi.json"
	title := "API Documentation"
	if err := starlark.UnpackArgs(b.Name(), args, kwargs, "template", &tmplContent, "spec_url?", &specURL, "title?", &title); err != nil {
		return nil, err
	}

	h, err := openapi.Custom(tmplContent, specURL, title)
	if err != nil {
		return nil, err
	}
	return newHTMLHandler(h), nil
}

// newHTMLHandler wraps an http.Handler into a Starlark callable returning an HTML response tuple.
func newHTMLHandler(handler http.Handler) starlark.Callable {
	return starlark.NewBuiltin(
		"openapi_ui_handler",
		func(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
			rec := &responseCapture{header: make(http.Header), body: new(bytes.Buffer)}
			req, _ := http.NewRequest(http.MethodGet, "/docs", nil)
			handler.ServeHTTP(rec, req)

			headers := starlark.NewDict(1)
			_ = headers.SetKey(starlark.String("content-type"), starlark.String("text/html; charset=utf-8"))

			return starlark.Tuple{
				starlark.MakeInt(http.StatusOK),
				starlark.String(rec.body.String()),
				headers,
			}, nil
		},
	)
}

// responseCapture buffers rendered template output bytes.
type responseCapture struct {
	header http.Header
	body   *bytes.Buffer
}

// Header implements [http.ResponseWriter].
func (r *responseCapture) Header() http.Header {
	return r.header
}

// Header implements [http.ResponseWriter].
func (r *responseCapture) Write(b []byte) (int, error) {
	return r.body.Write(b)
}

// Header implements [http.ResponseWriter].
func (r *responseCapture) WriteHeader(status int) {}
