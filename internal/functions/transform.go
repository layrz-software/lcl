package functions

import (
	"encoding/hex"
	"path"
	"strings"
	"time"
	"unicode/utf8"

	"go.starlark.net/starlark"

	"github.com/layrz-software/lcl/internal/convert"
	"github.com/layrz-software/lcl/internal/evalctx"
	"github.com/layrz-software/lcl/internal/strftime"
)

// transformFunctions returns the data type transformers category.
func transformFunctions() []*function {
	return []*function{
		{name: "TO_BOOL", minArgs: 1, maxArgs: 1, impl: toBool},
		{name: "TO_STR", minArgs: 1, maxArgs: 1, impl: toStr},
		{name: "TO_INT", minArgs: 1, maxArgs: 1, impl: toInt},
		{name: "TO_FLOAT", minArgs: 1, maxArgs: 1, impl: toFloat},
		{name: "UNIX_TO_STR", minArgs: 2, maxArgs: 3, impl: unixToStr},
		{name: "HEX_TO_STR", minArgs: 1, maxArgs: 1, impl: hexToStr},
		{name: "STR_TO_HEX", minArgs: 1, maxArgs: 1, impl: strToHex},
		{name: "HEX_TO_INT", minArgs: 1, maxArgs: 1, impl: hexToInt},
		{name: "INT_TO_HEX", minArgs: 1, maxArgs: 1, impl: intToHex},
	}
}

// toBool implements TO_BOOL. The strings "true" and "1" (any case) become
// True and "false" and "0" become False; every other value follows Python's
// bool(): non-empty strings and non-zero numbers are True, "" and zero are
// False.
func toBool(_ *evalctx.Env, args []starlark.Value) starlark.Value {
	if s, ok := args[0].(starlark.String); ok {
		switch strings.ToLower(string(s)) {
		case "true", "1":
			return starlark.True
		case "false", "0":
			return starlark.False
		}
	}
	return args[0].Truth()
}

// toStr implements TO_STR with Python str() rules.
func toStr(_ *evalctx.Env, args []starlark.Value) starlark.Value {
	if s, ok := convert.PyStr(args[0]); ok {
		return starlark.String(s)
	}
	return starlark.None
}

// toInt implements TO_INT: ints pass through, bools become 0/1, and floats
// truncate toward zero. A string is parsed as an integer when it is one, and
// otherwise as a decimal number whose integer part is taken, so "3.14" is 3,
// "-3.7" is -3 and "1e3" is 1000 (a deliberate difference: the Python engine
// raises). Text float() cannot parse, infinities and NaN yield None.
func toInt(_ *evalctx.Env, args []starlark.Value) starlark.Value {
	if i, ok := convert.PyInt(args[0]); ok {
		return i
	}
	if _, isStr := args[0].(starlark.String); isStr {
		if f, ok := convert.PyFloat(args[0]); ok {
			if i, ok := convert.PyInt(starlark.Float(f)); ok {
				return i
			}
		}
	}
	return starlark.None
}

// toFloat implements TO_FLOAT with Python float() rules; text that is not a
// number yields None.
func toFloat(_ *evalctx.Env, args []starlark.Value) starlark.Value {
	if f, ok := convert.PyFloat(args[0]); ok {
		return starlark.Float(f)
	}
	return starlark.None
}

// maxUnix is the largest timestamp (end of year 9999) Python can format.
const maxUnix = 253402300799

// minUnix is the smallest timestamp (start of year 1) Python can format.
const minUnix = -62135596799

// unixToStr implements UNIX_TO_STR(unix, format, timezone="UTC"). The
// timestamp goes through int(), so floats truncate and numeric strings work.
// An unknown time zone name falls back to UTC, like the Python engine; a
// malformed name yields None.
func unixToStr(e *evalctx.Env, args []starlark.Value) starlark.Value {
	t, ok := unixTime(args[0])
	format, fok := args[1].(starlark.String)
	if !ok || !fok {
		return starlark.None
	}
	loc := time.UTC
	if len(args) == 3 {
		name, nok := args[2].(starlark.String)
		if !nok {
			return starlark.None
		}
		var lok bool
		if loc, lok = location(e, string(name)); !lok {
			return starlark.None
		}
	}
	return starlark.String(strftime.Format(t.In(loc), string(format)))
}

// unixTime converts v with int() into a time.Time; timestamps outside the
// years 1 to 9999 are rejected.
func unixTime(v starlark.Value) (time.Time, bool) {
	n, ok := convert.PyInt(v)
	if !ok {
		return time.Time{}, false
	}
	i, fits := n.Int64()
	if !fits || i > maxUnix || i < minUnix {
		return time.Time{}, false
	}
	return time.Unix(i, 0), true
}

// location resolves an IANA zone name like Python's ZoneInfo with a UTC
// fallback. Names that are not normalized relative paths (empty, absolute,
// containing "." or ".." elements) are errors; names that are well formed but
// unknown, such as "Local", resolve to UTC. Results are cached.
func location(e *evalctx.Env, name string) (*time.Location, bool) {
	if name == "" || strings.ContainsRune(name, 0) || path.IsAbs(name) || path.Clean(name) != name || strings.HasPrefix(name, "..") {
		return nil, false
	}
	if loc, ok := e.Caches.Zones.Get(name); ok {
		return loc, true
	}
	loc, err := time.LoadLocation(name)
	if err != nil || name == "Local" {
		loc = time.UTC
	}
	e.Caches.Zones.Put(name, loc)
	return loc, true
}

// hexToStr implements HEX_TO_STR: an optional 0x prefix, then hex digit pairs
// with optional ASCII whitespace between bytes (Python's bytes.fromhex). The
// bytes must be ASCII; anything else yields None.
func hexToStr(_ *evalctx.Env, args []starlark.Value) starlark.Value {
	s, ok := args[0].(starlark.String)
	if !ok {
		return starlark.None
	}
	b, ok := fromHex(strings.TrimPrefix(string(s), "0x"))
	if !ok || !isASCII(b) {
		return starlark.None
	}
	return starlark.String(b)
}

// fromHex decodes hex digit pairs, skipping ASCII whitespace between pairs
// like bytes.fromhex. A whitespace run inside a pair, a stray digit or a
// non-hex character fails.
func fromHex(s string) ([]byte, bool) {
	out := make([]byte, 0, len(s)/2)
	for i := 0; i < len(s); {
		if isHexSpace(s[i]) {
			i++
			continue
		}
		if i+1 >= len(s) {
			return nil, false
		}
		var pair [1]byte
		if _, err := hex.Decode(pair[:], []byte(s[i:i+2])); err != nil {
			return nil, false
		}
		out = append(out, pair[0])
		i += 2
	}
	return out, true
}

// isHexSpace reports whether c is ASCII whitespace.
func isHexSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\v' || c == '\f'
}

// isASCII reports whether every byte of b is below 0x80.
func isASCII(b []byte) bool {
	for _, c := range b {
		if c >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

// strToHex implements STR_TO_HEX: the value is rendered with str() and encoded
// as ASCII, then returned as lowercase hex without prefix. Text outside ASCII
// yields None.
func strToHex(_ *evalctx.Env, args []starlark.Value) starlark.Value {
	s, ok := convert.PyStr(args[0])
	if !ok || !isASCII([]byte(s)) {
		return starlark.None
	}
	return starlark.String(hex.EncodeToString([]byte(s)))
}

// hexToInt implements HEX_TO_INT like Python's int(text, 16): an optional
// sign, optional 0x prefix and underscores between digits. Only strings are
// accepted.
func hexToInt(_ *evalctx.Env, args []starlark.Value) starlark.Value {
	s, ok := args[0].(starlark.String)
	if !ok {
		return starlark.None
	}
	b, ok := convert.ParseInt(string(s), 16)
	if !ok {
		return starlark.None
	}
	return starlark.MakeBigInt(b)
}

// intToHex implements INT_TO_HEX: the value goes through int(), then lowercase
// hex without prefix. Negative numbers keep their minus sign ("-ff"), a fix
// over the Python engine's "xff".
func intToHex(_ *evalctx.Env, args []starlark.Value) starlark.Value {
	i, ok := convert.PyInt(args[0])
	if !ok {
		return starlark.None
	}
	return starlark.String(i.BigInt().Text(16))
}
