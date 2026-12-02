// Command lab is a small playground for the lcl package: it evaluates a demo
// table of LCL formulas (or the formula given as the first argument) against a
// sample context and prints a quick timing.
package main

import (
	"context"
	"flag"
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	_ "time/tzdata" // embed IANA zones so UNIX_TO_STR works on minimal images

	"github.com/layrz-software/lcl"
)

// demoFormulas covers every function category plus a few formulas that the
// validator must reject.
var demoFormulas = []string{
	// Data extraction.
	`GET_PARAM("123456.temperature", 0)`,
	`GET_PARAM(CONCAT(PRIMARY_DEVICE(), ".speed"), 0)`,
	`GET_SENSOR("engine.temp", 0)`,
	`GET_CUSTOM_FIELD("Tank ID", "unknown")`,
	`SUBSTRACT(GET_SENSOR("odometer", 0), GET_PREVIOUS_SENSOR("odometer", 0))`,
	`GET_DISTANCE_TRAVELED()`,
	`IS_PARAMETER_PRESENT("123456.gps.lat")`,
	`IS_NONE(GET_PARAM("123456.missing", None))`,
	// Logic.
	`COMPARE(GET_SENSOR("status", 0), 1)`,
	`INSIDE_RANGE(GET_SENSOR("pressure", 0), 10, 50)`,
	`AND_OPERATOR(GREATER_THAN(GET_SENSOR("engine.temp", 0), 60), LESS_THAN(GET_SENSOR("humidity", 0), 80))`,
	`IF(GREATER_THAN(GET_SENSOR("engine.temp", 0), 95), CONSTANT("OVERHEAT"), CONSTANT("NORMAL"))`,
	// Arithmetic.
	`MULTIPLY(GET_SENSOR("flow_rate", 0), GET_TIME_DIFFERENCE())`,
	`DIVIDE(GET_SENSOR("total_liters", 0), CONSTANT(1000))`,
	`ROUND(2.5)`,
	`ROUND(3.14159, 2)`,
	`ROUND(3.14, 1.5)`,
	`SQRT(SUM(MULTIPLY(3, 3), MULTIPLY(4, 4)))`,
	// Go-only extensions.
	`SIN(DIVIDE(PI(), 2))`,
	`SIN(TO_RAD(90))`,
	`TO_DEG(PI())`,
	`MOD(-7, 3)`,
	`ABS(-5.2)`,
	`LOG(8, 2)`,
	`EXP(2, 10)`,
	`SQRT(27, 3)`,
	`FACTORIAL(5)`,
	// Transformers.
	`TO_BOOL(GET_PARAM("123456.ignition", 0))`,
	`TO_INT("3.14")`,
	`TO_STR(3.0)`,
	`UNIX_TO_STR(NOW(), "%Y-%m-%d %H:%M:%S", "America/Panama")`,
	`HEX_TO_STR(GET_PARAM("123456.payload", ""))`,
	`INT_TO_HEX(255)`,
	// Strings.
	`CONCAT("Speed: ", TO_STR(GET_PARAM("123456.speed", 0)), " km/h")`,
	`SUBSTRING("Hello, World!", 0, 5)`,
	`REGEX(GET_PARAM("123456.plate", ""), "^[A-Z]{3}[0-9]{3}$")`,
	`REGEX(GET_SENSOR("code", "ab1234"), "\d{4}")`,
	// Randomizers and utilities.
	`RANDOM_INT(1, 10)`,
	`NOW()`,
	`VERSION()`,
	// None propagation and runtime errors collapse to None.
	`SUM(1, GET_PARAM("123456.missing", None))`,
	`DIVIDE(1, GET_SENSOR("zero", 0))`,
	// Must fail validation.
	`DIVIDE(1, 0)`,
	`FACTORIAL(101)`,
	`1 + 2`,
	`FOO(1)`,
	`x`,
	`NOW(1)`,
}

// sampleContext builds the fixed context all formulas run against.
func sampleContext() *lcl.Context {
	return &lcl.Context{
		Payload: map[string]any{
			"123456.temperature": 21.5,
			"123456.speed":       60,
			"123456.payload":     "48656c6c6f",
			"123456.plate":       "ABC123",
			"123456.ignition":    1,
		},
		Sensors: map[string]any{
			"engine.temp":  99,
			"status":       1,
			"odometer":     1500.0,
			"flow_rate":    2.5,
			"total_liters": 4200,
			"humidity":     55,
		},
		PreviousSensors: map[string]any{"odometer": 1400.0},
		CustomFields:    map[string]any{"Tank ID": "T-9"},
		PrimaryDevice:   "123456",
		TimeDifference:  30,
		Distance:        12.5,
		Now:             func() time.Time { return time.Unix(1700000000, 0).UTC() },
		Rand:            rand.New(rand.NewPCG(42, 1024)),
	}
}

// compact collapses all whitespace runs so a formula fits on one line.
func compact(s string) string { return strings.Join(strings.Fields(s), " ") }

// run compiles and evaluates src and returns a printable outcome.
func run(src string, c *lcl.Context, opts ...lcl.CompileOption) string {
	prog, err := lcl.Compile(src, opts...)
	if err != nil {
		return "COMPILE ERROR: " + err.Error()
	}
	v, err := prog.Eval(context.Background(), c)
	if err != nil {
		return "EVAL ERROR: " + err.Error()
	}
	return fmt.Sprintf("%s  [%T]", show(v), v)
}

// show renders a result; floats keep full precision in plain notation
// (1700000000, not 1.7e+09).
func show(v any) string {
	if f, ok := v.(float64); ok {
		return strconv.FormatFloat(f, 'f', -1, 64)
	}
	return fmt.Sprintf("%#v", v)
}

// timing compiles one formula once and evaluates it many times.
func timing(opts ...lcl.CompileOption) {
	const n = 100_000
	src := `IF(GREATER_THAN(GET_SENSOR("engine.temp", 0), 95), CONSTANT("OVERHEAT"), CONSTANT("NORMAL"))`
	prog, err := lcl.Compile(src, opts...)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}
	c := sampleContext()
	ctx := context.Background()
	start := time.Now()
	for i := 0; i < n; i++ {
		if _, err := prog.Eval(ctx, c); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return
		}
	}
	el := time.Since(start)
	fmt.Printf("\ntiming: compile once, eval %d times: %d ns/op (%s total)\n",
		n, el.Nanoseconds()/n, el.Round(time.Millisecond))
}

func main() {
	pyCompat := flag.Bool("python-compat", false,
		"compile with lcl.WithPythonCompat (Python argument order for CONTAINS, STARTS_WITH, ENDS_WITH)")
	flag.Parse()
	var opts []lcl.CompileOption
	if *pyCompat {
		opts = append(opts, lcl.WithPythonCompat())
	}
	fmt.Printf("lcl version: %s\n", lcl.EngineVersion())
	c := sampleContext()
	if flag.NArg() > 0 {
		fmt.Println(run(flag.Arg(0), c, opts...))
		timing(opts...)
		return
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	for _, f := range demoFormulas {
		fmt.Fprintf(w, "%s\t-> %s\n", compact(f), run(f, c, opts...))
	}
	w.Flush()
	timing(opts...)
}
