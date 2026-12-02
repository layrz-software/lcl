package lcl

import (
	"context"
	"testing"
)

const (
	simpleFormula = `SUM(GET_SENSOR("a", 0), 1)`
	nestedFormula = `IF(AND_OPERATOR(GREATER_THAN(GET_SENSOR("engine.temp", 0), 95), LESS_THAN(GET_SENSOR("humidity", 0), 80)), CONCAT("OVERHEAT ", TO_STR(GET_SENSOR("engine.temp", 0))), CONSTANT("NORMAL"))`
)

func benchContext() *Context {
	return &Context{Sensors: map[string]any{"a": 41, "engine.temp": 99, "humidity": 55}}
}

func benchmarkEval(b *testing.B, src string) {
	prog, err := Compile(src)
	if err != nil {
		b.Fatal(err)
	}
	c, ctx := benchContext(), context.Background()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := prog.Eval(ctx, c); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkEval times evaluation of an already compiled program.
func BenchmarkEval(b *testing.B) {
	b.Run("simple", func(b *testing.B) { benchmarkEval(b, simpleFormula) })
	b.Run("nested", func(b *testing.B) { benchmarkEval(b, nestedFormula) })
}

// BenchmarkCompile times parsing, validation and compilation with the cache
// bypassed.
func BenchmarkCompile(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := Compile(nestedFormula, WithoutCache()); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkCompileEval times what a service does when the formula arrives with
// every message: Compile followed by Eval.
func BenchmarkCompileEval(b *testing.B) {
	c, ctx := benchContext(), context.Background()
	run := func(b *testing.B, opts ...CompileOption) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			prog, err := Compile(nestedFormula, opts...)
			if err != nil {
				b.Fatal(err)
			}
			if _, err := prog.Eval(ctx, c); err != nil {
				b.Fatal(err)
			}
		}
	}
	b.Run("cached", func(b *testing.B) { run(b) })
	b.Run("uncached", func(b *testing.B) { run(b, WithoutCache()) })
}

// BenchmarkCompileEvalParallel runs the cached Compile+Eval path from every
// available CPU at once, which exposes lock contention in the cache.
func BenchmarkCompileEvalParallel(b *testing.B) {
	ctx := context.Background()
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		c := benchContext()
		for pb.Next() {
			prog, err := Compile(nestedFormula)
			if err != nil {
				b.Error(err)
				return
			}
			if _, err := prog.Eval(ctx, c); err != nil {
				b.Error(err)
				return
			}
		}
	})
}
