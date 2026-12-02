// Package lcl is an embeddable evaluator for LCL (Layrz Compute Language), a
// formula language for IoT sensors, implemented on top of Starlark.
//
// An LCL formula is a single expression: a tree of UPPER_CASE function calls
// whose leaves are literals. There are no variables, operators or loops:
//
//	IF(GREATER_THAN(GET_SENSOR("engine.temp", 0), 95), CONSTANT("OVERHEAT"), CONSTANT("NORMAL"))
//
// Every formula is also a syntactically valid Starlark expression, so the
// package reuses go.starlark.net for parsing and execution. A strict AST
// whitelist (see [Compile]) guarantees that only LCL constructs are accepted.
//
// # Usage
//
// Compile a formula once and evaluate it many times, from any number of
// goroutines. [Compile] is cached, so a service that receives the formula with
// every message may call it per message (see [Cache] and [WithoutCache]):
//
//	prog, err := lcl.Compile(`SUM(GET_PARAM("123.a", 0), 1)`)
//	if err != nil { ... }
//	v, err := prog.Eval(ctx, &lcl.Context{Payload: map[string]any{"123.a": 41}})
//	// v == float64(42)
//
// # Semantics
//
// The behaviour matches the original Python engine (layrz-sdk), including its
// result types and quirks, except for a short list of deliberate fixes:
//
//   - None propagation: if any argument is None the function returns None
//     (the fallback of the GET_* functions, IS_NONE, IF branches and CONSTANT
//     are the exceptions).
//   - Arithmetic (SUM, SUBSTRACT, MULTIPLY, DIVIDE, SQRT, TO_FLOAT, NOW)
//     returns floats; ROUND, CEIL, FLOOR and TO_INT return ints. Numeric
//     strings convert like Python's float() and int().
//   - Conditions use Python truthiness: IF("", a, b) is b, NOT(1) is false.
//   - A divisor that is a literal zero (DIVIDE(1, 0), also CONSTANT(0)) is a
//     compile error, "division by zero is indeterminate"; a divisor that is
//     zero only at runtime yields None. TO_INT of a decimal string takes the
//     integer part (TO_INT("3.14") is 3).
//   - CONTAINS, STARTS_WITH and ENDS_WITH take (value, search), the reverse of
//     the Python engine. [WithPythonCompat] compiles a program that uses the
//     Python order, (search, value), so formulas written for the Python
//     engine evaluate identically.
//   - Invalid input (a type mismatch, a failed cast, an invalid regex) yields
//     None, never an error and never error text. [Program.Eval] only fails
//     for engine-level problems: exceeding the step limit ([ErrStepLimit]),
//     context cancellation, or a recovered panic ([ErrInternal]).
//
// # Extensions
//
// A few functions exist only in this package: SIN, COS, TAN, TO_RAD, TO_DEG, LN, LOG, EXP,
// MOD (Python % semantics), ABS (ints stay ints, floats stay floats), PI, E,
// FACTORIAL (exact, 0 to 100), the two-argument SQRT(x, n), the n-th root, and
// the two-argument ROUND(x, digits), which rounds to a number of decimals like
// Python's round() and returns a float. MOD and DIVIDE reject a literal zero
// divisor, SQRT a literal zero index, ROUND a non-integer literal digits and
// FACTORIAL a literal argument outside 0 to 100, at [Compile] time.
//
// Results are Go-native values: nil, bool, int64 (or *big.Int when the value
// does not fit), float64 and string.
//
// The only package-level mutable state is the compile cache behind [Compile]
// ([DefaultCache]); everything else is stateless. The package performs no I/O
// besides time zone lookups through [time.LoadLocation]; hosts running on minimal
// images should import time/tzdata so UNIX_TO_STR can resolve IANA names.
package lcl
