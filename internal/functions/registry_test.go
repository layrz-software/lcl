package functions

import (
	"sort"
	"testing"
)

func TestRegistry(t *testing.T) {
	names := Names()
	if len(names) == 0 || !sort.StringsAreSorted(names) {
		t.Fatalf("Names() = %v, want a non-empty sorted list", names)
	}
	if got := len(Predeclared()); got != len(names) {
		t.Errorf("Predeclared() has %d entries, want %d", got, len(names))
	}
	lo, hi, ok := Arity("IF")
	if !ok || lo != 3 || hi != 3 {
		t.Errorf("Arity(IF) = %d, %d, %v", lo, hi, ok)
	}
	if lo, hi, ok = Arity("SUM"); !ok || lo != 0 || hi >= 0 {
		t.Errorf("Arity(SUM) = %d, %d, %v, want variadic from 0", lo, hi, ok)
	}
	if lo, hi, ok = Arity("GET_PARAM"); !ok || lo != 1 || hi != 2 {
		t.Errorf("Arity(GET_PARAM) = %d, %d, %v, want 1 to 2", lo, hi, ok)
	}
	if _, _, ok := Arity("NOPE"); ok {
		t.Error("Arity(NOPE) reported a function")
	}
}
