package lcl

import (
	"errors"
	"fmt"
)

// ErrStepLimit is returned by [Program.Eval] when a formula exceeds the
// configured execution step budget (see [WithMaxSteps]).
var ErrStepLimit = errors.New("lcl: execution step limit exceeded")

// ErrInternal is returned (wrapped, with the panic value) by [Program.Eval]
// when evaluation panics, for example because a host callback in [Context]
// panicked. The panic never escapes to the caller.
var ErrInternal = errors.New("lcl: internal error")

// CompileError describes a formula that failed to parse or validate. Line and
// Col are 1-based and refer to the source after Python-style escape
// normalization, so columns following an unknown escape sequence (such as \d)
// on the same line may be shifted by the number of backslashes inserted.
type CompileError struct {
	// Line is the 1-based line of the offending node, or 0 when unknown.
	Line int
	// Col is the 1-based column of the offending node, or 0 when unknown.
	Col int
	// Msg is a human readable description of the problem.
	Msg string
}

// Error implements the error interface.
func (e *CompileError) Error() string {
	if e.Line > 0 {
		return fmt.Sprintf("lcl: %d:%d: %s", e.Line, e.Col, e.Msg)
	}
	return "lcl: " + e.Msg
}
