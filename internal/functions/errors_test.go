package functions_test

import "testing"

// TestRuntimeFailuresCollapseToNone checks the error paths of the builtins:
// bad types and unparsable input yield None instead of an engine error.
func TestRuntimeFailuresCollapseToNone(t *testing.T) {
	for _, src := range []string{
		`UNIX_TO_STR(1, "%Y", "")`,
		`UNIX_TO_STR(1, "%Y", "../x")`,
		`UNIX_TO_STR(1, "%Y", 5)`,
		`UNIX_TO_STR("a", "%Y")`,
		`UNIX_TO_STR(1, 5)`,
		`UNIX_TO_STR(99999999999999, "%Y")`,
		`HEX_TO_STR(5)`,
		`HEX_TO_STR("zz")`,
		`STR_TO_HEX("é")`,
		`HEX_TO_INT(5)`,
		`HEX_TO_INT("zz")`,
		`INT_TO_HEX("a")`,
		`TO_INT("abc")`,
		`TO_FLOAT("abc")`,
		`SUBSTRING(5, 0, 1)`,
		`SUBSTRING("abc", "a", 1)`,
		`CONCAT(CONSTANT(None), 1)`,
		`REGEX("a", "(")`,
		`REGEX(5, "a")`,
		`GET_PARAM(5, 0)`,
		`SQRT("a")`,
		`SQRT(-1)`,
	} {
		t.Run(src, func(t *testing.T) {
			if got := evalWith(t, src, testContext()); got != nil {
				t.Errorf("%s = %#v, want nil", src, got)
			}
		})
	}
}
