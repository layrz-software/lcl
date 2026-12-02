package lcl

import (
	"context"
	"testing"
)

// evalWith compiles and evaluates src against c, failing the test on engine errors.
func evalWith(t *testing.T, src string, c *Context) any {
	t.Helper()
	p, err := Compile(src)
	if err != nil {
		t.Fatalf("Compile(%q): %v", src, err)
	}
	v, err := p.Eval(context.Background(), c)
	if err != nil {
		t.Fatalf("Eval(%q): %v", src, err)
	}
	return v
}
