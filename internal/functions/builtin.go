package functions

import (
	"errors"
	"fmt"

	"go.starlark.net/starlark"

	"github.com/layrz-software/lcl/internal/evalctx"
)

// allowsNone reports whether the function accepts None at argument position
// i without short-circuiting to None.
func (f *function) allowsNone(i int) bool {
	return i < 64 && f.noneOK&(1<<uint(i)) != 0
}

// builtin wraps the implementation of f into a Starlark builtin. It is the
// single place that implements None propagation: if any argument is None and
// the function does not list that position in noneOK, the result is None and
// the implementation is never called.
func (f *function) builtin() *starlark.Builtin {
	return starlark.NewBuiltin(f.name, func(t *starlark.Thread, _ *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
		if len(kwargs) != 0 {
			return nil, fmt.Errorf("lcl: %s: keyword arguments are not supported", f.name)
		}
		e, ok := evalctx.From(t)
		if !ok {
			return nil, errors.New("lcl: missing evaluation environment")
		}
		for i, a := range args {
			if a == starlark.None && !f.allowsNone(i) {
				return starlark.None, nil
			}
		}
		return f.impl(e, args), nil
	})
}
