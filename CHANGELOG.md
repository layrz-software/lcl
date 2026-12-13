# Changelog

## 1.2.0

### Engine

* New `Check(src, opts...) []*CompileError`: reports every problem of a formula in source order instead of stopping at the first one like `Compile`. A formula that cannot be parsed yields a single error. `Check` never evaluates and bypasses the compile cache.
* `CompileError` has new fields: `Kind` (`ErrorKind`, with the constants `KindSyntax`, `KindMultipleExpressions`, `KindAssignment`, `KindUnsupported`, `KindUnsupportedLiteral`, `KindUnknownFunction`, `KindArity`, `KindUnknownName`, `KindInvalidArgument` and `KindTooDeep`), `Name`, and `MinArgs`, `MaxArgs`, `GotArgs` for arity errors, so callers no longer parse the message. `Compile` and `Evaluate` behave exactly as before; the error `Line`, `Col` and `Msg` are unchanged.

## 1.1.0

### Engine

* New option `WithPythonCompat`: compiles a program in Python-compatibility mode, for hosts that must evaluate formulas written for the Python LCL engine. The mode is part of the compiled program and of the compile cache key, so the same source compiled with and without it never shares a `Program`. The default behaviour is unchanged.
* The `cmd/lab` playground accepts `-python-compat` (`make lab LAB_FLAGS=-python-compat`).

### Language

* In Python-compatibility mode `CONTAINS`, `STARTS_WITH` and `ENDS_WITH` take `(search, value)`, the argument order of the Python engine, instead of the default `(value, search)`. Non-string arguments still give `None`. No other function is affected.

## 1.0.1

### Docs

* The README no longer has the performance, differences and extensions sections. The function reference, the Go-only extensions and the differences from the Python engine live in the `/lcl` skill references (`.claude/skills/lcl/references/`).

## 1.0.0

First release of `github.com/layrz-software/lcl`, an embeddable, sandboxed runtime for LCL (Layrz Compute Language) built on Starlark.

### Engine

* `Compile` parses, validates and compiles a formula into an immutable `Program`. `Program.Eval` runs it against a `Context` and is safe for concurrent use by many goroutines.
* `Compile` is cached by default in a bounded LRU (`DefaultCacheSize` = 1024 programs, compile errors included), so compiling the formula on every message is cheap. `WithoutCache`, `NewCache`, `(*Cache).Compile`, `Len`, `Purge` and `DefaultCache` give control over it.
* `Context` supplies the payload, sensors, previous sensors, custom fields, primary device, and the time and distance deltas, plus an injectable clock and random source for deterministic tests.
* Results are plain Go values: `nil`, `bool`, `int64` (or `*big.Int`), `float64` and `string`.
* `EngineVersion` and `VersionString` report the module version from the Go build information (the git tag), with no version constant to bump. The `VERSION()` function returns it.

### Security

* Formulas are treated as untrusted input. A strict whitelist validator accepts only calls to known LCL functions with positional arguments, string, int and float literals, `None`, `True`, `False` and a unary minus on a numeric literal. Rejections are `*CompileError` values with line and column.
* Formulas cannot import modules or reach the file system, network or environment. They only see the data in `Context`.
* Every evaluation has a configurable step budget (`WithMaxSteps`, default `DefaultMaxSteps`) that returns `ErrStepLimit`, and cancelling the `context.Context` stops a running formula. Nesting depth is bounded.
* A panic inside a function or a host callback is recovered and returned as an error wrapping `ErrInternal`.

### Language

* Every LCL function is implemented: data extraction, logic, arithmetic, type transformers, strings, randomizers and utilities (`FunctionNames` lists them).
* Behaviour matches the Python LCL engine function by function: result types (arithmetic returns floats; `ROUND`, `CEIL`, `FLOOR` and `TO_INT` return ints), Python truthiness in `IF`, `NOT`, `AND_OPERATOR` and `OR_OPERATOR`, numeric strings converted like `float()` and `int()`, Python-style string escapes, `(?P<name>...)` regex groups and lookarounds, `str()` rendering and `strftime` directives.
* Deliberate fixes over the Python engine:
  * `CONTAINS`, `STARTS_WITH` and `ENDS_WITH` take `(value, search)`.
  * `REGEX` searches anywhere in the value instead of only matching at the start.
  * A literal zero divisor in `DIVIDE` is a compile error (`division by zero is indeterminate`); a zero at runtime returns `None`.
  * `TO_BOOL` converts `1`/`0` and `"true"`/`"false"` (any case) explicitly, and anything else follows Python `bool()`.
  * `TO_INT` of a decimal string takes the integer part (`TO_INT("3.14")` is `3`).
  * `INT_TO_HEX(-255)` is `"-ff"`.
  * Invalid input returns `None` instead of error text, and an error inside one call only makes that call `None`.
  * Unknown functions and wrong argument counts are compile errors.
  * The fallback of the `GET_*` functions is optional and defaults to `None`.
* Go-only extensions:
  * `SIN`, `COS`, `TAN`, `TO_RAD` and `TO_DEG`.
  * `LN`, `LOG(x, base)` and `EXP(x)` / `EXP(base, exponent)`.
  * `MOD(a, b)` (Python-style remainder) and `ABS`.
  * `PI()` and `E()`.
  * `FACTORIAL(n)` for 0 to 100.
  * `SQRT(x, n)` for the n-th root.
  * `ROUND(x, digits)` rounds to a number of decimals like Python's `round()`.
  * Literal arguments that can never be valid are compile errors: a zero divisor in `MOD`, a zero `SQRT` index, a non-integer `ROUND` digits value and a `FACTORIAL` argument outside 0 to 100.

### Tooling

* A playground (`cmd/lab`) to try formulas: `make lab FORMULA='SUM(1, 2)'`.
* A Makefile, golangci-lint configuration, a 90% line-coverage gate, and GitHub workflows for pull-request checks and tag-based releases.
* Go benchmarks: `BenchmarkEval`, `BenchmarkCompile`, `BenchmarkCompileEval` (cached and uncached) and `BenchmarkCompileEvalParallel`.
* A Claude Code plugin (`layrz-lcl`) with the `/lcl` skill for writing LCL formulas, and an `AGENTS.md` guide for AI coding agents.
* Licensed under the Apache License 2.0 (`LICENSE`, `NOTICE`).
