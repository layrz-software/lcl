package convert

import (
	"encoding/json"
	"math"
	"math/big"
	"reflect"
	"testing"

	"go.starlark.net/starlark"
)

// namedString and namedInt exercise the reflection fallback for named types.
type (
	namedString string
	namedInt    int16
	namedUint   uint16
	namedFloat  float32
	namedBool   bool
)

func TestToStarlarkScalars(t *testing.T) {
	big63 := new(big.Int).Lsh(big.NewInt(1), 63)
	cases := []struct {
		name string
		in   any
		want any // the Go value FromStarlark yields for the converted value
	}{
		{"nil", nil, nil},
		{"bool", true, true},
		{"string", "x", "x"},
		{"int", 7, int64(7)},
		{"int8", int8(-8), int64(-8)},
		{"int16", int16(16), int64(16)},
		{"int32", int32(32), int64(32)},
		{"int64", int64(64), int64(64)},
		{"uint", uint(1), int64(1)},
		{"uint8", uint8(8), int64(8)},
		{"uint16", uint16(16), int64(16)},
		{"uint32", uint32(32), int64(32)},
		{"uint64 beyond int64", uint64(1) << 63, big63},
		{"float32", float32(1.5), 1.5},
		{"float64", 2.5, 2.5},
		{"big.Int", big.NewInt(99), int64(99)},
		{"nil big.Int", (*big.Int)(nil), nil},
		{"named string", namedString("n"), "n"},
		{"named int", namedInt(-3), int64(-3)},
		{"named uint", namedUint(3), int64(3)},
		{"named float", namedFloat(0.5), 0.5},
		{"named bool", namedBool(true), true},
		{"unsupported struct", struct{}{}, nil},
		{"unsupported chan", make(chan int), nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := FromStarlark(ToStarlark(tc.in))
			if gb, ok := got.(*big.Int); ok {
				wb, _ := tc.want.(*big.Int)
				if wb == nil || gb.Cmp(wb) != 0 {
					t.Errorf("got %v, want %v", gb, tc.want)
				}
				return
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %#v, want %#v", got, tc.want)
			}
		})
	}
}

func TestToStarlarkJSONNumber(t *testing.T) {
	cases := []struct {
		in   json.Number
		want any
	}{
		{"42", int64(42)},
		{"-7", int64(-7)},
		{"2.5", 2.5},
		{"1e3", 1000.0},
		{"not-a-number", nil},
	}
	for _, tc := range cases {
		if got := FromStarlark(ToStarlark(tc.in)); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("json.Number(%q) = %#v, want %#v", tc.in, got, tc.want)
		}
	}
	huge := "123456789012345678901234567890"
	got, ok := FromStarlark(ToStarlark(json.Number(huge))).(*big.Int)
	if !ok || got.String() != huge {
		t.Errorf("huge json.Number = %v, want %s", got, huge)
	}
}

func TestToStarlarkCollections(t *testing.T) {
	str := "p"
	cases := []struct {
		name string
		in   any
		want any
	}{
		{"[]any", []any{1, "a", nil}, []any{int64(1), "a", nil}},
		{"map[string]any", map[string]any{"k": 1.5}, map[string]any{"k": 1.5}},
		{"typed slice", []string{"a", "b"}, []any{"a", "b"}},
		{"array", [2]int{1, 2}, []any{int64(1), int64(2)}},
		{"typed map", map[string]float64{"x": 1}, map[string]any{"x": 1.0}},
		{"non-string map keys", map[int]string{1: "a"}, nil},
		{"pointer", &str, "p"},
		{"nil pointer", (*string)(nil), nil},
		{"nested", map[string]any{"l": []any{map[string]any{"z": true}}}, map[string]any{"l": []any{map[string]any{"z": true}}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := FromStarlark(ToStarlark(tc.in)); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %#v, want %#v", got, tc.want)
			}
		})
	}
}

func TestToStarlarkPassesValuesThroughAndFreezes(t *testing.T) {
	v := starlark.String("same")
	if ToStarlark(v) != v {
		t.Error("a starlark.Value must be returned unchanged")
	}
	l, ok := ToStarlark([]any{1}).(*starlark.List)
	if !ok {
		t.Fatal("slice did not become a list")
	}
	if err := l.Append(starlark.MakeInt(2)); err == nil {
		t.Error("converted lists must be frozen")
	}
}

func TestFromStarlark(t *testing.T) {
	bigInt := starlark.MakeBigInt(new(big.Int).Lsh(big.NewInt(1), 70))
	d := starlark.NewDict(2)
	_ = d.SetKey(starlark.String("a"), starlark.MakeInt(1))
	_ = d.SetKey(starlark.MakeInt(2), starlark.String("two")) // non-string key is stringified
	cases := []struct {
		name string
		in   starlark.Value
		want any
	}{
		{"none", starlark.None, nil},
		{"bool", starlark.False, false},
		{"float", starlark.Float(1.25), 1.25},
		{"tuple", starlark.Tuple{starlark.MakeInt(1), starlark.String("x")}, []any{int64(1), "x"}},
		{"dict", d, map[string]any{"a": int64(1), "2": "two"}},
		{"builtin falls back to its string form", starlark.NewBuiltin("f", nil), "<built-in function f>"},
	}
	for _, tc := range cases {
		if got := FromStarlark(tc.in); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: got %#v, want %#v", tc.name, got, tc.want)
		}
	}
	if got, ok := FromStarlark(bigInt).(*big.Int); !ok || got.BitLen() != 71 {
		t.Errorf("big int result = %v", got)
	}
}

func TestPyStr(t *testing.T) {
	cases := []struct {
		in   starlark.Value
		want string
		ok   bool
	}{
		{starlark.String("s"), "s", true},
		{starlark.True, "True", true},
		{starlark.False, "False", true},
		{starlark.MakeInt(-12), "-12", true},
		{starlark.Float(2), "2.0", true},
		{starlark.None, "", false},
		{starlark.NewList(nil), "", false},
	}
	for _, tc := range cases {
		got, ok := PyStr(tc.in)
		if got != tc.want || ok != tc.ok {
			t.Errorf("PyStr(%v) = %q, %v; want %q, %v", tc.in, got, ok, tc.want, tc.ok)
		}
	}
}

func TestPyFloatRepr(t *testing.T) {
	cases := []struct {
		in   float64
		want string
	}{
		{0, "0.0"}, {math.Copysign(0, -1), "-0.0"},
		{1, "1.0"}, {-3, "-3.0"}, {2.5, "2.5"}, {0.1, "0.1"},
		{123456789.125, "123456789.125"},
		{1e15, "1000000000000000.0"}, {1e16, "1e+16"}, {1.5e300, "1.5e+300"},
		{0.0001, "0.0001"}, {0.00001, "1e-05"}, {1.25e-7, "1.25e-07"},
		{math.Inf(1), "inf"}, {math.Inf(-1), "-inf"}, {math.NaN(), "nan"},
	}
	for _, tc := range cases {
		if got := pyFloatRepr(tc.in); got != tc.want {
			t.Errorf("pyFloatRepr(%v) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
