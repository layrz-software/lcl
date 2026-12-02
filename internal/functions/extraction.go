package functions

import (
	"go.starlark.net/starlark"

	"github.com/layrz-software/lcl/internal/convert"
	"github.com/layrz-software/lcl/internal/evalctx"
)

// extractionFunctions returns the data extraction category.
func extractionFunctions() []*function {
	payload := func(c *evalctx.Context) map[string]any { return c.Payload }
	sensors := func(c *evalctx.Context) map[string]any { return c.Sensors }
	custom := func(c *evalctx.Context) map[string]any { return c.CustomFields }
	previous := func(c *evalctx.Context) map[string]any { return c.PreviousSensors }
	return []*function{
		{name: "GET_PARAM", minArgs: 1, maxArgs: 2, noneOK: bit(1), impl: lookupFrom(payload, true)},
		{name: "GET_SENSOR", minArgs: 1, maxArgs: 2, noneOK: bit(1), impl: lookupFrom(sensors, false)},
		{name: "GET_CUSTOM_FIELD", minArgs: 1, maxArgs: 2, noneOK: bit(1), impl: lookupFrom(custom, false)},
		{name: "GET_PREVIOUS_SENSOR", minArgs: 1, maxArgs: 2, noneOK: bit(1), impl: lookupFrom(previous, false)},
		{name: "GET_DISTANCE_TRAVELED", minArgs: 0, maxArgs: 0, impl: getDistance},
		{name: "IS_PARAMETER_PRESENT", minArgs: 1, maxArgs: 1, impl: presentIn(payload)},
		{name: "IS_SENSOR_PRESENT", minArgs: 1, maxArgs: 1, impl: presentIn(sensors)},
		{name: "IS_NONE", minArgs: 1, maxArgs: 1, noneOK: bit(0), impl: isNone},
	}
}

// lookup returns the value stored under key in m. found is true whenever the
// key exists, even when its value is nil (then the result is None); values of
// unsupported Go types also convert to None.
func lookup(m map[string]any, key string) (starlark.Value, bool) {
	raw, ok := m[key]
	if !ok {
		return nil, false
	}
	return convert.ToStarlark(raw), true
}

// lookupFrom builds a GET_* implementation reading from the map selected by
// src: (key, fallback?) returns the stored value, or the fallback (None when
// omitted) when the key is absent. A present key wins even if its value is
// nil. A key that is not a string can never be present, so it yields the
// fallback, except for GET_PARAM (strict), which yields None.
func lookupFrom(src func(*evalctx.Context) map[string]any, strict bool) implFunc {
	return func(e *evalctx.Env, args []starlark.Value) starlark.Value {
		var fallback starlark.Value = starlark.None
		if len(args) > 1 {
			fallback = args[1]
		}
		key, ok := args[0].(starlark.String)
		if !ok {
			if strict {
				return starlark.None
			}
			return fallback
		}
		if v, found := lookup(src(e.C), string(key)); found {
			return v
		}
		return fallback
	}
}

// presentIn builds an IS_*_PRESENT implementation: true when the key exists,
// whatever its value. Keys that are not strings are never present.
func presentIn(src func(*evalctx.Context) map[string]any) implFunc {
	return func(e *evalctx.Env, args []starlark.Value) starlark.Value {
		key, ok := args[0].(starlark.String)
		if !ok {
			return starlark.False
		}
		_, found := lookup(src(e.C), string(key))
		return starlark.Bool(found)
	}
}

// getDistance implements GET_DISTANCE_TRAVELED().
func getDistance(e *evalctx.Env, _ []starlark.Value) starlark.Value {
	return starlark.Float(e.C.Distance)
}

// isNone implements IS_NONE(value).
func isNone(_ *evalctx.Env, args []starlark.Value) starlark.Value {
	return starlark.Bool(args[0] == starlark.None)
}
