package functions

import (
	"strings"

	"go.starlark.net/starlark"

	"github.com/layrz-software/lcl/internal/convert"
	"github.com/layrz-software/lcl/internal/evalctx"
)

// logicFunctions returns the logical operations category.
func logicFunctions() []*function {
	return []*function{
		{name: "COMPARE", minArgs: 2, maxArgs: 2, impl: equality(true)},
		{name: "DIFFERENT", minArgs: 2, maxArgs: 2, impl: equality(false)},
		{name: "GREATER_THAN", minArgs: 2, maxArgs: 2, impl: ordering(func(a, b float64) bool { return a > b })},
		{name: "GREATER_THAN_OR_EQUALS_TO", minArgs: 2, maxArgs: 2, impl: ordering(func(a, b float64) bool { return a >= b })},
		{name: "LESS_THAN", minArgs: 2, maxArgs: 2, impl: ordering(func(a, b float64) bool { return a < b })},
		{name: "LESS_THAN_OR_EQUALS_TO", minArgs: 2, maxArgs: 2, impl: ordering(func(a, b float64) bool { return a <= b })},
		{name: "INSIDE_RANGE", minArgs: 3, maxArgs: 3, impl: insideRange},
		{name: "OUTSIDE_RANGE", minArgs: 3, maxArgs: 3, impl: outsideRange},
		{name: "AND_OPERATOR", minArgs: 0, maxArgs: variadic, impl: andOperator},
		{name: "OR_OPERATOR", minArgs: 0, maxArgs: variadic, impl: orOperator},
		{name: "NOT", minArgs: 1, maxArgs: 1, impl: not},
		{name: "IF", minArgs: 3, maxArgs: 3, noneOK: bit(1, 2), impl: ifFunc},
	}
}

// boolAsInt maps True/False to 1/0 and returns any other value unchanged.
func boolAsInt(v starlark.Value) starlark.Value {
	if b, ok := v.(starlark.Bool); ok {
		if b {
			return starlark.MakeInt(1)
		}
		return starlark.MakeInt(0)
	}
	return v
}

// sameKind compares a and b the way the Python engine does after turning
// every int, float and bool into a float: two numbers compare numerically,
// two strings compare as text, and any other pairing has no answer. cmp
// receives -1, 0 or 1.
func sameKind(a, b starlark.Value) (cmp int, ok bool) {
	if x, xok := convert.PyNumber(a); xok {
		y, yok := convert.PyNumber(b)
		if !yok {
			return 0, false
		}
		return compareFloats(x, y), true
	}
	if x, xok := a.(starlark.String); xok {
		if y, yok := b.(starlark.String); yok {
			return strings.Compare(string(x), string(y)), true
		}
	}
	return 0, false
}

// compareFloats orders two floats; NaN compares as neither smaller nor equal,
// reported as 2 so every ordering test fails.
func compareFloats(x, y float64) int {
	switch {
	case x < y:
		return -1
	case x > y:
		return 1
	case x == y:
		return 0
	}
	return nanOrder
}

// nanOrder is the comparison result when either operand is NaN.
const nanOrder = 2

// equality implements COMPARE (want == true) and DIFFERENT: numbers (bools
// included) compare as floats and strings as text. Mixing a string with a
// number has no answer and yields None.
func equality(want bool) implFunc {
	return func(_ *evalctx.Env, args []starlark.Value) starlark.Value {
		c, ok := sameKind(args[0], args[1])
		if !ok {
			return starlark.None
		}
		return starlark.Bool((c == 0) == want)
	}
}

// ordering implements the numeric comparison functions. Both arguments must
// be numbers (bools count as 0/1); anything else yields None.
func ordering(test func(a, b float64) bool) implFunc {
	return func(_ *evalctx.Env, args []starlark.Value) starlark.Value {
		a, ok1 := convert.PyNumber(args[0])
		b, ok2 := convert.PyNumber(args[1])
		if !ok1 || !ok2 {
			return starlark.None
		}
		return starlark.Bool(test(a, b))
	}
}

// insideRange implements INSIDE_RANGE(value, min, max): min <= value <= max
// over numbers; anything else yields None.
func insideRange(_ *evalctx.Env, args []starlark.Value) starlark.Value {
	v, ok1 := convert.PyNumber(args[0])
	lo, ok2 := convert.PyNumber(args[1])
	hi, ok3 := convert.PyNumber(args[2])
	if !ok1 || !ok2 || !ok3 {
		return starlark.None
	}
	return starlark.Bool(lo <= v && v <= hi)
}

// outsideRange implements OUTSIDE_RANGE(value, min, max), the negation of
// "min <= value <= max". Like the Python chained comparison, max is only
// examined when value >= min; the value and min must be of the same kind
// (both numbers or both strings), and a max of another kind then yields None.
func outsideRange(_ *evalctx.Env, args []starlark.Value) starlark.Value {
	c, ok := sameKind(args[1], args[0])
	if !ok {
		return starlark.None
	}
	if c > 0 { // min > value (NaN also lands here as "not inside")
		return starlark.True
	}
	hi, ok := sameKind(args[0], args[2])
	if !ok {
		return starlark.None
	}
	return starlark.Bool(hi > 0)
}

// andOperator implements AND_OPERATOR with the Python engine's algorithm: the
// first argument seeds the result as is (any type), and every later bool
// argument is combined with Python's "and". Later non-bool arguments are
// ignored, so the result can be a non-bool when the first argument is.
func andOperator(_ *evalctx.Env, args []starlark.Value) starlark.Value {
	var result starlark.Value = starlark.False
	for i, a := range args {
		switch {
		case i == 0:
			result = a
		case isBool(a):
			if result.Truth() {
				result = a
			}
		}
	}
	return result
}

// orOperator implements OR_OPERATOR: true when any argument is the bool True.
// Non-bool arguments are ignored, like the Python engine.
func orOperator(_ *evalctx.Env, args []starlark.Value) starlark.Value {
	for _, a := range args {
		if b, ok := a.(starlark.Bool); ok && bool(b) {
			return starlark.True
		}
	}
	return starlark.False
}

// isBool reports whether v is a Starlark bool.
func isBool(v starlark.Value) bool {
	_, ok := v.(starlark.Bool)
	return ok
}

// not implements NOT(value) with Python truthiness.
func not(_ *evalctx.Env, args []starlark.Value) starlark.Value {
	return !args[0].Truth()
}

// ifFunc implements IF(condition, ifTrue, ifFalse) with Python truthiness for
// the condition. The wrapper already turned a None condition into None; only
// the branches may be None.
func ifFunc(_ *evalctx.Env, args []starlark.Value) starlark.Value {
	if args[0].Truth() {
		return args[1]
	}
	return args[2]
}
