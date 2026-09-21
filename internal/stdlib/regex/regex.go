package regex

import (
	"fmt"
	"regexp"

	"go.starlark.net/starlark"
	"go.starlark.net/starlarkstruct"
)

// Module exports the strict Starlark environment for @std//regex.star.
func Module() starlark.StringDict {
	return starlark.StringDict{
		"regex": starlarkstruct.FromStringDict(starlark.String("regex"), starlark.StringDict{
			"match":   starlark.NewBuiltin("regex.match", builtinMatch),
			"find":    starlark.NewBuiltin("regex.find", builtinFind),
			"replace": starlark.NewBuiltin("regex.replace", builtinReplace),
		}),
	}
}

// builtinMatch reports whether the string contains any match of the regular expression pattern.
func builtinMatch(
	thread *starlark.Thread,
	builtin *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var pattern, text string
	if err := starlark.UnpackArgs(builtin.Name(), args, kwargs, "pattern", &pattern, "string", &text); err != nil {
		return nil, err
	}

	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, fmt.Errorf("regex.match: invalid pattern %q: %w", pattern, err)
	}

	return starlark.Bool(re.MatchString(text)), nil
}

// builtinFind returns the first matching substring, or None if no match is found.
func builtinFind(thread *starlark.Thread, builtin *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var pattern, text string
	if err := starlark.UnpackArgs(builtin.Name(), args, kwargs, "pattern", &pattern, "string", &text); err != nil {
		return nil, err
	}

	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, fmt.Errorf("regex.find: invalid pattern %q: %w", pattern, err)
	}

	loc := re.FindStringIndex(text)
	if loc == nil {
		return starlark.None, nil
	}

	return starlark.String(text[loc[0]:loc[1]]), nil
}

// builtinReplace replaces all matches of the pattern with the replacement string.
func builtinReplace(
	thread *starlark.Thread,
	builtin *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var pattern, replacement, text string
	if err := starlark.UnpackArgs(
		builtin.Name(),
		args,
		kwargs,
		"pattern",
		&pattern,
		"replacement",
		&replacement,
		"string",
		&text,
	); err != nil {
		return nil, err
	}

	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, fmt.Errorf("regex.replace: invalid pattern %q: %w", pattern, err)
	}

	return starlark.String(re.ReplaceAllString(text, replacement)), nil
}
