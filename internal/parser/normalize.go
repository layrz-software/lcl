package parser

import (
	"fmt"
	"strings"
)

// Normalize rewrites string literals so Starlark accepts what Python
// accepts. Python keeps unknown escape sequences literally ("\d" is the two
// characters backslash and d) while Starlark rejects them, and Starlark also
// rejects \x80-\xff and octal escapes above 127 that Python maps to U+0080..
// U+00FF. This pass is a small tokenizer aware of comments, single, double and
// triple quotes and the r prefix:
//
//   - an unknown escape \c becomes \\c (a literal backslash followed by c);
//   - \xNN and \OOO with a value in 128..255 become \u00NN;
//   - raw (r"...") strings and every escape Starlark already understands are
//     left untouched. \N{...} is also left untouched so it fails loudly
//     instead of silently meaning something different.
func Normalize(src string) string {
	if !strings.ContainsRune(src, '\\') {
		return src
	}
	var b strings.Builder
	b.Grow(len(src) + 8)
	i := 0
	for i < len(src) {
		c := src[i]
		switch c {
		case '#':
			j := strings.IndexByte(src[i:], '\n')
			if j < 0 {
				b.WriteString(src[i:])
				return b.String()
			}
			b.WriteString(src[i : i+j])
			i += j
		case '"', '\'':
			i = copyString(&b, src, i, hasRawPrefix(src, i))
		default:
			b.WriteByte(c)
			i++
		}
	}
	return b.String()
}

// hasRawPrefix reports whether the quote at src[i] is preceded by an r prefix
// that is not the tail of a longer identifier.
func hasRawPrefix(src string, i int) bool {
	k := i
	for k > 0 && i-k < 2 && (src[k-1] == 'r' || src[k-1] == 'b') {
		k--
	}
	if k == i || !strings.Contains(src[k:i], "r") {
		return false
	}
	return k == 0 || !isIdentByte(src[k-1])
}

func isIdentByte(c byte) bool {
	return c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

// copyString copies the string literal that starts with the quote at src[i]
// into b, normalizing escapes unless raw, and returns the index after it.
func copyString(b *strings.Builder, src string, i int, raw bool) int {
	q := src[i]
	triple := strings.HasPrefix(src[i:], string([]byte{q, q, q}))
	open := 1
	if triple {
		open = 3
	}
	b.WriteString(src[i : i+open])
	i += open
	quotes := 0
	for i < len(src) {
		c := src[i]
		if c == q {
			quotes++
			b.WriteByte(c)
			i++
			if !triple || quotes == 3 {
				return i
			}
			continue
		}
		quotes = 0
		if c != '\\' || i+1 >= len(src) {
			b.WriteByte(c)
			i++
			continue
		}
		if raw {
			b.WriteString(src[i : i+2])
			i += 2
			continue
		}
		i = copyEscape(b, src, i)
	}
	return i
}

// copyEscape handles the backslash at src[i] inside a non-raw string and
// returns the index after the consumed text.
func copyEscape(b *strings.Builder, src string, i int) int {
	n := src[i+1]
	switch {
	case strings.IndexByte("\n\\'\"abfnrtvuUN", n) >= 0:
		b.WriteString(src[i : i+2])
		return i + 2
	case n >= '0' && n <= '7':
		j, v := i+1, 0
		for k := 0; k < 3 && j < len(src) && src[j] >= '0' && src[j] <= '7'; k++ {
			v = v*8 + int(src[j]-'0')
			j++
		}
		if v > 127 && v < 256 {
			fmt.Fprintf(b, `\u%04x`, v)
		} else {
			b.WriteString(src[i:j])
		}
		return j
	case n == 'x':
		if i+4 <= len(src) {
			var v int
			if _, err := fmt.Sscanf(src[i+2:i+4], "%02x", &v); err == nil && isHex(src[i+2]) && isHex(src[i+3]) {
				if v > 127 {
					fmt.Fprintf(b, `\u%04x`, v)
				} else {
					b.WriteString(src[i : i+4])
				}
				return i + 4
			}
		}
		b.WriteString(src[i : i+2])
		return i + 2
	default:
		// Unknown escape: keep the backslash literally, as Python does.
		b.WriteString(`\\`)
		return i + 1
	}
}

func isHex(c byte) bool {
	return c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F'
}
