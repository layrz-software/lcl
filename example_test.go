package lcl_test

import (
	"context"
	"fmt"

	"github.com/layrz-software/lcl"
)

// Compile a formula once, then evaluate it for every incoming message.
func Example() {
	prog, err := lcl.Compile(`IF(GREATER_THAN(GET_SENSOR("engine.temp", 0), 95), "OVERHEAT", "NORMAL")`)
	if err != nil {
		fmt.Println("compile:", err)
		return
	}

	msg := &lcl.Context{Sensors: map[string]any{"engine.temp": 99}}
	result, err := prog.Eval(context.Background(), msg)
	if err != nil {
		fmt.Println("eval:", err)
		return
	}
	fmt.Println(result)
	// Output: OVERHEAT
}

// Data problems never fail an evaluation: they yield nil.
func ExampleProgram_Eval_missingData() {
	prog, _ := lcl.Compile(`DIVIDE(1, GET_PARAM("123456.liters", None))`)
	result, err := prog.Eval(context.Background(), &lcl.Context{})
	fmt.Println(result, err)
	// Output: <nil> <nil>
}

// Formulas the validator rejects return a *lcl.CompileError with a position.
func ExampleCompile_rejected() {
	_, err := lcl.Compile(`1 + 2`)
	fmt.Println(err)
	// Output: lcl: 1:3: operators are not supported
}
