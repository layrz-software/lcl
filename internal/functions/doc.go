// Package functions implements the LCL builtin function library: the
// registry of names, arities and None-propagation rules, plus one file per
// function category (extraction, logic, arithmetic, transform, strings and
// utils). Functions read their inputs through an [evalctx.Env] stored in the
// Starlark thread locals.
package functions
