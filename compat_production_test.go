package lcl

import (
	"context"
	"testing"
)

// Production formulas, verbatim from the Python-engine era.
const (
	prodEventType = `IF(OR_OPERATOR(AND_OPERATOR(CONTAINS(CONSTANT("PUMP"),GET_PARAM(CONCAT(PRIMARY_DEVICE(),".event.type"))),ENDS_WITH(GET_CUSTOM_FIELD("ats.custom.pump.identifier"),GET_PARAM(CONCAT(PRIMARY_DEVICE(),".event.type")))),COMPARE(GET_PARAM(CONCAT(PRIMARY_DEVICE(),".event.type")),CONSTANT("EVT_PUMP_NEW_TRANSACTION"))),GET_PARAM(CONCAT(PRIMARY_DEVICE(),".event.type")),CONSTANT(None))`
	prodVolume1   = `IF(AND_OPERATOR(CONTAINS(CONSTANT("PUMP"),GET_PARAM(CONCAT(PRIMARY_DEVICE(),".event.type"))),ENDS_WITH(GET_CUSTOM_FIELD("ats.custom.pump.identifier"),GET_PARAM(CONCAT(PRIMARY_DEVICE(),".event.type"))),COMPARE(GET_PARAM(CONCAT(PRIMARY_DEVICE(),".HO")),CONSTANT(1))),IF(COMPARE(GET_PARAM(CONCAT(PRIMARY_DEVICE(),".AMS"),0),CONSTANT(0)),CONSTANT(None),GET_PARAM(CONCAT(PRIMARY_DEVICE(),".AMS"),0)),CONSTANT(None))`
	prodIsReady   = `AND_OPERATOR(CONTAINS(CONSTANT("PUMP"),GET_PARAM(CONCAT(PRIMARY_DEVICE(),".event.type"))),STARTS_WITH(TO_STR("EVT_PUMP_DELIVERY_PROGRESS_ID"),GET_PARAM(CONCAT(PRIMARY_DEVICE(),".event.type"))),ENDS_WITH(GET_CUSTOM_FIELD("ats.custom.pump.identifier"),GET_PARAM(CONCAT(PRIMARY_DEVICE(),".event.type"))),COMPARE(GET_SENSOR("ST"),CONSTANT("FUELLING")))`
)

// prodContext builds the production message for a pump with the given custom
// pump identifier, event type and ST sensor value.
func prodContext(identifier, event string, st any) *Context {
	const dev = "179.189.206.13:3011"
	return &Context{
		PrimaryDevice: dev,
		Payload: map[string]any{
			dev + ".AM": 76.44, dev + ".GR": 1, dev + ".HO": 1, dev + ".LV": 1, dev + ".PU": 1,
			dev + ".VO": 76.44, dev + ".AMS": 99922.56, dev + ".ODO": 1831.4,
			dev + ".TAG": "000000004D705EA00", dev + ".USER": "user@example.com", dev + ".__PP": 1,
			dev + ".PAY_IN": nil, dev + ".PAY_TY": "Attendant Tagging", dev + ".origin": "127.0.0.1:49780",
			dev + ".PAY_PID": nil, dev + ".TAGROLE": "ATSMOBILE", dev + ".event.type": event,
			dev + ".protocol_id": 24, dev + ".AUTHORIZER_FULL": "UNK",
		},
		CustomFields: map[string]any{
			"ats.custom.fuel.type": "DIESEL", "ats.custom.pump.identifier": identifier,
		},
		Sensors: map[string]any{"ST": st},
	}
}

// TestPythonCompatProductionPumpCase evaluates the real pump formulas in both
// modes for the two production assets.
func TestPythonCompatProductionPumpCase(t *testing.T) {
	cases := []struct {
		asset, identifier, event string
	}{
		{"45250", "3", "EVT_PUMP_DELIVERY_PROGRESS_ID_003"},
		{"10239", "002", "EVT_PUMP_DELIVERY_PROGRESS_ID_002"},
	}
	formulas := []struct {
		name, src string
		st        any
		def, py   any
	}{
		{"event.type", prodEventType, "FUELLING", nil, nil},
		{"volume.1", prodVolume1, "FUELLING", nil, 99922.56},
		{"is.ready/FUELLING", prodIsReady, "FUELLING", false, true},
		{"is.ready/ST none", prodIsReady, nil, nil, nil}, // None propagates through COMPARE and AND_OPERATOR, as in the native engine
	}
	for _, a := range cases {
		for _, f := range formulas {
			want := f.py
			if f.name == "event.type" {
				want = a.event
			}
			for _, mode := range []struct {
				name string
				opts []CompileOption
				want any
			}{{"default", nil, f.def}, {"compat", []CompileOption{WithPythonCompat()}, want}} {
				t.Run(a.asset+"/"+f.name+"/"+mode.name, func(t *testing.T) {
					p, err := Compile(f.src, mode.opts...)
					if err != nil {
						t.Fatalf("Compile: %v", err)
					}
					got, err := p.Eval(context.Background(), prodContext(a.identifier, a.event, f.st))
					if err != nil {
						t.Fatalf("Eval: %v", err)
					}
					t.Logf("%s %s %s = %#v", a.asset, f.name, mode.name, got)
					if got != mode.want {
						t.Errorf("got %#v (%T), want %#v (%T)", got, got, mode.want, mode.want)
					}
				})
			}
		}
	}
}
