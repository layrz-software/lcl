package lcl

import (
	"context"
	"errors"
	"fmt"

	"go.starlark.net/starlark"
	"go.starlark.net/syntax"

	"github.com/layrz-software/lcl/internal/convert"
	"github.com/layrz-software/lcl/internal/evalctx"
	"github.com/layrz-software/lcl/internal/functions"
	"github.com/layrz-software/lcl/internal/parser"
)

// Program is a compiled LCL formula. It is immutable after [Compile] (apart
// from internal bounded caches guarded by locks) and safe for concurrent use
// by many goroutines.
type Program struct {
	fn       *starlark.Function
	maxSteps uint64
	caches   *evalctx.Caches
	compat   evalctx.Compat
}

// Compile parses, validates and compiles an LCL formula. The returned
// *Program can be evaluated any number of times. Errors are *[CompileError]
// values carrying the position of the offending construct.
//
// Compile is transparently cached: compiling the same source with the same
// options returns the same immutable *Program (or the same *CompileError)
// without parsing again, so a service may call Compile for every message.
// The cache is the bounded LRU returned by [DefaultCache]; pass
// [WithoutCache] to bypass it, or use [NewCache] for an isolated one.
func Compile(src string, opts ...CompileOption) (*Program, error) {
	return defaultCache.Compile(src, opts...)
}

// compileUncached does the real work of Compile for an already resolved
// configuration.
func compileUncached(src string, cfg compileConfig) (*Program, error) {
	expr, _, err := parser.Parse(src)
	if err != nil {
		return nil, compileError(err)
	}
	if err := parser.Validate(expr, functions.Arity, functions.Check); err != nil {
		return nil, compileError(err)
	}
	fn, err := buildFunc(expr)
	if err != nil {
		return nil, compileError(parser.FromSyntax(err))
	}
	return &Program{
		fn:       fn,
		maxSteps: cfg.maxSteps,
		caches:   evalctx.NewCaches(),
		compat:   cfg.compat,
	}, nil
}

// Eval evaluates the program against c, which may be nil for an empty
// context. Runtime failures inside LCL functions produce a nil result, not an
// error; Eval fails only with [ErrStepLimit], when ctx is cancelled (the
// returned error then wraps ctx.Err()), or with [ErrInternal] when a builtin,
// a host callback in c or the interpreter panics.
func (p *Program) Eval(ctx context.Context, c *Context) (result any, err error) {
	defer func() {
		if r := recover(); r != nil {
			result, err = nil, fmt.Errorf("%w: %v", ErrInternal, r)
		}
	}()
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("lcl: evaluation cancelled: %w", err)
	}
	if c == nil {
		c = &Context{}
	}
	th := &starlark.Thread{Name: "lcl"}
	evalctx.Attach(th, &evalctx.Env{C: c, Caches: p.caches, Version: VersionString(), Compat: p.compat})
	th.SetMaxExecutionSteps(p.maxSteps)
	exceeded := false
	th.OnMaxSteps = func(t *starlark.Thread) {
		exceeded = true
		t.Cancel("step limit exceeded")
	}
	stop := context.AfterFunc(ctx, func() { th.Cancel(ctx.Err().Error()) })
	defer stop()

	v, err := starlark.Call(th, p.fn, nil, nil)
	if err != nil {
		if exceeded {
			return nil, ErrStepLimit
		}
		if cerr := ctx.Err(); cerr != nil {
			return nil, fmt.Errorf("lcl: evaluation cancelled: %w", cerr)
		}
		return nil, fmt.Errorf("lcl: %w", err)
	}
	return convert.FromStarlark(v), nil
}

// buildFunc compiles the already parsed expression into a no-argument
// Starlark function by wrapping it in "def f(): return <expr>". Starting from
// the parsed AST avoids parsing the source a second time, which is the
// largest cost of Compile.
func buildFunc(expr syntax.Expr) (*starlark.Function, error) {
	pos, _ := expr.Span()
	file := &syntax.File{
		Path:    "<lcl>",
		Options: &syntax.FileOptions{},
		Stmts: []syntax.Stmt{&syntax.DefStmt{
			Def:  pos,
			Name: &syntax.Ident{NamePos: pos, Name: "formula"},
			Body: []syntax.Stmt{&syntax.ReturnStmt{Return: pos, Result: expr}},
		}},
	}
	predeclared := functions.Predeclared()
	prog, err := starlark.FileProgram(file, predeclared.Has)
	if err != nil {
		return nil, err
	}
	globals, err := prog.Init(&starlark.Thread{Name: "lcl-init"}, predeclared)
	if err != nil {
		return nil, err
	}
	fn, ok := globals["formula"].(*starlark.Function)
	if !ok {
		return nil, errors.New("lcl: internal error: formula function missing")
	}
	globals.Freeze()
	return fn, nil
}

// compileError converts a parser failure into the public *CompileError.
func compileError(err error) error {
	var pe *parser.Error
	if errors.As(err, &pe) {
		return publicError(pe)
	}
	return &CompileError{Msg: err.Error(), Kind: KindSyntax}
}

// publicError converts a parser error into the public *CompileError.
func publicError(pe *parser.Error) *CompileError {
	return &CompileError{
		Line: pe.Line, Col: pe.Col, Msg: pe.Msg, Kind: ErrorKind(pe.Kind),
		Name: pe.Name, MinArgs: pe.MinArgs, MaxArgs: pe.MaxArgs, GotArgs: pe.GotArgs,
	}
}

// FunctionNames returns the sorted names of every LCL function the engine
// implements.
func FunctionNames() []string { return functions.Names() }
