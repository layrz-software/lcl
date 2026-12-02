# Layrz Compute Language (LCL) for Go

[![Go Reference](https://pkg.go.dev/badge/github.com/layrz-software/lcl.svg)](https://pkg.go.dev/github.com/layrz-software/lcl)
[![Go](https://img.shields.io/github/go-mod/go-version/layrz-software/lcl?logo=go&logoColor=white)](https://github.com/layrz-software/lcl)
[![GitHub license](https://img.shields.io/github/license/layrz-software/lcl?logo=github)](https://github.com/layrz-software/lcl)

LCL is the formula language Layrz uses for sensors and triggers. This package is a sandboxed, embeddable Go runtime for it, built on [Starlark](https://github.com/google/starlark-go): compile a formula once, evaluate it for every incoming message, and share the compiled program freely between goroutines.

## Documentation

The language reference and the function catalog live at [developers.layrz.com/lcl](https://developers.layrz.com/lcl/). The Go API is documented on [pkg.go.dev](https://pkg.go.dev/github.com/layrz-software/lcl).

## Installation

```bash
go get github.com/layrz-software/lcl
```

Requires Go `1.27.0` or later.

## Usage

```go
package main

import (
	"context"
	"fmt"

	"github.com/layrz-software/lcl"
)

func main() {
	prog, err := lcl.Compile(`IF(GREATER_THAN(GET_SENSOR("engine.temp", 0), 95), "OVERHEAT", "NORMAL")`)
	if err != nil {
		fmt.Println("compile:", err)
		return
	}

	msg := &lcl.Context{Sensors: map[string]any{"engine.temp": 99}}
	result, err := prog.Eval(context.Background(), msg)
	if err != nil {
		fmt.Println("eval:", err)
		return
	}
	fmt.Println(result) // OVERHEAT
}
```

Results are plain Go values: `nil`, `bool`, `int64` (or `*big.Int` when it does not fit), `float64` and `string`. As in the Python engine, arithmetic returns floats (`SUM(1, 2)` is `3.0`) while `ROUND`, `CEIL`, `FLOOR` and `TO_INT` return ints.

Problems with the data (a missing parameter, a failed cast, a division by zero, an invalid regex) never fail an evaluation: the result is `nil`. `Eval` returns an error only for engine-level problems: exceeding the step budget (`lcl.ErrStepLimit`, tunable with `lcl.WithMaxSteps`), a cancelled `context.Context`, or an internal panic (`lcl.ErrInternal`). A formula the validator rejects fails at `Compile` with a `*lcl.CompileError` that carries the line and column.

## Performance

A preview from `go test -run '^$' -bench . -benchmem -count 5` (median of 5 runs):

| Benchmark | ns/op | B/op | allocs/op |
|---|---|---|---|
| Eval, simple (`SUM(GET_SENSOR("a", 0), 1)`) | 1090 | 960 | 18 |
| Eval, nested (`IF` / `AND_OPERATOR` / `CONCAT` tree) | 2482 | 1305 | 28 |
| Compile, uncached (the nested formula) | 23247 | 10352 | 180 |
| Compile + Eval, cached | 2546 | 1321 | 29 |
| Compile + Eval, uncached | 26398 | 11672 | 208 |

Measured on an AMD Ryzen 7 5700X 8-Core Processor (linux/amd64, Go 1.27.4). Run the benchmarks yourself with `go test -run '^$' -bench . -benchmem`.

`Compile` keeps a bounded LRU cache of compiled formulas (1024 by default, see `lcl.DefaultCache`, `lcl.NewCache` and `lcl.WithoutCache`), so a service that receives the formula with every message can simply call `Compile` and `Eval` each time: repeated formulas cost a cache lookup instead of a compile, and compile failures are cached too. A cached program retains roughly 1 to 2 KiB.

## Differences from the Python engine

LCL runs in production on the Python `layrz-sdk` engine, and this package matches it function by function: result types, Python truthiness (`IF("", a, b)` is `b`), numeric strings (`SUM(1, "2")` is `3.0`), argument handling and its quirks. These are the only deliberate differences, all fixes for bugs in the Python engine:

1. `CONTAINS`, `STARTS_WITH` and `ENDS_WITH` take `(value, search)` as documented; the Python engine has the arguments reversed. `CONTAINS("Hello", "ell")` is `true`.
2. `REGEX` searches anywhere in the value (`^` and `$` anchor when you write them); the Python engine only matches at the start. `REGEX("xxAB12", "[A-Z]{2}")` is `true`.
3. `DIVIDE` by a divisor that is zero at runtime returns `nil` (`DIVIDE(1, GET_SENSOR("x", 0))`); the Python engine ignores the division and returns the running value (`1.0`).
4. `TO_BOOL("false")` and `TO_BOOL("0")` (any case) are `false`, and `"true"` and `"1"` are `true`; every other value follows Python's `bool()`, so `TO_BOOL("yes")` is `true` and `TO_BOOL("")` is `false`.
5. `INT_TO_HEX(-255)` is `"-ff"`; the Python engine returns `"xff"`.
6. Invalid input returns `nil` instead of an error text used as a value: `GREATER_THAN("10", 5)`, `INSIDE_RANGE("5", 1, 10)`, `TO_FLOAT("abc")`, `CEIL("2.1")` and `HEX_TO_STR("zz")` no longer produce strings like `"Invalid argument 0 - must be real number, not str"`.
7. An exception inside one call (`TO_INT("abc")`, `SQRT(-1)`) makes that call `nil`, which then propagates through the normal `None` rules; the Python engine turns the whole formula into an error string.
8. An unknown function or a wrong number of arguments fails at `Compile` with a `*lcl.CompileError`; the Python engine fails at runtime.
9. The fallback of `GET_PARAM`, `GET_SENSOR`, `GET_CUSTOM_FIELD` and `GET_PREVIOUS_SENSOR` is optional and defaults to `None`; the Python engine's `GET_CUSTOM_FIELD` defaulted to an empty string.
10. `TO_INT` on a decimal string takes the integer part: `TO_INT("3.14")` is `3`, `TO_INT("-3.7")` is `-3` and `TO_INT("1e3")` is `1000`. Text that is not a finite number is `nil`. The Python engine raises for non-integer strings.
11. A divisor that is a literal zero (`DIVIDE(1, 0)`, `DIVIDE(1, 0.0)`, `DIVIDE(1, CONSTANT(0))`) is a compile error, `division by zero is indeterminate`, reported at the divisor's position.

`VERSION()` reports this module's version (the git tag) instead of the SDK version, and `RANDOM` / `RANDOM_INT` draw from Go's generator, so the values differ by nature.

## Extensions

These functions exist only in this package (they are not in the Python engine). Like the rest, `None` in gives `None` out, numeric arguments accept numbers, bools and numeric strings, and an invalid domain or a non-finite result is `nil`.

- `SIN(x)`, `COS(x)`, `TAN(x)`: trigonometry in radians, e.g. `SIN(DIVIDE(PI(), 2))` is `1.0`.
- `TO_RAD(degrees)`, `TO_DEG(radians)`: angle conversion; `TO_RAD(180)` is `3.14159...` and `SIN(TO_RAD(90))` is `1.0`, `TO_DEG(PI())` is `180.0`.
- `LN(x)`: natural logarithm; `LN(E())` is `1.0`, `x <= 0` is `nil`.
- `LOG(x, base)`: logarithm in any positive base other than 1; `LOG(8, 2)` is `3.0`.
- `EXP(x)` is e to the power `x`; `EXP(base, exponent)` is `base ** exponent`: `EXP(2, 10)` is `1024.0`. Results that overflow or are not real are `nil`.
- `MOD(a, b)`: remainder with Python's `%` semantics, the result takes the sign of the divisor: `MOD(-7, 3)` is `2.0`, `MOD(7, -3)` is `-2.0`. A literal zero divisor is a compile error (`division by zero is indeterminate`); a divisor that is zero at runtime is `nil`.
- `ABS(x)`: absolute value; ints stay ints (`ABS(-5)` is `5`) and floats stay floats (`ABS(-5.2)` is `5.2`).
- `PI()`, `E()`: the constants as floats.
- `FACTORIAL(n)`: exact factorial of a whole number from 0 to 100, as an int (a `*big.Int` beyond int64): `FACTORIAL(5)` is `120`. A literal argument that is negative, above 100 or not a whole number is a compile error (`FACTORIAL argument must be an integer between 0 and 100`); the same value at runtime is `nil`.
- `ROUND(x, digits)`: rounds to `digits` decimals (negative digits round to tens, hundreds, ...) like Python's `round(float(x), digits)`: the result is a float, correctly rounded half to even on the exact binary value (`ROUND(3.14159, 2)` is `3.14`, `ROUND(2.675, 2)` is `2.67`, `ROUND(1234.5, -2)` is `1200.0`). the value must be a number or bool (numeric strings are rejected, as in one-argument `ROUND`) and `digits` an int; any other type, or a `nil`, `NaN` or infinite value, gives `nil`. A non-integer literal `digits` is a compile error (`ROUND digits must be an integer`). The one-argument `ROUND(x)` is unchanged and returns an int.
- `SQRT(x, n)`: the `n`-th root, an extension of the Python-compatible `SQRT(x)`: `SQRT(27, 3)` is `3.0`, `SQRT(8, 1.5)` is `4.0`, and a negative `x` has a real root only for an odd whole `n` (`SQRT(-8, 3)` is `-2.0`, `SQRT(-4, 2)` is `nil`). A literal zero index is a compile error (`root index must not be zero`); zero at runtime is `nil`.

## Security model

Formulas are untrusted input, and the runtime is built for that:

- A strict validator whitelists the syntax before anything runs: only calls to known LCL functions with positional arguments, string, number and boolean literals, `None`, and a unary minus on a number. Operators, variables, attribute access, indexing, lambdas and comprehensions are rejected at `Compile`.
- Formulas cannot import modules or reach the file system, network or environment. They only see the data you put in `lcl.Context`.
- Every evaluation has a step budget and honours `context.Context` cancellation, so a runaway formula cannot hang the host. Nesting depth is bounded as well.
- Evaluation state is created per call, so concurrent evaluations of one `*lcl.Program` never share mutable data. Regular expressions run with a timeout.
- A panic inside a builtin or a host callback is recovered and returned as `lcl.ErrInternal`.

## Development

```bash
make help            # list every target
make lab FORMULA='SUM(1, 2)'   # try a formula in the playground (no FORMULA runs the demo)
make tests           # go test ./... -v -cover
make race            # tests with the race detector
make lint            # golangci-lint
make format          # golangci-lint fmt
make cover           # CI-identical line-coverage gate (90%)
make checks          # format, lint, tidy check, tests and coverage gate
make install-hooks   # run `make checks` before every commit
```

See [CONTRIBUTING](CONTRIBUTING) for the commit conventions.

Releases are tags: `git tag vX.Y.Z` on `main` and `git push --tags` creates the GitHub Release, and the Go module proxy serves the version. `VERSION()` in a formula and `lcl.EngineVersion()` report that tag, so there is no version constant to bump.

## FAQ

### Why is this package called `lcl`?

LCL stands for **Layrz Compute Language**, our interpretation of a calculation language (like the formulas in Microsoft Excel or Google Sheets) to perform mathematical and logical operations within Layrz.

We believe that the best way to solve a problem is to make it easy to solve. That's why we created LCL: *easy to learn, easy to use, and powerful enough to solve any problem*, even for people without a technical background. This package brings that same language to Go. Read the full reference at [developers.layrz.com/lcl](https://developers.layrz.com/lcl/).

### I have a question, how can I contact you?

If you need more assistance, you can open an issue on the [Repository](https://github.com/layrz-software/lcl) and we're happy to help you :)

## License

This project is licensed under the Apache License, Version 2.0 - see the [LICENSE](LICENSE) file for details. Redistributions must keep the [LICENSE](LICENSE) and [NOTICE](NOTICE) files.

Copyright © 2026 Layrz, Inc.

## Who are we? / Want to work with us?

**Layrz, Inc.** is leading the next industrial revolution. We build Layrz, a modular, plug & play IoT platform that helps companies and industries monitor, automate and control their operations in real time, from sensors and alerts to decisions, across Latin America, the United States and Europe.

Want to build with us? Contact us at [sales@layrz.com](mailto:sales@layrz.com) or via WhatsApp at [+(507)-6979-3073](https://wa.me/50769793073?text=From%20lcl%20go%20library.%20Hello).
