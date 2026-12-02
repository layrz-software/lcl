package functions

import (
	"math"
	"math/big"

	"go.starlark.net/starlark"

	"github.com/layrz-software/lcl/internal/convert"
	"github.com/layrz-software/lcl/internal/evalctx"
)

// mathFunctions returns the Go-only mathematical extensions (TO_RAD and TO_DEG
// multiply by pi/180 and 180/pi exactly like Python's math.radians and
// math.degrees). They do not
// exist in the Python engine; they follow the same conventions as the rest of
// the library: arguments convert like SUM's (numbers, bools and numeric
// strings), None in gives None out, and any invalid domain or non-finite
// result yields None.
func mathFunctions() []*function {
	return []*function{
		{name: "SIN", minArgs: 1, maxArgs: 1, impl: unary(math.Sin)},
		{name: "COS", minArgs: 1, maxArgs: 1, impl: unary(math.Cos)},
		{name: "TAN", minArgs: 1, maxArgs: 1, impl: unary(math.Tan)},
		{name: "TO_RAD", minArgs: 1, maxArgs: 1, impl: unary(func(d float64) float64 { return d * (math.Pi / 180) })},
		{name: "TO_DEG", minArgs: 1, maxArgs: 1, impl: unary(func(r float64) float64 { return r * (180 / math.Pi) })},
		{name: "LN", minArgs: 1, maxArgs: 1, impl: ln},
		{name: "LOG", minArgs: 2, maxArgs: 2, impl: logBase},
		{name: "EXP", minArgs: 1, maxArgs: 2, impl: exp},
		{name: "MOD", minArgs: 2, maxArgs: 2, impl: mod},
		{name: "ABS", minArgs: 1, maxArgs: 1, impl: abs},
		{name: "PI", minArgs: 0, maxArgs: 0, impl: constantFloat(math.Pi)},
		{name: "E", minArgs: 0, maxArgs: 0, impl: constantFloat(math.E)},
		{name: "FACTORIAL", minArgs: 1, maxArgs: 1, impl: factorial},
	}
}

// finite returns f as a Starlark float, or None when it is NaN or infinite
// (the cases where Python raises or returns a non-number).
func finite(f float64) starlark.Value {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return starlark.None
	}
	return starlark.Float(f)
}

// unary builds a one-argument float function from fn.
func unary(fn func(float64) float64) implFunc {
	return func(_ *evalctx.Env, args []starlark.Value) starlark.Value {
		x, ok := convert.PyFloat(args[0])
		if !ok {
			return starlark.None
		}
		return finite(fn(x))
	}
}

// constantFloat builds a no-argument function returning f.
func constantFloat(f float64) implFunc {
	return func(*evalctx.Env, []starlark.Value) starlark.Value { return starlark.Float(f) }
}

// ln implements LN(x), the natural logarithm; x <= 0 yields None.
func ln(_ *evalctx.Env, args []starlark.Value) starlark.Value {
	x, ok := convert.PyFloat(args[0])
	if !ok || x <= 0 {
		return starlark.None
	}
	return finite(math.Log(x))
}

// logBase implements LOG(x, base). x and base must be positive and base must
// not be 1.
func logBase(_ *evalctx.Env, args []starlark.Value) starlark.Value {
	x, ok1 := convert.PyFloat(args[0])
	b, ok2 := convert.PyFloat(args[1])
	if !ok1 || !ok2 || x <= 0 || b <= 0 || b == 1 {
		return starlark.None
	}
	r := math.Log(x) / math.Log(b)
	// Snap to the whole number that reproduces x exactly, so LOG(9, 3) is 2.0
	// rather than 2.0000000000000004.
	if c := math.Round(r); c != r && math.Pow(b, c) == x {
		r = c
	}
	return finite(r)
}

// exp implements EXP(x), e to the power x, and EXP(base, exponent), the power
// base ** exponent. Results that overflow or are not real numbers yield None.
func exp(_ *evalctx.Env, args []starlark.Value) starlark.Value {
	x, ok := convert.PyFloat(args[0])
	if !ok {
		return starlark.None
	}
	if len(args) == 1 {
		return finite(math.Exp(x))
	}
	e, ok := convert.PyFloat(args[1])
	if !ok {
		return starlark.None
	}
	return finite(math.Pow(x, e))
}

// mod implements MOD(a, b) with Python's % semantics: the result takes the
// sign of the divisor (MOD(-7, 3) is 2.0, MOD(7, -3) is -2.0). A zero divisor
// yields None.
func mod(_ *evalctx.Env, args []starlark.Value) starlark.Value {
	a, ok1 := convert.PyFloat(args[0])
	b, ok2 := convert.PyFloat(args[1])
	if !ok1 || !ok2 || b == 0 {
		return starlark.None
	}
	r := math.Mod(a, b)
	switch {
	case r == 0:
		r = math.Copysign(0, b)
	case (r < 0) != (b < 0):
		r += b
	}
	return finite(r)
}

// abs implements ABS(x). Ints (and bools) stay ints and floats stay floats;
// numeric strings convert to a float first.
func abs(_ *evalctx.Env, args []starlark.Value) starlark.Value {
	switch x := args[0].(type) {
	case starlark.Int:
		return starlark.MakeBigInt(new(big.Int).Abs(x.BigInt()))
	case starlark.Bool:
		n, _ := convert.PyInt(x)
		return n
	case starlark.Float:
		return starlark.Float(math.Abs(float64(x)))
	case starlark.String:
		if f, ok := convert.PyFloat(x); ok {
			return starlark.Float(math.Abs(f))
		}
	}
	return starlark.None
}

// factorial implements FACTORIAL(n) for whole numbers 0 <= n <= 100 and
// returns the exact int. Any other value yields None.
func factorial(_ *evalctx.Env, args []starlark.Value) starlark.Value {
	f, ok := convert.PyFloat(args[0])
	if !ok || f < 0 || f > maxFactorial || f != math.Trunc(f) {
		return starlark.None
	}
	r := big.NewInt(1)
	for i := int64(2); i <= int64(f); i++ {
		r.Mul(r, big.NewInt(i))
	}
	return starlark.MakeBigInt(r)
}
