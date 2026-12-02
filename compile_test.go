package lcl

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestCompileErrorMapping(t *testing.T) {
	cases := []struct {
		src       string
		wantMsg   string
		line, col int
	}{
		{`1 + 2`, "operators", 1, 3},
		{`FOO(1)`, `unknown function "FOO"`, 1, 1},
		{"SUM(1,\n  y)", `unknown name "y"`, 2, 3},
		{`NOW(1)`, "NOW expects 0 arguments, got 1", 1, 1},
		{`SUM(1,`, "", 0, 0},
		{``, "", 0, 0},
	}
	for _, tc := range cases {
		t.Run(tc.src, func(t *testing.T) {
			_, err := Compile(tc.src)
			var ce *CompileError
			if !errors.As(err, &ce) {
				t.Fatalf("error %T is not *CompileError: %v", err, err)
			}
			if !strings.Contains(ce.Msg, tc.wantMsg) {
				t.Errorf("message %q does not contain %q", ce.Msg, tc.wantMsg)
			}
			if tc.line != 0 && (ce.Line != tc.line || ce.Col != tc.col) {
				t.Errorf("position %d:%d, want %d:%d", ce.Line, ce.Col, tc.line, tc.col)
			}
		})
	}
}

func TestCompileErrorText(t *testing.T) {
	positioned := &CompileError{Line: 2, Col: 5, Msg: "boom"}
	if got, want := positioned.Error(), "lcl: 2:5: boom"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	plain := &CompileError{Msg: "boom"}
	if got, want := plain.Error(), "lcl: boom"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestFunctionNamesSorted(t *testing.T) {
	names := FunctionNames()
	if len(names) < 50 {
		t.Fatalf("only %d functions registered", len(names))
	}
	for i := 1; i < len(names); i++ {
		if names[i-1] >= names[i] {
			t.Fatalf("names not strictly sorted at %q, %q", names[i-1], names[i])
		}
	}
}

func TestStepLimit(t *testing.T) {
	p, err := Compile(`SUM(SUM(1, 2), SUM(3, 4), SUM(5, 6), SUM(7, 8))`, WithMaxSteps(5))
	if err != nil {
		t.Fatal(err)
	}
	_, err = p.Eval(context.Background(), nil)
	if !errors.Is(err, ErrStepLimit) {
		t.Fatalf("err = %v, want ErrStepLimit", err)
	}
	// The default budget is ample.
	p, _ = Compile(`SUM(SUM(1, 2), SUM(3, 4), SUM(5, 6), SUM(7, 8))`)
	if v, err := p.Eval(context.Background(), nil); err != nil || v != 36.0 {
		t.Fatalf("got %v, %v", v, err)
	}
	// Zero keeps the default.
	p, _ = Compile(`SUM(1, 2)`, WithMaxSteps(0))
	if _, err := p.Eval(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
}

func TestCancellation(t *testing.T) {
	p, _ := Compile(`SUM(1, 2)`)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := p.Eval(ctx, nil)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	ctx, cancel = context.WithTimeout(context.Background(), time.Nanosecond)
	defer cancel()
	time.Sleep(time.Millisecond)
	if _, err := p.Eval(ctx, nil); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want DeadlineExceeded", err)
	}
	// A nil context behaves like Background.
	//lint:ignore SA1012 deliberately testing nil handling
	if v, err := p.Eval(nil, nil); err != nil || v != 3.0 { //nolint:staticcheck
		t.Fatalf("nil ctx: %v, %v", v, err)
	}
}

func TestConcurrentEval(t *testing.T) {
	p, err := Compile(`IF(GREATER_THAN(GET_PARAM("d.v", 0), 50), CONCAT("hi:", TO_STR(GET_PARAM("d.v", 0)), UNIX_TO_STR(NOW(), "%H", "America/Panama")), CONSTANT("lo"))`)
	if err != nil {
		t.Fatal(err)
	}
	re, _ := Compile(`REGEX(GET_PARAM("d.s", ""), "^[a-z]+\d{2}$")`)
	var wg sync.WaitGroup
	for g := 0; g < 32; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for i := 0; i < 500; i++ {
				v := 40 + (g+i)%20
				c := &Context{
					Payload: map[string]any{"d.v": v, "d.s": "abc12"},
					Now:     func() time.Time { return time.Unix(1700000000, 0) },
				}
				got, err := p.Eval(context.Background(), c)
				if err != nil {
					t.Error(err)
					return
				}
				want := "lo"
				if v > 50 {
					want = "hi:" + itoa(v) + "17"
				}
				if got != want {
					t.Errorf("v=%d got %v want %v", v, got, want)
					return
				}
				if b, _ := re.Eval(context.Background(), c); b != true {
					t.Errorf("regex got %v", b)
					return
				}
			}
		}(g)
	}
	wg.Wait()
}

func itoa(i int) string {
	s := ""
	for ; i > 0; i /= 10 {
		s = string(rune('0'+i%10)) + s
	}
	return s
}

func TestCancellationDuringEvaluation(t *testing.T) {
	p, err := Compile(`SUM(NOW(), NOW(), NOW(), NOW())`)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := &Context{Now: func() time.Time {
		// Cancel from inside the evaluation and give the interpreter's
		// cancellation watcher time to fire before the next step.
		cancel()
		time.Sleep(20 * time.Millisecond)
		return time.Unix(1, 0)
	}}
	if _, err := p.Eval(ctx, c); !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
}

func TestEvalRecoversFromPanics(t *testing.T) {
	p, err := Compile(`NOW()`)
	if err != nil {
		t.Fatal(err)
	}
	c := &Context{Now: func() time.Time { panic("clock exploded") }}
	got, err := p.Eval(context.Background(), c)
	if got != nil || !errors.Is(err, ErrInternal) {
		t.Fatalf("got %v, %v; want nil and ErrInternal", got, err)
	}
	if !strings.Contains(err.Error(), "clock exploded") {
		t.Errorf("error %q does not carry the panic value", err)
	}
	// The program stays usable after a recovered panic.
	if v, err := p.Eval(context.Background(), &Context{Now: func() time.Time { return time.Unix(5, 0) }}); err != nil || v != 5.0 {
		t.Fatalf("after panic: %v, %v", v, err)
	}
}
