package functions

import (
	"math"

	"go.starlark.net/starlark"

	"github.com/layrz-software/lcl/internal/convert"
	"github.com/layrz-software/lcl/internal/evalctx"
)

// utilityFunctions returns the utility and randomizer categories.
func utilityFunctions() []*function {
	return []*function{
		{name: "CONSTANT", minArgs: 1, maxArgs: 1, noneOK: bit(0), impl: constant},
		{name: "NOW", minArgs: 0, maxArgs: 0, impl: now},
		{name: "GET_TIME_DIFFERENCE", minArgs: 0, maxArgs: 0, impl: timeDifference},
		{name: "PRIMARY_DEVICE", minArgs: 0, maxArgs: 0, impl: primaryDevice},
		{name: "VERSION", minArgs: 0, maxArgs: 0, impl: version},
		{name: "RANDOM", minArgs: 2, maxArgs: 2, impl: random},
		{name: "RANDOM_INT", minArgs: 2, maxArgs: 2, impl: randomInt},
	}
}

// constant implements CONSTANT(value): it returns its argument.
func constant(_ *evalctx.Env, args []starlark.Value) starlark.Value { return args[0] }

// now implements NOW(): the current UNIX time in seconds as a float, like
// the Python engine.
func now(e *evalctx.Env, _ []starlark.Value) starlark.Value {
	return starlark.Float(float64(e.Now().UnixMicro()) / 1e6)
}

// timeDifference implements GET_TIME_DIFFERENCE().
func timeDifference(e *evalctx.Env, _ []starlark.Value) starlark.Value {
	return starlark.MakeInt64(e.C.TimeDifference)
}

// primaryDevice implements PRIMARY_DEVICE(); an empty identifier is None.
func primaryDevice(e *evalctx.Env, _ []starlark.Value) starlark.Value {
	if e.C.PrimaryDevice == "" {
		return starlark.None
	}
	return starlark.String(e.C.PrimaryDevice)
}

// version implements VERSION(): the engine banner carried by the environment.
func version(e *evalctx.Env, _ []starlark.Value) starlark.Value { return starlark.String(e.Version) }

// random implements RANDOM(min, max): a float between the bounds, like
// Python's random.uniform. The bounds go through float(), so numeric strings
// work.
func random(e *evalctx.Env, args []starlark.Value) starlark.Value {
	a, ok1 := convert.PyFloat(args[0])
	b, ok2 := convert.PyFloat(args[1])
	if !ok1 || !ok2 {
		return starlark.None
	}
	r := a + (b-a)*e.Float64()
	if math.IsNaN(r) || math.IsInf(r, 0) {
		return starlark.None
	}
	return starlark.Float(r)
}

// randomInt implements RANDOM_INT(min, max): an int in [min, max]. The bounds
// go through int(), so floats truncate and numeric strings work; min > max
// yields None, like Python's randint raising.
func randomInt(e *evalctx.Env, args []starlark.Value) starlark.Value {
	lo, ok1 := intArg(args[0])
	hi, ok2 := intArg(args[1])
	if !ok1 || !ok2 || lo > hi {
		return starlark.None
	}
	span := hi - lo + 1
	if span <= 0 { // overflow: range wider than int64
		return starlark.None
	}
	return starlark.MakeInt64(lo + e.Int64N(span))
}

// intArg extracts an int64 through int() semantics.
func intArg(v starlark.Value) (int64, bool) {
	i, ok := convert.PyInt(v)
	if !ok {
		return 0, false
	}
	return i.Int64()
}
