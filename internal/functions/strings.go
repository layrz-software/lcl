package functions

import (
	"regexp"
	"strings"
	"time"

	"github.com/dlclark/regexp2"
	"go.starlark.net/starlark"

	"github.com/layrz-software/lcl/internal/convert"
	"github.com/layrz-software/lcl/internal/evalctx"
)

// stringFunctions returns the string operations category.
func stringFunctions() []*function {
	return []*function{
		{name: "CONCAT", minArgs: 0, maxArgs: variadic, impl: concat},
		{name: "SUBSTRING", minArgs: 2, maxArgs: 3, impl: substring},
		{name: "CONTAINS", minArgs: 2, maxArgs: 2, impl: stringPredicate(strings.Contains)},
		{name: "STARTS_WITH", minArgs: 2, maxArgs: 2, impl: stringPredicate(strings.HasPrefix)},
		{name: "ENDS_WITH", minArgs: 2, maxArgs: 2, impl: stringPredicate(strings.HasSuffix)},
		{name: "REGEX", minArgs: 2, maxArgs: 2, impl: regex},
	}
}

// concat implements CONCAT: every argument is rendered with Python str()
// rules and the pieces are joined; unsupported types yield None.
func concat(_ *evalctx.Env, args []starlark.Value) starlark.Value {
	var b strings.Builder
	for _, a := range args {
		s, ok := convert.PyStr(a)
		if !ok {
			return starlark.None
		}
		b.WriteString(s)
	}
	return starlark.String(b.String())
}

// substring implements SUBSTRING(value, start, end?) with Python slice
// semantics over runes: negative indices count from the end and out of range
// indices are clamped.
func substring(_ *evalctx.Env, args []starlark.Value) starlark.Value {
	s, ok := args[0].(starlark.String)
	if !ok {
		return starlark.None
	}
	runes := []rune(string(s))
	n := len(runes)
	start, ok := sliceIndex(args[1], n)
	if !ok {
		return starlark.None
	}
	end := n
	if len(args) == 3 {
		if end, ok = sliceIndex(args[2], n); !ok {
			return starlark.None
		}
	}
	if start >= end {
		return starlark.String("")
	}
	return starlark.String(string(runes[start:end]))
}

// sliceIndex normalizes an int index like Python's slice machinery for a
// sequence of length n. Ints and bools (True is 1) are accepted.
func sliceIndex(v starlark.Value, n int) (int, bool) {
	i, ok := v.(starlark.Int)
	if !ok {
		b, isBool := v.(starlark.Bool)
		if !isBool {
			return 0, false
		}
		i = starlark.MakeInt(0)
		if b {
			i = starlark.MakeInt(1)
		}
	}
	x, fits := i.Int64()
	if !fits {
		if i.Sign() < 0 {
			return 0, true
		}
		return n, true
	}
	if x < 0 {
		x += int64(n)
		if x < 0 {
			x = 0
		}
	}
	if x > int64(n) {
		x = int64(n)
	}
	return int(x), true
}

// stringPredicate builds CONTAINS, STARTS_WITH and ENDS_WITH. By default the
// first argument is the text and the second the search term, (value, search);
// the Python engine reverses them. A program compiled with the Python
// compatibility mode (evalctx.Compat.SearchFirst) uses the Python order,
// (search, value), instead. Both are rendered with str(), so numbers and bools
// work too. Other types yield None in either mode.
func stringPredicate(fn func(s, sub string) bool) implFunc {
	return func(e *evalctx.Env, args []starlark.Value) starlark.Value {
		if e.Compat.SearchFirst {
			args = []starlark.Value{args[1], args[0]}
		}
		s, ok1 := convert.PyStr(args[0])
		sub, ok2 := convert.PyStr(args[1])
		if !ok1 || !ok2 {
			return starlark.None
		}
		return starlark.Bool(fn(s, sub))
	}
}

// regexTimeout bounds a single match so catastrophic backtracking cannot
// stall an evaluation.
const regexTimeout = time.Second

// pyNamedBackref matches Python's (?P=name) backreference syntax.
var pyNamedBackref = regexp.MustCompile(`\(\?P=(\w+)\)`)

// regex implements REGEX(value, pattern) with Python re.search semantics: true
// when the pattern matches anywhere in value. Invalid patterns and timeouts
// yield None.
func regex(e *evalctx.Env, args []starlark.Value) starlark.Value {
	s, ok1 := args[0].(starlark.String)
	pat, ok2 := args[1].(starlark.String)
	if !ok1 || !ok2 {
		return starlark.None
	}
	re, ok := compileRegex(e, string(pat))
	if !ok {
		return starlark.None
	}
	m, err := re.MatchString(string(s))
	if err != nil {
		return starlark.None
	}
	return starlark.Bool(m)
}

// compileRegex compiles a Python-flavored pattern with regexp2, caching the
// result. Python's named group syntax (?P<n>..) and (?P=n) is translated to
// the .NET spelling regexp2 understands.
func compileRegex(e *evalctx.Env, pattern string) (*regexp2.Regexp, bool) {
	if re, ok := e.Caches.Regexes.Get(pattern); ok {
		return re, true
	}
	translated := strings.ReplaceAll(pattern, "(?P<", "(?<")
	translated = pyNamedBackref.ReplaceAllString(translated, `\k<$1>`)
	re, err := regexp2.Compile(translated, regexp2.None)
	if err != nil {
		return nil, false
	}
	re.MatchTimeout = regexTimeout
	e.Caches.Regexes.Put(pattern, re)
	return re, true
}
