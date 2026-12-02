package parser_test

import (
	"errors"
	"testing"

	"github.com/layrz-software/lcl/internal/parser"
)

func TestErrorText(t *testing.T) {
	if got := (&parser.Error{Line: 3, Col: 7, Msg: "boom"}).Error(); got != "3:7: boom" {
		t.Errorf("positioned error = %q", got)
	}
	if got := (&parser.Error{Msg: "boom"}).Error(); got != "boom" {
		t.Errorf("unpositioned error = %q", got)
	}
}

func TestParseKeepsLineNumbers(t *testing.T) {
	// Leading blank lines are preserved so positions match the caller's source.
	_, _, err := parser.Parse("\n\n  SUM(1,")
	var pe *parser.Error
	if !errors.As(err, &pe) || pe.Line != 3 {
		t.Fatalf("got %#v, want an *Error on line 3", err)
	}
}

func TestParseReturnsNormalizedSource(t *testing.T) {
	expr, norm, err := parser.Parse(`  CONCAT("\d")  `)
	if err != nil || expr == nil {
		t.Fatalf("Parse: %v", err)
	}
	if want := `CONCAT("\\d")`; norm != want {
		t.Errorf("normalized source = %q, want %q", norm, want)
	}
}

func TestFromSyntaxWrapsForeignErrors(t *testing.T) {
	err := parser.FromSyntax(errors.New("plain failure"))
	var pe *parser.Error
	if !errors.As(err, &pe) || pe.Msg != "plain failure" || pe.Line != 0 {
		t.Errorf("got %#v", err)
	}
}
