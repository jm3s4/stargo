package openapi

import (
	"go.starlark.net/starlark"
	"go.starlark.net/starlarkstruct"

	"github.com/ju4n97/stargo/internal/openapi"
)

// Module exports the stateless Starlark environment for @std//openapi.star.
func Module() starlark.StringDict {
	members := starlark.StringDict{
		"json":     starlark.NewBuiltin("openapi.json", builtinJSON),
		"yaml":     starlark.NewBuiltin("openapi.yaml", builtinYAML),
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

// builtinJSON constructs a specification handler for JSON serialization.
func builtinJSON(
	thread *starlark.Thread,
	builtin *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	if err := starlark.UnpackArgs(builtin.Name(), args, kwargs); err != nil {
		return nil, err
	}
	return &openapi.SpecHandler{Format: openapi.FormatJSON}, nil
}

// builtinYAML constructs a specification handler for YAML serialization.
func builtinYAML(
	thread *starlark.Thread,
	builtin *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	if err := starlark.UnpackArgs(builtin.Name(), args, kwargs); err != nil {
		return nil, err
	}
	return &openapi.SpecHandler{Format: openapi.FormatYAML}, nil
}

// builtinScalar constructs an interactive Scalar documentation portal handler.
func builtinScalar(
	thread *starlark.Thread,
	builtin *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	specURL := "/openapi.json"
	title := "API Reference"
	if err := starlark.UnpackArgs(builtin.Name(), args, kwargs, "spec_url?", &specURL, "title?", &title); err != nil {
		return nil, err
	}
	return &openapi.UIHandler{Portal: openapi.PortalScalar, SpecURL: specURL, Title: title}, nil
}

// builtinSwagger constructs an interactive Swagger UI portal handler.
func builtinSwagger(
	thread *starlark.Thread,
	builtin *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	specURL := "/openapi.json"
	title := "Swagger UI"
	if err := starlark.UnpackArgs(builtin.Name(), args, kwargs, "spec_url?", &specURL, "title?", &title); err != nil {
		return nil, err
	}
	return &openapi.UIHandler{Portal: openapi.PortalSwagger, SpecURL: specURL, Title: title}, nil
}

// builtinRedoc constructs a Redoc documentation portal handler.
func builtinRedoc(
	thread *starlark.Thread,
	builtin *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	specURL := "/openapi.json"
	title := "Redoc"
	if err := starlark.UnpackArgs(builtin.Name(), args, kwargs, "spec_url?", &specURL, "title?", &title); err != nil {
		return nil, err
	}
	return &openapi.UIHandler{Portal: openapi.PortalRedoc, SpecURL: specURL, Title: title}, nil
}

// builtinElements constructs a Stoplight Elements documentation portal handler.
func builtinElements(
	thread *starlark.Thread,
	builtin *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	specURL := "/openapi.json"
	title := "Elements"
	if err := starlark.UnpackArgs(builtin.Name(), args, kwargs, "spec_url?", &specURL, "title?", &title); err != nil {
		return nil, err
	}
	return &openapi.UIHandler{Portal: openapi.PortalElements, SpecURL: specURL, Title: title}, nil
}

// builtinCustom constructs a custom documentation portal handler from a user-provided HTML template.
func builtinCustom(
	thread *starlark.Thread,
	builtin *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var tmplContent string
	specURL := "/openapi.json"
	title := "API Documentation"
	if err := starlark.UnpackArgs(
		builtin.Name(),
		args,
		kwargs,
		"template",
		&tmplContent,
		"spec_url?",
		&specURL,
		"title?",
		&title,
	); err != nil {
		return nil, err
	}
	return &openapi.UIHandler{Portal: openapi.PortalCustom, SpecURL: specURL, Title: title, Template: tmplContent}, nil
}
