package parser

import (
	"fmt"

	"go.starlark.net/syntax"
)

// maxDepth bounds expression nesting so hostile input cannot exhaust the stack
// of the validator or of the Starlark compiler.
const maxDepth = 200

// Lookup reports the accepted argument count of the LCL function called name:
// at least min and at most max arguments, where a negative max means
// variadic. ok is false when no such function exists.
type Lookup func(name string) (min, max int, ok bool)

// Checker applies extra, per-function rules to the arguments of a call to a
// known function, after the argument count has been checked. It returns the
// index of the offending argument and a message, or -1 when the call is fine.
type Checker func(name string, args []syntax.Expr) (arg int, msg string)

// Validate checks that e only uses constructs LCL allows: calls to the
// functions known to lookup with positional arguments, string/int/float
// literals, the names None, True and False, and a unary minus applied to a
// numeric literal. check, which may be nil, adds per-function argument rules.
// Failures are *[Error] values.
func Validate(e syntax.Expr, lookup Lookup, check Checker) error {
	v := validator{lookup: lookup, check: check}
	return v.expr(e, 0)
}

// validator carries the function lookup through the recursive walk.
type validator struct {
	lookup Lookup
	check  Checker
}

func (v validator) expr(e syntax.Expr, depth int) error {
	if depth > maxDepth {
		return errAt(e, "expression is nested too deeply")
	}
	switch x := e.(type) {
	case *syntax.CallExpr:
		return v.call(x, depth)
	case *syntax.Literal:
		switch x.Token {
		case syntax.STRING, syntax.INT, syntax.FLOAT:
			return nil
		}
		return errAt(x, "bytes literals are not supported")
	case *syntax.Ident:
		switch x.Name {
		case "None", "True", "False":
			return nil
		}
		if _, _, ok := v.lookup(x.Name); ok {
			return errAt(x, "function %s must be called with parentheses", x.Name)
		}
		return errAt(x, "unknown name %q (variables are not supported)", x.Name)
	case *syntax.UnaryExpr:
		if lit, ok := x.X.(*syntax.Literal); ok && x.Op == syntax.MINUS &&
			(lit.Token == syntax.INT || lit.Token == syntax.FLOAT) {
			return nil
		}
		return errAt(x, "only a unary minus on a numeric literal is supported")
	}
	if b, ok := e.(*syntax.BinaryExpr); ok {
		return &Error{Line: int(b.OpPos.Line), Col: int(b.OpPos.Col), Msg: "operators are not supported"}
	}
	return errAt(e, "%s are not supported", describe(e))
}

func (v validator) call(x *syntax.CallExpr, depth int) error {
	id, ok := x.Fn.(*syntax.Ident)
	if !ok {
		return errAt(x.Fn, "only direct calls to LCL functions are supported")
	}
	lo, hi, ok := v.lookup(id.Name)
	if !ok {
		return errAt(id, "unknown function %q", id.Name)
	}
	for _, a := range x.Args {
		switch ax := a.(type) {
		case *syntax.BinaryExpr:
			if ax.Op == syntax.EQ {
				return errAt(ax, "keyword arguments are not supported")
			}
		case *syntax.UnaryExpr:
			if ax.Op == syntax.STAR || ax.Op == syntax.STARSTAR {
				return errAt(ax, "argument unpacking is not supported")
			}
		}
	}
	if n := len(x.Args); n < lo || (hi >= 0 && n > hi) {
		return errAt(id, "%s expects %s, got %d", id.Name, arityText(lo, hi), n)
	}
	for _, a := range x.Args {
		if err := v.expr(a, depth+1); err != nil {
			return err
		}
	}
	if v.check != nil {
		if i, msg := v.check(id.Name, x.Args); i >= 0 {
			return errAt(x.Args[i], "%s", msg)
		}
	}
	return nil
}

// arityText renders the accepted argument count of f for error messages.
func arityText(lo, hi int) string {
	plural := func(n int) string {
		if n == 1 {
			return "1 argument"
		}
		return fmt.Sprintf("%d arguments", n)
	}
	switch {
	case hi < 0:
		return "at least " + plural(lo)
	case lo == hi:
		return plural(lo)
	default:
		return fmt.Sprintf("%d to %d arguments", lo, hi)
	}
}

// describe names the kind of an unsupported expression.
func describe(e syntax.Expr) string {
	switch e.(type) {
	case *syntax.UnaryExpr:
		return "unary operators"
	case *syntax.ListExpr:
		return "list literals"
	case *syntax.DictExpr:
		return "dict literals"
	case *syntax.TupleExpr:
		return "tuples"
	case *syntax.LambdaExpr:
		return "lambda expressions"
	case *syntax.Comprehension:
		return "comprehensions"
	case *syntax.DotExpr:
		return "attribute accesses"
	case *syntax.IndexExpr:
		return "index expressions"
	case *syntax.SliceExpr:
		return "slice expressions"
	case *syntax.CondExpr:
		return "conditional expressions (use IF)"
	case *syntax.ParenExpr:
		return "parenthesized expressions"
	}
	return fmt.Sprintf("%T", e)
}

// errAt builds an Error positioned at node n.
func errAt(n syntax.Node, format string, args ...any) *Error {
	p := syntax.Start(n)
	return &Error{Line: int(p.Line), Col: int(p.Col), Msg: fmt.Sprintf(format, args...)}
}
