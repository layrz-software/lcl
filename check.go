package lcl

import (
	"cmp"
	"errors"
	"slices"

	"github.com/layrz-software/lcl/internal/functions"
	"github.com/layrz-software/lcl/internal/parser"
)

// Check reports every problem of a formula, where [Compile] stops at the first
// one. It returns nil when the formula is valid, that is, when [Compile] would
// succeed. The errors are in source order (by line, then column) and carry the
// same position, message and structured fields as the one [Compile] returns
// for the first of them; see [CompileError] and [ErrorKind].
//
// A formula that cannot be parsed (a syntax error, a second expression, an
// assignment) yields exactly one error, because there is no syntax tree to
// inspect. Otherwise Check keeps walking the tree: a call to an unknown
// function or with a wrong number of arguments is reported and its arguments
// are still checked, so ADD(NOPE(1), IF(1, 2)) gives three errors.
//
// Check never evaluates the formula and bypasses the compile cache, so it is
// safe to call once per keystroke from an editor backend without evicting the
// formulas a service evaluates. Its options are accepted for symmetry with
// [Compile]; none of them changes what is valid.
func Check(src string, _ ...CompileOption) []*CompileError {
	expr, _, err := parser.Parse(src)
	if err != nil {
		return []*CompileError{publicError(asParserError(err))}
	}
	perrs := parser.ValidateAll(expr, functions.Arity, functions.Check)
	if len(perrs) == 0 {
		if _, err := buildFunc(expr); err != nil {
			return []*CompileError{publicError(asParserError(parser.FromSyntax(err)))}
		}
		return nil
	}
	out := make([]*CompileError, len(perrs))
	for i, pe := range perrs {
		out[i] = publicError(pe)
	}
	slices.SortStableFunc(out, func(a, b *CompileError) int {
		return cmp.Or(cmp.Compare(a.Line, b.Line), cmp.Compare(a.Col, b.Col))
	})
	return out
}

// asParserError returns err as a *parser.Error, wrapping any other error.
func asParserError(err error) *parser.Error {
	var pe *parser.Error
	if errors.As(err, &pe) {
		return pe
	}
	return &parser.Error{Msg: err.Error(), Kind: parser.KindSyntax}
}
