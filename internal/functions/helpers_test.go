package functions_test

import (
	"context"
	"math/rand/v2"
	"reflect"
	"testing"
	"time"

	"github.com/layrz-software/lcl"
)

// testContext returns the sample context shared by the table tests.
func testContext() *lcl.Context {
	return &lcl.Context{
		Payload: map[string]any{
			"123456.temperature": 21.5,
			"123456.speed":       60,
			"123456.payload":     "48656c6c6f",
			"123456.plate":       "ABC123",
			"123456.nullval":     nil,
			"123456.flag":        true,
		},
		Sensors:         map[string]any{"engine.temp": 99, "status": 1, "label": "pump_active", "msg": "ERROR: boom", "odometer": 1500.0},
		PreviousSensors: map[string]any{"odometer": 1400.0},
		CustomFields:    map[string]any{"Tank ID": "T-9", "maxCapacity": 1000},
		PrimaryDevice:   "123456",
		TimeDifference:  30,
		Distance:        12.5,
		Now:             func() time.Time { return time.Unix(1700000000, 0).UTC() },
		Rand:            rand.New(rand.NewPCG(1, 2)),
	}
}

// evalWith compiles and evaluates src against c, failing the test on engine errors.
func evalWith(t *testing.T, src string, c *lcl.Context) any {
	t.Helper()
	p, err := lcl.Compile(src)
	if err != nil {
		t.Fatalf("lcl.Compile(%q): %v", src, err)
	}
	v, err := p.Eval(context.Background(), c)
	if err != nil {
		t.Fatalf("Eval(%q): %v", src, err)
	}
	return v
}

type evalCase struct {
	src  string
	want any
}

// runCases evaluates every case against a fresh sample context.
func runCases(t *testing.T, cases []evalCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.src, func(t *testing.T) {
			got := evalWith(t, tc.src, testContext())
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %#v (%T), want %#v (%T)", got, got, tc.want, tc.want)
			}
		})
	}
}

func deepEqual(a, b any) bool { return reflect.DeepEqual(a, b) }
