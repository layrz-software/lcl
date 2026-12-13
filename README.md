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

Problems with the data (a missing parameter, a failed cast, a division by zero, an invalid regex) never fail an evaluation: the result is `nil`. `Eval` returns an error only for engine-level problems: exceeding the step budget (`lcl.ErrStepLimit`, tunable with `lcl.WithMaxSteps`), a cancelled `context.Context`, or an internal panic (`lcl.ErrInternal`). A formula the validator rejects fails at `Compile` with a `*lcl.CompileError` that carries the line and column. `lcl.Check` reports every such problem of a formula (not just the first), each with a `Kind` and structured fields, which is what an editor or linter needs.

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
