package evalctx

import (
	"math/rand/v2"
	"testing"
	"time"

	"go.starlark.net/starlark"
)

func TestEnvUsesConfiguredSources(t *testing.T) {
	fixed := time.Unix(1700000000, 0)
	seed := func() *rand.Rand { return rand.New(rand.NewPCG(1, 2)) }
	e := &Env{C: &Context{Now: func() time.Time { return fixed }, Rand: seed()}}
	if !e.Now().Equal(fixed) {
		t.Error("Now override ignored")
	}
	// The configured source is deterministic: the same seed repeats.
	want := seed()
	if got := e.Float64(); got != want.Float64() {
		t.Errorf("Float64() = %v, want the seeded sequence", got)
	}
	if got := e.Int64N(1000); got != want.Int64N(1000) {
		t.Errorf("Int64N() = %v, want the seeded sequence", got)
	}
}

func TestEnvDefaults(t *testing.T) {
	e := &Env{C: &Context{}}
	if d := time.Since(e.Now()); d < 0 || d > time.Minute {
		t.Errorf("default clock is off by %v", d)
	}
	for i := 0; i < 100; i++ {
		if f := e.Float64(); f < 0 || f >= 1 {
			t.Fatalf("Float64() = %v out of [0,1)", f)
		}
		if n := e.Int64N(5); n < 0 || n >= 5 {
			t.Fatalf("Int64N(5) = %d out of [0,5)", n)
		}
	}
}

func TestNewCaches(t *testing.T) {
	c := NewCaches()
	if c.Regexes == nil || c.Zones == nil {
		t.Fatal("NewCaches returned nil caches")
	}
	loc := time.FixedZone("X", 3600)
	c.Zones.Put("X", loc)
	if got, ok := c.Zones.Get("X"); !ok || got != loc {
		t.Error("zone cache did not return the stored zone")
	}
}

func TestAttachFrom(t *testing.T) {
	th := &starlark.Thread{}
	if _, ok := From(th); ok {
		t.Fatal("From on a bare thread must report false")
	}
	e := &Env{C: &Context{}}
	Attach(th, e)
	if got, ok := From(th); !ok || got != e {
		t.Error("From did not return the attached Env")
	}
}
