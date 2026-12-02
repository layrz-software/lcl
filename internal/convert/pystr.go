package convert

import (
	"math"
	"strconv"
	"strings"

	"go.starlark.net/starlark"
)

// PyStr renders v the way Python's str() does for the scalar types LCL
// handles: True/False, decimal ints, repr-style floats and strings as is. The
// second result is false for any other type (None, lists, dicts).
func PyStr(v starlark.Value) (string, bool) {
	switch x := v.(type) {
	case starlark.String:
		return string(x), true
	case starlark.Bool:
		if x {
			return "True", true
		}
		return "False", true
	case starlark.Int:
		return x.String(), true
	case starlark.Float:
		return pyFloatRepr(float64(x)), true
	}
	return "", false
}

// pyFloatRepr formats f like Python's repr(float): the shortest round-trip
// digits, positional notation for decimal exponents in [-4, 16) and
// scientific notation (e+16, e-05) otherwise.
func pyFloatRepr(f float64) string {
	switch {
	case math.IsNaN(f):
		return "nan"
	case math.IsInf(f, 1):
		return "inf"
	case math.IsInf(f, -1):
		return "-inf"
	case f == 0:
		if math.Signbit(f) {
			return "-0.0"
		}
		return "0.0"
	}
	sign := ""
	if f < 0 {
		sign, f = "-", -f
	}
	// Shortest digits in the form d.ddde+XX.
	e := strconv.FormatFloat(f, 'e', -1, 64)
	mant, expText, _ := strings.Cut(e, "e")
	exp, _ := strconv.Atoi(expText)
	digits := strings.Replace(mant, ".", "", 1)

	if exp >= -4 && exp < 16 {
		if exp >= 0 {
			for len(digits) < exp+1 {
				digits += "0"
			}
			frac := digits[exp+1:]
			if frac == "" {
				frac = "0"
			}
			return sign + digits[:exp+1] + "." + frac
		}
		return sign + "0." + strings.Repeat("0", -exp-1) + digits
	}
	out := digits[:1]
	if len(digits) > 1 {
		out += "." + digits[1:]
	}
	expSign := "+"
	if exp < 0 {
		expSign, exp = "-", -exp
	}
	expDigits := strconv.Itoa(exp)
	if len(expDigits) < 2 {
		expDigits = "0" + expDigits
	}
	return sign + out + "e" + expSign + expDigits
}
