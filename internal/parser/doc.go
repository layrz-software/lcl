// Package parser turns LCL source text into a validated Starlark expression.
// It normalizes Python-style string escapes, parses the formula and enforces
// the strict whitelist of constructs LCL allows.
package parser
