package convert

import (
	"encoding/json"
	"math/big"
	"reflect"

	"go.starlark.net/starlark"
)

// ToStarlark converts a Go value coming from an evaluation context into a
// Starlark value. nil and unsupported types become None. Lists and dicts are frozen.
func ToStarlark(v any) starlark.Value {
	switch x := v.(type) {
	case nil:
		return starlark.None
	case starlark.Value:
		return x
	case bool:
		return starlark.Bool(x)
	case string:
		return starlark.String(x)
	case int:
		return starlark.MakeInt64(int64(x))
	case int8:
		return starlark.MakeInt64(int64(x))
	case int16:
		return starlark.MakeInt64(int64(x))
	case int32:
		return starlark.MakeInt64(int64(x))
	case int64:
		return starlark.MakeInt64(x)
	case uint:
		return starlark.MakeUint64(uint64(x))
	case uint8:
		return starlark.MakeUint64(uint64(x))
	case uint16:
		return starlark.MakeUint64(uint64(x))
	case uint32:
		return starlark.MakeUint64(uint64(x))
	case uint64:
		return starlark.MakeUint64(x)
	case float32:
		return starlark.Float(float64(x))
	case float64:
		return starlark.Float(x)
	case *big.Int:
		if x == nil {
			return starlark.None
		}
		return starlark.MakeBigInt(x)
	case json.Number:
		return fromJSONNumber(x)
	case []any:
		items := make([]starlark.Value, len(x))
		for i, it := range x {
			items[i] = ToStarlark(it)
		}
		l := starlark.NewList(items)
		l.Freeze()
		return l
	case map[string]any:
		d := starlark.NewDict(len(x))
		for k, it := range x {
			_ = d.SetKey(starlark.String(k), ToStarlark(it))
		}
		d.Freeze()
		return d
	}
	return reflectToStarlark(reflect.ValueOf(v))
}

// fromJSONNumber converts a json.Number to an int when it is integral and
// to a float otherwise; unparsable numbers become None.
func fromJSONNumber(n json.Number) starlark.Value {
	if i, err := n.Int64(); err == nil {
		return starlark.MakeInt64(i)
	}
	if b, ok := new(big.Int).SetString(string(n), 10); ok {
		return starlark.MakeBigInt(b)
	}
	if f, err := n.Float64(); err == nil {
		return starlark.Float(f)
	}
	return starlark.None
}

// reflectToStarlark handles typed slices, arrays, string-keyed maps and
// pointers (for example []string or map[string]float64) that the type switch
// in ToStarlark does not cover. Anything else becomes None.
func reflectToStarlark(rv reflect.Value) starlark.Value {
	switch rv.Kind() {
	case reflect.Pointer, reflect.Interface:
		if rv.IsNil() {
			return starlark.None
		}
		return ToStarlark(rv.Elem().Interface())
	case reflect.Slice, reflect.Array:
		items := make([]starlark.Value, rv.Len())
		for i := range items {
			items[i] = ToStarlark(rv.Index(i).Interface())
		}
		l := starlark.NewList(items)
		l.Freeze()
		return l
	case reflect.Map:
		if rv.Type().Key().Kind() != reflect.String {
			return starlark.None
		}
		d := starlark.NewDict(rv.Len())
		it := rv.MapRange()
		for it.Next() {
			_ = d.SetKey(starlark.String(it.Key().String()), ToStarlark(it.Value().Interface()))
		}
		d.Freeze()
		return d
	case reflect.Bool:
		return starlark.Bool(rv.Bool())
	case reflect.String:
		return starlark.String(rv.String())
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return starlark.MakeInt64(rv.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return starlark.MakeUint64(rv.Uint())
	case reflect.Float32, reflect.Float64:
		return starlark.Float(rv.Float())
	}
	return starlark.None
}

// FromStarlark converts a Starlark result into a Go-native value: nil, bool,
// int64 (or *big.Int when it does not fit), float64, string, []any or
// map[string]any.
func FromStarlark(v starlark.Value) any {
	switch x := v.(type) {
	case starlark.NoneType:
		return nil
	case starlark.Bool:
		return bool(x)
	case starlark.Int:
		if i, ok := x.Int64(); ok {
			return i
		}
		return x.BigInt()
	case starlark.Float:
		return float64(x)
	case starlark.String:
		return string(x)
	case *starlark.List:
		out := make([]any, x.Len())
		for i := range out {
			out[i] = FromStarlark(x.Index(i))
		}
		return out
	case starlark.Tuple:
		out := make([]any, len(x))
		for i, it := range x {
			out[i] = FromStarlark(it)
		}
		return out
	case *starlark.Dict:
		out := make(map[string]any, x.Len())
		for _, kv := range x.Items() {
			k, ok := kv[0].(starlark.String)
			key := string(k)
			if !ok {
				key = kv[0].String()
			}
			out[key] = FromStarlark(kv[1])
		}
		return out
	}
	return v.String()
}
