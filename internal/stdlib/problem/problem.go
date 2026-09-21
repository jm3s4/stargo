package problem

import (
	"errors"
	"fmt"
	"maps"
	"net/http"
	"strings"

	"go.starlark.net/starlark"
	"go.starlark.net/starlarkstruct"

	"github.com/ju4n97/stargo/internal/runtime"
)

// Problem represents an RFC 9457 Problem Details error payload.
type Problem struct {
	Status     int
	Title      string
	Detail     string
	TypeURI    string
	Instance   string
	Extensions map[string]any
}

// ToMap converts the Problem into a serializable JSON map.
func (p *Problem) ToMap() map[string]any {
	out := make(map[string]any, 4+len(p.Extensions))
	out["status"] = p.Status
	out["title"] = p.Title
	out["type"] = p.TypeURI
	if p.Detail != "" {
		out["detail"] = p.Detail
	}
	if p.Instance != "" {
		out["instance"] = p.Instance
	}
	maps.Copy(out, p.Extensions)
	return out
}

// Value wraps a Problem as an immutable, attribute-accessible Starlark value.
type Value struct {
	Problem *Problem
}

// String implements [Starlark.Value].
func (pv *Value) String() string {
	return fmt.Sprintf("<problem %d %q>", pv.Problem.Status, pv.Problem.Title)
}

// Type implements [Starlark.Value].
func (pv *Value) Type() string {
	return "Problem"
}

// Freeze implements [Starlark.Value].
func (pv *Value) Freeze() {
}

// Truth implements [Starlark.Value].
func (pv *Value) Truth() starlark.Bool {
	return starlark.True
}

// Hash implements [Starlark.Value].
func (pv *Value) Hash() (uint32, error) {
	return 0, errors.New("unhashable type: Problem")
}

// Attr implements [Starlark.Value].
func (pv *Value) Attr(name string) (starlark.Value, error) {
	switch name {
	case "status":
		return starlark.MakeInt(pv.Problem.Status), nil
	case "title":
		return starlark.String(pv.Problem.Title), nil
	case "detail":
		return starlark.String(pv.Problem.Detail), nil
	case "type":
		return starlark.String(pv.Problem.TypeURI), nil
	case "instance":
		return starlark.String(pv.Problem.Instance), nil
	default:
		if val, exists := pv.Problem.Extensions[name]; exists {
			return runtime.ToStarlarkValue(val)
		}
		return nil, nil
	}
}

// AttrNames implements [Starlark.Value].
func (pv *Value) AttrNames() []string {
	names := []string{"status", "title", "detail", "type", "instance"}
	for k := range pv.Problem.Extensions {
		names = append(names, k)
	}
	return names
}

// ExtractProblem unwraps a Starlark value into its underlying Problem instance.
func ExtractProblem(val starlark.Value) (*Problem, bool) {
	if pv, ok := val.(*Value); ok {
		return pv.Problem, true
	}
	return nil, false
}

// Module exports the strict Starlark environment for @std//problem.star.
func Module() starlark.StringDict {
	return starlark.StringDict{
		"problem": starlarkstruct.FromStringDict(starlark.String("problem"), starlark.StringDict{
			"new": starlark.NewBuiltin("problem.new", builtinNew),
		}),
	}
}

// builtinNew creates an RFC 9457 Problem Details object with automatic IANA titles and URN slugs.
func builtinNew(thread *starlark.Thread, builtin *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var status int
	var detailVal, titleVal, typeVal, instanceVal starlark.Value

	var extensionKwargs []starlark.Tuple

	for _, kw := range kwargs {
		key := kw.Index(0).(starlark.String).GoString()
		switch key {
		case "detail":
			detailVal = kw.Index(1)
		case "title":
			titleVal = kw.Index(1)
		case "type_uri":
			typeVal = kw.Index(1)
		case "instance":
			instanceVal = kw.Index(1)
		default:
			extensionKwargs = append(extensionKwargs, kw)
		}
	}

	if err := starlark.UnpackPositionalArgs(builtin.Name(), args, nil, 1, &status, &detailVal); err != nil {
		return nil, err
	}

	if status < 100 || status > 599 {
		return nil, fmt.Errorf("problem.new: status must be between 100 and 599, got %d", status)
	}

	title := ""
	if titleVal != nil && titleVal != starlark.None {
		title = titleVal.(starlark.String).GoString()
	} else {
		title = http.StatusText(status)
		if title == "" {
			title = "Error"
		}
	}

	typeURI := ""
	if typeVal != nil && typeVal != starlark.None {
		typeURI = typeVal.(starlark.String).GoString()
	} else {
		slug := strings.ToLower(strings.ReplaceAll(title, " ", "-"))
		typeURI = "urn:stargo:error:" + slug
	}

	detail := ""
	if detailVal != nil && detailVal != starlark.None {
		detail = detailVal.(starlark.String).GoString()
	}

	instance := ""
	if instanceVal != nil && instanceVal != starlark.None {
		instance = instanceVal.(starlark.String).GoString()
	}

	extensions := make(map[string]any, len(extensionKwargs))
	for _, kw := range extensionKwargs {
		key := kw.Index(0).(starlark.String).GoString()
		goVal, err := runtime.ToGoValue(kw.Index(1))
		if err != nil {
			return nil, fmt.Errorf("problem.new: extension %q: %w", key, err)
		}
		extensions[key] = goVal
	}

	p := &Problem{
		Status:     status,
		Title:      title,
		Detail:     detail,
		TypeURI:    typeURI,
		Instance:   instance,
		Extensions: extensions,
	}

	return &Value{Problem: p}, nil
}
