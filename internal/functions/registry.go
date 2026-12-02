package functions

import (
	"sort"
	"sync"

	"go.starlark.net/starlark"

	"github.com/layrz-software/lcl/internal/evalctx"
)

// implFunc is the body of an LCL function. It receives arguments that already
// passed None propagation and arity validation, and returns starlark.None to
// signal a runtime failure.
type implFunc func(e *evalctx.Env, args []starlark.Value) starlark.Value

// function describes one LCL function: its arity and None behavior.
type function struct {
	name string
	// minArgs and maxArgs bound the argument count; maxArgs < 0 is variadic.
	minArgs, maxArgs int
	// noneOK is a bitmask of argument positions that may be None without the
	// call short-circuiting to None.
	noneOK uint64
	impl   implFunc
}

// variadic marks a function as accepting any number of arguments above min.
const variadic = -1

// registry maps LCL function names to their definitions. It is built once at
// package initialization and never mutated afterwards.
var registry = buildRegistry()

// buildRegistry collects the functions of every category.
func buildRegistry() map[string]*function {
	groups := [][]*function{
		extractionFunctions(),
		logicFunctions(),
		arithmeticFunctions(),
		transformFunctions(),
		stringFunctions(),
		utilityFunctions(),
		mathFunctions(),
	}
	m := make(map[string]*function)
	for _, g := range groups {
		for _, f := range g {
			m[f.name] = f
		}
	}
	return m
}

// predeclared is the shared Starlark global environment. Builtins are
// immutable and the dictionary is never written after construction, so one
// instance serves every program and goroutine.
var predeclared = sync.OnceValue(func() starlark.StringDict {
	d := make(starlark.StringDict, len(registry))
	for name, f := range registry {
		d[name] = f.builtin()
	}
	return d
})

// Predeclared returns the Starlark global environment exposing every LCL
// function as a builtin. The result is shared and read-only: callers must not
// modify it.
func Predeclared() starlark.StringDict { return predeclared() }

// Names returns the sorted names of every LCL function the engine implements.
func Names() []string {
	names := make([]string, 0, len(registry))
	for n := range registry {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// bit returns the noneOK mask for the given argument positions.
func bit(positions ...uint) uint64 {
	var m uint64
	for _, p := range positions {
		m |= 1 << p
	}
	return m
}

// Arity reports the accepted argument count of the function called name: at
// least min and at most max arguments, where a negative max means variadic.
// ok is false when no such function exists. It satisfies parser.Lookup.
func Arity(name string) (min, max int, ok bool) {
	f, found := registry[name]
	if !found {
		return 0, 0, false
	}
	return f.minArgs, f.maxArgs, true
}
