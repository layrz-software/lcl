package functions_test

import (
	"math/big"
	"testing"
	"time"

	"github.com/layrz-software/lcl"
)

func TestExtraction(t *testing.T) {
	runCases(t, []evalCase{
		{`GET_PARAM("123456.temperature", 0)`, 21.5},
		{`GET_PARAM("123456.speed", 0)`, int64(60)},
		{`GET_PARAM("nope", 7)`, int64(7)},
		{`GET_PARAM("nope")`, nil}, // the fallback is optional and defaults to None
		{`GET_PARAM("nope", None)`, nil},
		{`GET_PARAM("123456.nullval", "fb")`, nil}, // a present key wins even when its value is nil
		{`GET_PARAM(CONCAT(PRIMARY_DEVICE(), ".speed"), 0)`, int64(60)},
		{`GET_PARAM(None, 0)`, nil},
		{`GET_PARAM(5, 0)`, nil},
		{`GET_SENSOR("engine.temp", 0)`, int64(99)},
		{`GET_SENSOR("engine.temp")`, int64(99)},
		{`GET_SENSOR("missing", 0.0)`, 0.0},
		{`GET_SENSOR("missing")`, nil},
		{`GET_SENSOR(5, 3)`, int64(3)}, // a non-string key is simply never present
		{`GET_CUSTOM_FIELD("Tank ID", "unknown")`, "T-9"},
		{`GET_CUSTOM_FIELD("tank id", "unknown")`, "unknown"},
		{`GET_CUSTOM_FIELD("missing")`, nil}, // None, not the Python engine's empty string
		{`GET_CUSTOM_FIELD("maxCapacity")`, int64(1000)},
		{`GET_PREVIOUS_SENSOR("odometer", 0)`, 1400.0},
		{`GET_PREVIOUS_SENSOR("zzz", 5)`, int64(5)},
		{`GET_PREVIOUS_SENSOR("zzz")`, nil},
		{`SUBSTRACT(GET_SENSOR("odometer", 0), GET_PREVIOUS_SENSOR("odometer", 0))`, 100.0},
		{`GET_DISTANCE_TRAVELED()`, 12.5},
		{`IS_PARAMETER_PRESENT("123456.speed")`, true},
		{`IS_PARAMETER_PRESENT("123456.nullval")`, true}, // presence is about the key
		{`IS_PARAMETER_PRESENT("zzz")`, false},
		{`IS_PARAMETER_PRESENT(5)`, false},
		{`IS_PARAMETER_PRESENT(None)`, nil},
		{`IS_SENSOR_PRESENT("status")`, true},
		{`IS_SENSOR_PRESENT("zzz")`, false},
		{`IS_NONE(None)`, true},
		{`IS_NONE(GET_PARAM("zzz", None))`, true},
		{`IS_NONE(0)`, false},
		{`IS_NONE(GET_PARAM("123456.speed", None))`, false},
	})
}

func TestLogic(t *testing.T) {
	runCases(t, []evalCase{
		{`COMPARE(1, 1.0)`, true},
		{`COMPARE("1", 1)`, nil}, // mixed kinds have no answer
		{`COMPARE(1, "1")`, nil},
		{`COMPARE("a", "a")`, true},
		{`COMPARE("a", "b")`, false},
		{`COMPARE(True, 1)`, true},
		{`COMPARE(True, True)`, true},
		{`COMPARE(None, 1)`, nil},
		{`DIFFERENT(GET_SENSOR("label", ""), "OK")`, true},
		{`DIFFERENT(1, 1.0)`, false},
		{`DIFFERENT("a", "b")`, true},
		{`DIFFERENT("a", 1)`, nil},
		{`GREATER_THAN(5, 3)`, true},
		{`GREATER_THAN(3, 5)`, false},
		{`GREATER_THAN(True, 0)`, true},
		{`GREATER_THAN("5", 3)`, nil},
		{`GREATER_THAN("10", 5)`, nil},
		{`GREATER_THAN(None, 3)`, nil},
		{`GREATER_THAN_OR_EQUALS_TO(5, 5.0)`, true},
		{`LESS_THAN(1, 2.5)`, true},
		{`LESS_THAN(1, "2")`, nil},
		{`LESS_THAN_OR_EQUALS_TO(3, 3)`, true},
		{`LESS_THAN_OR_EQUALS_TO(4, 3)`, false},
		{`INSIDE_RANGE(5, 1, 10)`, true},
		{`INSIDE_RANGE(1, 1, 10)`, true},
		{`INSIDE_RANGE(11, 1, 10)`, false},
		{`INSIDE_RANGE("a", 1, 10)`, nil},
		{`INSIDE_RANGE("5", 1, 10)`, nil},
		{`OUTSIDE_RANGE(11.9, 11.5, 14.5)`, false},
		{`OUTSIDE_RANGE(20, 11.5, 14.5)`, true},
		{`OUTSIDE_RANGE(1, 11.5, 14.5)`, true},
		{`OUTSIDE_RANGE("b", "a", "c")`, false}, // strings compare as text
		{`OUTSIDE_RANGE("z", "a", "c")`, true},
		{`OUTSIDE_RANGE("0", "a", "c")`, true},
		{`OUTSIDE_RANGE(5, "a", 9)`, nil}, // value and minimum of different kinds
		{`OUTSIDE_RANGE("b", "a", 5)`, nil},
		{`OUTSIDE_RANGE(0, 1, "x")`, true}, // like the chained comparison, max is not examined
		{`OUTSIDE_RANGE(2, 1, "x")`, nil},
		{`AND_OPERATOR(True, True)`, true},
		{`AND_OPERATOR(True, True, False)`, false},
		{`AND_OPERATOR(False, True)`, false},
		{`AND_OPERATOR(True, 1)`, true}, // later non-bools are ignored
		{`AND_OPERATOR(1, True)`, true},
		{`AND_OPERATOR("a", True)`, true},
		{`AND_OPERATOR(0, True)`, int64(0)}, // the first argument seeds the result as is
		{`AND_OPERATOR(2, 3)`, int64(2)},
		{`AND_OPERATOR(5)`, int64(5)},
		{`AND_OPERATOR(True)`, true},
		{`AND_OPERATOR()`, false},
		{`AND_OPERATOR(True, None)`, nil},
		{`AND_OPERATOR(None, True)`, nil},
		{`OR_OPERATOR(False, False, True)`, true},
		{`OR_OPERATOR(False, False)`, false},
		{`OR_OPERATOR(False, "x")`, false}, // only bool arguments count
		{`OR_OPERATOR(0, "")`, false},
		{`OR_OPERATOR(1)`, false},
		{`OR_OPERATOR()`, false},
		{`OR_OPERATOR(None, True)`, nil},
		{`NOT(True)`, false},
		{`NOT(1)`, false}, // Python truthiness
		{`NOT(0)`, true},
		{`NOT("")`, true},
		{`NOT("x")`, false},
		{`NOT(0.0)`, true},
		{`NOT(None)`, nil},
		{`NOT(IS_PARAMETER_PRESENT("zzz"))`, true},
		{`IF(True, 1, 2)`, int64(1)},
		{`IF(False, 1, "x")`, "x"},
		{`IF(None, 1, 2)`, nil},
		{`IF(1, 1, 2)`, int64(1)},
		{`IF(0, 1, 2)`, int64(2)},
		{`IF("", "yes", "no")`, "no"},
		{`IF("x", "yes", "no")`, "yes"},
		{`IF(0.0, "yes", "no")`, "no"},
		{`IF(True, None, 2)`, nil},
		{`IF(False, 1, None)`, nil},
		{`IF(GREATER_THAN(GET_SENSOR("engine.temp", 0), 95), CONSTANT("OVERHEAT"), CONSTANT("NORMAL"))`, "OVERHEAT"},
	})
}

func TestArithmetic(t *testing.T) {
	runCases(t, []evalCase{
		{`SUM(1, 2)`, 3.0}, // arithmetic always yields floats
		{`SUM(1, 2, 3, 4)`, 10.0},
		{`SUM(1, 2.5)`, 3.5},
		{`SUM(True, 1)`, 2.0},
		{`SUM(1, "2")`, 3.0}, // numeric strings convert like float()
		{`SUM(1, "1_0")`, 11.0},
		{`SUM(1, "abc")`, 1.0}, // unconvertible arguments are skipped
		{`SUM(1)`, 1.0},
		{`SUM()`, int64(0)}, // nothing folded in: still the int 0, like the Python engine
		{`SUM("x")`, int64(0)},
		{`SUBSTRACT("x")`, int64(0)},
		{`MULTIPLY("x")`, int64(0)},
		{`DIVIDE("x")`, int64(0)},
		{`SUM(1, None)`, nil},
		{`SUBSTRACT(10, 3, 2)`, 5.0},
		{`SUBSTRACT(10, 0.5)`, 9.5},
		{`SUBSTRACT("x", 5, 2)`, 3.0}, // the first convertible argument seeds the result
		{`MULTIPLY(2, 3, 4)`, 24.0},
		{`MULTIPLY(2, 1.5)`, 3.0},
		{`MULTIPLY(2, "x", 3)`, 6.0},
		{`MULTIPLY("x", 5)`, 0.0}, // an unconvertible first argument leaves the product at 0
		{`MULTIPLY(GET_SENSOR("status", 0), GET_TIME_DIFFERENCE())`, 30.0},
		{`DIVIDE(10, 4)`, 2.5},
		{`DIVIDE(10, 2)`, 5.0},
		{`DIVIDE(100, 5, 2)`, 10.0},
		{`DIVIDE(8, "x", 2)`, 4.0},
		{`DIVIDE("x", 2)`, 0.0},
		{`DIVIDE(1, "x")`, 1.0},
		// A divisor that is zero at runtime yields None (the Python engine
		// returns the running value); a literal zero divisor is a compile error.
		{`DIVIDE(1, GET_SENSOR("zero", 0))`, nil},
		{`DIVIDE(0, GET_SENSOR("zero", 0))`, nil},
		{`DIVIDE(100, GET_SENSOR("zero", 0), 5)`, nil},
		{`DIVIDE(1, "0")`, nil},
		{`SUM(9223372036854775807, 1)`, 9223372036854775808.0},
		{`CEIL(2.1)`, int64(3)},
		{`CEIL(-2.9)`, int64(-2)},
		{`CEIL(5)`, int64(5)},
		{`CEIL(True)`, int64(1)},
		{`CEIL("2.1")`, nil},
		{`FLOOR(2.9)`, int64(2)},
		{`FLOOR(-2.1)`, int64(-3)},
		{`ROUND(2.5)`, int64(2)},
		{`ROUND(3.5)`, int64(4)},
		{`ROUND(-2.5)`, int64(-2)},
		{`ROUND(2.4)`, int64(2)},
		{`ROUND("x")`, nil},
		{`CEIL(MULTIPLY(1e308, 10))`, nil},
		{`SQRT(16)`, 4.0},
		{`SQRT(2.25)`, 1.5},
		{`SQRT(True)`, 1.0},
		{`SQRT(-1)`, nil},
		{`SQRT(27, 3)`, 3.0}, // Go-only: the n-th root
		{`SQRT(16, 4)`, 2.0},
		{`SQRT(8, 1.5)`, 4.0},
		{`SQRT(9, 2)`, 3.0},
		{`SQRT(-8, 3)`, -2.0},
		{`SQRT(-32, 5)`, -2.0},
		{`SQRT(-4, 2)`, nil},
		{`SQRT(-8, 1.5)`, nil},
		{`SQRT(-16, 4)`, nil},
		{`SQRT(8, GET_SENSOR("zero", 0))`, nil},
		{`SQRT(0, -1)`, nil},
		{`SQRT("27", 3)`, nil},
		{`SQRT(27, "3")`, nil},
		{`SQRT(1, -3)`, 1.0},
		{`SQRT("4")`, nil},
		{`SQRT(SUM(MULTIPLY(3, 3), MULTIPLY(4, 4)))`, 5.0},
	})
}

func TestUtility(t *testing.T) {
	runCases(t, []evalCase{
		{`CONSTANT(32)`, int64(32)},
		{`CONSTANT("ALERT")`, "ALERT"},
		{`CONSTANT(True)`, true},
		{`CONSTANT(2.5)`, 2.5},
		{`CONSTANT(None)`, nil},
		{`CONSTANT(-4)`, int64(-4)},
		{`CONSTANT(-4.5)`, -4.5},
		{`NOW()`, 1700000000.0}, // a float, like the Python engine
		{`GET_TIME_DIFFERENCE()`, int64(30)},
		{`PRIMARY_DEVICE()`, "123456"},
	})
}

func TestPrimaryDeviceEmptyIsNone(t *testing.T) {
	if got := evalWith(t, `PRIMARY_DEVICE()`, &lcl.Context{}); got != nil {
		t.Errorf("got %#v, want nil", got)
	}
}

func TestNowDefaultsToWallClock(t *testing.T) {
	got, ok := evalWith(t, `NOW()`, &lcl.Context{}).(float64)
	if !ok || got < 1_700_000_000 {
		t.Errorf("NOW() = %v, want a plausible unix timestamp", got)
	}
}

func TestNowKeepsFractionalSeconds(t *testing.T) {
	c := &lcl.Context{Now: func() time.Time { return time.Unix(1700000000, 500_000_000) }}
	if got := evalWith(t, `NOW()`, c); got != 1700000000.5 {
		t.Errorf("NOW() = %v, want 1700000000.5", got)
	}
}

func TestRandom(t *testing.T) {
	c := testContext()
	for i := 0; i < 200; i++ {
		f, ok := evalWith(t, `RANDOM(5, 10)`, c).(float64)
		if !ok || f < 5 || f > 10 {
			t.Fatalf("RANDOM(5, 10) = %v", f)
		}
		n, ok := evalWith(t, `RANDOM_INT(1, 3)`, c).(int64)
		if !ok || n < 1 || n > 3 {
			t.Fatalf("RANDOM_INT(1, 3) = %v", n)
		}
	}
	seen := map[int64]bool{}
	for i := 0; i < 500; i++ {
		seen[evalWith(t, `RANDOM_INT(1, 3)`, c).(int64)] = true
	}
	if len(seen) != 3 {
		t.Errorf("RANDOM_INT(1, 3) bounds not both inclusive: %v", seen)
	}
	// Bounds go through float() and int(), so strings and floats are accepted.
	if f, ok := evalWith(t, `RANDOM("5", 6)`, c).(float64); !ok || f < 5 || f > 6 {
		t.Errorf(`RANDOM("5", 6) = %v`, f)
	}
	for _, src := range []string{`RANDOM_INT(1.5, 3)`, `RANDOM_INT("1", "2")`} {
		if n, ok := evalWith(t, src, c).(int64); !ok || n < 1 || n > 3 {
			t.Errorf("%s = %v", src, n)
		}
	}
	for _, src := range []string{`RANDOM_INT(3, 1)`, `RANDOM_INT("x", 3)`, `RANDOM("a", 3)`, `RANDOM(None, 3)`} {
		if got := evalWith(t, src, c); got != nil {
			t.Errorf("%s = %#v, want nil", src, got)
		}
	}
	// Same seed, same sequence.
	a := evalWith(t, `RANDOM(0, 100)`, testContext())
	b := evalWith(t, `RANDOM(0, 100)`, testContext())
	if a != b {
		t.Errorf("seeded Rand not deterministic: %v vs %v", a, b)
	}
	// Default source works too.
	if _, ok := evalWith(t, `RANDOM_INT(1, 6)`, &lcl.Context{}).(int64); !ok {
		t.Error("RANDOM_INT with default source failed")
	}
}

func TestContextConversions(t *testing.T) {
	c := &lcl.Context{Payload: map[string]any{
		"i8": int8(-3), "u64": uint64(1 << 63), "f32": float32(1.5), "b": true,
		"list": []any{1, "a"}, "dict": map[string]any{"k": 2},
		"strs": []string{"x", "y"}, "ptr": new(int),
	}}
	cases := []struct {
		src  string
		want any
	}{
		{`GET_PARAM("i8", 0)`, int64(-3)},
		{`GET_PARAM("u64", 0)`, new(big.Int).Lsh(big.NewInt(1), 63)},
		{`GET_PARAM("f32", 0)`, 1.5},
		{`GET_PARAM("b", 0)`, true},
		{`GET_PARAM("list", 0)`, []any{int64(1), "a"}},
		{`GET_PARAM("dict", 0)`, map[string]any{"k": int64(2)}},
		{`GET_PARAM("strs", 0)`, []any{"x", "y"}},
		{`GET_PARAM("ptr", 9)`, int64(0)},
	}
	for _, tc := range cases {
		got := evalWith(t, tc.src, c)
		if !equalAny(got, tc.want) {
			t.Errorf("%s = %#v, want %#v", tc.src, got, tc.want)
		}
	}
}

// equalAny compares results, treating *big.Int by value.
func equalAny(a, b any) bool {
	if x, ok := a.(*big.Int); ok {
		y, ok := b.(*big.Int)
		return ok && x.Cmp(y) == 0
	}
	return deepEqual(a, b)
}
