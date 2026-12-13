package parser

import (
	"errors"
	"fmt"
	"strings"

	"go.starlark.net/syntax"
)

// Error describes a formula that failed to parse or validate. Line and Col are
// 1-based and refer to the source after escape normalization; both are 0 when
// the position is unknown.
type Error struct {
	// Line is the 1-based line of the offending node, or 0 when unknown.
	Line int
	// Col is the 1-based column of the offending node, or 0 when unknown.
	Col int
	// Msg is a human readable description of the problem.
	Msg string
	// Kind classifies the problem; see the Kind constants.
	Kind Kind
	// Name is the function or identifier concerned (KindUnknownFunction,
	// KindArity, KindUnknownName) or the literal kind (KindUnsupportedLiteral);
	// empty otherwise.
	Name string
	// MinArgs, MaxArgs and GotArgs describe an arity mismatch (KindArity):
	// the accepted range (MaxArgs is negative when unbounded) and the number
	// of arguments received.
	MinArgs, MaxArgs, GotArgs int
}

// Kind classifies an [Error] so callers do not have to parse its message.
type Kind string

// Error kinds.
const (
	// KindSyntax is a syntax error that makes the source unparseable.
	KindSyntax Kind = "syntax"
	// KindMultipleExpressions is a second expression or statement after the
	// first one.
	KindMultipleExpressions Kind = "multiple_expressions"
	// KindAssignment is an assignment statement.
	KindAssignment Kind = "assignment"
	// KindUnsupported is a construct the whitelist does not allow (operators,
	// lists, keyword arguments, ...).
	KindUnsupported Kind = "unsupported"
	// KindUnsupportedLiteral is a literal of a type LCL does not have (bytes).
	KindUnsupportedLiteral Kind = "unsupported_literal"
	// KindUnknownFunction is a call to a function LCL does not define.
	KindUnknownFunction Kind = "unknown_function"
	// KindArity is a call with too few or too many arguments.
	KindArity Kind = "arity"
	// KindUnknownName is a bare name that is not a call.
	KindUnknownName Kind = "unknown_name"
	// KindInvalidArgument is a literal argument that can never be valid.
	KindInvalidArgument Kind = "invalid_argument"
	// KindTooDeep is an expression nested beyond the supported depth.
	KindTooDeep Kind = "too_deep"
)

// Error implements the error interface.
func (e *Error) Error() string {
	if e.Line > 0 {
		return fmt.Sprintf("%d:%d: %s", e.Line, e.Col, e.Msg)
	}
	return e.Msg
}

// Parse trims and escape-normalizes src and parses it as a single Starlark
// expression. It returns the expression and the normalized source it was
// parsed from. Failures are *[Error] values.
func Parse(src string) (syntax.Expr, string, error) {
	norm := Normalize(trim(src))
	expr, err := (&syntax.FileOptions{}).ParseExpr("<lcl>", norm, 0)
	if err != nil {
		return nil, "", FromSyntax(err)
	}
	return expr, norm, nil
}

// FromSyntax converts a Starlark syntax or resolver error into an *[Error].
func FromSyntax(err error) error {
	var se syntax.Error
	if errors.As(err, &se) {
		return &Error{Line: int(se.Pos.Line), Col: int(se.Pos.Col), Msg: se.Msg, Kind: syntaxKind(se.Msg)}
	}
	return &Error{Msg: err.Error(), Kind: KindSyntax}
}

// syntaxKind classifies a Starlark syntax error message: a statement or
// expression that follows the first expression is either an assignment or a
// second expression; everything else is a plain syntax error.
func syntaxKind(msg string) Kind {
	switch {
	case !strings.Contains(msg, "after expression, want EOF"):
		return KindSyntax
	case strings.HasPrefix(msg, "got '='"):
		return KindAssignment
	default:
		return KindMultipleExpressions
	}
}

// trim strips surrounding whitespace, which Starlark would otherwise reject as
// an unexpected indent. Leading newlines are kept so reported line numbers
// still match the caller's source.
func trim(src string) string {
	body := strings.TrimRight(src, " \t\r\n")
	rest := strings.TrimLeft(body, " \t\r\n")
	lead := body[:len(body)-len(rest)]
	return strings.Repeat("\n", strings.Count(lead, "\n")) + rest
}
