package funcs

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/JFAexe/pkg/convert"
	"github.com/JFAexe/pkg/reflection"
	"github.com/JFAexe/pkg/reflection/dynamic"
	"github.com/JFAexe/pkg/template"
)

// ErrAssertion is the base error of [Assert], reported when the piped
// condition is not truthy.
var ErrAssertion = errors.New("assertion failed")

// ExtensionFunctions returns a function map of standalone extension
// functions not bound to a namespace.
func ExtensionFunctions() template.FuncMap {
	return template.FuncMap{
		"assert":         Assert,
		"ternary":        Ternary,
		"coalesce":       Coalesce,
		"default":        Default,
		"zero":           Zero,
		"isZero":         IsZero,
		"isEmpty":        IsEmpty,
		"slice":          Slice,
		"query":          Query,
		"queryOr":        QueryOr,
		"index":          Index,
		"indexOr":        IndexOr,
		"indexOrSet":     IndexOrSet,
		"set":            Set,
		"unset":          Unset,
		"isSet":          IsSet,
		"in":             In,
		"isEqual":        IsEqual,
		"isNotEqual":     IsNotEqual,
		"isGreater":      IsGreater,
		"isGreaterEqual": IsGreaterEqual,
		"isLess":         IsLess,
		"isLessEqual":    IsLessEqual,
		"is":             Is,
	}
}

// Assert renders nothing and reports an error when the piped condition is not truthy.
//
// An optional preceding argument is used as the assertion message; without it
// the condition itself is included in the error. Returns an error when no
// condition is supplied or the condition is falsy.
//
// The condition is converted to a boolean using the same rules as
// [Convert.Bool]: nil, false, 0, "", empty containers and zero values are
// considered falsy.
//
// Signatures:
//
//	( condition any ) -> string
//	( message any, condition any ) -> string
//
// Examples:
//
//	Assert 42 -> ""
//	"" | Assert "value is required" -> error: assertion failed: value is required
//	Assert 0 -> error: assertion failed (condition: 0)
func Assert(args ...any) (string, error) {
	if len(args) == 0 {
		return "", fmt.Errorf("%w: missing condition", ErrAssertion)
	}

	condition, rest := popOne(args)

	if convert.ToBool(condition) {
		return "", nil
	}

	if len(rest) > 0 {
		if msg := convert.ToString(rest[0]); msg != "" {
			return "", fmt.Errorf("%w: %s", ErrAssertion, msg)
		}
	}

	return "", fmt.Errorf("%w (condition: %v)", ErrAssertion, condition)
}

// Ternary is an inline conditional: it returns truthy when the piped condition
// is truthy and falsy otherwise.
//
// The condition is converted to a boolean using the same rules as
// [Convert.Bool].
//
// Signatures:
//
//	( truthy any, falsy any, condition any ) -> any
//
// Examples:
//
//	5 | Ternary "yes" "no" -> yes
//	Ternary "yes" "no" 0 -> no
func Ternary(truthy, falsy, condition any) any {
	if convert.ToBool(condition) {
		return truthy
	}

	return falsy
}

// Coalesce returns the first non-empty argument, or nil when all arguments
// are empty.
//
// A piped value becomes the last argument and is therefore checked last.
// Emptiness is determined using the same rules as [IsEmpty]. A nil result
// renders as <no value> in a template.
//
// Signatures:
//
//	( values ...any ) -> any
//
// Examples:
//
//	Coalesce "" "a" "b" -> a
//	"" | Coalesce "a" -> a
//	Coalesce "" "" -> nil
func Coalesce(args ...any) any {
	for _, v := range args {
		if !reflection.IsEmpty(v) {
			return v
		}
	}

	return nil
}

// Default returns default when the piped value is empty and the value itself otherwise.
//
// Emptiness is determined using the same rules as [IsEmpty].
//
// Signatures:
//
//	( default any, value any ) -> any
//
// Examples:
//
//	"" | Default "fallback" -> fallback
//	Default "fallback" "value" -> value
func Default(fallback, value any) any {
	if reflection.IsEmpty(value) {
		return fallback
	}

	return value
}

// Zero returns the zero value of the piped value's type.
//
// For nil input, nil is returned. For composite types a new zero value
// of the same kind is created.
//
// Signatures:
//
//	( value any ) -> any
//
// Examples:
//
//	5 | Zero -> 0
//	Zero "text" -> ""
//	List 1 2 | Zero -> []
func Zero(value any) any {
	return reflection.Zero(value)
}

// IsZero reports whether the piped value is the zero value of its type.
//
// Pointers and interfaces are unwrapped first; nil values are considered
// zero. Unlike [IsEmpty], a non-nil empty slice or map is not zero.
//
// Signatures:
//
//	( value any ) -> bool
//
// Examples:
//
//	"" | IsZero -> true
//	IsZero 5 -> false
//	IsZero 0 -> true
func IsZero(value any) bool {
	return reflection.IsZero(value)
}

// IsEmpty reports whether the piped value is empty.
//
// Slices, arrays and maps are empty when their length is zero, and every
// other kind falls back to [IsZero]. A nil value is considered empty.
// For structs, all fields must be zero values.
//
// Signatures:
//
//	( value any ) -> bool
//
// Examples:
//
//	"" | IsEmpty -> true
//	IsEmpty "x" -> false
//	Convert.List nil | IsEmpty -> true
func IsEmpty(value any) bool {
	return reflection.IsEmpty(value)
}

// Slice returns a slice of the piped list or a substring of the piped string.
//
// Indices follow the Go slice semantics: start is inclusive, end is exclusive.
// A missing start defaults to 0, a missing end to the length of the collection.
// A negative index counts from the end of the collection: -1 is the last element.
// A single list of indices is accepted as well.
//
// Strings are sliced by runes and returned as strings.
//
// Returns an error when an index is not a number or is out of range.
//
// Signatures:
//
//	( item []any ) -> []any
//	( start int, item []any ) -> []any
//	( start int, end int, item []any ) -> []any
//	( value string ) -> string
//	( start int, value string ) -> string
//	( start int, end int, value string ) -> string
//
// Examples:
//
//	List 1 2 3 | Slice -> [1 2 3]
//	List 1 2 3 | Slice 1 -> [2 3]
//	Slice 1 2 ( List 1 2 3 ) -> [2]
//	List 1 2 3 | Slice -2 -> [2 3]
//	"hello" | Slice 1 3 -> el
//	"привет" | Slice -3 -> вет
func Slice(args ...any) (any, error) {
	if len(args) == 0 {
		return nil, fmt.Errorf("slice: missing list/string")
	}

	item, indices := popOne(args)

	return dynamic.Slice(item, listFlatten(indices))
}

// Query resolves a jq-like path in the piped value.
//
// Query arguments are joined into a single path: each argument is parsed
// as query text, so "lists[].inner" and separate "lists[]" "inner" parts
// are equivalent. The last argument is the value, as in [Index].
//
// A path is a sequence of segments separated by dots. A segment is a map
// key, struct field name or list index, resolved like [Index]. Segments
// may be followed by brackets:
//
//	[]            iterate and flatten nested results into one list
//	[*]           iterate and keep each nested result as one element
//	[n]           select one element; negative values count from the end
//	[start:end]   select a range; either bound may be omitted
//	["key"]       select a key literally, allowing dots and spaces
//
// A segment may be followed by ? to make it optional: when it cannot be
// resolved, the element is skipped during [] or [*] iteration and the
// whole query yields nil. Quoted keys accept double-quoted Go escapes
// or single quotes with a backslash escaping the next character.
//
// A query with [] or [*] returns a list of collected values. [] merges
// the results of nested iterations into the same list, while [*] keeps
// each nested result as a single element. Both iterate slices, arrays,
// maps and structs; map iteration order is unspecified, no sorting is
// performed. Ordinary list-valued fields are left intact: the two forms
// differ only in how nested iteration results are merged. A query
// without [] or [*] returns the resolved value. Indexing a string
// returns one character, slicing a string returns a substring.
//
// Returns an error when the query is malformed or a required segment
// cannot be resolved.
//
// Signatures:
//
//	( query ...any, value map[any]any ) -> any
//	( query ...any, value T ) -> any
//	( query ...any, value []any ) -> any
//	( query ...any, value string ) -> any
//
// Examples:
//
//	Map "a" ( Map "b" 3 ) | Query "a.b" -> 3
//	List 10 20 30 | Query "[-1]" -> 30
//	"привет" | Query "[-1]" -> т
func Query(args ...any) (any, error) {
	if len(args) < 2 {
		return nil, fmt.Errorf("query: expected query and value")
	}

	item, keys := popOne(args)

	res, found, err := dynamic.Query(item, convert.ToStringSlice(listFlatten(keys)))
	if err != nil {
		return nil, fmt.Errorf("query: %w", err)
	}

	if !found {
		return nil, nil
	}

	return res, nil
}

// QueryOr resolves the jq-like path in the piped value and returns the
// found value; fallback is returned when the path cannot be resolved.
//
// The path syntax is the same as in [Query], including optional segments
// marked with ?. Unlike Query, this function does not report an error:
// a malformed or unresolvable query returns fallback. Without ?, a single
// unresolvable element also makes the whole query fall back to fallback.
//
// Signatures:
//
//	( query ...any, fallback any, value []any ) -> any
//	( query ...any, fallback any, value map[any]any ) -> any
//	( query ...any, fallback any, value T ) -> any
//	( query ...any, fallback any, value string ) -> any
//
// Examples:
//
//	Map "a" 1 | QueryOr "a" 0 -> 1
//	Map "a" 1 | QueryOr "b" 0 -> 0
//	List ( Map "a" 1 ) ( Map "b" 2 ) | QueryOr "[].a" 0 -> 0
//	List ( Map "a" 1 ) ( Map "b" 2 ) | QueryOr "[].a?" 0 -> [1]
//	List 10 20 30 | QueryOr "[5]" 0 -> 0
func QueryOr(args ...any) any {
	if len(args) < 3 {
		return nil
	}

	item, value, keys := popTwo(args)

	res, found, err := dynamic.Query(item, convert.ToStringSlice(listFlatten(keys)))
	if err != nil || !found {
		return value
	}

	return res
}

// Index resolves a path in the piped item and returns the addressed value.
//
// Path elements are map keys, struct field names or list indices,
// one level per element. Negative indices for lists, arrays and strings
// count from the end (-1 is the last element). Strings accept exactly one
// rune index; the result is that rune. A single list of path elements is
// accepted as well.
//
// Returns an error when a path element cannot be resolved.
//
// Signatures:
//
//	( path ...any, item []any ) -> any
//	( path ...any, item map[any]any ) -> any
//	( path ...any, item T ) -> any
//	( index int, value string ) -> rune
//
// Examples:
//
//	Map "a" 1 "b" 2 | Index "b" -> 2
//	Index 0 ( List "x" "y" ) -> x
//	Index -1 ( List "x" "y" ) -> y
//	Index 1 "hello" -> 101 (the rune 'e')
//	printf "%c" ( Index -1 "hello" ) -> o
func Index(args ...any) (any, error) {
	if len(args) == 0 {
		return nil, fmt.Errorf("index: missing item")
	}

	item, keys := popOne(args)

	return dynamic.Index(item, listFlatten(keys))
}

// IndexOr returns the value at path in item, or fallback if the path cannot be
// resolved.
//
// With no path, it returns item unless item is empty; otherwise it returns
// fallback. A resolved nil value is returned as nil.
//
// Path arguments may be passed separately or as one list. Negative indices
// for lists, arrays and strings count from the end. Strings accept exactly
// one rune index.
//
// Signatures:
//
//	( fallback any, item any ) -> any
//	( path ...any, fallback any, item []any ) -> any
//	( path ...any, fallback any, item map[any]any ) -> any
//	( path ...any, fallback any, item T ) -> any
//	( index int, fallback any, item string ) -> any
//
// Examples:
//
//	Map "a" 1 | IndexOr "missing" -> map[a:1]
//	Map "a" 1 | IndexOr "b" 0 -> 0
//	List "first" "second" | IndexOr 1 "missing" -> second
func IndexOr(args ...any) any {
	if len(args) < 2 {
		return nil
	}

	item, value, keys := popTwo(args)

	if keys = listFlatten(keys); len(keys) == 0 {
		return Default(value, item)
	}

	if v, err := dynamic.Index(item, keys); err == nil {
		return v
	}

	return value
}

// IndexOrSet resolves the path in the piped item and returns the found value;
// when the path cannot be resolved, value is set at the path first and then
// returned.
//
// Negative indices for lists and arrays count from the end. The item is
// modified in place, so structs must be passed as pointers for the assignment
// to succeed. Maps are always modified in place. The original map type is
// preserved.
//
// Signatures:
//
//	( path ...any, value any, item []any ) -> any
//	( path ...any, value any, item map[any]any ) -> any
//	( path ...any, value any, item T ) -> any
//
// Examples:
//
//	Map "a" 1 "b" 5 | IndexOrSet "b" 2 -> 5
//	IndexOrSet "b" 2 ( Map "a" 1 ) -> 2
//	Map "a" 1 | IndexOrSet "c" 3 -> 3
func IndexOrSet(args ...any) (any, error) {
	if len(args) < 3 {
		return nil, fmt.Errorf("indexOrSet: expected ...path, value, item")
	}

	item, value, keys := popTwo(args)

	keys = listFlatten(keys)

	if v, err := dynamic.Index(item, keys); err == nil {
		return v, nil
	}

	if _, err := dynamic.Set(item, value, keys); err != nil {
		return nil, err
	}

	return dynamic.Index(item, keys)
}

// Set assigns value at the path in the piped item and returns the item.
//
// Path elements are map keys, struct field names or list indices.
// Negative indices for lists and arrays count from the end. Intermediate path
// elements must already exist. For maps, the final key is created when
// missing; for structs, fields must exist and the struct must be passed as a
// pointer; for lists, the index must be within bounds. Strings cannot be
// modified. The item is returned with its original type.
//
// Signatures:
//
//	( path ...any, value any, item []any ) -> []any
//	( path ...any, value any, item map[any]any ) -> map[any]any
//	( path ...any, value any, item T ) -> T
//
// Examples:
//
//	Map "a" 1 | Set "b" 2 -> map[a:1 b:2]
//	Set 0 9 ( List 1 2 ) -> [9 2]
//	Set -1 9 ( List 1 2 ) -> [1 9]
//	Map "user" ( Map "age" 1 ) | Set "user" "name" "Jane" -> map[user:map[age:1 name:Jane]]
func Set(args ...any) (any, error) {
	if len(args) < 3 {
		return nil, fmt.Errorf("set: expected ...path, value, item")
	}

	item, value, keys := popTwo(args)

	return dynamic.Set(item, value, listFlatten(keys))
}

// Unset removes the key at the path from the piped map or resets the field of
// the piped struct to its zero value, and returns the item.
//
// The path may traverse lists, where negative indices count from the end; only
// the final element must name a map key or struct field. Elements cannot be
// removed from lists themselves. Missing map keys and nil pointers encountered
// before the final element are a no-op. Structs must be passed as pointers for
// the reset to take effect.
//
// Signatures:
//
//	( path ...any, item []any ) -> []any
//	( path ...any, item map[any]any ) -> map[any]any
//	( path ...any, item T ) -> T
//
// Examples:
//
//	Map "a" 1 "b" 2 | Unset "b" -> map[a:1]
//	Unset "x" ( Map "a" 1 ) -> map[a:1]
//	List ( Map "a" 1 "b" 2 ) | Unset 0 "b" -> [map[a:1]]
func Unset(args ...any) (any, error) {
	if len(args) < 2 {
		return nil, fmt.Errorf("unset: expected ...path, item")
	}

	item, path := popOne(args)

	return dynamic.Unset(item, listFlatten(path))
}

// IsSet reports whether the path resolves in the piped item.
//
// With an empty path, IsSet reports whether the item is non-empty
// according to [IsEmpty].
//
// Signatures:
//
//	( item []any ) -> bool
//	( item map[any]any ) -> bool
//	( item T ) -> bool
//	( path ...any, item []any ) -> bool
//	( path ...any, item map[any]any ) -> bool
//	( path ...any, item T ) -> bool
//
// Examples:
//
//	Map "a" 1 | IsSet "a" -> true
//	Map "a" 1 | IsSet "b" -> false
//	"" | IsSet -> false
func IsSet(args ...any) bool {
	if len(args) == 0 {
		return false
	}

	item, path := popOne(args)

	return dynamic.IsSet(item, listFlatten(path))
}

// In reports whether any of the supplied values equals the piped item
// or one of its elements.
//
// Slices and arrays are searched by element, maps by value, and structs by
// exported field value. Other items are compared as a whole, so a string is
// not searched for substrings. Comparison uses Equal and Compare methods when
// available and otherwise falls back to deep equality; numbers of different
// types compare numerically. A nil item or value reports false.
//
// Signatures:
//
//	( values ...any, value any ) -> bool
//	( values ...any, item []any ) -> bool
//	( values ...any, item map[any]any ) -> bool
//	( values ...any, item T ) -> bool
//
// Examples:
//
//	List 1 2 3 | In 2 -> true
//	List 1 2 3 | In 5 -> false
//	In 2 ( Map "a" 1 "b" 2 ) -> true
//	"hello" | In "ell" -> false
//	List 1 2 3 | In 1 5 -> true
func In(args ...any) bool {
	if len(args) < 2 {
		return false
	}

	item, values := popOne(args)

	for _, v := range values {
		if dynamic.In(item, v) {
			return true
		}
	}

	return false
}

// IsEqual reports whether the piped value compares equal to the other value.
//
// Numbers of different types compare numerically. Values of the same type may
// define their own order with a Compare method. Other values compare by their
// lowercased formatted representation. A pair of [json.Number] values is
// compared as float64, which may lose precision.
//
// Signatures:
//
//	( other any, value any ) -> bool
//
// Examples:
//
//	42 | IsEqual 42 -> true
//	"TEXT" | IsEqual "text" -> true
//	1 | IsEqual "1" -> true
//	IsEqual "a" "b" -> false
func IsEqual(other, value any) bool {
	return extensionCompareAny(value, other) == 0
}

// IsNotEqual reports whether the piped value is not equal to the other
// value.
//
// Comparison follows the same rules as [IsEqual].
//
// Signatures:
//
//	( other any, value any ) -> bool
//
// Examples:
//
//	42 | IsNotEqual 43 -> true
//	"text" | IsNotEqual "text" -> false
func IsNotEqual(other, value any) bool {
	return extensionCompareAny(value, other) != 0
}

// IsGreater reports whether the piped value compares greater than the
// other value, using the same comparison rules as [IsEqual].
//
// Signatures:
//
//	( other any, value any ) -> bool
//
// Examples:
//
//	10 | IsGreater 5 -> true
//	"b" | IsGreater "a" -> true
//	5 | IsGreater 10 -> false
func IsGreater(other, value any) bool {
	return extensionCompareAny(value, other) > 0
}

// IsGreaterEqual reports whether the piped value is greater than or
// equal to the other value.
//
// Comparison follows the same rules as [IsEqual].
//
// Signatures:
//
//	( other any, value any ) -> bool
//
// Examples:
//
//	5 | IsGreaterEqual 5 -> true
//	4 | IsGreaterEqual 5 -> false
func IsGreaterEqual(other, value any) bool {
	return extensionCompareAny(value, other) >= 0
}

// IsLess reports whether the piped value is less than the other value.
//
// Comparison follows the same rules as [IsEqual].
//
// Signatures:
//
//	( other any, value any ) -> bool
//
// Examples:
//
//	5 | IsLess 10 -> true
//	"a" | IsLess "b" -> true
//	10 | IsLess 5 -> false
func IsLess(other, value any) bool {
	return extensionCompareAny(value, other) < 0
}

// IsLessEqual reports whether the piped value is less than or equal
// to the other value.
//
// Comparison follows the same rules as [IsEqual].
//
// Signatures:
//
//	( other any, value any ) -> bool
//
// Examples:
//
//	5 | IsLessEqual 5 -> true
//	6 | IsLessEqual 5 -> false
func IsLessEqual(other, value any) bool {
	return extensionCompareAny(value, other) <= 0
}

// Is returns the predicate functions for value checks and comparisons.
//
// Examples:
//
//	List 1 2 3 | List.Filter Is.Greater 1 -> [2 3]
//	Is.Set "a" ( Map "a" 1 ) -> true
func Is() template.FuncMap {
	return template.FuncMap{
		"Zero":         IsZero,
		"Empty":        IsEmpty,
		"Set":          IsSet,
		"In":           In,
		"Equal":        IsEqual,
		"NotEqual":     IsNotEqual,
		"Greater":      IsGreater,
		"GreaterEqual": IsGreaterEqual,
		"Less":         IsLess,
		"LessEqual":    IsLessEqual,
	}
}

func extensionCompareAny(a, b any) int {
	if ja, ok := a.(json.Number); ok {
		if jb, ok := b.(json.Number); ok {
			return cmp.Compare(convert.ToFloat64(ja), convert.ToFloat64(jb))
		}
	}

	return reflection.Compare(a, b)
}
