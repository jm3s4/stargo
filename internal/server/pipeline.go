package server

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	stdhttp "net/http"
	"slices"
	"strings"
	"time"

	"go.starlark.net/starlark"

	"github.com/ju4n97/stargo/internal/app"
	"github.com/ju4n97/stargo/internal/i18n"
	"github.com/ju4n97/stargo/internal/runtime"
	core "github.com/ju4n97/stargo/internal/schema"
	"github.com/ju4n97/stargo/internal/stdlib/problem"
	stdlibschema "github.com/ju4n97/stargo/internal/stdlib/schema"
	"github.com/ju4n97/stargo/internal/stdlib/stream"
)

// Pipeline executes request decoding, contract coercion, Starlark evaluation, and egress masking.
type Pipeline struct {
	engine      *runtime.Engine
	bundle      *i18n.Bundle
	maxBodySize int64
}

// NewPipeline creates a request execution pipeline.
func NewPipeline(engine *runtime.Engine, bundle *i18n.Bundle, maxBodySize int64) *Pipeline {
	if bundle == nil {
		bundle = i18n.DefaultBundle()
	}
	if maxBodySize <= 0 {
		maxBodySize = 10 * 1000 * 1000
	}
	return &Pipeline{
		engine:      engine,
		bundle:      bundle,
		maxBodySize: maxBodySize,
	}
}

// ServeEndpoint runs the full execution lifecycle for a matched route.
func (p *Pipeline) ServeEndpoint(w stdhttp.ResponseWriter, r *stdhttp.Request, ep *app.Endpoint, pathParams map[string]any) {
	reqTime := time.Now().UTC()

	// Body size boundary enforcement
	if r.ContentLength > p.maxBodySize {
		p.writeProblem(w, r, stdhttp.StatusRequestEntityTooLarge, fmt.Sprintf("request body exceeds limit of %d bytes", p.maxBodySize), nil)
		return
	}

	bodyReader := io.LimitReader(r.Body, p.maxBodySize+1)
	rawBody, err := io.ReadAll(bodyReader)
	if err != nil {
		p.writeProblem(w, r, stdhttp.StatusBadRequest, "failed to read request body", nil)
		return
	}
	if int64(len(rawBody)) > p.maxBodySize {
		p.writeProblem(w, r, stdhttp.StatusRequestEntityTooLarge, fmt.Sprintf("request body exceeds limit of %d bytes", p.maxBodySize), nil)
		return
	}

	// Decode body
	var decodedBody any
	if len(rawBody) > 0 {
		ct := r.Header.Get("Content-Type")
		if strings.HasPrefix(ct, "application/json") || ct == "" {
			dec := json.NewDecoder(bytes.NewReader(rawBody))
			dec.UseNumber()
			if err := dec.Decode(&decodedBody); err != nil {
				p.writeProblem(w, r, stdhttp.StatusBadRequest, "Malformed JSON request body", nil)
				return
			}
		} else {
			decodedBody = string(rawBody)
		}
	}

	// Extract query
	queryParams := make(map[string]any, len(r.URL.Query()))
	for k, v := range r.URL.Query() {
		if len(v) == 1 {
			queryParams[k] = v[0]
		} else if len(v) > 1 {
			items := make([]any, len(v))
			for i, item := range v {
				items[i] = item
			}
			queryParams[k] = items
		}
	}

	// Ingress validation & coercion
	var violations []core.InvalidParam
	coercedPath := p.processCoordinate(ep.Input != nil, ep.Input, "path", pathParams, &violations)
	coercedQuery := p.processCoordinate(ep.Input != nil, ep.Input, "query", queryParams, &violations)
	coercedBody := p.processCoordinate(ep.Input != nil, ep.Input, "body", decodedBody, &violations)

	if len(violations) > 0 {
		p.writeProblem(w, r, stdhttp.StatusUnprocessableEntity, "Request failed schema validation constraints", violations)
		return
	}

	// Build Starlark execution context
	starBody, err := runtime.ToStarlarkValue(coercedBody)
	if err != nil {
		p.writeProblem(w, r, stdhttp.StatusInternalServerError, "failed to marshal body to Starlark", nil)
		return
	}

	ctxVal, err := NewContextValue(r, coercedPath.(map[string]any), coercedQuery.(map[string]any), starBody, nil, reqTime)
	if err != nil {
		p.writeProblem(w, r, stdhttp.StatusInternalServerError, "failed to construct context", nil)
		return
	}

	// Chain middlewares around the final handler
	handlerChain := composeMiddlewares(ep.Middlewares, ep.Handler)

	// Execute handler chain
	result, err := p.engine.Exec(r.Context(), handlerChain, starlark.Tuple{ctxVal}, nil)
	if err != nil {
		p.writeProblem(w, r, stdhttp.StatusInternalServerError, err.Error(), nil)
		return
	}

	// Unpack and dispatch response
	status, payloadVal, headers := p.unpackResult(result)

	if prob, ok := problem.ExtractProblem(payloadVal); ok {
		p.writeProblemObject(w, prob)
		return
	}

	if streamVal, ok := stream.ExtractStream(payloadVal); ok {
		for k, v := range headers {
			w.Header().Set(k, v)
		}
		_ = streamVal.WriteResponse(w, r)
		return
	}

	// Egress schema masking
	var finalPayload any
	if payloadVal != nil && payloadVal != starlark.None {
		goPayload, err := runtime.ToGoValue(payloadVal)
		if err != nil {
			p.writeProblem(w, r, stdhttp.StatusInternalServerError, "failed to serialize response", nil)
			return
		}

		if ep.Output != nil {
			if schemaVal, ok := ep.Output[status]; ok {
				if targetSchema, err := stdlibschema.ExtractSchema(schemaVal); err == nil {
					goPayload = targetSchema.Mask(goPayload)
				}
			}
		}
		finalPayload = goPayload
	}

	p.writeResponse(w, status, finalPayload, headers)
}

// composeMiddlewares wraps the endpoint handler with middleware functions from right to left.
func composeMiddlewares(mws []starlark.Callable, finalHandler starlark.Callable) starlark.Callable {
	if len(mws) == 0 {
		return finalHandler
	}

	current := finalHandler
	for _, mw := range slices.Backward(mws) {
		next := current
		current = starlark.NewBuiltin(
			"middleware_step",
			func(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
				if len(args) == 0 {
					return nil, errors.New("middleware expected request context")
				}
				ctxArg := args[0]

				nextBuiltin := starlark.NewBuiltin(
					"next",
					func(t *starlark.Thread, _ *starlark.Builtin, nextArgs starlark.Tuple, _ []starlark.Tuple) (starlark.Value, error) {
						arg := ctxArg
						if len(nextArgs) > 0 {
							arg = nextArgs[0]
						}
						return starlark.Call(t, next, starlark.Tuple{arg}, nil)
					},
				)

				return starlark.Call(thread, mw, starlark.Tuple{ctxArg, nextBuiltin}, nil)
			},
		)
	}
	return current
}

// processCoordinate applies coercion and validates constraints for a specific ingress coordinate.
func (p *Pipeline) processCoordinate(
	hasInput bool,
	input *app.IngressContract,
	coord string,
	val any,
	violations *[]core.InvalidParam,
) any {
	if !hasInput || input == nil {
		return val
	}

	var s core.Schema
	switch coord {
	case "path":
		s = input.Path
	case "query":
		s = input.Query
	case "body":
		s = input.Body
	}

	if s == nil {
		return val
	}

	coerced, err := s.Coerce(val)
	if err != nil {
		*violations = append(*violations, s.Validate(val, coord)...)
		return val
	}

	*violations = append(*violations, s.Validate(coerced, coord)...)
	return coerced
}

// unpackResult normalizes handler returns into status, payload, and headers.
func (p *Pipeline) unpackResult(val starlark.Value) (int, starlark.Value, map[string]string) {
	if val == nil || val == starlark.None {
		return stdhttp.StatusOK, starlark.None, nil
	}
	if _, ok := problem.ExtractProblem(val); ok {
		return stdhttp.StatusOK, val, nil
	}
	if tuple, ok := val.(starlark.Tuple); ok {
		status := stdhttp.StatusOK
		if len(tuple) > 0 {
			if s, ok := tuple[0].(starlark.Int); ok {
				v, _ := s.Int64()
				status = int(v)
			}
		}
		var payload starlark.Value = starlark.None
		if len(tuple) > 1 {
			payload = tuple[1]
		}
		var headers map[string]string
		if len(tuple) > 2 {
			if dict, ok := tuple[2].(*starlark.Dict); ok {
				headers = make(map[string]string, dict.Len())
				for _, item := range dict.Items() {
					headers[item.Index(0).(starlark.String).GoString()] = item.Index(1).(starlark.String).GoString()
				}
			}
		}
		return status, payload, headers
	}
	if s, ok := val.(starlark.Int); ok {
		v, _ := s.Int64()
		return int(v), starlark.None, nil
	}
	return stdhttp.StatusOK, val, nil
}

// writeProblem formats an RFC 9457 Problem Details error.
func (p *Pipeline) writeProblem(w stdhttp.ResponseWriter, r *stdhttp.Request, status int, detail string, violations []core.InvalidParam) {
	locale := p.bundle.Negotiate(r.Header.Get("Accept-Language"))
	slug := strings.ToLower(strings.ReplaceAll(stdhttp.StatusText(status), " ", "_"))
	title := p.bundle.Translate(locale, "problem."+slug+".title", nil, stdhttp.StatusText(status))

	for i, v := range violations {
		violations[i].Reason = p.bundle.Translate(locale, v.Code, v.Params, v.Reason)
	}

	urnSlug := strings.ToLower(strings.ReplaceAll(stdhttp.StatusText(status), " ", "-"))
	prob := &problem.Problem{
		Status:  status,
		Title:   title,
		Detail:  detail,
		TypeURI: "urn:stargo:error:" + urnSlug,
	}
	if len(violations) > 0 {
		prob.Extensions = map[string]any{"invalid_params": violations}
	}
	p.writeProblemObject(w, prob)
}

// writeProblemObject serializes an RFC 9457 Problem Details payload to the response.
func (p *Pipeline) writeProblemObject(w stdhttp.ResponseWriter, prob *problem.Problem) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(prob.Status)
	_ = json.NewEncoder(w).Encode(prob.ToMap())
}

// writeResponse streams the payload as JSON or writes raw bytes for custom media types.
func (p *Pipeline) writeResponse(w stdhttp.ResponseWriter, status int, payload any, headers map[string]string) {
	for k, v := range headers {
		w.Header().Set(k, v)
	}
	if payload == nil {
		w.WriteHeader(status)
		return
	}

	ct := w.Header().Get("Content-Type")
	if ct == "" {
		ct = "application/json; charset=utf-8"
		w.Header().Set("Content-Type", ct)
	}

	w.WriteHeader(status)

	// Direct raw byte write: bypass JSON re-encoding if payload is already raw bytes
	switch v := payload.(type) {
	case []byte:
		_, _ = w.Write(v)
		return
	case json.RawMessage:
		_, _ = w.Write(v)
		return
	}

	// Non-JSON string payloads write directly
	if !strings.HasPrefix(ct, "application/json") && !strings.HasSuffix(ct, "+json") {
		if s, ok := payload.(string); ok {
			_, _ = io.WriteString(w, s)
			return
		}
	}

	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(payload)
}
