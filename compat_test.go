package lcl

import (
	"context"
	"testing"
)

// compatContext is the real-data example that motivated the compatibility
// mode: an event type and a custom field that ends it.
func compatContext() *Context {
	return &Context{
		Payload:      map[string]any{"dev.event.type": "EVT_PUMP_DELIVERY_PROGRESS_ID_003"},
		CustomFields: map[string]any{"ats.custom.pump.identifier": "PROGRESS_ID_003"},
	}
}

// evalOpts compiles src with opts (through the shared cache, whose key covers
// them) and evaluates it against c.
func evalOpts(t *testing.T, src string, c *Context, opts ...CompileOption) any {
	t.Helper()
	p, err := Compile(src, opts...)
	if err != nil {
		t.Fatalf("Compile(%q): %v", src, err)
	}
	v, err := p.Eval(context.Background(), c)
	if err != nil {
		t.Fatalf("Eval(%q): %v", src, err)
	}
	return v
}

func TestStringPredicateOrder(t *testing.T) {
	const (
		event = `GET_PARAM("dev.event.type", "")`
		ident = `GET_CUSTOM_FIELD("ats.custom.pump.identifier", "")`
	)
	cases := []struct {
		name        string
		src         string
		wantDefault any
		wantCompat  any
	}{
		{"contains literal", `CONTAINS("ERROR: boom", "ERROR")`, true, false},
		{"contains literal reversed", `CONTAINS("ERROR", "ERROR: boom")`, false, true},
		{"starts_with literal", `STARTS_WITH("TRUCK-1", "TRUCK-")`, true, false},
		{"starts_with literal reversed", `STARTS_WITH("TRUCK-", "TRUCK-1")`, false, true},
		{"ends_with literal", `ENDS_WITH("pump_active", "_active")`, true, false},
		{"ends_with literal reversed", `ENDS_WITH("_active", "pump_active")`, false, true},
		{"numbers go through str()", `CONTAINS(23, 12345)`, false, true},
		{"python example: contains", `CONTAINS(CONSTANT("PUMP"), ` + event + `)`, false, true},
		{"python example: starts_with", `STARTS_WITH("EVT_", ` + event + `)`, false, true},
		{"python example: ends_with", `ENDS_WITH(` + ident + `, ` + event + `)`, false, true},
		{"default order on the real data", `ENDS_WITH(` + event + `, ` + ident + `)`, true, false},
		{"none argument", `CONTAINS("a", None)`, nil, nil},
		{"unsupported type first", `CONTAINS(GET_PARAM("missing", None), "a")`, nil, nil},
		{"list-like param", `STARTS_WITH(` + event + `, GET_PARAM("list", ""))`, nil, nil},
	}
	for _, tc := range cases {
		c := compatContext()
		c.Payload["list"] = []any{"x"}
		t.Run(tc.name+"/default", func(t *testing.T) {
			if got := evalOpts(t, tc.src, c); got != tc.wantDefault {
				t.Errorf("default %s = %v, want %v", tc.src, got, tc.wantDefault)
			}
		})
		t.Run(tc.name+"/compat", func(t *testing.T) {
			if got := evalOpts(t, tc.src, c, WithPythonCompat()); got != tc.wantCompat {
				t.Errorf("compat %s = %v, want %v", tc.src, got, tc.wantCompat)
			}
		})
	}
}

func TestPythonCompatOnlyAffectsPredicateOrder(t *testing.T) {
	for _, src := range []string{`REGEX("xxAB12", "[A-Z]{2}")`, `TO_INT("3.14")`, `TO_BOOL("false")`} {
		if a, b := evalOpts(t, src, nil), evalOpts(t, src, nil, WithPythonCompat()); a != b {
			t.Errorf("%s: default %v, compat %v; want identical", src, a, b)
		}
	}
}

func TestCacheKeyIncludesPythonCompat(t *testing.T) {
	const src = `CONTAINS("a", "abc")`
	c := NewCache(8)
	def, err := c.Compile(src)
	if err != nil {
		t.Fatal(err)
	}
	compat, err := c.Compile(src, WithPythonCompat())
	if err != nil {
		t.Fatal(err)
	}
	if def == compat {
		t.Fatal("default and compat compiles of the same source shared a program")
	}
	if again, _ := c.Compile(src, WithPythonCompat()); again != compat {
		t.Error("compat compile did not hit the cache")
	}
	if again, _ := c.Compile(src); again != def {
		t.Error("default compile did not hit the cache")
	}
	if c.Len() != 2 {
		t.Errorf("Len() = %d, want 2", c.Len())
	}
	for _, tc := range []struct {
		p    *Program
		want bool
	}{{def, false}, {compat, true}} {
		v, err := tc.p.Eval(context.Background(), nil)
		if err != nil || v != tc.want {
			t.Errorf("Eval = %v, %v; want %v", v, err, tc.want)
		}
	}
}

func TestDefaultCacheKeepsModesApart(t *testing.T) {
	const src = `STARTS_WITH("ab", "abc")`
	if a, b := evalOpts(t, src, nil), evalOpts(t, src, nil, WithPythonCompat()); a != false || b != true {
		t.Errorf("default %v, compat %v; want false, true", a, b)
	}
	// Repeated compiles stay in their own mode through the shared cache.
	if a, b := evalOpts(t, src, nil), evalOpts(t, src, nil, WithPythonCompat()); a != false || b != true {
		t.Errorf("second round: default %v, compat %v; want false, true", a, b)
	}
}
