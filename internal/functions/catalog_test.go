package functions_test

import (
	"strings"
	"testing"

	"github.com/layrz-software/lcl"
	"github.com/layrz-software/lcl/internal/functions"
)

func TestFunctionNamesCoverCatalog(t *testing.T) {
	want := strings.Fields(`GET_PARAM GET_SENSOR GET_CUSTOM_FIELD GET_DISTANCE_TRAVELED GET_PREVIOUS_SENSOR
IS_PARAMETER_PRESENT IS_SENSOR_PRESENT IS_NONE COMPARE DIFFERENT GREATER_THAN GREATER_THAN_OR_EQUALS_TO
LESS_THAN LESS_THAN_OR_EQUALS_TO INSIDE_RANGE OUTSIDE_RANGE AND_OPERATOR OR_OPERATOR NOT IF SUM SUBSTRACT
MULTIPLY DIVIDE CEIL FLOOR ROUND SQRT TO_BOOL TO_STR TO_INT TO_FLOAT UNIX_TO_STR HEX_TO_STR STR_TO_HEX
HEX_TO_INT INT_TO_HEX CONCAT SUBSTRING CONTAINS STARTS_WITH ENDS_WITH REGEX RANDOM RANDOM_INT CONSTANT NOW
GET_TIME_DIFFERENCE PRIMARY_DEVICE VERSION
SIN COS TAN TO_RAD TO_DEG LN LOG EXP MOD ABS PI E FACTORIAL`)
	got := map[string]bool{}
	for _, n := range lcl.FunctionNames() {
		got[n] = true
	}
	for _, n := range want {
		if !got[n] {
			t.Errorf("function %s missing", n)
		}
		delete(got, n)
	}
	for n := range got {
		t.Errorf("unexpected function %s", n)
	}
}

func TestNoneProgationEverywhere(t *testing.T) {
	// Every function must return None when its first argument is None,
	// except those documented as exceptions.
	exceptions := map[string]bool{"IS_NONE": true, "CONSTANT": true, "IF": false}
	argsFor := map[string]string{}
	for _, name := range lcl.FunctionNames() {
		minArgs, _, _ := functions.Arity(name)
		if minArgs == 0 || exceptions[name] {
			continue
		}
		args := []string{"None"}
		for i := 1; i < minArgs; i++ {
			args = append(args, "1")
		}
		argsFor[name] = name + "(" + strings.Join(args, ", ") + ")"
	}
	for name, src := range argsFor {
		t.Run(name, func(t *testing.T) {
			if got := evalWith(t, src, testContext()); got != nil {
				t.Errorf("%s = %#v, want nil", src, got)
			}
		})
	}
	// None in a later position also propagates.
	for _, src := range []string{`SUM(1, None)`, `COMPARE(1, None)`, `CONCAT("a", None)`, `UNIX_TO_STR(1, "%Y", None)`, `SUBSTRING("abc", 0, None)`, `INSIDE_RANGE(1, 0, None)`} {
		if got := evalWith(t, src, testContext()); got != nil {
			t.Errorf("%s = %#v, want nil", src, got)
		}
	}
}

func TestEscapeNormalization(t *testing.T) {
	cases := []evalCase{
		{`REGEX("ab1234", "\d{4}")`, true},
		{`REGEX("ab123", "\d{4}")`, false},
		{`REGEX(GET_SENSOR("zzz", "x9999"), "\d{4}")`, true},
		{`REGEX("a.b", "a\.b")`, true},
		{`REGEX("axb", "a\.b")`, false},
		{`REGEX("a b", "a\sb")`, true},
		{`REGEX("ab1234", r"\d{4}")`, true},
		{`REGEX("a\\b", "a\\\\b")`, true},
		{`REGEX("a\nb", "a\nb")`, true},
		{`CONCAT("a\nb", "\t", "\\", "\"", '\'')`, "a\nb\t\\\"'"},
		{`CONCAT("""x\dy""")`, `x\dy`},
		{`CONCAT("x\"y", "\d")`, `x"y\d`},
		{`CONCAT(r"\n")`, `\n`},
		{`CONCAT("\x41\101\u00e9")`, "AAé"},
		{`CONCAT("\xe9")`, "é"},
		{`CONCAT("\351")`, "é"},
		{`CONCAT("a#b\d")  # comment with "quote\d`, `a#b\d`},
		{`CONCAT("a\
b")`, "ab"},
	}
	runCases(t, cases)
}
