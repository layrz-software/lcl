package functions

import (
	"math"
	"math/big"

	"go.starlark.net/syntax"
)

const (
	// divisionByZeroMsg is the compile error for a divisor that is literally zero.
	divisionByZeroMsg = "division by zero is indeterminate"
	// zeroRootMsg is the compile error for SQRT with a literal zero index.
	zeroRootMsg = "root index must not be zero"
	// factorialRangeMsg is the compile error for a literal FACTORIAL argument
	// that can never be valid.
	factorialRangeMsg = "FACTORIAL argument must be an integer between 0 and 100"
	// roundDigitsMsg is the compile error for a ROUND digits literal that is not
	// a whole number.
	roundDigitsMsg = "ROUND digits must be an integer"
	// maxFactorial is the largest argument FACTORIAL accepts.
	maxFactorial = 100
)

// Check applies the compile-time argument rules that go beyond arity. It has
// the shape of parser.Checker: it returns the index of the offending argument
// and a message, or -1.
//
//   - DIVIDE and MOD reject a divisor that is a literal zero (0, 0.0, -0 or
//     CONSTANT of those); a divisor that only becomes zero at runtime still
//     evaluates to None.
//   - SQRT rejects a literal zero root index.
//   - ROUND rejects a digits argument that is a non-integer literal.
//   - FACTORIAL rejects a literal argument that is negative, above 100 or not
//     a whole number.
func Check(name string, args []syntax.Expr) (int, string) {
	switch name {
	case "DIVIDE", "MOD":
		for i := 1; i < len(args); i++ {
			if v, ok := literalNumber(args[i]); ok && v == 0 {
				return i, divisionByZeroMsg
			}
		}
	case "SQRT":
		if len(args) == 2 {
			if v, ok := literalNumber(args[1]); ok && v == 0 {
				return 1, zeroRootMsg
			}
		}
	case "ROUND":
		if len(args) == 2 {
			if v, ok := literalNumber(args[1]); ok && v != math.Trunc(v) {
				return 1, roundDigitsMsg
			}
		}
	case "FACTORIAL":
		if len(args) == 1 {
			if v, ok := literalNumber(args[0]); ok && (v < 0 || v > maxFactorial || v != math.Trunc(v)) {
				return 0, factorialRangeMsg
			}
		}
	}
	return -1, ""
}

// literalNumber returns the value of e when it is a numeric literal, a unary
// minus on one, or CONSTANT of one. Integers too large for a float come back
// as +Inf or -Inf, which is enough for the range checks above.
func literalNumber(e syntax.Expr) (float64, bool) {
	switch x := e.(type) {
	case *syntax.Literal:
		switch v := x.Value.(type) {
		case int64:
			return float64(v), true
		case *big.Int:
			f, _ := new(big.Float).SetInt(v).Float64()
			return f, true
		case float64:
			return v, true
		}
	case *syntax.UnaryExpr:
		if x.Op == syntax.MINUS {
			if v, ok := literalNumber(x.X); ok {
				return -v, true
			}
		}
	case *syntax.CallExpr:
		if id, ok := x.Fn.(*syntax.Ident); ok && id.Name == "CONSTANT" && len(x.Args) == 1 {
			return literalNumber(x.Args[0])
		}
	}
	return 0, false
}
