package lcl

import "github.com/layrz-software/lcl/internal/evalctx"

// Context carries the per-evaluation data LCL functions read from: the device
// payload, current and previous sensors, custom fields, the primary device,
// time and distance deltas, and optional clock and random-source overrides. It
// is only read during [Program.Eval]; the maps must not be mutated
// concurrently with an evaluation that uses them. See the field documentation
// on the aliased type.
type Context = evalctx.Context
