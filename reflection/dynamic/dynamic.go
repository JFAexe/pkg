package dynamic

import (
	"errors"
	"fmt"
	"reflect"

	"github.com/JFAexe/pkg/reflection"
)

// ErrIndexRequired is returned by [Index], [Set] and [Unset] when no
// path elements are provided.
var ErrIndexRequired = errors.New("at least one key/index is required")

// Index resolves a flat path in item and returns the addressed value.
//
// Each path element is a map key, struct field name or list index,
// resolved one level at a time with [reflection.Lookup]. Negative indices
// for strings, slices and arrays count from the end. Path elements are
// used as-is; nested lists are not flattened.
//
// Returns an error wrapping [ErrIndexRequired] when args is empty, or
// naming the path element that could not be resolved.
func Index(item any, args []any) (any, error) {
	if len(args) == 0 {
		return nil, fmt.Errorf("index: %w", ErrIndexRequired)
	}

	v := reflect.ValueOf(item)

	for i, k := range args {
		next, err := reflection.Lookup(v, k)
		if err != nil {
			return nil, fmt.Errorf("key %v (%d): %w", k, i, err)
		}

		v = next
	}

	return v.Interface(), nil
}

// Set assigns value at the flat path in the item and returns the item.
//
// Intermediate path elements must already exist; the last one is created
// for maps or must be settable for structs and lists. Negative indices for
// slices and arrays count from the end.
func Set(item, value any, path []any) (any, error) {
	if len(path) == 0 {
		return item, fmt.Errorf("set: %w", ErrIndexRequired)
	}

	var (
		v         = reflect.ValueOf(item)
		key, rest = path[len(path)-1], path[:len(path)-1]
	)

	for i, k := range rest {
		next, err := reflection.Lookup(v, k)
		if err != nil {
			return item, fmt.Errorf("key %v (%d): %w", k, i, err)
		}

		v = next
	}

	if err := reflection.Set(v, key, value); err != nil {
		return item, fmt.Errorf("key %v: %w", key, err)
	}

	return item, nil
}

// Unset removes the key at the flat path from the item, or resets the
// struct field to its zero value, and returns the item.
//
// Missing map keys and nil pointers encountered while resolving the
// path are a no-op. A nil pointer used as the final target returns
// [reflection.ErrNilPointer]. Negative indices for slices and arrays in
// intermediate path elements count from the end.
func Unset(item any, path []any) (any, error) {
	if len(path) == 0 {
		return item, fmt.Errorf("unset: %w", ErrIndexRequired)
	}

	var (
		v         = reflect.ValueOf(item)
		key, rest = path[len(path)-1], path[:len(path)-1]
	)

	for i, k := range rest {
		next, err := reflection.Lookup(v, k)
		if err != nil {
			if errors.Is(err, reflection.ErrKeyMissing) || errors.Is(err, reflection.ErrNilPointer) {
				return item, nil
			}

			return item, fmt.Errorf("key %v (%d): %w", k, i, err)
		}

		v = next
	}

	if err := reflection.Unset(v, key); err != nil {
		return item, fmt.Errorf("key %v: %w", key, err)
	}

	return item, nil
}

// IsSet reports whether the path resolves in item.
//
// Without a path it reports whether item is not empty, following
// [reflection.IsEmpty]. Otherwise it calls [Index] and reports whether
// it succeeded.
func IsSet(item any, args []any) bool {
	if len(args) == 0 {
		return !reflection.IsEmpty(item)
	}

	_, err := Index(item, args)

	return err == nil
}

// In reports whether value is contained in item.
//
// Slices and arrays are searched by element, maps by value, and structs
// by exported field value. Elements are compared with
// [reflection.Equal], so Equal(T) and Compare(T) methods are honored.
// When item is not a collection, item itself is compared with value.
// A nil item or value reports false.
func In(item, value any) bool {
	if value == nil || item == nil {
		return false
	}

	switch reflection.IndirectValue(item).Kind() {
	case reflect.Slice, reflect.Array, reflect.Map, reflect.Struct:
		for v := range reflection.Values(item) {
			if reflection.Equal(v, value) {
				return true
			}
		}
	}

	return reflection.Equal(item, value)
}

// Slice returns the part of item selected by up to two indices.
//
// One index selects from that index to the end; two select [start:end].
// Negative indices count from the end. Strings are sliced by rune and
// return a string; slices and arrays return []any. Returns an error for
// more than two indices, an unsupported item kind, or out-of-range
// bounds.
func Slice(item any, indices []any) (any, error) {
	if len(indices) > 2 {
		return nil, fmt.Errorf("slice: expected at most two indices, got %d", len(indices))
	}

	v := reflection.IndirectValue(reflect.ValueOf(item))

	var (
		runes  []rune
		length int
	)

	switch v.Kind() {
	case reflect.String:
		runes = []rune(v.String())
		length = len(runes)
	case reflect.Slice, reflect.Array:
		length = v.Len()
	default:
		return nil, fmt.Errorf("slice: expected list or string, got %v", item)
	}

	start, end := 0, length

	for i, index := range indices {
		n, err := reflection.ResolveIndex(index)
		if err != nil {
			return nil, fmt.Errorf("index (%d): %w", i, err)
		}

		if idx := int(n); i == 0 {
			start = idx
		} else {
			end = idx
		}
	}

	if start < 0 {
		start += length
	}

	if end < 0 {
		end += length
	}

	if start < 0 || start > length || end < start || end > length {
		return nil, fmt.Errorf("slice: index out of range [%d:%d] (length %d)", start, end, length)
	}

	if v.Kind() == reflect.String {
		return string(runes[start:end]), nil
	}

	out := make([]any, end-start)

	for i := start; i < end; i++ {
		out[i-start] = v.Index(i).Interface()
	}

	return out, nil
}
