package funcs

import (
	"fmt"
	"reflect"

	"github.com/JFAexe/pkg/convert"
	"github.com/JFAexe/pkg/reflection"
	"github.com/JFAexe/pkg/template"
)

var _ NamespaceInit[Map] = MapInit

// MapNamespace returns a function map exposing the [Map] namespace
// as "map".
func MapNamespace() template.FuncMap {
	return template.FuncMap{
		"map": NamespaceVariadic(MapInit),
	}
}

// MapFunctions returns a function map binding every [Map] method under
// the "map" prefix.
func MapFunctions() template.FuncMap {
	return NamespaceFunctions[Map]("map")
}

// MapInit implements the "map" namespace dispatch: it creates a new
// map from the arguments, see [Map.New].
func MapInit(ns Map, args []any) (any, error) {
	return ns.New(args...)
}

// Map provides functions for building and transforming maps.
//
// Calling the namespace with arguments creates a new map from them, the same
// as [Map.New]. Without arguments it returns the namespace instance.
//
// Signatures:
//
//	( keys and values ...any ) -> map[any]any
//
// Examples:
//
//	Map "a" 1 -> map[a:1]
type Map struct{}

// New creates a map from alternating key and value arguments.
//
// With a single list argument, nested two-element lists contribute a key and
// a value; other elements are treated as ordinary alternating arguments. New
// returns an error if the resulting argument count is odd or any key is not
// comparable.
//
// Signatures:
//
//	( keys and values ...any ) -> map[any]any
//	( pairs []any ) -> map[any]any
//
// Examples:
//
//	Map.New "a" 1 "b" 2 -> map[a:1 b:2]
//	Map.New -> map[]
//	Map.New ( List ( List "a" 1 ) ( List "b" 2 ) ) -> map[a:1 b:2]
func (Map) New(args ...any) (map[any]any, error) {
	if len(args) == 1 {
		var (
			nested = listArgSlice(args)
			flat   = make([]any, 0, len(nested)*2)
		)

		for _, item := range nested {
			if reflection.IsSlice(item) {
				if pair := convert.ToAnySlice(item); len(pair) == 2 {
					flat = append(flat, pair[0], pair[1])

					continue
				}
			}

			flat = append(flat, item)
		}

		args = flat
	}

	if len(args)%2 != 0 {
		return nil, fmt.Errorf("amount of arguments for key-value pairs should be even, got %d: %v", len(args), args)
	}

	out := make(map[any]any, len(args)/2)

	for i := 0; i < len(args); i += 2 {
		key := args[i]

		if key != nil && !reflect.ValueOf(key).Comparable() {
			return nil, fmt.Errorf("map key at argument %d has non-comparable type %T", i, key)
		}

		out[key] = args[i+1]
	}

	return out, nil
}

// Merge returns a new map containing the entries of the piped map, updated
// with the entries of the source maps.
//
// Sources are applied in argument order: later sources override earlier ones
// and the piped map itself. Non-map arguments are skipped. The result is
// always a map[any]any.
//
// Signatures:
//
//	( items ...any, item map[any]any ) -> map[any]any
//
// Examples:
//
//	Map.Merge ( Map "a" 9 ) ( Map "b" 2 ) ( Map "a" 1 ) -> map[a:9 b:2]
//	Map "a" 1 | Map.Merge ( Map "b" 2 ) -> map[a:1 b:2]
func (Map) Merge(args ...any) map[any]any {
	if len(args) == 0 {
		return make(map[any]any)
	}

	var (
		to, with = popOne(args)
		t        = convert.ToAnyMap(to)
	)

	for _, w := range with {
		rv, ok := reflection.MapValue(w)
		if !ok {
			continue
		}

		reflection.Merge(t, rv, false)
	}

	return t
}

// DeepMerge returns a new map containing the entries of the piped map,
// deeply merged with the entries of the source maps.
//
// Sources are applied in argument order over the piped map: later sources
// override earlier ones. Maps are merged recursively; non-map values in
// sources replace target values. The target and source maps are not
// modified, and nested maps in the result are map[any]any. Non-map
// arguments are skipped.
//
// Signatures:
//
//	( items ...any, item map[any]any ) -> map[any]any
//
// Examples:
//
//	Map.DeepMerge ( Map "a" ( Map "b" 2 "c" 3 ) ) ( Map "a" ( Map "b" 1 ) "x" 1 ) -> map[a:map[b:2 c:3] x:1]
//	Map "a" ( Map "b" 1 ) | Map.DeepMerge ( Map "a" ( Map "b" 2 ) ) -> map[a:map[b:2]]
func (Map) DeepMerge(args ...any) map[any]any {
	if len(args) == 0 {
		return make(map[any]any)
	}

	var (
		to, with = popOne(args)
		t        = make(map[any]any)
	)

	rv, ok := reflection.MapValue(to)
	if !ok {
		rv = reflect.ValueOf(convert.ToAnyMap(to))
	}

	reflection.Merge(t, rv, true)

	for _, w := range with {
		rv, ok := reflection.MapValue(w)
		if !ok {
			continue
		}

		reflection.Merge(t, rv, true)
	}

	return t
}

// Pick returns a new map containing only the requested entries from
// the piped map.
//
// Key lists are flattened one level deep. Keys are converted to the source
// map's key type; invalid and missing keys are skipped.
//
// Signatures:
//
//	( keys ...any, item map[any]any ) -> map[any]any
//
// Examples:
//
//	Map.Pick "b" ( Map "a" 1 "b" 2 ) -> map[b:2]
//	Map "a" 1 "b" 2 | Map.Pick "a" -> map[a:1]
func (Map) Pick(args ...any) map[any]any {
	out := make(map[any]any)

	if len(args) == 0 {
		return out
	}

	m, keys := popOne(args)

	rv, ok := reflection.MapValue(m)
	if !ok {
		return out
	}

	for _, k := range listFlatten(keys) {
		if kv, err := reflection.ResolveKey(rv, k); err == nil {
			if val := rv.MapIndex(kv); val.IsValid() {
				out[kv.Interface()] = val.Interface()
			}
		}
	}

	return out
}

// Omit returns a new map containing the entries of the piped map
// except those with the requested keys.
//
// Key lists are flattened one level deep. Keys are converted to the source
// map's key type; invalid and missing keys are skipped.
//
// Signatures:
//
//	( keys ...any, item map[any]any ) -> map[any]any
//
// Examples:
//
//	Map.Omit "b" ( Map "a" 1 "b" 2 ) -> map[a:1]
//	Map "a" 1 "b" 2 | Map.Omit "a" "b" -> map[]
func (Map) Omit(args ...any) map[any]any {
	out := make(map[any]any)

	if len(args) == 0 {
		return out
	}

	item, keys := popOne(args)

	rv, ok := reflection.MapValue(item)
	if !ok {
		return out
	}

	keys = listFlatten(keys)

	excluded := make(map[any]struct{}, len(keys))

	for _, key := range keys {
		kv, err := reflection.ResolveKey(rv, key)
		if err == nil {
			excluded[kv.Interface()] = struct{}{}
		}
	}

	for it := rv.MapRange(); it.Next(); {
		key := it.Key().Interface()

		if _, skip := excluded[key]; !skip {
			out[key] = it.Value().Interface()
		}
	}

	return out
}

// Keys returns the keys of the piped map in arbitrary order.
//
// Signatures:
//
//	( m any ) -> []any
//
// Examples:
//
//	Map.Keys ( Map "a" 1 ) -> [a]
//	Map "a" 1 "b" 2 | Map.Keys -> [a b] or [b a]
func (Map) Keys(m any) []any {
	rv, ok := reflection.MapValue(m)
	if !ok {
		return make([]any, 0)
	}

	var (
		out  = make([]any, 0, rv.Len())
		iter = rv.MapRange()
	)

	for iter.Next() {
		out = append(out, iter.Key().Interface())
	}

	return out
}

// Values returns the values of the piped map in arbitrary order.
//
// Signatures:
//
//	( m any ) -> []any
//
// Examples:
//
//	Map.Values ( Map "a" 1 ) -> [1]
//	Map "a" 1 "b" 2 | Map.Values -> [1 2] or [2 1]
func (Map) Values(m any) []any {
	rv, ok := reflection.MapValue(m)
	if !ok {
		return make([]any, 0)
	}

	var (
		out  = make([]any, 0, rv.Len())
		iter = rv.MapRange()
	)

	for iter.Next() {
		out = append(out, iter.Value().Interface())
	}

	return out
}
