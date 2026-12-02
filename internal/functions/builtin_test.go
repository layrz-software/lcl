package functions

import (
	"strings"
	"testing"

	"go.starlark.net/starlark"

	"github.com/layrz-software/lcl/internal/evalctx"
)

func TestBuiltinRejectsKeywordArguments(t *testing.T) {
	th := &starlark.Thread{}
	evalctx.Attach(th, &evalctx.Env{C: &evalctx.Context{}})
	kwargs := []starlark.Tuple{{starlark.String("a"), starlark.MakeInt(1)}}
	_, err := starlark.Call(th, Predeclared()["SUM"], starlark.Tuple{starlark.MakeInt(1), starlark.MakeInt(2)}, kwargs)
	if err == nil || !strings.Contains(err.Error(), "keyword arguments are not supported") {
		t.Fatalf("err = %v", err)
	}
}

func TestBuiltinRequiresEnvironment(t *testing.T) {
	_, err := starlark.Call(&starlark.Thread{}, Predeclared()["NOW"], nil, nil)
	if err == nil || !strings.Contains(err.Error(), "missing evaluation environment") {
		t.Fatalf("err = %v", err)
	}
}

func TestBuiltinVersionUsesEnvironment(t *testing.T) {
	th := &starlark.Thread{}
	evalctx.Attach(th, &evalctx.Env{C: &evalctx.Context{}, Version: "LCL test"})
	v, err := starlark.Call(th, Predeclared()["VERSION"], nil, nil)
	if err != nil || v != starlark.String("LCL test") {
		t.Fatalf("got %v, %v", v, err)
	}
}
