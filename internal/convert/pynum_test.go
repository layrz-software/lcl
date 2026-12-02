package convert

import (
	"math"
	"math/big"
	"testing"

	"go.starlark.net/starlark"
)

func TestPyNumber(t *testing.T) {
	huge := starlark.MakeBigInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(400), nil))
	cases := []struct {
		in   starlark.Value
		want float64
		ok   bool
	}{
		{starlark.MakeInt(3), 3, true},
		{starlark.Float(2.5), 2.5, true},
		{starlark.True, 1, true},
		{starlark.False, 0, true},
		{huge, 0, false}, // float(10**400) raises OverflowError in Python
		{starlark.String("1"), 0, false},
		{starlark.None, 0, false},
	}
	for _, tc := range cases {
		got, ok := PyNumber(tc.in)
		if got != tc.want || ok != tc.ok {
			t.Errorf("PyNumber(%v) = %v, %v; want %v, %v", tc.in, got, ok, tc.want, tc.ok)
		}
	}
}

func TestPyFloat(t *testing.T) {
	cases := []struct {
		in   starlark.Value
		want float64
		ok   bool
	}{
		{starlark.String("3.5"), 3.5, true},
		{starlark.String(" 12 "), 12, true},
		{starlark.String("1e3"), 1000, true},
		{starlark.String(".5"), 0.5, true},
		{starlark.String("5."), 5, true},
		{starlark.String("1_0.5"), 10.5, true},
		{starlark.String("-inf"), math.Inf(-1), true},
		{starlark.String("1e999"), math.Inf(1), true}, // out of range becomes inf, like Python
		{starlark.String(""), 0, false},
		{starlark.String("  "), 0, false},
		{starlark.String("0x10"), 0, false},
		{starlark.String("1p3"), 0, false},
		{starlark.String("_1"), 0, false},
		{starlark.String("1_"), 0, false},
		{starlark.String("1__0"), 0, false},
		{starlark.String("abc"), 0, false},
		{starlark.MakeInt(7), 7, true},
		{starlark.True, 1, true},
		{starlark.None, 0, false},
	}
	for _, tc := range cases {
		got, ok := PyFloat(tc.in)
		if got != tc.want || ok != tc.ok {
			t.Errorf("PyFloat(%v) = %v, %v; want %v, %v", tc.in, got, ok, tc.want, tc.ok)
		}
	}
	if f, ok := PyFloat(starlark.String("nan")); !ok || !math.IsNaN(f) {
		t.Errorf(`PyFloat("nan") = %v, %v`, f, ok)
	}
}

func TestPyInt(t *testing.T) {
	cases := []struct {
		in   starlark.Value
		want string
		ok   bool
	}{
		{starlark.MakeInt(5), "5", true},
		{starlark.True, "1", true},
		{starlark.False, "0", true},
		{starlark.Float(3.99), "3", true},
		{starlark.Float(-3.99), "-3", true},
		{starlark.Float(1e30), "1000000000000000019884624838656", true},
		{starlark.Float(math.NaN()), "", false},
		{starlark.Float(math.Inf(1)), "", false},
		{starlark.String(" -42 "), "-42", true},
		{starlark.String("+5"), "5", true},
		{starlark.String("1_000"), "1000", true},
		{starlark.String("123456789012345678901234567890"), "123456789012345678901234567890", true},
		{starlark.String("3.14"), "", false},
		{starlark.String("1e3"), "", false},
		{starlark.String("0x10"), "", false},
		{starlark.String(""), "", false},
		{starlark.None, "", false},
	}
	for _, tc := range cases {
		got, ok := PyInt(tc.in)
		if ok != tc.ok || (ok && got.String() != tc.want) {
			t.Errorf("PyInt(%v) = %v, %v; want %v, %v", tc.in, got, ok, tc.want, tc.ok)
		}
	}
}

func TestParseIntHex(t *testing.T) {
	cases := []struct {
		in   string
		want string
		ok   bool
	}{
		{"ff", "255", true},
		{"FF", "255", true},
		{"0x1f", "31", true},
		{"0X1F", "31", true},
		{" -0x1f ", "-31", true},
		{"+a", "10", true},
		{"f_f", "255", true},
		{"0x_f", "15", true},
		{"", "", false},
		{"0x", "", false},
		{"-", "", false},
		{"0x-5", "", false},
		{"zz", "", false},
		{"_f", "", false},
		{"f_", "", false},
		{"f__f", "", false},
		{"--1", "", false},
	}
	for _, tc := range cases {
		got, ok := ParseInt(tc.in, 16)
		if ok != tc.ok || (ok && got.String() != tc.want) {
			t.Errorf("ParseInt(%q, 16) = %v, %v; want %v, %v", tc.in, got, ok, tc.want, tc.ok)
		}
	}
	// Hex digits and the 0x prefix are not valid in base 10.
	for _, in := range []string{"ff", "0x10"} {
		if _, ok := ParseInt(in, 10); ok {
			t.Errorf("ParseInt(%q, 10) should fail", in)
		}
	}
}
