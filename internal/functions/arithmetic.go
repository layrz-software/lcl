package functions

import (
	"math"

	"go.starlark.net/starlark"

	"github.com/layrz-software/lcl/internal/convert"
	"github.com/layrz-software/lcl/internal/evalctx"
)

// arithmeticFunctions returns the arithmetic operations category.
func arithmeticFunctions() []*function {
	return []*function{
		{name: "SUM", minArgs: 0, maxArgs: variadic, impl: sum},
		{name: "SUBSTRACT", minArgs: 0, maxArgs: variadic, impl: substract},
		{name: "MULTIPLY", minArgs: 0, maxArgs: variadic, impl: multiply},
		{name: "DIVIDE", minArgs: 0, maxArgs: variadic, impl: divide},
		{name: "CEIL", minArgs: 1, maxArgs: 1, impl: roundWith(math.Ceil)},
		{name: "FLOOR", minArgs: 1, maxArgs: 1, impl: roundWith(math.Floor)},
		{name: "ROUND", minArgs: 1, maxArgs: 2, impl: round},
		{name: "SQRT", minArgs: 1, maxArgs: 2, impl: sqrt},
	}
}

// toNum returns v as an int or float Starlark value. Booleans count as
// integers (True=1) as in Python; every other type is rejected.
func toNum(v starlark.Value) (starlark.Value, bool) {
	switch x := v.(type) {
	case starlark.Int, starlark.Float:
		return x, true
	case starlark.Bool:
		return boolAsInt(x), true
	}
	return nil, false
}

// accumulator mirrors the Python engine's running result: it starts as the
// int 0 and only becomes a float once an argument has been folded in, so a
// call where nothing could be folded still returns the int 0.
type accumulator struct {
	value  float64
	folded bool
}

// set replaces the running value with f.
func (a *accumulator) set(f float64) { a.value, a.folded = f, true }

// result returns the int 0 until a value was folded in, then the float.
func (a *accumulator) result() starlark.Value {
	if !a.folded {
		return starlark.MakeInt(0)
	}
	return starlark.Float(a.value)
}

// sum implements SUM: the total of every argument that float() accepts, as a
// float. Arguments that cannot be converted are skipped, like the Python
// engine, so SUM() and SUM("x") return the int 0.
func sum(_ *evalctx.Env, args []starlark.Value) starlark.Value {
	var acc accumulator
	for _, a := range args {
		if f, ok := convert.PyFloat(a); ok {
			acc.set(acc.value + f)
		}
	}
	return acc.result()
}

// substract implements SUBSTRACT: the first convertible argument minus every
// later convertible one.
func substract(_ *evalctx.Env, args []starlark.Value) starlark.Value {
	var acc accumulator
	for _, a := range args {
		f, ok := convert.PyFloat(a)
		switch {
		case !ok:
		case !acc.folded:
			acc.set(f)
		default:
			acc.set(acc.value - f)
		}
	}
	return acc.result()
}

// multiply implements MULTIPLY. As in the Python engine, an unconvertible
// first argument leaves the accumulator at 0, so any later product is 0.0.
func multiply(_ *evalctx.Env, args []starlark.Value) starlark.Value {
	var acc accumulator
	for i, a := range args {
		f, ok := convert.PyFloat(a)
		switch {
		case !ok:
		case i == 0:
			acc.set(f)
		default:
			acc.set(acc.value * f)
		}
	}
	return acc.result()
}

// divide implements DIVIDE with the same accumulator rules as MULTIPLY.
// Dividing by zero yields None (a deliberate fix: the Python engine ignores
// the division and returns the running value).
func divide(_ *evalctx.Env, args []starlark.Value) starlark.Value {
	var acc accumulator
	for i, a := range args {
		f, ok := convert.PyFloat(a)
		switch {
		case !ok:
		case i == 0:
			acc.set(f)
		case f == 0:
			return starlark.None
		default:
			acc.set(acc.value / f)
		}
	}
	return acc.result()
}

// roundWith implements CEIL, FLOOR and ROUND: ints pass through, floats go
// through fn and become ints. NaN and infinities yield None, as Python raises.
func roundWith(fn func(float64) float64) implFunc {
	return func(_ *evalctx.Env, args []starlark.Value) starlark.Value {
		n, ok := toNum(args[0])
		if !ok {
			return starlark.None
		}
		f, isFloat := n.(starlark.Float)
		if !isFloat {
			return n
		}
		i, err := starlark.NumberToInt(starlark.Float(fn(float64(f))))
		if err != nil {
			return starlark.None
		}
		return i
	}
}

// sqrt implements SQRT(value), the square root, and the Go-only extension
// SQRT(value, index), the index-th root. Arguments must be numbers (bools
// count, strings do not); the result is a float. A negative value has a real
// root only for an odd whole index (SQRT(-8, 3) is -2.0); anything else, a
// zero index and non-finite results yield None.
func sqrt(_ *evalctx.Env, args []starlark.Value) starlark.Value {
	x, ok := convert.PyNumber(args[0])
	if !ok {
		return starlark.None
	}
	n := 2.0
	if len(args) == 2 {
		if n, ok = convert.PyNumber(args[1]); !ok || n == 0 {
			return starlark.None
		}
	}
	if x >= 0 {
		return finite(root(x, n))
	}
	if n != math.Trunc(n) || math.Mod(n, 2) == 0 {
		return starlark.None
	}
	return finite(-root(-x, n))
}

// root returns x ** (1/n) for x >= 0, snapping to the nearest whole number
// when that number raised to n gives x back exactly, so SQRT(27, 3) is 3.0
// rather than 3.0000000000000004.
func root(x, n float64) float64 {
	if n == 2 {
		return math.Sqrt(x)
	}
	r := math.Pow(x, 1/n)
	if c := math.Round(r); c != r && math.Pow(c, n) == x {
		return c
	}
	return r
}
