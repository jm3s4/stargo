package schema

import (
	"errors"
	"fmt"
	"regexp"

	"go.starlark.net/starlark"
	"go.starlark.net/starlarkstruct"

	"github.com/ju4n97/stargo/internal/config"
	core "github.com/ju4n97/stargo/internal/schema"
)

// Value wraps an internal [core.Schema] as a first-class Starlark value.
type Value struct {
	Schema core.Schema
}

// String implements [Starlark.Value].
func (v *Value) String() string {
	return fmt.Sprintf("<schema %s>", v.Schema.Kind())
}

// Type implements [Starlark.Value].
func (v *Value) Type() string {
	return "schema"
}

// Freeze implements [Starlark.Value].
func (v *Value) Freeze() {
	// Schemas are immutable once constructed
}

// Truth implements [Starlark.Value].
func (v *Value) Truth() starlark.Bool {
	return starlark.True
}

// Hash implements [Starlark.Value].
func (v *Value) Hash() (uint32, error) {
	return 0, errors.New("unhashable type: schema")
}

// ExtractSchema unwraps a Starlark value into its underlying core.Schema instance.
func ExtractSchema(val starlark.Value) (core.Schema, error) {
	if sv, ok := val.(*Value); ok {
		return sv.Schema, nil
	}
	return nil, fmt.Errorf("expected schema value, received %s", val.Type())
}

// Module exports the Starlark environment for @std//schema.star.
func Module() starlark.StringDict {
	members := starlark.StringDict{
		"string": starlark.NewBuiltin("schema.string", builtinString),
		"int":    starlark.NewBuiltin("schema.int", builtinInt),
		"float":  starlark.NewBuiltin("schema.float", builtinFloat),
		"bool":   starlark.NewBuiltin("schema.bool", builtinBool),
		"any":    starlark.NewBuiltin("schema.any", builtinAny),
		"object": starlark.NewBuiltin("schema.object", builtinObject),
		"list":   starlark.NewBuiltin("schema.list", builtinList),
		"record": starlark.NewBuiltin("schema.record", builtinRecord),
		"union":  starlark.NewBuiltin("schema.union", builtinUnion),
		"file":   starlark.NewBuiltin("schema.file", builtinFile),
	}

	schemaStruct := starlarkstruct.FromStringDict(starlark.String("schema"), members)

	return starlark.StringDict{
		"s":      schemaStruct,
		"schema": schemaStruct,
	}
}

// builtinString declares a string validation constraint.
func builtinString(
	thread *starlark.Thread,
	builtin *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var minVal, maxVal starlark.Value
	var format, pattern, desc string
	var enumVal, defVal starlark.Value

	if err := starlark.UnpackArgs(builtin.Name(), args, kwargs,
		"min_len?", &minVal,
		"max_len?", &maxVal,
		"format?", &format,
		"pattern?", &pattern,
		"enum?", &enumVal,
		"default?", &defVal,
		"description?", &desc,
	); err != nil {
		return nil, err
	}

	s := &core.StringSchema{
		Desc:   desc,
		Format: format,
	}

	if minVal != nil && minVal != starlark.None {
		val, err := starlark.AsInt32(minVal)
		if err != nil || val < 0 {
			return nil, errors.New("schema.string: min_len must be non-negative integer")
		}
		s.MinLen = &val
	}

	if maxVal != nil && maxVal != starlark.None {
		val, err := starlark.AsInt32(maxVal)
		if err != nil || val < 0 {
			return nil, errors.New("schema.string: max_len must be non-negative integer")
		}
		s.MaxLen = &val
	}

	if pattern != "" {
		re, err := regexp.Compile(pattern)
		if err != nil {
			return nil, fmt.Errorf("schema.string: invalid pattern regex %q: %w", pattern, err)
		}
		s.Pattern = re
	}

	if enumVal != nil && enumVal != starlark.None {
		seq, ok := enumVal.(starlark.Sequence)
		if !ok {
			return nil, errors.New("schema.string: enum must be a list of strings")
		}
		iter := seq.Iterate()
		defer iter.Done()
		var item starlark.Value
		for iter.Next(&item) {
			str, ok := item.(starlark.String)
			if !ok {
				return nil, fmt.Errorf("schema.string: enum item must be string, got %s", item.Type())
			}
			s.Enum = append(s.Enum, str.GoString())
		}
	}

	if defVal != nil && defVal != starlark.None {
		str, ok := defVal.(starlark.String)
		if !ok {
			return nil, fmt.Errorf("schema.string: default must be string, got %s", defVal.Type())
		}
		val := str.GoString()
		s.Default = &val
	}

	return &Value{Schema: s}, nil
}

// builtinInt declares an integer validation constraint.
func builtinInt(thread *starlark.Thread, builtin *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var minVal, maxVal, multipleVal, enumVal, defVal starlark.Value
	var desc string

	if err := starlark.UnpackArgs(builtin.Name(), args, kwargs,
		"min?", &minVal,
		"max?", &maxVal,
		"multiple_of?", &multipleVal,
		"enum?", &enumVal,
		"default?", &defVal,
		"description?", &desc,
	); err != nil {
		return nil, err
	}

	s := &core.IntSchema{Desc: desc}

	if minVal != nil && minVal != starlark.None {
		i, ok := minVal.(starlark.Int)
		if !ok {
			return nil, errors.New("schema.int: min must be integer")
		}
		val, _ := i.Int64()
		s.Min = &val
	}

	if maxVal != nil && maxVal != starlark.None {
		i, ok := maxVal.(starlark.Int)
		if !ok {
			return nil, errors.New("schema.int: max must be integer")
		}
		val, _ := i.Int64()
		s.Max = &val
	}

	if multipleVal != nil && multipleVal != starlark.None {
		i, ok := multipleVal.(starlark.Int)
		if !ok {
			return nil, errors.New("schema.int: multiple_of must be integer")
		}
		val, _ := i.Int64()
		if val <= 0 {
			return nil, errors.New("schema.int: multiple_of must be greater than zero")
		}
		s.MultipleOf = &val
	}

	if enumVal != nil && enumVal != starlark.None {
		seq, ok := enumVal.(starlark.Sequence)
		if !ok {
			return nil, errors.New("schema.int: enum must be a list of integers")
		}
		iter := seq.Iterate()
		defer iter.Done()
		var item starlark.Value
		for iter.Next(&item) {
			i, ok := item.(starlark.Int)
			if !ok {
				return nil, fmt.Errorf("schema.int: enum item must be integer, got %s", item.Type())
			}
			val, _ := i.Int64()
			s.Enum = append(s.Enum, val)
		}
	}

	if defVal != nil && defVal != starlark.None {
		i, ok := defVal.(starlark.Int)
		if !ok {
			return nil, fmt.Errorf("schema.int: default must be integer, got %s", defVal.Type())
		}
		val, _ := i.Int64()
		s.Default = &val
	}

	return &Value{Schema: s}, nil
}

// builtinFloat declares a floating-point validation constraint.
func builtinFloat(
	thread *starlark.Thread,
	builtin *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var minVal, maxVal, multipleVal, defVal starlark.Value
	var desc string

	if err := starlark.UnpackArgs(builtin.Name(), args, kwargs,
		"min?", &minVal,
		"max?", &maxVal,
		"multiple_of?", &multipleVal,
		"default?", &defVal,
		"description?", &desc,
	); err != nil {
		return nil, err
	}

	s := &core.FloatSchema{Desc: desc}

	if minVal != nil && minVal != starlark.None {
		val, ok := starlark.AsFloat(minVal)
		if !ok {
			return nil, errors.New("schema.float: min must be number")
		}
		s.Min = &val
	}

	if maxVal != nil && maxVal != starlark.None {
		val, ok := starlark.AsFloat(maxVal)
		if !ok {
			return nil, errors.New("schema.float: max must be number")
		}
		s.Max = &val
	}

	if multipleVal != nil && multipleVal != starlark.None {
		val, ok := starlark.AsFloat(multipleVal)
		if !ok || val <= 0 {
			return nil, errors.New("schema.float: multiple_of must be positive number")
		}
		s.MultipleOf = &val
	}

	if defVal != nil && defVal != starlark.None {
		val, ok := starlark.AsFloat(defVal)
		if !ok {
			return nil, errors.New("schema.float: default must be number")
		}
		s.Default = &val
	}

	return &Value{Schema: s}, nil
}

// builtinBool declares a boolean validation constraint.
func builtinBool(thread *starlark.Thread, builtin *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var defVal starlark.Value
	var desc string

	if err := starlark.UnpackArgs(builtin.Name(), args, kwargs,
		"default?", &defVal,
		"description?", &desc,
	); err != nil {
		return nil, err
	}

	s := &core.BoolSchema{Desc: desc}
	if defVal != nil && defVal != starlark.None {
		b, ok := defVal.(starlark.Bool)
		if !ok {
			return nil, errors.New("schema.bool: default must be boolean")
		}
		val := bool(b)
		s.Default = &val
	}

	return &Value{Schema: s}, nil
}

// builtinAny declares a passthrough schema permitting arbitrary data without masking.
func builtinAny(thread *starlark.Thread, builtin *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var desc string
	if err := starlark.UnpackArgs(builtin.Name(), args, kwargs, "description?", &desc); err != nil {
		return nil, err
	}
	return &Value{Schema: &core.AnySchema{Desc: desc}}, nil
}

// builtinObject declares an object contract with defined properties and required fields.
func builtinObject(
	thread *starlark.Thread,
	builtin *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var name string
	var propsDict *starlark.Dict
	var reqVal starlark.Value
	var desc string

	// Handle flexible signatures: s.object(props) vs s.object("Name", props)
	if len(args) > 0 {
		switch first := args[0].(type) {
		case starlark.String:
			name = first.GoString()
			if len(args) > 1 {
				dict, ok := args[1].(*starlark.Dict)
				if !ok {
					return nil, errors.New("schema.object: properties must be a dictionary")
				}
				propsDict = dict
			}
		case *starlark.Dict:
			propsDict = first
		default:
			return nil, errors.New("schema.object: first argument must be string name or properties dictionary")
		}
	}

	if err := starlark.UnpackArgs(builtin.Name(), nil, kwargs,
		"name?", &name,
		"properties?", &propsDict,
		"props?", &propsDict,
		"required?", &reqVal,
		"description?", &desc,
	); err != nil {
		return nil, err
	}

	props := make(map[string]core.Schema)
	if propsDict != nil {
		for _, item := range propsDict.Items() {
			k, ok := item.Index(0).(starlark.String)
			if !ok {
				return nil, errors.New("schema.object: property key must be string")
			}
			schemaVal, err := ExtractSchema(item.Index(1))
			if err != nil {
				return nil, fmt.Errorf("schema.object: property %q: %w", k.GoString(), err)
			}
			props[k.GoString()] = schemaVal
		}
	}

	var required []string
	if reqVal != nil && reqVal != starlark.None {
		seq, ok := reqVal.(starlark.Sequence)
		if !ok {
			return nil, errors.New("schema.object: required must be a list of strings")
		}
		iter := seq.Iterate()
		defer iter.Done()
		var item starlark.Value
		for iter.Next(&item) {
			str, ok := item.(starlark.String)
			if !ok {
				return nil, errors.New("schema.object: required field name must be string")
			}
			required = append(required, str.GoString())
		}
	}

	return &Value{
		Schema: &core.ObjectSchema{
			Name:       name,
			Desc:       desc,
			Properties: props,
			Required:   required,
		},
	}, nil
}

// builtinList declares a uniform array schema.
func builtinList(thread *starlark.Thread, builtin *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var itemVal starlark.Value
	var minVal, maxVal starlark.Value
	var unique bool
	var desc string

	if err := starlark.UnpackArgs(builtin.Name(), args, kwargs,
		"item_schema", &itemVal,
		"min_items?", &minVal,
		"max_items?", &maxVal,
		"unique_items?", &unique,
		"description?", &desc,
	); err != nil {
		return nil, err
	}

	itemSchema, err := ExtractSchema(itemVal)
	if err != nil {
		return nil, fmt.Errorf("schema.list: %w", err)
	}

	s := &core.ListSchema{
		Item:        itemSchema,
		Desc:        desc,
		UniqueItems: unique,
	}

	if minVal != nil && minVal != starlark.None {
		val, err := starlark.AsInt32(minVal)
		if err != nil || val < 0 {
			return nil, errors.New("schema.list: min_items must be non-negative integer")
		}
		s.MinItems = &val
	}

	if maxVal != nil && maxVal != starlark.None {
		val, err := starlark.AsInt32(maxVal)
		if err != nil || val < 0 {
			return nil, errors.New("schema.list: max_items must be non-negative integer")
		}
		s.MaxItems = &val
	}

	return &Value{Schema: s}, nil
}

// builtinRecord declares an arbitrary string key-value dictionary (additionalProperties).
func builtinRecord(
	thread *starlark.Thread,
	builtin *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var valSchemaVal starlark.Value
	var desc string

	if err := starlark.UnpackArgs(builtin.Name(), args, kwargs,
		"value_schema", &valSchemaVal,
		"description?", &desc,
	); err != nil {
		return nil, err
	}

	valSchema, err := ExtractSchema(valSchemaVal)
	if err != nil {
		return nil, fmt.Errorf("schema.record: %w", err)
	}

	return &Value{
		Schema: &core.RecordSchema{
			Value: valSchema,
			Desc:  desc,
		},
	}, nil
}

// builtinUnion declares a polymorphic union schema matching one of several branches (oneOf).
func builtinUnion(
	thread *starlark.Thread,
	builtin *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var desc string
	var customKwargs []starlark.Tuple
	for _, kw := range kwargs {
		if kw.Index(0).(starlark.String).GoString() == "description" {
			desc = kw.Index(1).(starlark.String).GoString()
		} else {
			customKwargs = append(customKwargs, kw)
		}
	}

	if len(customKwargs) > 0 {
		return nil, fmt.Errorf("schema.union: unexpected keyword argument %s", customKwargs[0].Index(0))
	}

	if len(args) == 0 {
		return nil, errors.New("schema.union: at least one branch schema is required")
	}

	var branches []core.Schema
	for index, arg := range args {
		branch, err := ExtractSchema(arg)
		if err != nil {
			return nil, fmt.Errorf("schema.union: branch [%d]: %w", index, err)
		}
		branches = append(branches, branch)
	}

	return &Value{
		Schema: &core.UnionSchema{
			Schemas: branches,
			Desc:    desc,
		},
	}, nil
}

// builtinFile declares an incoming multipart file upload boundary.
func builtinFile(thread *starlark.Thread, builtin *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var maxSizeVal starlark.Value
	var typesVal starlark.Value
	var desc string

	if err := starlark.UnpackArgs(builtin.Name(), args, kwargs,
		"max_size?", &maxSizeVal,
		"allowed_types?", &typesVal,
		"description?", &desc,
	); err != nil {
		return nil, err
	}

	maxBytes := int64(5 * 1000 * 1000)

	if maxSizeVal != nil && maxSizeVal != starlark.None {
		switch v := maxSizeVal.(type) {
		case starlark.String:
			var byteSize config.ByteSize
			if err := byteSize.UnmarshalText([]byte(v.GoString())); err != nil {
				return nil, fmt.Errorf("schema.file: invalid max_size %q: %w", v.GoString(), err)
			}
			maxBytes = byteSize.Bytes()
		case starlark.Int:
			val, _ := v.Int64()
			if val <= 0 {
				return nil, errors.New("schema.file: max_size must be positive integer")
			}
			maxBytes = val
		default:
			return nil, errors.New("schema.file: max_size must be string or integer")
		}
	}

	var allowedTypes []string
	if typesVal != nil && typesVal != starlark.None {
		seq, ok := typesVal.(starlark.Sequence)
		if !ok {
			return nil, errors.New("schema.file: allowed_types must be a list of strings")
		}
		iter := seq.Iterate()
		defer iter.Done()
		var item starlark.Value
		for iter.Next(&item) {
			str, ok := item.(starlark.String)
			if !ok {
				return nil, errors.New("schema.file: allowed_types item must be string")
			}
			allowedTypes = append(allowedTypes, str.GoString())
		}
	}

	return &Value{
		Schema: &core.FileSchema{
			MaxSize:      maxBytes,
			AllowedTypes: allowedTypes,
			Desc:         desc,
		},
	}, nil
}
