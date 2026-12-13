package lcl_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/layrz-software/lcl"
)

// want is the comparable shape of one expected error.
type want struct {
	kind             lcl.ErrorKind
	line, col        int
	name             string
	minArgs, maxArgs int
	gotArgs          int
}

func shape(e *lcl.CompileError) want {
	return want{e.Kind, e.Line, e.Col, e.Name, e.MinArgs, e.MaxArgs, e.GotArgs}
}

func TestCheck(t *testing.T) {
	tests := []struct {
		name    string
		formula string
		want    []want
	}{
		{name: "valid", formula: `IF(GREATER_THAN(GET_SENSOR("t", 0), 95), "HOT", "OK")`},
		{name: "valid literal", formula: `42`},
		{
			name: "all errors in source order", formula: `SUM(NOPE(1), FOO(2, 3), IF(1, 2))`,
			want: []want{
				{kind: lcl.KindUnknownFunction, line: 1, col: 5, name: "NOPE"},
				{kind: lcl.KindUnknownFunction, line: 1, col: 14, name: "FOO"},
				{kind: lcl.KindArity, line: 1, col: 25, name: "IF", minArgs: 3, maxArgs: 3, gotArgs: 2},
			},
		},
		{
			name: "unknown outer function still checks its arguments", formula: `ADD(NOPE(1), IF(1,2), true)`,
			want: []want{
				{kind: lcl.KindUnknownFunction, line: 1, col: 1, name: "ADD"},
				{kind: lcl.KindUnknownFunction, line: 1, col: 5, name: "NOPE"},
				{kind: lcl.KindArity, line: 1, col: 14, name: "IF", minArgs: 3, maxArgs: 3, gotArgs: 2},
				{kind: lcl.KindUnknownName, line: 1, col: 23, name: "true"},
			},
		},
		{
			name: "arity range too many", formula: `GET_PARAM("a", 1, 2)`,
			want: []want{{kind: lcl.KindArity, line: 1, col: 1, name: "GET_PARAM", minArgs: 1, maxArgs: 2, gotArgs: 3}},
		},
		{
			name: "exact arity", formula: `NOT()`,
			want: []want{{kind: lcl.KindArity, line: 1, col: 1, name: "NOT", minArgs: 1, maxArgs: 1, gotArgs: 0}},
		},
		{
			name: "errors on several lines", formula: "SUM(\n  NOPE(1),\n  x\n)",
			want: []want{
				{kind: lcl.KindUnknownFunction, line: 2, col: 3, name: "NOPE"},
				{kind: lcl.KindUnknownName, line: 3, col: 3, name: "x"},
			},
		},
		{
			name: "function without parentheses", formula: `SUM(SUM)`,
			want: []want{{kind: lcl.KindUnknownName, line: 1, col: 5, name: "SUM"}},
		},
		{
			name: "bytes literal", formula: `b"x"`,
			want: []want{{kind: lcl.KindUnsupportedLiteral, line: 1, col: 1, name: "bytes"}},
		},
		{
			name: "operator and operands", formula: `NOPE(1) + FOO(2)`,
			want: []want{
				{kind: lcl.KindUnknownFunction, line: 1, col: 1, name: "NOPE"},
				{kind: lcl.KindUnsupported, line: 1, col: 9},
				{kind: lcl.KindUnknownFunction, line: 1, col: 11, name: "FOO"},
			},
		},
		{
			name: "keyword argument", formula: `GET_PARAM(a=1)`,
			want: []want{{kind: lcl.KindUnsupported, line: 1, col: 11}},
		},
		{
			name: "invalid literal argument next to an unknown function", formula: `SUM(DIVIDE(1, 0), NOPE())`,
			want: []want{
				{kind: lcl.KindInvalidArgument, line: 1, col: 15},
				{kind: lcl.KindUnknownFunction, line: 1, col: 19, name: "NOPE"},
			},
		},
		{
			name: "syntax error is a single error", formula: `SUM(NOPE(1), `,
			want: []want{{kind: lcl.KindSyntax, line: 1, col: 13}},
		},
		{
			name: "second expression is a single error", formula: "NOPE(1)\nFOO(2)",
			want: []want{{kind: lcl.KindMultipleExpressions, line: 2, col: 4}},
		},
		{
			name: "assignment is a single error", formula: `x = NOPE(1)`,
			want: []want{{kind: lcl.KindAssignment, line: 1, col: 4}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errs := lcl.Check(tt.formula)
			var got []want
			for _, e := range errs {
				got = append(got, shape(e))
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("Check(%q)\n got  %+v\n want %+v", tt.formula, got, tt.want)
			}
		})
	}
}

// TestCheckAgreesWithCompile pins that Check is valid exactly when Compile
// succeeds and that its first error is the one Compile returns, field by field.
func TestCheckAgreesWithCompile(t *testing.T) {
	formulas := []string{
		`SUM(1, 2)`, `NOPE(1)`, `IF(1, 2)`, `GET_PARAM("a", 1, 2)`, `x`, `SUM`, `b"x"`, `1 + 2`, `[1]`,
		`GET_PARAM(a=1)`, `SUM(*x)`, `DIVIDE(1, 0)`, `SQRT(4, 0)`, `ROUND(1, 1.5)`, `FACTORIAL(101)`,
		`SUM(1,`, "SUM(1)\nSUM(2)", `x = 1`, ``, `"a".upper()`, `-x`, `SUM(1, 2)[0]`,
	}
	for _, f := range formulas {
		_, err := lcl.Compile(f, lcl.WithoutCache())
		errs := lcl.Check(f)
		if (err == nil) != (len(errs) == 0) {
			t.Errorf("%q: Compile err = %v, Check = %v", f, err, errs)
			continue
		}
		if err == nil {
			continue
		}
		var ce *lcl.CompileError
		if !errors.As(err, &ce) {
			t.Fatalf("%q: %T is not a *CompileError", f, err)
		}
		if !reflect.DeepEqual(ce, errs[0]) {
			t.Errorf("%q: Compile error %+v differs from first Check error %+v", f, ce, errs[0])
		}
		if ce.Kind == "" {
			t.Errorf("%q: error has no Kind", f)
		}
	}
}

// TestCompileErrorTextUnchanged pins the Compile messages, which Check and the
// new fields must not alter.
func TestCompileErrorTextUnchanged(t *testing.T) {
	tests := map[string]string{
		`NOPE(1)`:        `lcl: 1:1: unknown function "NOPE"`,
		`IF(1, 2)`:       `lcl: 1:1: IF expects 3 arguments, got 2`,
		`x`:              `lcl: 1:1: unknown name "x" (variables are not supported)`,
		`1 + 2`:          `lcl: 1:3: operators are not supported`,
		`DIVIDE(1, 0)`:   `lcl: 1:11: division by zero is indeterminate`,
		`SUM(NOPE(), x)`: `lcl: 1:5: unknown function "NOPE"`,
	}
	for f, msg := range tests {
		_, err := lcl.Compile(f, lcl.WithoutCache())
		if err == nil || err.Error() != msg {
			t.Errorf("Compile(%q) = %v, want %q", f, err, msg)
		}
	}
}

func TestCheckDoesNotUseTheCache(t *testing.T) {
	c := lcl.DefaultCache()
	c.Purge()
	lcl.Check(`SUM(1)`)
	lcl.Check(`NOPE(1)`)
	if n := c.Len(); n != 0 {
		t.Fatalf("cache has %d entries after Check, want 0", n)
	}
}
