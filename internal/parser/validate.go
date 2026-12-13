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
// It returns the first failure as an *[Error]; use [ValidateAll] for every one.
func Validate(e syntax.Expr, lookup Lookup, check Checker) error {
	if errs := ValidateAll(e, lookup, check); len(errs) > 0 {
		return errs[0]
	}
	return nil
}

// ValidateAll applies the same rules as [Validate] but keeps walking after a
// failure and returns every one, in walk order (which is source order except
// that a per-function argument rule is reported after the errors of the call's
// own arguments). The first element is what [Validate] returns. A call to an
// unknown function, or with a wrong argument count, still has its arguments
// validated. The result is nil for a valid expression.
func ValidateAll(e syntax.Expr, lookup Lookup, check Checker) []*Error {
	v := validator{lookup: lookup, check: check}
	v.expr(e, 0)
	return v.errs
}

// validator carries the function lookup and the collected errors through the
// recursive walk.
type validator struct {
	lookup Lookup
	check  Checker
	errs   []*Error
}

// add records an error.
func (v *validator) add(e *Error) { v.errs = append(v.errs, e) }

func (v *validator) expr(e syntax.Expr, depth int) {
	if depth > maxDepth {
		v.add(errAt(e, KindTooDeep, "expression is nested too deeply"))
		return
	}
	switch x := e.(type) {
	case *syntax.CallExpr:
		v.call(x, depth)
		return
	case *syntax.Literal:
		switch x.Token {
		case syntax.STRING, syntax.INT, syntax.FLOAT:
			return
		}
		err := errAt(x, KindUnsupportedLiteral, "bytes literals are not supported")
		err.Name = "bytes"
		v.add(err)
		return
	case *syntax.Ident:
		switch x.Name {
		case "None", "True", "False":
			return
		}
		var err *Error
		if _, _, ok := v.lookup(x.Name); ok {
			err = errAt(x, KindUnknownName, "function %s must be called with parentheses", x.Name)
		} else {
			err = errAt(x, KindUnknownName, "unknown name %q (variables are not supported)", x.Name)
		}
		err.Name = x.Name
		v.add(err)
		return
	case *syntax.UnaryExpr:
		if lit, ok := x.X.(*syntax.Literal); ok && x.Op == syntax.MINUS &&
			(lit.Token == syntax.INT || lit.Token == syntax.FLOAT) {
			return
		}
		v.add(errAt(x, KindUnsupported, "only a unary minus on a numeric literal is supported"))
		return
	case *syntax.BinaryExpr:
		v.add(&Error{
			Line: int(x.OpPos.Line), Col: int(x.OpPos.Col), Kind: KindUnsupported,
			Msg: "operators are not supported",
		})
		v.expr(x.X, depth+1)
		v.expr(x.Y, depth+1)
		return
	}
	v.add(errAt(e, KindUnsupported, "%s are not supported", describe(e)))
}

func (v *validator) call(x *syntax.CallExpr, depth int) {
	id, ok := x.Fn.(*syntax.Ident)
	if !ok {
		v.add(errAt(x.Fn, KindUnsupported, "only direct calls to LCL functions are supported"))
		return
	}
	lo, hi, known := v.lookup(id.Name)
	if !known {
		err := errAt(id, KindUnknownFunction, "unknown function %q", id.Name)
		err.Name = id.Name
		v.add(err)
	}
	// Keyword arguments and unpacking make the argument count meaningless, so
	// they are reported and the arity and argument rules are skipped.
	bad := false
	for _, a := range x.Args {
		switch ax := a.(type) {
		case *syntax.BinaryExpr:
			if ax.Op == syntax.EQ {
				v.add(errAt(ax, KindUnsupported, "keyword arguments are not supported"))
				bad = true
			}
		case *syntax.UnaryExpr:
			if ax.Op == syntax.STAR || ax.Op == syntax.STARSTAR {
				v.add(errAt(ax, KindUnsupported, "argument unpacking is not supported"))
				bad = true
			}
		}
	}
	arityOK := known && !bad
	if n := len(x.Args); arityOK && (n < lo || (hi >= 0 && n > hi)) {
		err := errAt(id, KindArity, "%s expects %s, got %d", id.Name, arityText(lo, hi), n)
		err.Name, err.MinArgs, err.MaxArgs, err.GotArgs = id.Name, lo, hi, n
		v.add(err)
		arityOK = false
	}
	before := len(v.errs)
	for _, a := range x.Args {
		if isKeywordOrUnpack(a) {
			continue
		}
		v.expr(a, depth+1)
	}
	if arityOK && v.check != nil && len(v.errs) == before {
		if i, msg := v.check(id.Name, x.Args); i >= 0 {
			v.add(errAt(x.Args[i], KindInvalidArgument, "%s", msg))
		}
	}
}

// isKeywordOrUnpack reports whether a is a keyword argument or an unpacking,
// which call has already reported.
func isKeywordOrUnpack(a syntax.Expr) bool {
	switch ax := a.(type) {
	case *syntax.BinaryExpr:
		return ax.Op == syntax.EQ
	case *syntax.UnaryExpr:
		return ax.Op == syntax.STAR || ax.Op == syntax.STARSTAR
	}
	return false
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
func errAt(n syntax.Node, kind Kind, format string, args ...any) *Error {
	p := syntax.Start(n)
	return &Error{Line: int(p.Line), Col: int(p.Col), Kind: kind, Msg: fmt.Sprintf(format, args...)}
}
