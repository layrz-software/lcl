package convert

import (
	"errors"
	"math"
	"math/big"
	"strconv"
	"strings"

	"go.starlark.net/starlark"
)

// PyNumber returns v as a float64 when Python would treat it as a number
// after the engine's float standardization: ints, floats and bools (True is
// 1). Ints too large for a float and every other type report false.
func PyNumber(v starlark.Value) (float64, bool) {
	switch x := v.(type) {
	case starlark.Float:
		return float64(x), true
	case starlark.Bool:
		if x {
			return 1, true
		}
		return 0, true
	case starlark.Int:
		return intToFloat(x)
	}
	return 0, false
}

// intToFloat converts an int like Python's float(int): ints beyond the float
// range raise OverflowError there, so they report false here.
func intToFloat(i starlark.Int) (float64, bool) {
	f := float64(i.Float())
	if math.IsInf(f, 0) {
		return 0, false
	}
	return f, true
}

// PyFloat converts v like Python's float(): numbers and bools directly, and
// strings through the float grammar (surrounding whitespace, underscores
// between digits, exponents, inf, infinity and nan). Any other type, or text
// that does not parse, reports false.
func PyFloat(v starlark.Value) (float64, bool) {
	if s, ok := v.(starlark.String); ok {
		return parseFloat(string(s))
	}
	return PyNumber(v)
}

// parseFloat parses the text form accepted by Python's float().
func parseFloat(s string) (float64, bool) {
	t := strings.TrimSpace(s)
	if t == "" || strings.ContainsAny(t, "xXpP") {
		return 0, false
	}
	if strings.Contains(t, "_") {
		var ok bool
		if t, ok = stripUnderscores(t); !ok {
			return 0, false
		}
	}
	f, err := strconv.ParseFloat(t, 64)
	if err != nil && !errors.Is(err, strconv.ErrRange) {
		return 0, false
	}
	return f, true
}

// PyInt converts v like Python's int(): ints and bools directly, floats
// truncated toward zero (NaN and infinities fail), and strings parsed as
// base-10 integers. Any other type, or text that does not parse, reports
// false.
func PyInt(v starlark.Value) (starlark.Int, bool) {
	switch x := v.(type) {
	case starlark.Int:
		return x, true
	case starlark.Bool:
		if x {
			return starlark.MakeInt(1), true
		}
		return starlark.MakeInt(0), true
	case starlark.Float:
		i, err := starlark.NumberToInt(starlark.Float(math.Trunc(float64(x))))
		return i, err == nil
	case starlark.String:
		b, ok := ParseInt(string(x), 10)
		if !ok {
			return starlark.Int{}, false
		}
		return starlark.MakeBigInt(b), true
	}
	return starlark.Int{}, false
}

// ParseInt parses s like Python's int(s, base) for base 10 or 16: surrounding
// whitespace, an optional sign, an optional 0x prefix (base 16 only) and
// single underscores between digits are accepted.
func ParseInt(s string, base int) (*big.Int, bool) {
	t := strings.TrimSpace(s)
	neg := false
	if t != "" && (t[0] == '+' || t[0] == '-') {
		neg, t = t[0] == '-', t[1:]
	}
	if base == 16 && len(t) >= 2 && (t[:2] == "0x" || t[:2] == "0X") {
		t = strings.TrimPrefix(t[2:], "_")
	}
	digits, ok := stripUnderscores(t)
	if !ok || digits == "" {
		return nil, false
	}
	for i := 0; i < len(digits); i++ {
		if !isDigit(digits[i], base) {
			return nil, false
		}
	}
	b, ok := new(big.Int).SetString(digits, base)
	if !ok {
		return nil, false
	}
	if neg {
		b.Neg(b)
	}
	return b, true
}

// isDigit reports whether c is a valid digit in base 10 or 16.
func isDigit(c byte, base int) bool {
	if c >= '0' && c <= '9' {
		return true
	}
	return base == 16 && (c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F')
}

// stripUnderscores removes digit separators. A separator is only valid between
// two characters that are not themselves separators, like in Python literals.
func stripUnderscores(s string) (string, bool) {
	if !strings.Contains(s, "_") {
		return s, true
	}
	if s[0] == '_' || s[len(s)-1] == '_' || strings.Contains(s, "__") {
		return "", false
	}
	return strings.ReplaceAll(s, "_", ""), true
}
