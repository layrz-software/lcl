package lcl

import (
	"errors"
	"fmt"

	"github.com/layrz-software/lcl/internal/parser"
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
	// Kind classifies the problem so callers do not have to parse Msg. It is
	// never empty on errors returned by [Compile] or [Check].
	Kind ErrorKind
	// Name is the function or identifier concerned for [KindUnknownFunction],
	// [KindArity] and [KindUnknownName], and "bytes" for
	// [KindUnsupportedLiteral]; empty otherwise.
	Name string
	// MinArgs, MaxArgs and GotArgs describe a [KindArity] error: the accepted
	// argument count (MaxArgs is negative when the function is variadic) and
	// the number of arguments the call had. They are zero for other kinds.
	MinArgs, MaxArgs, GotArgs int
}

// ErrorKind classifies a [CompileError].
type ErrorKind string

// The kinds of compile error.
const (
	// KindSyntax is a syntax error that makes the formula unparseable. It is
	// always the only error [Check] reports for such a formula.
	KindSyntax ErrorKind = ErrorKind(parser.KindSyntax)
	// KindMultipleExpressions is a second expression or statement after the
	// first one. It makes the formula unparseable, so [Check] reports only it.
	KindMultipleExpressions ErrorKind = ErrorKind(parser.KindMultipleExpressions)
	// KindAssignment is an assignment statement ("x = ..."). Like
	// [KindMultipleExpressions] it is the only error reported.
	KindAssignment ErrorKind = ErrorKind(parser.KindAssignment)
	// KindUnsupported is a construct the whitelist rejects: operators, lists,
	// dicts, attribute access, keyword arguments, and so on.
	KindUnsupported ErrorKind = ErrorKind(parser.KindUnsupported)
	// KindUnsupportedLiteral is a literal of a type LCL does not have (bytes).
	KindUnsupportedLiteral ErrorKind = ErrorKind(parser.KindUnsupportedLiteral)
	// KindUnknownFunction is a call to a function LCL does not define.
	KindUnknownFunction ErrorKind = ErrorKind(parser.KindUnknownFunction)
	// KindArity is a call with too few or too many arguments.
	KindArity ErrorKind = ErrorKind(parser.KindArity)
	// KindUnknownName is a bare name that is not a call (a variable, a
	// lowercase true or false, or a function name without parentheses).
	KindUnknownName ErrorKind = ErrorKind(parser.KindUnknownName)
	// KindInvalidArgument is a literal argument that can never be valid, for
	// example a literal zero divisor.
	KindInvalidArgument ErrorKind = ErrorKind(parser.KindInvalidArgument)
	// KindTooDeep is an expression nested beyond the supported depth.
	KindTooDeep ErrorKind = ErrorKind(parser.KindTooDeep)
)

// Error implements the error interface.
func (e *CompileError) Error() string {
	if e.Line > 0 {
		return fmt.Sprintf("lcl: %d:%d: %s", e.Line, e.Col, e.Msg)
	}
	return "lcl: " + e.Msg
}
