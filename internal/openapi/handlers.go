package openapi

import (
	"errors"
	"fmt"
	stdhttp "net/http"
	"net/http/httptest"

	"go.starlark.net/starlark"
)

// Format specifies the serialization format for OpenAPI documents.
type Format int

const (
	// FormatJSON renders specifications in JavaScript Object Notation.
	FormatJSON Format = iota
	// FormatYAML renders specifications in YAML Ain't Markup Language.
	FormatYAML
)

// SpecHandler is a route handler representing an OpenAPI specification endpoint.
type SpecHandler struct {
	Format Format
}

// String implements [starlark.Value].
func (h *SpecHandler) String() string {
	return "<openapi.spec_handler>"
}

// Type implements [starlark.Value].
func (h *SpecHandler) Type() string {
	return "SpecHandler"
}

// Freeze implements [starlark.Value].
func (h *SpecHandler) Freeze() {}

// Truth implements [starlark.Value].
func (h *SpecHandler) Truth() starlark.Bool {
	return starlark.True
}

// Hash implements [starlark.Value].
func (h *SpecHandler) Hash() (uint32, error) {
	return 0, errors.New("unhashable type: SpecHandler")
}

// Name implements [starlark.Callable].
func (h *SpecHandler) Name() string {
	return "openapi.spec_handler"
}

// CallInternal implements [starlark.Callable] as a no-op fallback when executed outside the HTTP server.
func (h *SpecHandler) CallInternal(
	thread *starlark.Thread,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	return starlark.None, nil
}

// PortalType identifies an embedded documentation UI.
type PortalType int

const (
	// PortalScalar renders the Scalar interactive API reference.
	PortalScalar PortalType = iota
	// PortalSwagger renders the Swagger UI testing console.
	PortalSwagger
	// PortalRedoc renders the Redoc three-panel documentation reader.
	PortalRedoc
	// PortalElements renders the Stoplight Elements API component viewer.
	PortalElements
	// PortalCustom renders a user-supplied Go HTML template.
	PortalCustom
)

// UIHandler is a route handler representing an embedded documentation UI endpoint.
type UIHandler struct {
	Portal   PortalType
	SpecURL  string
	Title    string
	Template string
}

// String implements [starlark.Value].
func (h *UIHandler) String() string {
	return "<openapi.ui_handler>"
}

// Type implements [starlark.Value].
func (h *UIHandler) Type() string {
	return "UIHandler"
}

// Freeze implements [starlark.Value].
func (h *UIHandler) Freeze() {}

// Truth implements [starlark.Value].
func (h *UIHandler) Truth() starlark.Bool {
	return starlark.True
}

// Hash implements [starlark.Value].
func (h *UIHandler) Hash() (uint32, error) {
	return 0, errors.New("unhashable type: UIHandler")
}

// Name implements [starlark.Callable].
func (h *UIHandler) Name() string {
	return "openapi.ui_handler"
}

// CallInternal implements [starlark.Callable], returning rendered HTML for procedural invocation and testing.
func (h *UIHandler) CallInternal(
	thread *starlark.Thread,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	nativeHandler, err := h.HTTPHandler()
	if err != nil {
		return nil, err
	}

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(stdhttp.MethodGet, "/docs", nil)
	nativeHandler.ServeHTTP(rec, req)

	headers := starlark.NewDict(1)
	if err := headers.SetKey(starlark.String("content-type"), starlark.String("text/html; charset=utf-8")); err != nil {
		return nil, err
	}

	return starlark.Tuple{
		starlark.MakeInt(rec.Code),
		starlark.String(rec.Body.String()),
		headers,
	}, nil
}

// HTTPHandler constructs the underlying net/http Handler for the UI portal.
func (h *UIHandler) HTTPHandler() (stdhttp.Handler, error) {
	switch h.Portal {
	case PortalScalar:
		return Scalar(h.SpecURL, h.Title), nil
	case PortalSwagger:
		return Swagger(h.SpecURL, h.Title), nil
	case PortalRedoc:
		return Redoc(h.SpecURL, h.Title), nil
	case PortalElements:
		return Elements(h.SpecURL, h.Title), nil
	case PortalCustom:
		return Custom(h.Template, h.SpecURL, h.Title)
	default:
		return nil, fmt.Errorf("unsupported portal type: %v", h.Portal)
	}
}
