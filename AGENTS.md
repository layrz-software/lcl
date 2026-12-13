# AGENTS.md

This file provides guidance to AI coding agents (Claude Code, Codex, etc.) when working with code in this repository.

## Project Overview

`lcl` (`github.com/layrz-software/lcl`, Apache-2.0, © 2026 Layrz, Inc.) is a sandboxed, embeddable Go runtime for LCL
(Layrz Compute Language), the formula language Layrz uses for sensors and triggers. A formula is a single expression:
a tree of `UPPER_CASE` function calls with literal leaves, no operators, variables or loops. The runtime is built on
[Starlark](https://github.com/google/starlark-go) (`go.starlark.net`): every LCL formula is also a valid Starlark
expression, and a strict AST whitelist decides what is accepted.

It ports the Python `layrz-sdk` LCL engine with full parity except a short list of deliberate bug fixes, plus a few
Go-only extension functions. Language reference: <https://developers.layrz.com/lcl/>. Go API: pkg.go.dev.

Public API surface (root package `lcl`; keep it small and documented):

- `Compile(src, opts...) (*Program, error)` and `(*Program).Eval(ctx, *Context) (any, error)`
- `Context` (alias of the internal evaluation context: payload, sensors, previous sensors, custom fields, primary
  device, time and distance deltas, injectable clock and random source)
- Compile cache: `Cache`, `NewCache`, `DefaultCache`, `(*Cache).Compile`, `Len`, `Purge`, option `WithoutCache`,
  constants `DefaultCacheSize`
- Options: `WithMaxSteps`, `WithPythonCompat`, constant `DefaultMaxSteps`
- Errors: `*CompileError` (line, column, `Kind`, `Name`, arity fields), `ErrStepLimit`, `ErrInternal`; `Check(src, opts...)` returns every `*CompileError` of a formula
- Introspection: `FunctionNames`, `EngineVersion`, `VersionString`

Anything else is `internal/` and must not leak into the public API.

## Repository Structure

- Root package `lcl` (`engine.go`, `cache.go`, `context.go`, `options.go`, `errors.go`, `version.go`, `doc.go`):
  a thin facade over `internal/`. Tests live beside it (`*_test.go`, `example_test.go`, `benchmark_test.go`).
- `internal/parser/` - parse, `Normalize` (Python string escapes), and the AST **validator** (whitelist, arity and per-function literal checks supplied by `functions`)
- `internal/functions/` - the LCL functions: `registry.go` (names, arity, `None` rules), `builtin.go` (the single
  `None`-propagation wrapper), `extraction.go`, `logic.go`, `arithmetic.go`, `math.go` (Go-only extensions),
  `transform.go`, `strings.go`, `utils.go`, and `check.go` (compile-time literal checks)
- `internal/convert/` - Go values to Starlark, Python-compatible `float()`, `int()`, `str()` conversions
- `internal/strftime/` - Python-compatible `strftime` for `UNIX_TO_STR`
- `internal/evalctx/` - per-evaluation environment (`Context`, caches, clock, random source)
- `internal/cache/` - bounded generic cache used for regexes and time zones
- `cmd/lab/` - playground that evaluates a demo table or one formula against a fixed sample context
- `.claude/skills/lcl/` - Claude Code skill for **writing LCL formulas** (`SKILL.md` and `references/`:
  `functions.md`, `semantics.md`, `patterns.md`, `triggers.md`); `.claude-plugin/` packages it as the `layrz-lcl` plugin
- `.github/workflows/` - `checks.yaml` (PR: lint-go, coverage, changelog) and `deploy.yaml` (tag: GitHub Release)
- `.githooks/` - pre-commit runs `make checks`
- Git-ignored local files and directories are private: never commit them and never reference them in published files
  (README, CHANGELOG, docs, comments, workflows, skills).

Dependency direction (no cycles): `lcl` -> `parser`, `functions`, `convert`, `evalctx`, and wires them together
(`parser.Validate` receives `functions.Arity` and `functions.Check` as injected function values, so `parser` imports no
other internal package); `functions` -> `convert`, `evalctx`, `strftime`; `evalctx` -> `cache`; `convert`, `strftime`,
`cache` and `parser` depend on nothing internal.

## Development Commands

Go `1.27.0` or later (`go.mod`; CI uses `1.27.0`). Everything is behind `make`; run `make help` to list targets.

```bash
make help                        # list every target and the current variables
make lab FORMULA='SUM(1, 2)'     # evaluate one formula (no FORMULA runs the demo table)
make tests                       # go test ./... -v -cover
make race                        # tests with the race detector
make lint                        # golangci-lint run ./...
make format                      # golangci-lint fmt ./... (gofmt + goimports)
make vet                         # go vet ./...
make build                       # go build ./...
make tidy                        # go mod tidy
make cover                       # CI-identical line-coverage gate (default 90%, COVERAGE_THRESHOLD=NN to override)
make cover-html                  # coverage.html from the last `make cover`
make checks                      # format, lint, tidy is clean, tests, coverage gate (what the pre-commit hook runs)
make install-hooks               # git config core.hooksPath .githooks
make clean                       # remove coverage artifacts
```

Direct equivalents: `go run ./cmd/lab 'FORMULA'`, `go test ./...`, `go test -race ./...`,
`go test -run '^$' -bench . -benchmem`. The linter version is pinned in `.golangci-lint-version` (`v2.13.2`); config in
`.golangci.yaml`.

## Engine Rules Agents Must Preserve

- **Formulas are untrusted input.** The validator whitelists syntax: calls to known LCL functions with positional
  arguments, string/int/float literals, `None`, `True`, `False`, and a unary minus on a numeric literal. Do **not**
  add Starlark builtins, attribute access, indexing, operators, comprehensions, lambdas or any access to files, network or
  environment. Formulas only see what the host puts in `lcl.Context`.
- **Panics are recovered** and returned as `ErrInternal` (including host callbacks). Evaluation is bounded by the step
  budget (`ErrStepLimit`, `WithMaxSteps`) and honours `context.Context` cancellation; nesting depth is bounded;
  regexes have a timeout. Do not weaken any of these.
- **Parity with the Python `layrz-sdk` engine is the default.** Result types, truthiness, numeric-string handling and
  quirks match it. Every deviation is deliberate, listed in section 8 of `.claude/skills/lcl/references/semantics.md`
  ("Differences from the legacy Python engine") and covered by tests. Do not "fix" a quirk silently: if parity is wrong, add it to that list.
- **Go-only functions** (`SIN COS TAN TO_RAD TO_DEG LN LOG EXP MOD ABS PI E FACTORIAL`, two-argument `SQRT` and
  two-argument `ROUND`) are marked as Go-only in `.claude/skills/lcl/references/functions.md` and in the Go-only
  warning list of `.claude/skills/lcl/SKILL.md`.
- **Data problems yield `None`, never an error or error text.** `Eval` only fails with `ErrStepLimit`, context
  cancellation or `ErrInternal`. `None` propagation lives in one place (`builtin.go`); a function opts a position out
  with `noneOK`.
- **Compile errors only for problems detectable from the literal formula text**: unknown function, wrong arity,
  forbidden syntax, and the literal checks in `internal/functions/check.go` (literal zero divisor in `DIVIDE`/`MOD`,
  literal zero `SQRT` index, non-integer literal `ROUND` digits, literal `FACTORIAL` argument outside 0..100). The same value arriving from data is a
  runtime `None`.
- **Numbers behave like Python:** arithmetic returns floats (`SUM(1, 2)` is `3.0`; `SUM()` is the int `0`), while
  `ROUND` (half to even), `CEIL`, `FLOOR`, `TO_INT` return ints. Results are Go-native: `nil`, `bool`, `int64`
  (or `*big.Int`), `float64`, `string`.
- The only package-level mutable state is the compile cache (`DefaultCache`). Evaluation state is created per call so
  one `*Program` is safe for concurrent use.

## Adding a New LCL Function

1. Implement it in the right `internal/functions/*.go` file by category (do not append to a large file; split instead).
   Go-only math goes in `math.go`.
2. Register it in that file's `...Functions()` list with `minArgs`/`maxArgs` (use `variadic`) and `noneOK` only when
   `None` must pass through. Keep the `None` rule centralized in the wrapper.
3. Invalid input returns `starlark.None`; guard non-finite results with `finite(...)`; never return error text.
4. If a literal argument can never be valid, add the check to `internal/functions/check.go` (message constant,
   argument index) so it is a compile error; the runtime value must still yield `None`.
5. Tests: table tests for normal cases, `None` propagation, wrong types, boundaries, numeric strings and the
   compile-error path (`internal/functions/*_test.go`, `compile_test.go`); keep the 90% line-coverage gate green.
6. Docs: a bullet under `## Unreleased` in `CHANGELOG.md`, the entry (with lab-verified examples) in
   `.claude/skills/lcl/references/functions.md`, the Go-only warning list in `.claude/skills/lcl/SKILL.md` for
   Go-only functions, and section 8 ("Differences from the legacy Python engine") of
   `.claude/skills/lcl/references/semantics.md` for behaviour changes. The README does not list functions.
7. Add a row to `demoFormulas` in `cmd/lab/main.go`.
8. Run `make checks`.

## Quality Gates

- **Coverage:** 90% line coverage minimum, excluding `/cmd/`. CI runs it via `layrz-software/layrz-actions`
  (`check-go` with tests plus `coverage-check` with `threshold: 90`); locally use `make cover`.
- **Lint:** golangci-lint v2.13.2 with `.golangci.yaml` (copyloopvar, dupl, ginkgolinter, goconst, gocyclo, govet,
  ineffassign, lll, misspell, nakedret, prealloc, revive, staticcheck, unconvert, unparam, unused; `dupl`/`lll` are
  relaxed under `internal/` and tests; `SUBSTRACT` is allowed as the historical spelling).
- **Docs:** every exported identifier has a doc comment; every `internal/` package has a `doc.go`.
- **Structure:** files stay under 400 lines; split by responsibility instead of growing a file.
- **Formatting:** Go uses `gofmt` (tabs). The 2-space indentation rule of other projects does **not** apply here; use
  `make format`. Markdown and YAML files use 2 spaces.
- Skill examples under `.claude/skills/lcl/references/` carry verified results (`# → value`); re-check them against
  `go run ./cmd/lab '<formula>'` whenever behaviour changes.

## Contributing

- Commits follow Conventional Commits (see `CONTRIBUTING`): `<type>: <description>`, lowercase type (`feat`, `fix`, `docs`,
  `perf`, `refactor`, `test`, `sec`, `lab`, `exp`, `deps`, `revert`, `chore`, `style`), imperative description without a
  trailing period, optional scope, `BREAKING CHANGE:` in the footer, co-authors in the footer. Several declarations can
  share a commit body, one `<type>: <description>` line each.
- **Signed commits are required** by the organization rulesets.
- Open pull requests against `main`. Required checks: `lint-go` and `coverage`. The `changelog` job comments on PRs.
  User-visible changes go under `## Unreleased` in `CHANGELOG.md`.
- Run `make install-hooks` once so `make checks` runs before every commit.
- **Releases:** tag `vX.Y.Z` on `main` (`git tag vX.Y.Z && git push --tags`). The `deploy` workflow validates the tag
  format and that it is on `main`, then creates the GitHub Release (a tag containing `alpha`, `beta` or `rc` is a
  pre-release). The module proxy serves the tag. There is **no version constant**: `lcl.EngineVersion()`,
  `lcl.VersionString()` and `VERSION()` read the tag from the build information. The `.claude-plugin/plugin.json` version
  tracks the skill and is bumped by hand when the skill changes.

## Documentation Notes

- The README has no performance, differences or extensions sections; keep it that way. Never publish performance
  comparisons with the Python engine.
- Keep `README.md`, `doc.go`, `CHANGELOG.md` and the skill references consistent when behaviour changes.
- The docs site is <https://developers.layrz.com/lcl/>.
