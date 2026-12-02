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
}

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
		return &Error{Line: int(se.Pos.Line), Col: int(se.Pos.Col), Msg: se.Msg}
	}
	return &Error{Msg: err.Error()}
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
