package functions

import (
	"math"
	"math/big"
	"strconv"

	"go.starlark.net/starlark"

	"github.com/layrz-software/lcl/internal/convert"
	"github.com/layrz-software/lcl/internal/evalctx"
)

const (
	// maxRoundDigits is the largest digits value that can still change a float64
	// (Python's NDIGITS_MAX); above it ROUND returns the value unchanged.
	maxRoundDigits = 323
	// minRoundDigits is the smallest digits value that can keep a non-zero
	// result (Python's NDIGITS_MIN); below it ROUND returns a signed zero.
	minRoundDigits = -308
)

// round implements ROUND(value) and the Go-only ROUND(value, digits).
//
// With one argument it rounds half to even and returns an int, exactly like
// the Python engine. With two it follows Python's round(float(value), digits):
// a float correctly rounded half to even on the exact binary value, so
// ROUND(2.675, 2) is 2.67. digits must be an int or a bool; any other type,
// NaN and infinities yield None.
func round(_ *evalctx.Env, args []starlark.Value) starlark.Value {
	if len(args) == 1 {
		return roundWith(math.RoundToEven)(nil, args)
	}
	x, ok := convert.PyNumber(args[0])
	if !ok || math.IsNaN(x) || math.IsInf(x, 0) {
		return starlark.None
	}
	var d starlark.Value
	if d, ok = toNum(args[1]); !ok {
		return starlark.None
	}
	digits, isInt := d.(starlark.Int)
	if !isInt {
		return starlark.None
	}
	n, fits := digits.Int64()
	switch {
	case fits && n >= minRoundDigits && n <= maxRoundDigits:
		return finite(roundDigits(x, int(n)))
	case digits.Sign() > 0:
		return starlark.Float(x)
	}
	return starlark.Float(math.Copysign(0, x))
}

// roundDigits rounds x, which must be finite, to n decimal digits (n in
// minRoundDigits..maxRoundDigits), half to even on its exact value. The
// result may be +Inf or -Inf when rounding overflows.
func roundDigits(x float64, n int) float64 {
	var r float64
	if n >= 0 {
		// strconv rounds the exact binary expansion half to even.
		r, _ = strconv.ParseFloat(strconv.FormatFloat(x, 'f', n, 64), 64)
	} else {
		r = roundTens(x, -n)
	}
	if r == 0 {
		return math.Copysign(0, x)
	}
	return r
}

// roundTens rounds x to a multiple of 10^k (k > 0), half to even, using exact
// rational arithmetic.
func roundTens(x float64, k int) float64 {
	scale := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(k)), nil)
	q := new(big.Rat).SetFloat64(x)
	q.Quo(q, new(big.Rat).SetInt(scale))
	n, rem := new(big.Int).QuoRem(q.Num(), q.Denom(), new(big.Int))
	// Compare 2*|rem| with the denominator to decide the rounding step.
	twice := new(big.Int).Abs(rem)
	twice.Lsh(twice, 1)
	if c := twice.Cmp(q.Denom()); c > 0 || (c == 0 && n.Bit(0) == 1) {
		n.Add(n, big.NewInt(int64(q.Sign())))
	}
	f, _ := new(big.Rat).SetInt(n.Mul(n, scale)).Float64()
	return f
}
