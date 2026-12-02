package parser_test

import (
	"testing"

	"github.com/layrz-software/lcl/internal/parser"
)

func TestNormalize(t *testing.T) {
	cases := map[string]string{
		`"\d"`:         `"\\d"`,
		`"\n"`:         `"\n"`,
		`r"\d"`:        `r"\d"`,
		`"\\d"`:        `"\\d"`,
		`'a\.b'`:       `'a\\.b'`,
		`"x" # \d`:     `"x" # \d`,
		`"\xff"`:       `"\u00ff"`,
		`"\x41"`:       `"\x41"`,
		`"""a\d"""`:    `"""a\\d"""`,
		`no escapes`:   `no escapes`,
		`"a" "\w" 'b'`: `"a" "\\w" 'b'`,
	}
	for in, want := range cases {
		if got := parser.Normalize(in); got != want {
			t.Errorf("Normalize(%s) = %s, want %s", in, got, want)
		}
	}
}

func TestNormalizeEdgeCases(t *testing.T) {
	cases := []struct{ name, in, want string }{
		{"identifier ending in r is not a raw prefix", `bar"\d"`, `bar"\\d"`},
		{"underscore identifier before quote", `x_r"\d"`, `x_r"\\d"`},
		{"rb prefix is raw", `rb"\d"`, `rb"\d"`},
		{"br prefix is raw", `br'\d'`, `br'\d'`},
		{"octal below 128 is kept", `"\101"`, `"\101"`},
		{"octal above 127 becomes a code point", `"\377"`, `"\u00ff"`},
		{"short octal is kept", `"\12"`, `"\12"`},
		{"octal beyond one byte is kept", `"\400"`, `"\400"`},
		{"invalid hex digits are kept", `"\xZZ"`, `"\xZZ"`},
		{"truncated hex is kept", `"\x4"`, `"\x4"`},
		{"lone hex marker is kept", `"\x"`, `"\x"`},
		{"unknown escape doubles the backslash", `"\q"`, `"\\q"`},
		{"trailing backslash is kept", `"a\`, `"a\`},
		{"unterminated string still normalizes", `"unterminated \d`, `"unterminated \\d`},
		{"quotes inside triple strings", `'''a\d''b'''`, `'''a\\d''b'''`},
		{"comment to end of input", `"a" # \d`, `"a" # \d`},
		{"comment followed by code", "# \\d\n\"\\d\"", "# \\d\n\"\\\\d\""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := parser.Normalize(tc.in); got != tc.want {
				t.Errorf("Normalize(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}
