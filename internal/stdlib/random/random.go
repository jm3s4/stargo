package random

import (
	"errors"
	"fmt"
	"math/rand/v2"

	"go.starlark.net/starlark"
	"go.starlark.net/starlarkstruct"
)

// Module exports the strict Starlark environment for @std//random.star.
func Module() starlark.StringDict {
	return starlark.StringDict{
		"random": starlarkstruct.FromStringDict(starlark.String("random"), starlark.StringDict{
			"int":     starlark.NewBuiltin("random.int", builtinInt),
			"float":   starlark.NewBuiltin("random.float", builtinFloat),
			"choice":  starlark.NewBuiltin("random.choice", builtinChoice),
			"shuffle": starlark.NewBuiltin("random.shuffle", builtinShuffle),
		}),
	}
}

// builtinInt returns a pseudo-random integer between min and max inclusive.
func builtinInt(thread *starlark.Thread, builtin *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var minVal, maxVal int64
	if err := starlark.UnpackArgs(builtin.Name(), args, kwargs, "min", &minVal, "max", &maxVal); err != nil {
		return nil, err
	}
	if minVal > maxVal {
		return nil, fmt.Errorf("random.int: min (%d) cannot be greater than max (%d)", minVal, maxVal)
	}

	delta := uint64(maxVal - minVal + 1)
	res := minVal + int64(rand.Uint64N(delta))
	return starlark.MakeInt64(res), nil
}

// builtinFloat returns a pseudo-random floating-point number in the half-open interval [0.0, 1.0).
func builtinFloat(
	thread *starlark.Thread,
	builtin *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	if err := starlark.UnpackArgs(builtin.Name(), args, kwargs); err != nil {
		return nil, err
	}
	return starlark.Float(rand.Float64()), nil
}

// builtinChoice selects and returns a single random element from a non-empty sequence.
func builtinChoice(
	thread *starlark.Thread,
	builtin *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var seq starlark.Sequence
	if err := starlark.UnpackArgs(builtin.Name(), args, kwargs, "list", &seq); err != nil {
		return nil, err
	}

	length := seq.Len()
	if length == 0 {
		return nil, errors.New("random.choice: empty sequence")
	}

	idx := rand.IntN(length)
	iter := seq.Iterate()
	defer iter.Done()

	var item starlark.Value
	for i := 0; i <= idx; i++ {
		iter.Next(&item)
	}
	return item, nil
}

// builtinShuffle returns a new list containing all elements of the input sequence in random order.
func builtinShuffle(
	thread *starlark.Thread,
	builtin *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var seq starlark.Sequence
	if err := starlark.UnpackArgs(builtin.Name(), args, kwargs, "list", &seq); err != nil {
		return nil, err
	}

	length := seq.Len()
	elems := make([]starlark.Value, length)
	iter := seq.Iterate()
	defer iter.Done()

	var item starlark.Value
	for i := 0; iter.Next(&item); i++ {
		elems[i] = item
	}

	rand.Shuffle(length, func(i, j int) {
		elems[i], elems[j] = elems[j], elems[i]
	})

	return starlark.NewList(elems), nil
}
