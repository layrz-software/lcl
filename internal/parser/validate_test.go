package parser_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/layrz-software/lcl/internal/functions"
	"github.com/layrz-software/lcl/internal/parser"
)

// parse runs the full parse and validate pipeline the engine uses.
func parse(src string) error {
	expr, _, err := parser.Parse(src)
	if err != nil {
		return err
	}
	return parser.Validate(expr, functions.Arity, functions.Check)
}

func TestRejections(t *testing.T) {
	cases := []struct {
		src     string
		wantMsg string
		line    int
		col     int
	}{
		{`1 + 2`, "operators", 1, 3},
		{`FOO(1)`, `unknown function "FOO"`, 1, 1},
		{`x`, `unknown name "x"`, 1, 1},
		{`SUM`, "must be called", 1, 1},
		{`[1, 2]`, "list literals", 1, 1},
		{`{"a": 1}`, "dict literals", 1, 1},
		{`(1, 2)`, "parenthesized", 1, 1},
		{`lambda: 1`, "lambda", 1, 1},
		{`[x for x in y]`, "comprehensions", 1, 1},
		{`"a".upper()`, "only direct calls", 1, 1},
		{`SUM(1, 2).x`, "attribute access", 1, 1},
		{`SUM(1, 2)[0]`, "index expressions", 1, 1},
		{`SUM(1, 2)[0:1]`, "slice expressions", 1, 1},
		{`1 if True else 2`, "conditional", 1, 1},
		{`(SUM(1, 2))`, "parenthesized", 1, 1},
		{`b"abc"`, "bytes", 1, 1},
		{`-x`, "unary minus", 1, 1},
		{`+5`, "unary minus", 1, 1},
		{`not True`, "unary minus", 1, 1},
		{`SUM(1, 2) + 1`, "operators", 1, 11},
		{`SUM(a=1, b=2)`, "keyword arguments", 1, 5},
		{`SUM(*x)`, "unpacking", 1, 5},
		{`SUM(**x)`, "unpacking", 1, 5},
		{"SUM(1,\n  y)", `unknown name "y"`, 2, 3},
		{`SUM(1,`, "", 0, 0},
		{``, "", 0, 0},
		// Arity.
		{`TO_STR()`, "TO_STR expects 1 argument, got 0", 1, 1},
		{`GET_PARAM()`, "GET_PARAM expects 1 to 2 arguments, got 0", 1, 1},
		{`GET_PARAM("a", 1, 2)`, "GET_PARAM expects 1 to 2 arguments, got 3", 1, 1},
		{`NOW(1)`, "NOW expects 0 arguments, got 1", 1, 1},
		{`NOT()`, "NOT expects 1 argument, got 0", 1, 1},
		{`UNIX_TO_STR(1)`, "UNIX_TO_STR expects 2 to 3 arguments, got 1", 1, 1},
		{`SUBSTRING("a", 1, 2, 3)`, "SUBSTRING expects 2 to 3 arguments, got 4", 1, 1},
		{`IF(True, 1)`, "IF expects 3 arguments, got 2", 1, 1},
		{`GET_DISTANCE_TRAVELED(1)`, "GET_DISTANCE_TRAVELED expects 0 arguments, got 1", 1, 1},
		{`SUM(1, FOO())`, `unknown function "FOO"`, 1, 8},
	}
	for _, tc := range cases {
		t.Run(tc.src, func(t *testing.T) {
			err := parse(tc.src)
			if err == nil {
				t.Fatal("expected an error")
			}
			var ce *parser.Error
			if !errors.As(err, &ce) {
				t.Fatalf("error %T is not *parser.Error: %v", err, err)
			}
			if !strings.Contains(ce.Msg, tc.wantMsg) {
				t.Errorf("message %q does not contain %q", ce.Msg, tc.wantMsg)
			}
			if tc.line != 0 && (ce.Line != tc.line || ce.Col != tc.col) {
				t.Errorf("position %d:%d, want %d:%d", ce.Line, ce.Col, tc.line, tc.col)
			}
		})
	}
}

func TestAccepts(t *testing.T) {
	for _, src := range []string{
		`True`, `None`, `42`, `-1`, `-1.5`, `"x"`, `'x'`, `"""x"""`,
		"SUM(1,\n  2,  # trailing comment\n  3)\n",
		`  SUM(1, 2)  `,
		`IF(True, CONSTANT(None), None)`,
	} {
		if err := parse(src); err != nil {
			t.Errorf("parse(%q): %v", src, err)
		}
	}
}

func TestDeepNestingRejected(t *testing.T) {
	src := strings.Repeat("NOT(", 500) + "True" + strings.Repeat(")", 500)
	if err := parse(src); err == nil {
		t.Error("expected deep nesting to be rejected")
	}
}

func TestUnsupportedNamedEscapeFails(t *testing.T) {
	if parse(`CONCAT("\N{DASH}")`) == nil {
		t.Error(`\N{...} must fail loudly rather than silently change meaning`)
	}
}

// TestArityMessages exercises the argument-count messages with a stub lookup,
// including variadic functions with a minimum.
func TestArityMessages(t *testing.T) {
	lookup := func(name string) (int, int, bool) {
		switch name {
		case "AT_LEAST_TWO":
			return 2, -1, true
		case "EXACT_ONE":
			return 1, 1, true
		case "ONE_TO_THREE":
			return 1, 3, true
		}
		return 0, 0, false
	}
	cases := []struct{ src, want string }{
		{`AT_LEAST_TWO(1)`, "AT_LEAST_TWO expects at least 2 arguments, got 1"},
		{`EXACT_ONE()`, "EXACT_ONE expects 1 argument, got 0"},
		{`EXACT_ONE(1, 2)`, "EXACT_ONE expects 1 argument, got 2"},
		{`ONE_TO_THREE(1, 2, 3, 4)`, "ONE_TO_THREE expects 1 to 3 arguments, got 4"},
	}
	for _, tc := range cases {
		expr, _, err := parser.Parse(tc.src)
		if err != nil {
			t.Fatal(err)
		}
		err = parser.Validate(expr, lookup, nil)
		var pe *parser.Error
		if !errors.As(err, &pe) || pe.Msg != tc.want {
			t.Errorf("%s: got %v, want %q", tc.src, err, tc.want)
		}
	}
	for _, ok := range []string{`AT_LEAST_TWO(1, 2, 3)`, `EXACT_ONE(1)`, `ONE_TO_THREE(1, 2)`} {
		expr, _, _ := parser.Parse(ok)
		if err := parser.Validate(expr, lookup, nil); err != nil {
			t.Errorf("%s: unexpected error %v", ok, err)
		}
	}
}

func TestValidateAllCollectsEverything(t *testing.T) {
	lookup := func(name string) (int, int, bool) {
		switch name {
		case "ALL": // at least one argument
			return 1, -1, true
		case "TWO":
			return 2, 2, true
		}
		return 0, 0, false
	}
	expr, _, err := parser.Parse(`ALL(TWO(1), NOPE(), x)`)
	if err != nil {
		t.Fatal(err)
	}
	errs := parser.ValidateAll(expr, lookup, nil)
	kinds := make([]parser.Kind, len(errs))
	for i, e := range errs {
		kinds[i] = e.Kind
	}
	wantKinds := []parser.Kind{parser.KindArity, parser.KindUnknownFunction, parser.KindUnknownName}
	if len(kinds) != len(wantKinds) {
		t.Fatalf("kinds = %v, want %v", kinds, wantKinds)
	}
	for i := range kinds {
		if kinds[i] != wantKinds[i] {
			t.Fatalf("kinds = %v, want %v", kinds, wantKinds)
		}
	}
	if a := errs[0]; a.Name != "TWO" || a.MinArgs != 2 || a.MaxArgs != 2 || a.GotArgs != 1 {
		t.Fatalf("arity error = %+v", a)
	}
	first := parser.Validate(expr, lookup, nil)
	if first == nil || first.Error() != errs[0].Error() {
		t.Fatalf("Validate = %v, want the first of ValidateAll (%v)", first, errs[0])
	}

	expr, _, _ = parser.Parse(`ALL()`)
	errs = parser.ValidateAll(expr, lookup, nil)
	if len(errs) != 1 || errs[0].MinArgs != 1 || errs[0].MaxArgs >= 0 || errs[0].GotArgs != 0 {
		t.Fatalf("variadic arity error = %+v", errs)
	}
}
