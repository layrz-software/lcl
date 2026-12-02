package functions_test

import (
	"errors"
	"fmt"
	"math"
	"math/big"
	"testing"

	"github.com/layrz-software/lcl"
)

func TestMathExtensions(t *testing.T) {
	big100, _ := new(big.Int).SetString("93326215443944152681699238856266700490715968264381621468592963895217599993229915608941463976156518286253697920827223758251185210916864000000000000000000000000", 10)
	fact100 := func(got any) bool { b, ok := got.(*big.Int); return ok && b.Cmp(big100) == 0 }
	runCases(t, []evalCase{
		{`SIN(0)`, 0.0},
		{`COS(0)`, 1.0},
		{`TAN(0)`, 0.0},
		{`SIN("0")`, 0.0}, // numeric strings convert like SUM's arguments
		{`SIN("abc")`, nil},
		{`SIN(None)`, nil},
		{`TO_RAD(0)`, 0.0},
		{`TO_RAD("x")`, nil},
		{`TO_RAD(None)`, nil},
		{`TO_DEG(0)`, 0.0},
		{`TO_DEG("x")`, nil},
		{`LN(1)`, 0.0},
		{`LN(0)`, nil},
		{`LN(-1)`, nil},
		{`LN("x")`, nil},
		{`LOG(8, 2)`, 3.0},
		{`LOG(100, 10)`, 2.0},
		{`LOG(9, 3)`, 2.0},
		{`LOG(2, 0.5)`, -1.0}, // a float base is fine
		{`LOG(0, 2)`, nil},
		{`LOG(-1, 2)`, nil},
		{`LOG(8, 0)`, nil},
		{`LOG(8, -2)`, nil},
		{`LOG(8, 1)`, nil},
		{`LOG(8, "x")`, nil},
		{`EXP(0)`, 1.0},
		{`EXP(2, 10)`, 1024.0},
		{`EXP(2, -1)`, 0.5},
		{`EXP(-8, 1)`, -8.0},
		{`EXP(-8, 0.5)`, nil}, // not a real number
		{`EXP(0, -1)`, nil},   // division by zero
		{`EXP(10, 400)`, nil}, // overflow
		{`EXP(1000)`, nil},
		{`EXP(2, "x")`, nil},
		{`EXP("x")`, nil},
		{`MOD(7, 3)`, 1.0},
		{`MOD(-7, 3)`, 2.0}, // Python semantics: the sign of the divisor
		{`MOD(7, -3)`, -2.0},
		{`MOD(-7, -3)`, -1.0},
		{`MOD(7.5, 2)`, 1.5},
		{`MOD(-6, 3)`, 0.0},
		{`MOD(6, -3)`, math.Copysign(0, -1)},
		{`MOD("7", 3)`, 1.0},
		{`MOD(7, GET_SENSOR("zero", 0))`, nil},
		{`MOD("x", 3)`, nil},
		{`ABS(-5)`, int64(-5 * -1)}, // ints stay ints
		{`ABS(5)`, int64(5)},
		{`ABS(-5.2)`, 5.2}, // floats stay floats
		{`ABS(True)`, int64(1)},
		{`ABS("-3.5")`, 3.5},
		{`ABS("x")`, nil},
		{`ABS(-9223372036854775807)`, int64(9223372036854775807)},
		{`PI()`, math.Pi},
		{`E()`, math.E},
		{`FACTORIAL(0)`, int64(1)},
		{`FACTORIAL(5)`, int64(120)},
		{`FACTORIAL(20)`, int64(2432902008176640000)},
		{`FACTORIAL(5.0)`, int64(120)},
		{`FACTORIAL("5")`, int64(120)},
		{`FACTORIAL(GET_SENSOR("f", 5.5))`, nil},
		{`FACTORIAL(GET_SENSOR("neg", -1))`, nil},
		{`FACTORIAL(GET_SENSOR("big", 101))`, nil},
		{`FACTORIAL("x")`, nil},
		{`FACTORIAL(None)`, nil},
	})
	if got := evalWith(t, `FACTORIAL(21)`, testContext()); !equalAny(got, mustBig("51090942171709440000")) {
		t.Errorf("FACTORIAL(21) = %v", got)
	}
	if got := evalWith(t, `FACTORIAL(100)`, testContext()); !fact100(got) {
		t.Errorf("FACTORIAL(100) = %v", got)
	}
}

// TestMathTranscendental checks floating-point results with a tolerance; the
// expected values are Python's math.* results for the same inputs.
func TestMathTranscendental(t *testing.T) {
	const tol = 1e-12
	cases := []struct {
		src  string
		want float64
	}{
		{`SIN(DIVIDE(PI(), 2))`, 1.0},
		{`COS(PI())`, -1.0},
		{`SIN(True)`, 0.8414709848078965},
		{`TO_RAD(180)`, math.Pi},
		{`TO_RAD(90)`, math.Pi / 2},
		{`TO_RAD("180")`, math.Pi},
		{`TO_DEG(PI())`, 180.0},
		{`TO_DEG(1)`, 57.29577951308232},
		{`SIN(TO_RAD(90))`, 1.0},
		{`COS(TO_RAD(60))`, 0.5},
		{`LN(E())`, 1.0},
		{`EXP(1)`, math.E},
		{`EXP(9, 0.5)`, 3.0},
	}
	for _, tc := range cases {
		t.Run(tc.src, func(t *testing.T) {
			got, ok := evalWith(t, tc.src, testContext()).(float64)
			if !ok || math.Abs(got-tc.want) > tol {
				t.Errorf("got %v, want %v within %g", got, tc.want, tol)
			}
		})
	}
}

// TestRadiansDegreesMatchPython pins the exact Python formulas: x * (pi/180)
// for math.radians and x * (180/pi) for math.degrees.
func TestRadiansDegreesMatchPython(t *testing.T) {
	for _, x := range []float64{60, 90, 45, 1, 123.456} {
		src := fmt.Sprintf("TO_RAD(%v)", x)
		if got := evalWith(t, src, testContext()); got != x*(math.Pi/180) {
			t.Errorf("%s = %v, want %v", src, got, x*(math.Pi/180))
		}
		src = fmt.Sprintf("TO_DEG(%v)", x)
		if got := evalWith(t, src, testContext()); got != x*(180/math.Pi) {
			t.Errorf("%s = %v, want %v", src, got, x*(180/math.Pi))
		}
	}
	// Python: math.cos(math.radians(60)) == 0.5000000000000001
	if got := evalWith(t, `COS(TO_RAD(60))`, testContext()); got != 0.5000000000000001 {
		t.Errorf("COS(TO_RAD(60)) = %v", got)
	}
}

func mustBig(s string) *big.Int {
	b, _ := new(big.Int).SetString(s, 10)
	return b
}

func TestCompileTimeRules(t *testing.T) {
	cases := []struct {
		src       string
		msg       string
		line, col int
	}{
		{`DIVIDE(1, 0)`, "division by zero is indeterminate", 1, 11},
		{`DIVIDE(1.0, 0.0)`, "division by zero is indeterminate", 1, 13},
		{`DIVIDE(0, 0)`, "division by zero is indeterminate", 1, 11},
		{`DIVIDE(1, -0)`, "division by zero is indeterminate", 1, 11},
		{`DIVIDE(1, CONSTANT(0))`, "division by zero is indeterminate", 1, 11},
		{`DIVIDE(1, CONSTANT(0.0))`, "division by zero is indeterminate", 1, 11},
		{`DIVIDE(10, 2, 0)`, "division by zero is indeterminate", 1, 15},
		{`MOD(5, 0)`, "division by zero is indeterminate", 1, 8},
		{`MOD(5, 0.0)`, "division by zero is indeterminate", 1, 8},
		{`MOD(5, CONSTANT(0))`, "division by zero is indeterminate", 1, 8},
		{`SQRT(8, 0)`, "root index must not be zero", 1, 9},
		{`SQRT(8, 0.0)`, "root index must not be zero", 1, 9},
		{`SQRT(8, CONSTANT(0))`, "root index must not be zero", 1, 9},
		{`ROUND(2.5, 1.5)`, "ROUND digits must be an integer", 1, 12},
		{`ROUND(2.5, -0.5)`, "ROUND digits must be an integer", 1, 12},
		{`ROUND(2.5, CONSTANT(1.5))`, "ROUND digits must be an integer", 1, 12},
		{`FACTORIAL(101)`, "FACTORIAL argument must be an integer between 0 and 100", 1, 11},
		{`FACTORIAL(-1)`, "FACTORIAL argument must be an integer between 0 and 100", 1, 11},
		{`FACTORIAL(2.5)`, "FACTORIAL argument must be an integer between 0 and 100", 1, 11},
		{`FACTORIAL(CONSTANT(150))`, "FACTORIAL argument must be an integer between 0 and 100", 1, 11},
		{`FACTORIAL(99999999999999999999999)`, "FACTORIAL argument must be an integer between 0 and 100", 1, 11},
	}
	for _, tc := range cases {
		t.Run(tc.src, func(t *testing.T) {
			_, err := lcl.Compile(tc.src)
			var ce *lcl.CompileError
			if !errors.As(err, &ce) {
				t.Fatalf("got %v, want a *CompileError", err)
			}
			if ce.Msg != tc.msg || ce.Line != tc.line || ce.Col != tc.col {
				t.Errorf("got %d:%d %q, want %d:%d %q", ce.Line, ce.Col, ce.Msg, tc.line, tc.col, tc.msg)
			}
		})
	}
	// Values that are only zero or out of range at runtime still compile.
	for _, src := range []string{
		`DIVIDE(1, GET_SENSOR("zero", 0))`, `DIVIDE(1, "0")`, `DIVIDE(0, 5)`, `MOD(0, 5)`, `SQRT(0, 2)`,
		`ROUND(2.5, 2)`, `ROUND(2.5, -2)`, `ROUND(2.5, 2.0)`, `ROUND(2.5, GET_SENSOR("n", 1.5))`,
		`FACTORIAL(0)`, `FACTORIAL(100)`, `FACTORIAL(100.0)`, `FACTORIAL(GET_SENSOR("n", 5))`,
	} {
		if _, err := lcl.Compile(src); err != nil {
			t.Errorf("Compile(%s): %v", src, err)
		}
	}
}
