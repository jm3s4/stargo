package server

import (
	"encoding/base64"
	"errors"
	"fmt"
	stdhttp "net/http"
	"strings"
	"time"

	"go.starlark.net/starlark"

	"github.com/ju4n97/stargo/internal/runtime"
	core "github.com/ju4n97/stargo/internal/schema"
)

// RequestContext encapsulates all incoming HTTP coordinates and metadata for a single request.
type RequestContext struct {
	Method    string
	Path      *starlark.Dict
	Query     *starlark.Dict
	Headers   *starlark.Dict
	Body      starlark.Value
	Files     *starlark.Dict
	Timestamp int64
	Now       string
	RawHeader stdhttp.Header
}

// ContextValue wraps RequestContext as an attribute-accessible Starlark value.
type ContextValue struct {
	rc *RequestContext
}

// String implements [Starlark.Value].
func (cv *ContextValue) String() string {
	return fmt.Sprintf("<Context %s>", cv.rc.Method)
}

// Type implements [Starlark.Value].
func (cv *ContextValue) Type() string {
	return "Context"
}

// Freeze implements [Starlark.Value].
func (cv *ContextValue) Freeze() {
}

// Truth implements [Starlark.Value].
func (cv *ContextValue) Truth() starlark.Bool {
	return starlark.True
}

// Hash implements [Starlark.Value].
func (cv *ContextValue) Hash() (uint32, error) {
	return 0, errors.New("unhashable type: Context")
}

// Attr implements [Starlark.Value].
func (cv *ContextValue) Attr(name string) (starlark.Value, error) {
	switch name {
	case "method":
		return starlark.String(cv.rc.Method), nil
	case "path":
		return cv.rc.Path, nil
	case "query":
		return cv.rc.Query, nil
	case "headers":
		return cv.rc.Headers, nil
	case "body":
		if cv.rc.Body == nil {
			return starlark.None, nil
		}
		return cv.rc.Body, nil
	case "files":
		return cv.rc.Files, nil
	case "timestamp":
		return starlark.MakeInt64(cv.rc.Timestamp), nil
	case "now":
		return starlark.String(cv.rc.Now), nil
	case "bearer_token":
		return starlark.NewBuiltin("Context.bearer_token", cv.builtinBearerToken), nil
	case "basic_auth":
		return starlark.NewBuiltin("Context.basic_auth", cv.builtinBasicAuth), nil
	default:
		return nil, nil
	}
}

// AttrNames implements [Starlark.Value].
func (cv *ContextValue) AttrNames() []string {
	return []string{"method", "path", "query", "headers", "body", "files", "timestamp", "now", "bearer_token", "basic_auth"}
}

func (cv *ContextValue) builtinBearerToken(
	thread *starlark.Thread,
	builtin *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	if err := starlark.UnpackArgs(builtin.Name(), args, kwargs); err != nil {
		return nil, err
	}

	authHeader := cv.rc.RawHeader.Get("Authorization")
	if authHeader == "" {
		return starlark.None, nil
	}

	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return starlark.None, nil
	}

	token := strings.TrimSpace(parts[1])
	if token == "" {
		return starlark.None, nil
	}

	return starlark.String(token), nil
}

func (cv *ContextValue) builtinBasicAuth(
	thread *starlark.Thread,
	builtin *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	if err := starlark.UnpackArgs(builtin.Name(), args, kwargs); err != nil {
		return nil, err
	}

	authHeader := cv.rc.RawHeader.Get("Authorization")
	if authHeader == "" {
		return starlark.Tuple{starlark.String(""), starlark.String(""), starlark.Bool(false)}, nil
	}

	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Basic") {
		return starlark.Tuple{starlark.String(""), starlark.String(""), starlark.Bool(false)}, nil
	}

	decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(parts[1]))
	if err != nil {
		//nolint:nilerr // Malformed Basic Auth is represented by the returned ok=false value.
		return starlark.Tuple{
			starlark.String(""),
			starlark.String(""),
			starlark.Bool(false),
		}, nil
	}

	user, pass, ok := strings.Cut(string(decoded), ":")
	if !ok {
		return starlark.Tuple{starlark.String(""), starlark.String(""), starlark.Bool(false)}, nil
	}

	return starlark.Tuple{starlark.String(user), starlark.String(pass), starlark.Bool(true)}, nil
}

// NewContextValue constructs an initialized ContextValue wrapping incoming request data.
func NewContextValue(
	req *stdhttp.Request,
	pathParams map[string]any,
	queryParams map[string]any,
	bodyVal starlark.Value,
	files map[string]*core.FileDescriptor,
	frozenTime time.Time,
) (*ContextValue, error) {
	if frozenTime.IsZero() {
		frozenTime = time.Now().UTC()
	}

	// Lowercase headers map per RFC 9110
	headersDict := starlark.NewDict(len(req.Header))
	for k, v := range req.Header {
		if len(v) > 0 {
			_ = headersDict.SetKey(starlark.String(strings.ToLower(k)), starlark.String(v[0]))
		}
	}

	pathDict := starlark.NewDict(len(pathParams))
	for k, v := range pathParams {
		starVal, err := runtime.ToStarlarkValue(v)
		if err != nil {
			return nil, fmt.Errorf("context: path param %q: %w", k, err)
		}
		_ = pathDict.SetKey(starlark.String(k), starVal)
	}

	queryDict := starlark.NewDict(len(queryParams))
	for k, v := range queryParams {
		starVal, err := runtime.ToStarlarkValue(v)
		if err != nil {
			return nil, fmt.Errorf("context: query param %q: %w", k, err)
		}
		_ = queryDict.SetKey(starlark.String(k), starVal)
	}

	filesDict := starlark.NewDict(len(files))
	for k, f := range files {
		starVal, err := runtime.ToStarlarkValue(f)
		if err != nil {
			return nil, fmt.Errorf("context: file %q: %w", k, err)
		}
		_ = filesDict.SetKey(starlark.String(k), starVal)
	}

	rc := &RequestContext{
		Method:    strings.ToUpper(req.Method),
		Path:      pathDict,
		Query:     queryDict,
		Headers:   headersDict,
		Body:      bodyVal,
		Files:     filesDict,
		Timestamp: frozenTime.Unix(),
		Now:       frozenTime.Format(time.RFC3339),
		RawHeader: req.Header,
	}

	return &ContextValue{rc: rc}, nil
}
