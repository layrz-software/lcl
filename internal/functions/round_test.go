package functions_test

import (
	"math"
	"testing"
)

// TestRoundDigits checks ROUND(x, digits) against values produced by Python's
// round(float(x), digits).
func TestRoundDigits(t *testing.T) {
	runCases(t, []evalCase{
		// One argument is unchanged: half to even, int result.
		{`ROUND(2.5)`, int64(2)},
		{`ROUND("2.5")`, nil},
		{`ROUND(2.5, "x")`, nil},
		// The documented examples.
		{`ROUND(2.675, 2)`, 2.67},
		{`ROUND(0.125, 2)`, 0.12},
		{`ROUND(0.375, 2)`, 0.38},
		{`ROUND(3.14159, 2)`, 3.14},
		{`ROUND(1234.5, -2)`, 1200.0},
		{`ROUND(-2.5, 0)`, -2.0},
		{`ROUND(5, 1)`, 5.0},
		// Extra values verified with Python 3.
		{`ROUND(1.005, 2)`, 1.0},
		{`ROUND(0.5, 0)`, 0.0},
		{`ROUND(1.5, 0)`, 2.0},
		{`ROUND(2.5, 0)`, 2.0},
		{`ROUND(-1.005, 2)`, -1.0},
		{`ROUND(0.285, 2)`, 0.28},
		{`ROUND(2.0000005, 6)`, 2.000001},
		{`ROUND(1e-7, 3)`, 0.0},
		{`ROUND(123456789.987654321, 5)`, 123456789.98765},
		{`ROUND(1e22, 2)`, 1e22},
		{`ROUND(0.1, 1)`, 0.1},
		{`ROUND(0.15, 1)`, 0.1},
		{`ROUND(0.25, 1)`, 0.2},
		{`ROUND(0.35, 1)`, 0.3},
		{`ROUND(1234.5678, -1)`, 1230.0},
		{`ROUND(1250.0, -2)`, 1200.0},
		{`ROUND(1350.0, -2)`, 1400.0},
		{`ROUND(15, -1)`, 20.0},
		{`ROUND(25, -1)`, 20.0},
		{`ROUND(1234.5, -3)`, 1000.0},
		{`ROUND(1234.5, -4)`, 0.0},
		{`ROUND(-1234.5, -4)`, 0.0},
		{`ROUND(True, 0)`, 1.0},
		{`ROUND(7, 0)`, 7.0},
		{`ROUND(7, True)`, 7.0},
		{`ROUND(0.0, 5)`, 0.0},
		{`ROUND(5e-324, 323)`, 0.0},
		{`ROUND(1e300, -299)`, 1e300},
		// Out-of-range digits behave like Python.
		{`ROUND(1.5, 400)`, 1.5},
		{`ROUND(1.5, 99999999999999999999999)`, 1.5},
		{`ROUND(5e-324, 324)`, 5e-324},
		{`ROUND(1.5, -400)`, 0.0},
		{`ROUND(1.5, -99999999999999999999999)`, 0.0},
		// Data problems yield None.
		{`ROUND(None, 2)`, nil},
		{`ROUND(2.5, None)`, nil},
		{`ROUND("2.5", 1)`, nil},
		{`ROUND(2.5, "1")`, nil},
		{`ROUND(2.567, GET_SENSOR("ratio", 1.5))`, nil},
		{`ROUND(2.567, 2.0)`, nil},
		{`ROUND(SUM(1e308, 1e308), 2)`, nil},
		{`ROUND(1.7976931348623157e308, -308)`, nil}, // rounds up past the float range
		{`ROUND(GET_SENSOR("engine.temp", 0), 1)`, 99.0},
		{`ROUND(GET_SENSOR("odometer", 0), -2)`, 1500.0},
	})
}

// TestRoundDigitsSign checks that rounding to zero keeps the sign, as Python.
func TestRoundDigitsSign(t *testing.T) {
	for src, neg := range map[string]bool{
		`ROUND(-0.4, 0)`:     true,
		`ROUND(0.4, 0)`:      false,
		`ROUND(-1234.5, -4)`: true,
		`ROUND(-1.5, -400)`:  true,
		`ROUND(1.5, -400)`:   false,
	} {
		f, ok := evalWith(t, src, testContext()).(float64)
		if !ok || f != 0 || math.Signbit(f) != neg {
			t.Errorf("%s = %v, want signed zero (negative=%v)", src, f, neg)
		}
	}
}
