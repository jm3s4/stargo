package http

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	stdhttp "net/http"
	"net/url"
	"strings"
	"time"

	"go.starlark.net/starlark"
	"go.starlark.net/starlarkstruct"

	"github.com/ju4n97/stargo/internal/runtime"
)

// ResponseValue wraps an outbound HTTP response as an attribute-accessible Starlark value.
type ResponseValue struct {
	status  int
	ok      bool
	headers *starlark.Dict
	body    []byte
}

// String implements [Starlark.Value].
func (rv *ResponseValue) String() string {
	return fmt.Sprintf("<Response [%d]>", rv.status)
}

// Type implements [Starlark.Value].
func (rv *ResponseValue) Type() string {
	return "Response"
}

// Freeze implements [Starlark.Value].
func (rv *ResponseValue) Freeze() {
}

// Truth implements [Starlark.Value].
func (rv *ResponseValue) Truth() starlark.Bool {
	return starlark.Bool(rv.ok)
}

// Hash implements [Starlark.Value].
func (rv *ResponseValue) Hash() (uint32, error) {
	return 0, errors.New("unhashable type: Response")
}

// Attr implements [Starlark.Value].
func (rv *ResponseValue) Attr(name string) (starlark.Value, error) {
	switch name {
	case "status":
		return starlark.MakeInt(rv.status), nil
	case "ok":
		return starlark.Bool(rv.ok), nil
	case "headers":
		return rv.headers, nil
	case "json":
		return starlark.NewBuiltin(
			"Response.json",
			func(thread *starlark.Thread, builtin *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
				if err := starlark.UnpackArgs(builtin.Name(), args, kwargs); err != nil {
					return nil, err
				}
				var decoded any
				decoder := json.NewDecoder(bytes.NewReader(rv.body))
				decoder.UseNumber()
				if err := decoder.Decode(&decoded); err != nil {
					return nil, fmt.Errorf("invalid JSON: %w", err)
				}
				return runtime.ToStarlarkValue(decoded)
			},
		), nil
	case "text":
		return starlark.NewBuiltin(
			"Response.text",
			func(thread *starlark.Thread, builtin *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
				if err := starlark.UnpackArgs(builtin.Name(), args, kwargs); err != nil {
					return nil, err
				}
				return starlark.String(string(rv.body)), nil
			},
		), nil
	case "bytes":
		return starlark.NewBuiltin(
			"Response.bytes",
			func(thread *starlark.Thread, builtin *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
				if err := starlark.UnpackArgs(builtin.Name(), args, kwargs); err != nil {
					return nil, err
				}
				return starlark.Bytes(string(rv.body)), nil
			},
		), nil
	default:
		return nil, nil
	}
}

// AttrNames implements [Starlark.Value].
func (rv *ResponseValue) AttrNames() []string {
	return []string{"status", "ok", "headers", "json", "text", "bytes"}
}

// ClientValue represents a pre-configured HTTP client sharing a base URL, timeouts, and headers.
type ClientValue struct {
	baseURL        string
	defaultHeaders map[string]string
	defaultTimeout time.Duration
	httpClient     *stdhttp.Client
}

// String implements [Starlark.Value].
func (cv *ClientValue) String() string {
	return fmt.Sprintf("<Client base_url=%q>", cv.baseURL)
}

// Type implements [Starlark.Value].
func (cv *ClientValue) Type() string {
	return "Client"
}

// Freeze implements [Starlark.Value].
func (cv *ClientValue) Freeze() {
}

// Truth implements [Starlark.Value].
func (cv *ClientValue) Truth() starlark.Bool {
	return starlark.True
}

// Hash implements [Starlark.Value].
func (cv *ClientValue) Hash() (uint32, error) {
	return 0, errors.New("unhashable type: Client")
}

// Attr implements [Starlark.Value].
func (cv *ClientValue) Attr(name string) (starlark.Value, error) {
	switch name {
	case "get", "post", "put", "patch", "delete":
		return newClientVerbBuiltin(cv, strings.ToUpper(name)), nil
	case "request":
		return newClientRequestBuiltin(cv), nil
	default:
		return nil, nil
	}
}

// AttrNames implements [Starlark.Value].
func (cv *ClientValue) AttrNames() []string {
	return []string{"get", "post", "put", "patch", "delete", "request"}
}

// Module exports the strict Starlark environment for @std//http.star.
func Module() starlark.StringDict {
	members := starlark.StringDict{
		// Outbound request methods
		"get":     newGlobalVerbBuiltin("GET"),
		"post":    newGlobalVerbBuiltin("POST"),
		"put":     newGlobalVerbBuiltin("PUT"),
		"patch":   newGlobalVerbBuiltin("PATCH"),
		"delete":  newGlobalVerbBuiltin("DELETE"),
		"request": starlark.NewBuiltin("http.request", builtinGlobalRequest),
		"client":  starlark.NewBuiltin("http.client", builtinClientConstructor),

		// Status text helper
		"status_text": starlark.NewBuiltin("http.status_text", builtinStatusText),
	}

	// Register all IANA status codes, HTTP methods, and standard headers
	registerConstants(members)

	return starlark.StringDict{
		"http": starlarkstruct.FromStringDict(starlark.String("http"), members),
	}
}

func newGlobalVerbBuiltin(method string) *starlark.Builtin {
	return starlark.NewBuiltin(
		"http."+strings.ToLower(method),
		func(thread *starlark.Thread, builtin *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
			return executeCall(thread, builtin.Name(), nil, method, args, kwargs)
		},
	)
}

func builtinGlobalRequest(
	thread *starlark.Thread,
	builtin *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var method, targetURL string
	var bodyVal, headersVal, queryVal starlark.Value
	var timeoutStr string

	if err := starlark.UnpackArgs(builtin.Name(), args, kwargs,
		"method", &method,
		"url", &targetURL,
		"body?", &bodyVal,
		"headers?", &headersVal,
		"query?", &queryVal,
		"timeout?", &timeoutStr,
	); err != nil {
		return nil, err
	}

	return executeRawRequest(thread, nil, method, targetURL, bodyVal, headersVal, queryVal, timeoutStr)
}

func newClientVerbBuiltin(client *ClientValue, method string) *starlark.Builtin {
	return starlark.NewBuiltin(
		"Client."+strings.ToLower(method),
		func(thread *starlark.Thread, builtin *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
			return executeCall(thread, builtin.Name(), client, method, args, kwargs)
		},
	)
}

func newClientRequestBuiltin(client *ClientValue) *starlark.Builtin {
	return starlark.NewBuiltin(
		"Client.request",
		func(thread *starlark.Thread, builtin *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
			var method, targetURL string
			var bodyVal, headersVal, queryVal starlark.Value
			var timeoutStr string

			if err := starlark.UnpackArgs(builtin.Name(), args, kwargs,
				"method", &method,
				"url", &targetURL,
				"body?", &bodyVal,
				"headers?", &headersVal,
				"query?", &queryVal,
				"timeout?", &timeoutStr,
			); err != nil {
				return nil, err
			}

			return executeRawRequest(thread, client, method, targetURL, bodyVal, headersVal, queryVal, timeoutStr)
		},
	)
}

func builtinClientConstructor(
	thread *starlark.Thread,
	builtin *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var baseURL string
	var headersVal starlark.Value
	var timeoutStr string

	if err := starlark.UnpackArgs(builtin.Name(), args, kwargs,
		"base_url?", &baseURL,
		"headers?", &headersVal,
		"timeout?", &timeoutStr,
	); err != nil {
		return nil, err
	}

	defaultTimeout := 15 * time.Second
	if timeoutStr != "" {
		d, err := time.ParseDuration(timeoutStr)
		if err != nil {
			return nil, fmt.Errorf("http.client: invalid timeout %q: %w", timeoutStr, err)
		}
		defaultTimeout = d
	}

	headers := make(map[string]string)
	if headersVal != nil && headersVal != starlark.None {
		dict, ok := headersVal.(*starlark.Dict)
		if !ok {
			return nil, errors.New("http.client: headers must be a dictionary")
		}
		for _, item := range dict.Items() {
			k := asString(item.Index(0))
			v := asString(item.Index(1))
			headers[strings.ToLower(k)] = v
		}
	}

	return &ClientValue{
		baseURL:        strings.TrimRight(baseURL, "/"),
		defaultHeaders: headers,
		defaultTimeout: defaultTimeout,
		httpClient:     &stdhttp.Client{},
	}, nil
}

func builtinStatusText(
	thread *starlark.Thread,
	builtin *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var code int
	if err := starlark.UnpackArgs(builtin.Name(), args, kwargs, "code", &code); err != nil {
		return nil, err
	}
	return starlark.String(stdhttp.StatusText(code)), nil
}

func executeCall(
	thread *starlark.Thread,
	funcName string,
	client *ClientValue,
	method string,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var targetURL string
	var bodyVal, headersVal, queryVal starlark.Value
	var timeoutStr string

	switch method {
	case "GET", "DELETE":
		if err := starlark.UnpackArgs(funcName, args, kwargs,
			"url", &targetURL,
			"headers?", &headersVal,
			"query?", &queryVal,
			"timeout?", &timeoutStr,
		); err != nil {
			return nil, err
		}
	default:
		if err := starlark.UnpackArgs(funcName, args, kwargs,
			"url", &targetURL,
			"body?", &bodyVal,
			"headers?", &headersVal,
			"timeout?", &timeoutStr,
		); err != nil {
			return nil, err
		}
	}

	return executeRawRequest(thread, client, method, targetURL, bodyVal, headersVal, queryVal, timeoutStr)
}

func executeRawRequest(
	thread *starlark.Thread,
	client *ClientValue,
	method, rawURL string,
	bodyVal, headersVal, queryVal starlark.Value,
	timeoutStr string,
) (starlark.Value, error) {
	finalURL := rawURL
	if client != nil && client.baseURL != "" && !strings.HasPrefix(rawURL, "http://") && !strings.HasPrefix(rawURL, "https://") {
		finalURL = client.baseURL + "/" + strings.TrimPrefix(rawURL, "/")
	}

	parsedURL, err := url.Parse(finalURL)
	if err != nil {
		return nil, fmt.Errorf("http: invalid URL %q: %w", finalURL, err)
	}

	// Append query parameters
	if queryVal != nil && queryVal != starlark.None {
		dict, ok := queryVal.(*starlark.Dict)
		if !ok {
			return nil, errors.New("http: query must be a dictionary")
		}
		q := parsedURL.Query()
		for _, item := range dict.Items() {
			k := asString(item.Index(0))
			v := asString(item.Index(1))
			q.Set(k, v)
		}
		parsedURL.RawQuery = q.Encode()
	}

	// Prepare request payload
	var bodyReader io.Reader
	contentType := ""

	if bodyVal != nil && bodyVal != starlark.None {
		switch b := bodyVal.(type) {
		case starlark.String:
			bodyReader = strings.NewReader(b.GoString())
		case starlark.Bytes:
			bodyReader = bytes.NewReader([]byte(b))
		case *starlark.Dict, *starlark.List:
			goVal, err := runtime.ToGoValue(b)
			if err != nil {
				return nil, fmt.Errorf("http: serialize body: %w", err)
			}
			encoded, err := json.Marshal(goVal)
			if err != nil {
				return nil, fmt.Errorf("http: serialize body to JSON: %w", err)
			}
			bodyReader = bytes.NewReader(encoded)
			contentType = "application/json"
		default:
			return nil, fmt.Errorf("http: unsupported body type: %s", bodyVal.Type())
		}
	}

	timeout := 15 * time.Second
	if client != nil {
		timeout = client.defaultTimeout
	}
	if timeoutStr != "" {
		t, err := time.ParseDuration(timeoutStr)
		if err != nil {
			return nil, fmt.Errorf("http: invalid timeout %q: %w", timeoutStr, err)
		}
		timeout = t
	}

	baseCtx := context.Background()
	if threadCtx, ok := runtime.ContextFromThread(thread); ok && threadCtx != nil {
		baseCtx = threadCtx
	}

	ctx, cancel := context.WithTimeout(baseCtx, timeout)
	defer cancel()

	req, err := stdhttp.NewRequestWithContext(ctx, method, parsedURL.String(), bodyReader)
	if err != nil {
		return nil, fmt.Errorf("http: construct request: %w", err)
	}

	// Set default client headers
	if client != nil {
		for k, v := range client.defaultHeaders {
			req.Header.Set(k, v)
		}
	}

	// Set request headers
	if headersVal != nil && headersVal != starlark.None {
		dict, ok := headersVal.(*starlark.Dict)
		if !ok {
			return nil, errors.New("http: headers must be a dictionary")
		}
		for _, item := range dict.Items() {
			k := asString(item.Index(0))
			v := asString(item.Index(1))
			req.Header.Set(k, v)
		}
	}

	if contentType != "" && req.Header.Get("Content-Type") == "" {
		req.Header.Set("Content-Type", contentType)
	}

	httpDoer := stdhttp.DefaultClient
	if client != nil && client.httpClient != nil {
		httpDoer = client.httpClient
	}

	resp, err := httpDoer.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http: request failed: %w", err)
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("http: read response body: %w", err)
	}

	respHeaders := starlark.NewDict(len(resp.Header))
	for k, v := range resp.Header {
		if len(v) > 0 {
			_ = respHeaders.SetKey(starlark.String(strings.ToLower(k)), starlark.String(v[0]))
		}
	}

	return &ResponseValue{
		status:  resp.StatusCode,
		ok:      resp.StatusCode >= 200 && resp.StatusCode < 300,
		headers: respHeaders,
		body:    bodyBytes,
	}, nil
}

func registerConstants(members starlark.StringDict) {
	// 1xx Informational
	members["STATUS_CONTINUE"] = starlark.MakeInt(100)
	members["STATUS_SWITCHING_PROTOCOLS"] = starlark.MakeInt(101)
	members["STATUS_PROCESSING"] = starlark.MakeInt(102)
	members["STATUS_EARLY_HINTS"] = starlark.MakeInt(103)

	// 2xx Success
	members["STATUS_OK"] = starlark.MakeInt(200)
	members["STATUS_CREATED"] = starlark.MakeInt(201)
	members["STATUS_ACCEPTED"] = starlark.MakeInt(202)
	members["STATUS_NON_AUTHORITATIVE_INFO"] = starlark.MakeInt(203)
	members["STATUS_NO_CONTENT"] = starlark.MakeInt(204)
	members["STATUS_RESET_CONTENT"] = starlark.MakeInt(205)
	members["STATUS_PARTIAL_CONTENT"] = starlark.MakeInt(206)
	members["STATUS_MULTI_STATUS"] = starlark.MakeInt(207)
	members["STATUS_ALREADY_REPORTED"] = starlark.MakeInt(208)
	members["STATUS_IM_USED"] = starlark.MakeInt(226)

	// 3xx Redirection
	members["STATUS_MULTIPLE_CHOICES"] = starlark.MakeInt(300)
	members["STATUS_MOVED_PERMANENTLY"] = starlark.MakeInt(301)
	members["STATUS_FOUND"] = starlark.MakeInt(302)
	members["STATUS_SEE_OTHER"] = starlark.MakeInt(303)
	members["STATUS_NOT_MODIFIED"] = starlark.MakeInt(304)
	members["STATUS_USE_PROXY"] = starlark.MakeInt(305)
	members["STATUS_TEMPORARY_REDIRECT"] = starlark.MakeInt(307)
	members["STATUS_PERMANENT_REDIRECT"] = starlark.MakeInt(308)

	// 4xx Client error
	members["STATUS_BAD_REQUEST"] = starlark.MakeInt(400)
	members["STATUS_UNAUTHORIZED"] = starlark.MakeInt(401)
	members["STATUS_PAYMENT_REQUIRED"] = starlark.MakeInt(402)
	members["STATUS_FORBIDDEN"] = starlark.MakeInt(403)
	members["STATUS_NOT_FOUND"] = starlark.MakeInt(404)
	members["STATUS_METHOD_NOT_ALLOWED"] = starlark.MakeInt(405)
	members["STATUS_NOT_ACCEPTABLE"] = starlark.MakeInt(406)
	members["STATUS_PROXY_AUTH_REQUIRED"] = starlark.MakeInt(407)
	members["STATUS_REQUEST_TIMEOUT"] = starlark.MakeInt(408)
	members["STATUS_CONFLICT"] = starlark.MakeInt(409)
	members["STATUS_GONE"] = starlark.MakeInt(410)
	members["STATUS_LENGTH_REQUIRED"] = starlark.MakeInt(411)
	members["STATUS_PRECONDITION_FAILED"] = starlark.MakeInt(412)
	members["STATUS_PAYLOAD_TOO_LARGE"] = starlark.MakeInt(413)
	members["STATUS_REQUEST_ENTITY_TOO_LARGE"] = starlark.MakeInt(413)
	members["STATUS_REQUEST_URI_TOO_LONG"] = starlark.MakeInt(414)
	members["STATUS_UNSUPPORTED_MEDIA_TYPE"] = starlark.MakeInt(415)
	members["STATUS_REQUESTED_RANGE_NOT_SATISFIABLE"] = starlark.MakeInt(416)
	members["STATUS_EXPECTATION_FAILED"] = starlark.MakeInt(417)
	members["STATUS_TEAPOT"] = starlark.MakeInt(418)
	members["STATUS_MISDIRECTED_REQUEST"] = starlark.MakeInt(421)
	members["STATUS_UNPROCESSABLE_ENTITY"] = starlark.MakeInt(422)
	members["STATUS_LOCKED"] = starlark.MakeInt(423)
	members["STATUS_FAILED_DEPENDENCY"] = starlark.MakeInt(424)
	members["STATUS_TOO_EARLY"] = starlark.MakeInt(425)
	members["STATUS_UPGRADE_REQUIRED"] = starlark.MakeInt(426)
	members["STATUS_PRECONDITION_REQUIRED"] = starlark.MakeInt(428)
	members["STATUS_TOO_MANY_REQUESTS"] = starlark.MakeInt(429)
	members["STATUS_REQUEST_HEADER_FIELDS_TOO_LARGE"] = starlark.MakeInt(431)
	members["STATUS_UNAVAILABLE_FOR_LEGAL_REASONS"] = starlark.MakeInt(451)

	// 5xx Server error
	members["STATUS_INTERNAL_SERVER_ERROR"] = starlark.MakeInt(500)
	members["STATUS_NOT_IMPLEMENTED"] = starlark.MakeInt(501)
	members["STATUS_BAD_GATEWAY"] = starlark.MakeInt(502)
	members["STATUS_SERVICE_UNAVAILABLE"] = starlark.MakeInt(503)
	members["STATUS_GATEWAY_TIMEOUT"] = starlark.MakeInt(504)
	members["STATUS_HTTP_VERSION_NOT_SUPPORTED"] = starlark.MakeInt(505)
	members["STATUS_VARIANT_ALSO_NEGOTIATES"] = starlark.MakeInt(506)
	members["STATUS_INSUFFICIENT_STORAGE"] = starlark.MakeInt(507)
	members["STATUS_LOOP_DETECTED"] = starlark.MakeInt(508)
	members["STATUS_NOT_EXTENDED"] = starlark.MakeInt(510)
	members["STATUS_NETWORK_AUTHENTICATION_REQUIRED"] = starlark.MakeInt(511)

	// Method constants
	members["METHOD_GET"] = starlark.String("GET")
	members["METHOD_POST"] = starlark.String("POST")
	members["METHOD_PUT"] = starlark.String("PUT")
	members["METHOD_PATCH"] = starlark.String("PATCH")
	members["METHOD_DELETE"] = starlark.String("DELETE")
	members["METHOD_OPTIONS"] = starlark.String("OPTIONS")
	members["METHOD_HEAD"] = starlark.String("HEAD")
	members["METHOD_CONNECT"] = starlark.String("CONNECT")
	members["METHOD_TRACE"] = starlark.String("TRACE")

	// Header constants
	members["HEADER_AUTHORIZATION"] = starlark.String("authorization")
	members["HEADER_CONTENT_TYPE"] = starlark.String("content-type")
	members["HEADER_ACCEPT"] = starlark.String("accept")
	members["HEADER_USER_AGENT"] = starlark.String("user-agent")
	members["HEADER_RETRY_AFTER"] = starlark.String("retry-after")
	members["HEADER_IF_NONE_MATCH"] = starlark.String("if-none-match")
	members["HEADER_ETAG"] = starlark.String("etag")
	members["HEADER_LOCATION"] = starlark.String("location")
}

func asString(v starlark.Value) string {
	if s, ok := v.(starlark.String); ok {
		return s.GoString()
	}
	return v.String()
}
