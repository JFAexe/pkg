package funcs

import (
	"fmt"
	"slices"

	"github.com/JFAexe/pkg/convert"
	"github.com/JFAexe/pkg/reflection"
	"github.com/JFAexe/pkg/reflection/dynamic"
	"github.com/JFAexe/pkg/template"
)

var _ NamespaceInit[List] = ListInit

// ListNamespace returns a function map exposing the [List] namespace
// as "list".
func ListNamespace() template.FuncMap {
	return template.FuncMap{
		"list": NamespaceVariadic(ListInit),
	}
}

// ListFunctions returns a function map binding every [List] method under
// the "list" prefix.
func ListFunctions() template.FuncMap {
	return NamespaceFunctions[List]("list")
}

// ListInit implements the "list" namespace dispatch: it creates a new
// list from the arguments, see [List.New].
func ListInit(ns List, args []any) (any, error) {
	return ns.New(args...), nil
}

// List provides functions for building and transforming lists.
//
// Calling the namespace with arguments creates a new list from them, the
// same as [List.New]. Without arguments it returns the namespace instance.
//
// Most functions accept either a single list or a sequence of elements:
// a lone slice argument is treated as the collection, otherwise every
// argument becomes an element.
//
// Signatures:
//
//	( values ...any ) -> []any
//
// Examples:
//
//	List 1 2 3 -> [1 2 3]
type List struct{}

// New creates a list from the given values.
//
// With no values it returns an empty list.
//
// Signatures:
//
//	( values ...any ) -> []any
//
// Examples:
//
//	List.New 1 2 3 -> [1 2 3]
//	List.New -> []
func (List) New(values ...any) []any {
	return values
}

// Range returns a list of integers from lower to upper with the given step.
//
// With one argument the range starts at 0, with two arguments the step
// defaults to 1 and flips to -1 when upper is below lower. A zero step
// yields an empty list. The result is capped at 1048576 elements.
//
// Signatures:
//
//	( upper int ) -> []int
//	( lower int, upper int ) -> []int
//	( lower int, upper int, step int ) -> []int
//
// Examples:
//
//	List.Range 4 -> [0 1 2 3]
//	List.Range 1 5 -> [1 2 3 4]
//	List.Range 1 5 2 -> [1 3]
//	List.Range 4 0 -> [4 3 2 1]
func (List) Range(args ...any) []int {
	var lower, upper, step int64

	switch len(args) {
	case 0:
		return make([]int, 0)
	case 1:
		upper = convert.ToInt64(args[0])
		step = 1
	default:
		lower = convert.ToInt64(args[0])
		upper = convert.ToInt64(args[1])
		step = 1

		if len(args) > 2 {
			step = convert.ToInt64(args[2])
		}
	}

	if step == 0 {
		return make([]int, 0)
	}

	if upper < lower && step == 1 {
		step = -1
	}

	var count int64

	switch {
	case step > 0 && upper > lower:
		count = (upper - lower + step - 1) / step
	case step < 0 && upper < lower:
		count = (lower - upper - step - 1) / -step
	default:
		return make([]int, 0)
	}

	count = min(count, maxRangeLength)

	out := make([]int, count)

	for i := int64(0); i < count; i++ {
		out[i] = int(lower + i*step)
	}

	return out
}

// First returns the first element of the piped list.
//
// Returns an error when the list has no first element.
//
// Signatures:
//
//	( items ...any ) -> any
//
// Examples:
//
//	List.First ( List 1 2 3 ) -> 1
//	List "a" "b" | List.First -> a
func (List) First(items ...any) (any, error) {
	if items = listArgSlice(items); len(items) > 0 {
		return items[0], nil
	}

	return nil, fmt.Errorf("%w: list has too few elements: need at least 1, got 0", ErrValueRequired)
}

// Last returns the last element of the piped list.
//
// Returns an error when the list is empty.
//
// Signatures:
//
//	( items ...any ) -> any
//
// Examples:
//
//	List.Last ( List 1 2 3 ) -> 3
//	List "a" "b" | List.Last -> b
func (List) Last(items ...any) (any, error) {
	if items = listArgSlice(items); len(items) > 0 {
		return items[len(items)-1], nil
	}

	return nil, fmt.Errorf("%w: list has too few elements: need at least 1, got 0", ErrValueRequired)
}

// Init returns a copy of the piped list without its last element.
//
// Lists of one element or fewer yield an empty list.
//
// Signatures:
//
//	( items ...any ) -> []any
//
// Examples:
//
//	List.Init ( List 1 2 3 ) -> [1 2]
//	List "a" "b" | List.Init -> [a]
func (List) Init(items ...any) []any {
	if items := listArgSlice(items); len(items) > 1 {
		return slices.Clone(items[:len(items)-1])
	}

	return make([]any, 0)
}

// Tail returns a copy of the piped list without its first element.
//
// Lists of one element or fewer yield an empty list.
//
// Signatures:
//
//	( items ...any ) -> []any
//
// Examples:
//
//	List.Tail ( List 1 2 3 ) -> [2 3]
//	List "a" "b" | List.Tail -> [b]
func (List) Tail(items ...any) []any {
	if items := listArgSlice(items); len(items) > 1 {
		return slices.Clone(items[1:])
	}

	return make([]any, 0)
}

// Any reports whether at least one element of the piped list
// satisfies the predicate.
//
// A predicate is written first, followed by its bound arguments, if any.
// An already-bound predicate can be passed as a value, for example the
// result of [Predicate.Bind]. Writing bound arguments before the predicate
// is not supported.
//
// A binary predicate takes one bound argument, a ternary predicate two, and
// a variadic predicate any number. A single leading non-function value is
// used as an equality check. With no predicate, each element is checked for
// truthiness. An empty list yields false.
//
// Signatures:
//
//	( items []any ) -> bool
//	( predicate UnaryPredicate, items []any ) -> bool
//	( predicate UnaryErrorPredicate, items []any ) -> bool
//	( predicate BinaryPredicate, arg any, items []any ) -> bool
//	( predicate BinaryErrorPredicate, arg any, items []any ) -> bool
//	( predicate TernaryPredicate, arg1 any, arg2 any, items []any ) -> bool
//	( predicate TernaryErrorPredicate, arg1 any, arg2 any, items []any ) -> bool
//	( predicate VariadicPredicate, args ...any, items []any ) -> bool
//	( predicate VariadicErrorPredicate, args ...any, items []any ) -> bool
//	( value any, items []any ) -> bool
//
// Examples:
//
//	List "ab" "cd" | List.Any String.Is.Contains "b" -> true
//	List 1 2 3 | List.Any 2 -> true
//	List "ab" "cd" | List.Any ( Predicate.Bind "b" String.Is.Contains ) -> true
//	List 0 "" "x" | List.Any -> true
func (List) Any(args ...any) (bool, error) {
	items, pred, err := predicatePop(args)
	if err != nil {
		return false, err
	}

	return listQuantify(items, pred, false)
}

// All reports whether every element of the piped list satisfies
// the predicate.
//
// The call forms are the same as in [List.Any]. An empty list yields false.
//
// Signatures:
//
//	( items []any ) -> bool
//	( predicate UnaryPredicate, items []any ) -> bool
//	( predicate UnaryErrorPredicate, items []any ) -> bool
//	( predicate BinaryPredicate, arg any, items []any ) -> bool
//	( predicate BinaryErrorPredicate, arg any, items []any ) -> bool
//	( predicate TernaryPredicate, arg1 any, arg2 any, items []any ) -> bool
//	( predicate TernaryErrorPredicate, arg1 any, arg2 any, items []any ) -> bool
//	( predicate VariadicPredicate, args ...any, items []any ) -> bool
//	( predicate VariadicErrorPredicate, args ...any, items []any ) -> bool
//	( value any, items []any ) -> bool
//
// Examples:
//
//	List.All 1 ( List 1 1 2 ) -> false
//	List 5 8 | List.All Math.Is.Between 1 10 -> true
//	List 0 "" "x" | List.All -> false
func (List) All(args ...any) (bool, error) {
	items, pred, err := predicatePop(args)
	if err != nil {
		return false, err
	}

	return listQuantify(items, pred, true)
}

// None reports whether no element of the piped list satisfies
// the predicate.
//
// The predicate is resolved the same way as in [List.Any].
//
// The call forms are the same as in [List.Any]. An empty list yields true.
//
// Signatures:
//
//	( items []any ) -> bool
//	( predicate UnaryPredicate, items []any ) -> bool
//	( predicate UnaryErrorPredicate, items []any ) -> bool
//	( predicate BinaryPredicate, arg any, items []any ) -> bool
//	( predicate BinaryErrorPredicate, arg any, items []any ) -> bool
//	( predicate TernaryPredicate, arg1 any, arg2 any, items []any ) -> bool
//	( predicate TernaryErrorPredicate, arg1 any, arg2 any, items []any ) -> bool
//	( predicate VariadicPredicate, args ...any, items []any ) -> bool
//	( predicate VariadicErrorPredicate, args ...any, items []any ) -> bool
//	( value any, items []any ) -> bool
//
// Examples:
//
//	List.None 9 ( List 1 2 3 ) -> true
//	List 1 2 3 | List.None 3 -> false
func (f List) None(args ...any) (bool, error) {
	ok, err := f.Any(args...)

	return !ok, err
}

// Filter returns the elements of the piped list that satisfy the predicate.
//
// The call forms are the same as in [List.Any]. With no predicate, each
// element is checked for truthiness. Returns an error when the piped value
// is not a list or the predicate fails.
//
// Signatures:
//
//	( items []any ) -> []any
//	( predicate UnaryPredicate, items []any ) -> []any
//	( predicate UnaryErrorPredicate, items []any ) -> []any
//	( predicate BinaryPredicate, arg any, items []any ) -> []any
//	( predicate BinaryErrorPredicate, arg any, items []any ) -> []any
//	( predicate TernaryPredicate, arg1 any, arg2 any, items []any ) -> []any
//	( predicate TernaryErrorPredicate, arg1 any, arg2 any, items []any ) -> []any
//	( predicate VariadicPredicate, args ...any, items []any ) -> []any
//	( predicate VariadicErrorPredicate, args ...any, items []any ) -> []any
//	( value any, items []any ) -> []any
//
// Examples:
//
//	List.Filter 1 ( List 1 2 1 ) -> [1 1]
//	List "cat" "dog" | List.Filter String.Is.Contains "a" -> [cat]
//	List 0 "" "x" | List.Filter -> [x]
func (List) Filter(args ...any) ([]any, error) {
	items, pred, err := predicatePop(args)
	if err != nil {
		return nil, err
	}

	if !reflection.IsSlice(items) {
		return nil, fmt.Errorf("filter: expected a list, got %T", items)
	}

	out := make([]any, 0)

	for item := range reflection.Values(items) {
		ok, e := pred(item)
		if e != nil {
			return nil, fmt.Errorf("filter: %w", e)
		}

		if ok {
			out = append(out, item)
		}
	}

	return out, nil
}

// Append returns the piped list with the values appended to its end.
//
// Signatures:
//
//	( values ...any, items []any ) -> []any
//
// Examples:
//
//	List.Append 3 ( List 1 2 ) -> [1 2 3]
//	List 1 2 | List.Append 3 4 -> [1 2 3 4]
func (List) Append(args ...any) []any {
	if len(args) == 0 {
		return make([]any, 0)
	}

	item, values := popOne(args)

	return append(convert.ToAnySlice(item), values...)
}

// Prepend returns the piped list with the values inserted
// before its first element.
//
// Signatures:
//
//	( values ...any, items []any ) -> []any
//
// Examples:
//
//	List.Prepend 3 ( List 1 2 ) -> [3 1 2]
//	List 1 2 | List.Prepend 3 4 -> [3 4 1 2]
func (List) Prepend(args ...any) []any {
	if len(args) == 0 {
		return make([]any, 0)
	}

	item, values := popOne(args)

	return append(values, convert.ToAnySlice(item)...)
}

// Concat concatenates the piped lists into a single list.
//
// The inputs are flattened one level deep, e.g. a list of lists.
//
// Signatures:
//
//	( items ...any ) -> []any
//
// Examples:
//
//	List.Concat ( List 1 2 ) ( List 3 ) -> [1 2 3]
//	List ( List 1 2 ) ( List 3 4 ) | List.Concat -> [1 2 3 4]
func (List) Concat(items ...any) []any {
	return listConcat(listArgSlice(items))
}

// Flatten removes one level of nesting from the piped list.
//
// Signatures:
//
//	( items ...any ) -> []any
//
// Examples:
//
//	List.Flatten ( List ( List 1 2 ) 3 ) -> [1 2 3]
//	List ( List 1 ( List 2 ) ) | List.Flatten -> [1 [2]]
func (List) Flatten(items ...any) []any {
	return listFlatten(listArgSlice(items))
}

// Compact removes consecutive equal elements from the piped list.
//
// Signatures:
//
//	( items ...any ) -> []any
//
// Examples:
//
//	List.Compact 1 1 2 2 2 3 -> [1 2 3]
//	List 1 1 2 | List.Compact -> [1 2]
func (List) Compact(items ...any) []any {
	return slices.CompactFunc(listArgSlice(items), reflection.Equal)
}

// Reverse returns a new list with the elements of the piped list
// in reverse order.
//
// Signatures:
//
//	( items ...any ) -> []any
//
// Examples:
//
//	List.Reverse 1 2 3 -> [3 2 1]
//	List "a" "b" | List.Reverse -> [b a]
func (List) Reverse(items ...any) []any {
	out := listArgSlice(items)

	slices.Reverse(out)

	return out
}

// Sort sorts the elements of the piped list in ascending order.
//
// Sort uses the same comparison rules as [IsEqual] and preserves the
// input order of elements that compare equal. Mixed numbers and strings
// can produce an inconsistent order because two numbers are compared
// numerically while a number and a string are compared as text.
//
// Signatures:
//
//	( items ...any ) -> []any
//
// Examples:
//
//	List.Sort 3 1 2 -> [1 2 3]
//	List "b" "a" | List.Sort -> [a b]
func (List) Sort(items ...any) []any {
	out := listArgSlice(items)

	if len(out) > 1 {
		slices.SortStableFunc(out, extensionCompareAny)
	}

	return out
}

// SortBy sorts the elements of the piped list in ascending order by the
// value at the given path.
//
// The path is resolved as in [Index]. An element whose path cannot be
// resolved has a nil sort key. SortBy uses the same comparison rules
// and stability guarantees as [List.Sort].
//
// Signatures:
//
//	( path ...any, items []any ) -> []any
//
// Examples:
//
//	List.SortBy "b" ( List ( Map "b" 2 ) ( Map "b" 1 ) ) -> [map[b:1] map[b:2]]
//	List ( Map "b" 2 ) ( Map "b" 1 ) | List.SortBy "b" -> [map[b:1] map[b:2]]
func (List) SortBy(args ...any) []any {
	if len(args) == 0 {
		return make([]any, 0)
	}

	var (
		item, path = popOne(args)
		out        = convert.ToAnySlice(item)
	)

	if len(out) <= 1 {
		return out
	}

	type kv struct {
		key any
		val any
	}

	pairs := make([]kv, len(out))

	path = listFlatten(path)

	for i, v := range out {
		var k any

		if rv, err := dynamic.Index(v, path); err == nil {
			k = rv
		}

		pairs[i] = kv{k, v}
	}

	slices.SortStableFunc(pairs, func(a, b kv) int { return extensionCompareAny(a.key, b.key) })

	for i, p := range pairs {
		out[i] = p.val
	}

	return out
}

// Unique removes duplicate elements from the piped list, keeping the
// first occurrence of each.
//
// Elements are compared with Equal and Compare methods when available,
// and by deep equality otherwise.
//
// Signatures:
//
//	( items ...any ) -> []any
//
// Examples:
//
//	List.Unique 1 2 1 3 -> [1 2 3]
//	List "a" "b" "a" | List.Unique -> [a b]
func (List) Unique(items ...any) []any {
	s := listArgSlice(items)

	if len(s) <= 1 {
		return s
	}

	return listUniqueBy(s, convert.ToAny)
}

// UniqueBy keeps the first element for each distinct value at the
// given path.
//
// Elements are compared with Equal and Compare methods when available,
// and by deep equality otherwise.
//
// Signatures:
//
//	( path ...any, items []any ) -> []any
//
// Examples:
//
//	List.UniqueBy "b" ( List ( Map "b" 1 ) ( Map "b" 1 ) ) -> [map[b:1]]
//	List ( Map "b" 1 ) ( Map "b" 2 ) | List.UniqueBy "b" -> [map[b:1] map[b:2]]
func (List) UniqueBy(args ...any) []any {
	if len(args) == 0 {
		return make([]any, 0)
	}

	var (
		item, path = popOne(args)
		s          = convert.ToAnySlice(item)
	)

	if len(s) <= 1 {
		return s
	}

	path = listFlatten(path)

	return listUniqueBy(s, func(v any) any {
		if k, err := dynamic.Index(v, path); err == nil {
			return k
		}

		return v
	})
}

// Chunk splits the piped list into consecutive chunks of at most
// size elements.
//
// A non-positive size or an empty list yields an empty result.
// Returns an error when no size is provided.
//
// Signatures:
//
//	( size int, items []any ) -> [][]any
//
// Examples:
//
//	List.Chunk 2 ( List 1 2 3 ) -> [[1 2] [3]]
//	List 1 2 3 4 | List.Chunk 3 -> [[1 2 3] [4]]
func (List) Chunk(args ...any) ([][]any, error) {
	if len(args) < 2 {
		return nil, fmt.Errorf("%w: expected size, ...args", ErrValueRequired)
	}

	var (
		n = convert.ToInt(args[0])
		s = listArgSlice(args[1:])
	)

	if n <= 0 || len(s) == 0 {
		return make([][]any, 0), nil
	}

	out := make([][]any, 0, 1+(len(s)-1)/n)

	for chunk := range slices.Chunk(s, n) {
		out = append(out, slices.Clone(chunk))
	}

	return out, nil
}

// Zip groups the elements of the piped lists by index, stopping
// at the shortest list.
//
// Signatures:
//
//	( values ...any ) -> [][]any
//
// Examples:
//
//	List.Zip ( List 1 2 ) ( List "a" "b" ) -> [[1 a] [2 b]]
//	List.Zip ( List 1 2 3 ) ( List "a" ) -> [[1 a]]
func (List) Zip(values ...any) [][]any {
	var (
		lists  = make([][]any, 0, len(values))
		minLen = -1
	)

	for _, v := range values {
		s := convert.ToAnySlice(v)

		lists = append(lists, s)

		if minLen == -1 || len(s) < minLen {
			minLen = len(s)
		}
	}

	if minLen <= 0 {
		return make([][]any, 0)
	}

	out := make([][]any, minLen)

	for i := range out {
		pair := make([]any, len(lists))

		for j, s := range lists {
			pair[j] = s[i]
		}

		out[i] = pair
	}

	return out
}

// Unzip splits the piped list of lists into separate lists
// by element index, the inverse of [List.Zip].
//
// Rows of different lengths are not padded. Each output column contains only
// the elements present at that position, so a shorter row contributes
// nothing to later columns.
//
// Signatures:
//
//	( items []any ) -> [][]any
//
// Examples:
//
//	List.Unzip ( List ( List 1 "a" ) ( List 2 "b" ) ) -> [[1 2] [a b]]
//	List.Unzip ( List ( List 1 ) ( List 2 "b" ) ) -> [[1 2] [b]]
func (List) Unzip(items any) [][]any {
	var (
		width int

		s = convert.ToAnySlice(items)
	)

	for _, item := range s {
		if n := len(convert.ToAnySlice(item)); n > width {
			width = n
		}
	}

	out := make([][]any, width)

	if width == 0 {
		return out
	}

	for i := range out {
		out[i] = make([]any, 0, len(s))
	}

	for _, item := range s {
		for j, v := range convert.ToAnySlice(item) {
			out[j] = append(out[j], v)
		}
	}

	return out
}

func listArgSlice(items []any) []any {
	if len(items) == 1 && reflection.IsSlice(items[0]) {
		items = convert.ToAnySlice(items[0])
	}

	return items
}

func listConcat(values []any) []any {
	out := make([][]any, 0, len(values))

	for _, v := range values {
		out = append(out, convert.ToAnySlice(v))
	}

	return slices.Concat(out...)
}

func listFlatten(values []any) []any {
	out := make([]any, 0, len(values))

	for _, v := range values {
		out = append(out, convert.ToAnySlice(v)...)
	}

	return out
}

func listUniqueBy(s []any, key func(any) any) []any {
	var (
		seen = make([]any, 0, len(s))
		out  = make([]any, 0, len(s))
	)

next:
	for _, item := range s {
		k := key(item)

		for _, prev := range seen {
			if reflection.Equal(prev, k) {
				continue next
			}
		}

		seen = append(seen, k)
		out = append(out, item)
	}

	return out
}

func listQuantify(items []any, pred UnaryErrorPredicate, all bool) (bool, error) {
	if all && len(items) == 0 {
		return false, nil
	}

	for item := range reflection.Values(items) {
		ok, e := pred(item)
		if e != nil {
			return false, e
		}

		if ok != all {
			return !all, nil
		}
	}

	return all, nil
}
