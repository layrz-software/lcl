package lcl

import "github.com/layrz-software/lcl/internal/evalctx"

// DefaultMaxSteps is the execution step budget applied to every evaluation
// unless overridden with [WithMaxSteps].
const DefaultMaxSteps uint64 = 100_000

// CompileOption customizes [Compile].
type CompileOption func(*compileConfig)

type compileConfig struct {
	maxSteps uint64
	noCache  bool
	compat   evalctx.Compat
}

// newConfig applies opts on top of the defaults.
func newConfig(opts []CompileOption) compileConfig {
	cfg := compileConfig{maxSteps: DefaultMaxSteps}
	for _, o := range opts {
		o(&cfg)
	}
	return cfg
}

// WithoutCache makes [Compile] (and [Cache.Compile]) bypass the compile cache:
// the formula is compiled from scratch and the result is neither looked up nor
// stored.
func WithoutCache() CompileOption {
	return func(c *compileConfig) { c.noCache = true }
}

// WithMaxSteps sets the maximum number of Starlark execution steps a single
// [Program.Eval] call may consume. A value of 0 keeps [DefaultMaxSteps].
func WithMaxSteps(n uint64) CompileOption {
	return func(c *compileConfig) {
		if n > 0 {
			c.maxSteps = n
		}
	}
}

// WithPythonCompat compiles the formula in Python-compatibility mode, in which
// the program follows the Python LCL engine where this library deliberately
// differs from it. Today that is the argument order of CONTAINS, STARTS_WITH
// and ENDS_WITH: (search, value) instead of the default (value, search), so
// CONTAINS("PUMP", GET_PARAM("dev.event.type")) asks whether the event contains
// "PUMP". Formulas written for the Python engine then evaluate identically.
//
// The mode is part of the program and of the compile cache key, so the same
// source compiled with and without it yields two distinct programs. Other
// differences (REGEX, DIVIDE, TO_BOOL, TO_INT, ...) are not affected.
func WithPythonCompat() CompileOption {
	return func(c *compileConfig) { c.compat.SearchFirst = true }
}
