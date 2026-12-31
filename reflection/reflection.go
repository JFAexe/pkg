// Package reflection provides opinionated helpers on top of the standard
// reflect package.
package reflection

import (
	"cmp"
	"errors"
	"fmt"
	"math"
	"math/big"
	"reflect"
	"strings"
	"unicode/utf8"

	"github.com/JFAexe/pkg/cache"
)

var (
	// ErrNilPointer is returned by [Lookup], [Set] and [Unset] when the
	// target is a nil pointer or interface.
	ErrNilPointer = errors.New("nil pointer")
	// ErrInvalidIndex is returned by [ResolveIndex] for values that are
	// not usable as an index.
	ErrInvalidIndex = errors.New("invalid index")
	// ErrOutOfRange is returned by [Lookup] and [Set] when the index is
	// outside the target's bounds.
	ErrOutOfRange = errors.New("index out of range")
	// ErrTypeMismatch is returned when a key or field cannot be
	// converted to the required type.
	ErrTypeMismatch = errors.New("type mismatch")
	// ErrKeyMissing is returned by [Lookup] and [ResolveField] when the
	// key matches no map entry or struct field.
	ErrKeyMissing = errors.New("key missing")
	// ErrNotSettable is returned by [SetTarget] when the target cannot
	// be modified (e.g. an element of a non-pointer slice).
	ErrNotSettable = errors.New("target is not settable")
)

var equalCache, compareCache cache.Cache[reflect.Type, *reflect.Method]

type cloneKey struct {
	typ reflect.Type
	ptr uintptr
	len int
	cap int
}

// ResolveIndex converts i to an int64 slice, array or string index.
//
// Signed and unsigned integers are accepted directly; unsigned values
// exceeding [math.MaxInt64] are rejected. Floats are accepted only if
// they are finite, integral and within [math.MinInt64, math.MaxInt64).
// Anything else returns [ErrInvalidIndex]. A negative index is returned
// as is; [Lookup] and [Set] interpret it as counting from the end.
func ResolveIndex(index any) (int64, error) {
	switch v := reflect.ValueOf(index); v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int(), nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		if u := v.Uint(); u <= math.MaxInt64 {
			return int64(u), nil
		}
	case reflect.Float32, reflect.Float64:
		if f := v.Float(); !math.IsNaN(f) && !math.IsInf(f, 0) && f == math.Trunc(f) && f >= math.MinInt64 && f < math.MaxInt64 {
			return int64(f), nil
		}
	}

	return 0, ErrInvalidIndex
}

// ResolveKey converts key to a value assignable to m's key type.
//
// m must be a map; calling ResolveKey with any other kind panics.
// A nil key is treated as the zero value of the map's key type.
// Any other key is converted via [Convert]; failures are wrapped with
// [ErrTypeMismatch].
func ResolveKey(target reflect.Value, key any) (reflect.Value, error) {
	kt := target.Type().Key()

	if key == nil {
		return reflect.Zero(kt), nil
	}

	kv, err := Convert(reflect.ValueOf(key), kt)
	if err != nil {
		return reflect.Value{}, fmt.Errorf("%w: %v", ErrTypeMismatch, err)
	}

	if !kv.Comparable() {
		return reflect.Value{}, fmt.Errorf("%w: key of type %T is not comparable", ErrTypeMismatch, key)
	}

	return kv, nil
}

// ResolveField returns the exported field of struct v whose name
// matches key.
//
// Matching rules follow [Fields]: field names may be overridden by
// json, yaml or toml tags. A non-string key returns [ErrTypeMismatch];
// a string that matches no field returns [ErrKeyMissing].
func ResolveField(target reflect.Value, key any) (reflect.Value, error) {
	ks, ok := key.(string)
	if !ok {
		return reflect.Value{}, ErrTypeMismatch
	}

	for name, field := range Fields(target) {
		if name == ks {
			return field, nil
		}
	}

	return reflect.Value{}, ErrKeyMissing
}

// Lookup returns the element of target addressed by key.
//
// Target may be a slice, array, string, map or struct; pointers and
// interfaces are unwrapped first, and a nil target returns
// [ErrNilPointer]. key is interpreted depending on the target kind:
//
//   - slice, array, string: an integer index; a negative index counts
//     from the end (-1 is the last element); see [ResolveIndex]
//   - map: an assignable key; see [ResolveKey]
//   - struct: an exported field name, possibly overridden by a tag;
//     see [StructTags] and [ResolveField]
//
// The returned reflect.Value is read-only for map elements. For slice,
// array and struct field elements it is addressable (and therefore
// settable) only when target is a pointer; use [Set] to write through
// a value.
func Lookup(target, key any) (reflect.Value, error) {
	v := IndirectValue(target)
	if !v.IsValid() {
		return reflect.Value{}, ErrNilPointer
	}

	switch v.Kind() {
	case reflect.String:
		index, err := ResolveIndex(key)
		if err != nil {
			return reflect.Value{}, err
		}

		if index < 0 {
			index += int64(utf8.RuneCountInString(v.String()))
		}

		if index < 0 {
			return reflect.Value{}, ErrOutOfRange
		}

		for _, r := range v.String() {
			if index == 0 {
				return reflect.ValueOf(r), nil
			}

			index--
		}

		return reflect.Value{}, ErrOutOfRange
	case reflect.Array, reflect.Slice:
		index, err := ResolveIndex(key)
		if err != nil {
			return reflect.Value{}, err
		}

		if index < 0 {
			index += int64(v.Len())
		}

		if index < 0 || index >= int64(v.Len()) {
			return reflect.Value{}, ErrOutOfRange
		}

		return v.Index(int(index)), nil
	case reflect.Map:
		kv, err := ResolveKey(v, key)
		if err != nil {
			return reflect.Value{}, err
		}

		val := v.MapIndex(kv)

		if !val.IsValid() {
			return reflect.Value{}, ErrKeyMissing
		}

		return val, nil
	case reflect.Struct:
		return ResolveField(v, key)
	}

	return reflect.Value{}, fmt.Errorf("cannot index into type %v", v.Kind())
}

// Set assigns value to the element of target addressed by key.
//
// Target may be a slice, array, map or struct; pointers and interfaces
// are unwrapped first. Strings are not supported because they are
// immutable. For slice and array elements to be settable, target must
// be a pointer; a negative index counts from the end (-1 is the last
// element). value is converted to the element type when necessary
// and possible; see [Convert].
//
// For maps, a nil map returns an error rather than allocating a new
// one; callers that expect lazy initialization should check for a nil
// map beforehand.
func Set(target, key, value any) error {
	v := IndirectValue(target)
	if !v.IsValid() {
		return ErrNilPointer
	}

	val := reflect.ValueOf(value)

	switch v.Kind() {
	case reflect.Slice, reflect.Array:
		idx, err := ResolveIndex(key)
		if err != nil {
			return fmt.Errorf("index: %w", err)
		}

		raw := idx

		if idx < 0 {
			idx += int64(v.Len())
		}

		if idx < 0 || idx >= int64(v.Len()) {
			return fmt.Errorf("%w: %d not in [0:%d]", ErrOutOfRange, raw, v.Len())
		}

		return SetTarget(v.Index(int(idx)), val)
	case reflect.Map:
		if v.IsNil() {
			return fmt.Errorf("cannot set key in nil map")
		}

		kv, err := ResolveKey(v, key)
		if err != nil {
			return fmt.Errorf("key: %w", err)
		}

		converted, err := Convert(val, v.Type().Elem())
		if err != nil {
			return err
		}

		v.SetMapIndex(kv, converted)

		return nil
	case reflect.Struct:
		target, err := ResolveField(v, key)
		if err != nil {
			return fmt.Errorf("key: %w", err)
		}

		return SetTarget(target, val)
	}

	return fmt.Errorf("cannot set on type %v", v.Kind())
}

// Unset resets the element of target addressed by key to its zero
// value.
//
// Only maps and struct fields can be unset. Map entries are removed
// with [reflect.Value.SetMapIndex]; struct fields are zeroed. For
// struct fields to be settable, target must be a pointer. Slices and
// arrays cannot be unset — use [Set] with an explicit zero value if
// you need to clear an element.
//
// Unsetting a key in a nil map is a no-op and returns nil.
func Unset(target, key any) error {
	v := IndirectValue(target)
	if !v.IsValid() {
		return ErrNilPointer
	}

	switch v.Kind() {
	case reflect.Map:
		if v.IsNil() {
			return nil
		}

		kv, err := ResolveKey(v, key)
		if err != nil {
			return fmt.Errorf("key: %w", err)
		}

		v.SetMapIndex(kv, reflect.Value{})

		return nil
	case reflect.Struct:
		target, err := ResolveField(v, key)
		if err != nil {
			return fmt.Errorf("key: %w", err)
		}

		return SetTarget(target, reflect.Zero(target.Type()))
	case reflect.Slice, reflect.Array:
		return fmt.Errorf("cannot unset elements from slice or array, use Set with zero value instead")
	}

	return fmt.Errorf("cannot unset on type %v", v.Kind())
}

// SetTarget assigns val to target, converting val to target's type
// when needed.
//
// SetTarget is the low-level primitive behind [Set] and [Unset]. It
// returns [ErrNotSettable] if target cannot be modified, and
// propagates any conversion error from [Convert]. An invalid val is
// treated as the zero value of target's type; see [Convert].
func SetTarget(target, value reflect.Value) error {
	if !target.CanSet() {
		return ErrNotSettable
	}

	converted, err := Convert(value, target.Type())
	if err != nil {
		return err
	}

	target.Set(converted)

	return nil
}

// Convert returns val converted to target type.
//
// An invalid val is treated as a zero value of the target type, which
// makes Convert convenient for filling optional fields. If val's type
// is already target, val is returned unchanged. Otherwise the standard
// Go conversion rules apply; types that are not convertible return an
// error rather than panicking.
func Convert(value reflect.Value, target reflect.Type) (reflect.Value, error) {
	if !value.IsValid() {
		return reflect.Zero(target), nil
	}

	if value.Type() == target {
		return value, nil
	}

	if !value.CanConvert(target) {
		return reflect.Value{}, fmt.Errorf("value type %v not convertible to %v", value.Type(), target)
	}

	return value.Convert(target), nil
}

// Compare returns an integer comparing value and target: negative when
// value < target, zero when equal, positive when value > target.
//
// Same-type values use their Compare(T) int method when available,
// including methods declared on *T. Numbers are compared numerically;
// everything else is compared by its fmt representation.
func Compare(value, target any) int {
	var (
		a = IndirectValue(value)
		b = IndirectValue(target)
	)

	switch {
	case !a.IsValid() && !b.IsValid():
		return 0
	case !a.IsValid():
		return -1
	case !b.IsValid():
		return 1
	}

	if a.Type() == b.Type() {
		if m, _ := compareCache.LoadOrCompute(a.Type(), methodCompute(a.Type(), "Compare", reflect.Int)); m != nil {
			if recv, arg, ok := methodArgs(a, b, m); ok {
				return int(m.Func.Call([]reflect.Value{recv, arg})[0].Int())
			}
		}
	}

	if a.Kind() == reflect.Bool && b.Kind() == reflect.Bool {
		switch {
		case a.Bool() == b.Bool():
			return 0
		case a.Bool():
			return 1
		default:
			return -1
		}
	}

	if IsNumber(a) && IsNumber(b) {
		return compareNumbers(a, b)
	}

	return cmp.Compare(strings.ToLower(fmt.Sprint(a.Interface())), strings.ToLower(fmt.Sprint(b.Interface())))
}

// Equal reports whether value and target represent equal values.
//
// Values of the same type are compared with their own Equal(T) bool
// method when available, including methods declared on *T; then with
// their Compare(T) int method (equal when it returns 0). All other
// cases fall back to [Compare], which uses [reflect.DeepEqual] and
// cross-type numeric conversion.
//
// Pointers and interfaces are unwrapped first.
func Equal(value, target any) bool {
	var (
		a = IndirectValue(value)
		b = IndirectValue(target)
	)

	if !a.IsValid() || !b.IsValid() {
		return a.IsValid() == b.IsValid()
	}

	var (
		at = a.Type()
		bt = b.Type()
	)

	if at == bt {
		if method, _ := equalCache.LoadOrCompute(at, methodCompute(at, "Equal", reflect.Bool)); method != nil {
			if recv, arg, ok := methodArgs(a, b, method); ok {
				return method.Func.Call([]reflect.Value{recv, arg})[0].Bool()
			}
		}

		if method, _ := compareCache.LoadOrCompute(at, methodCompute(at, "Compare", reflect.Int)); method != nil {
			if recv, arg, ok := methodArgs(a, b, method); ok {
				return method.Func.Call([]reflect.Value{recv, arg})[0].Int() == 0
			}
		}

		return reflect.DeepEqual(a.Interface(), b.Interface())
	}

	if !IsNumber(a) || !IsNumber(b) || (a.CanFloat() && math.IsNaN(a.Float())) || (b.CanFloat() && math.IsNaN(b.Float())) {
		return false
	}

	return compareNumbers(a, b) == 0
}

// Clone returns a deep copy of value.
//
// Maps, slices, arrays, pointers, interfaces and exported struct fields
// are cloned recursively; other values and unexported struct fields are
// copied as is. Nil values keep their type and nilness, and slice capacity
// is preserved. Cyclic references are preserved and point to the
// corresponding value in the clone.
func Clone[T any](value T) T {
	rv := reflect.ValueOf(value)

	switch rv.Kind() {
	case reflect.Map, reflect.Pointer, reflect.Slice, reflect.Array, reflect.Struct, reflect.Interface:
	default:
		return value
	}

	cloned := cloneValue(rv, make(map[cloneKey]reflect.Value))
	if !cloned.IsValid() {
		return value
	}

	result, ok := cloned.Interface().(T)
	if !ok {
		return value
	}

	return result
}

// Merge merges the entries of src into dst.
//
// src must be a map; non-map values are ignored. dst must be non-nil.
// When deep is false entries are copied as is, replacing existing
// entries. When deep is true nested maps are merged recursively, and
// missing nested maps are created as map[any]any; non-map values still
// replace existing entries. Existing nested map[any]any values in dst are
// updated in place, while maps in src are never modified.
func Merge(dst map[any]any, src any, deep bool) {
	sv, ok := MapValue(src)
	if !ok {
		return
	}

	mergeValue(dst, sv, deep)
}

func methodCompute(t reflect.Type, name string, result reflect.Kind) func() (*reflect.Method, error) {
	return func() (*reflect.Method, error) {
		if method, ok := methodLookup(t, name, result); ok {
			return &method, nil
		}

		if t.Kind() != reflect.Pointer {
			if method, ok := methodLookup(reflect.PointerTo(t), name, result); ok {
				return &method, nil
			}
		}

		return nil, nil
	}
}

func methodLookup(t reflect.Type, name string, result reflect.Kind) (reflect.Method, bool) {
	method, ok := t.MethodByName(name)
	if !ok {
		return reflect.Method{}, false
	}

	if method.Type.IsVariadic() || method.Type.NumIn() != 2 || method.Type.In(0) != t {
		return reflect.Method{}, false
	}

	if method.Type.NumOut() != 1 || method.Type.Out(0).Kind() != result {
		return reflect.Method{}, false
	}

	return method, true
}

func methodArgs(a, b reflect.Value, method *reflect.Method) (recv, arg reflect.Value, ok bool) {
	recv, ok = methodValue(a, method.Type.In(0))
	if !ok {
		return reflect.Value{}, reflect.Value{}, false
	}

	arg, ok = methodValue(b, method.Type.In(1))
	if !ok {
		return reflect.Value{}, reflect.Value{}, false
	}

	return recv, arg, true
}

func methodValue(v reflect.Value, want reflect.Type) (reflect.Value, bool) {
	if v.Type().AssignableTo(want) {
		return v, true
	}

	if want.Kind() == reflect.Pointer && want.Elem() == v.Type() {
		if v.CanAddr() {
			return v.Addr(), true
		}

		p := reflect.New(v.Type())

		p.Elem().Set(v)

		return p, true
	}

	return reflect.Value{}, false
}

func compareNumbers(a, b reflect.Value) int {
	switch {
	case a.CanInt() && b.CanInt():
		return cmp.Compare(a.Int(), b.Int())
	case a.CanUint() && b.CanUint():
		return cmp.Compare(a.Uint(), b.Uint())
	case a.CanFloat() && b.CanFloat():
		return cmp.Compare(a.Float(), b.Float())
	case IsNumber(a) && IsNumber(b):
		switch {
		case a.CanFloat() && math.IsNaN(a.Float()):
			return -1
		case b.CanFloat() && math.IsNaN(b.Float()):
			return 1
		default:
			return toBigFloat(a).Cmp(toBigFloat(b))
		}
	}

	return 0
}

func toBigFloat(v reflect.Value) *big.Float {
	f := new(big.Float).SetPrec(64)

	switch {
	case v.CanInt():
		return f.SetInt64(v.Int())
	case v.CanUint():
		return f.SetUint64(v.Uint())
	default:
		return f.SetFloat64(v.Float())
	}
}

func cloneValue(value reflect.Value, seen map[cloneKey]reflect.Value) reflect.Value {
	if !value.IsValid() {
		return value
	}

	switch value.Kind() {
	case reflect.Interface:
		if value.IsNil() {
			return value
		}

		return cloneValue(value.Elem(), seen)
	case reflect.Map:
		if value.IsNil() {
			return value
		}

		key := cloneKey{
			typ: value.Type(),
			ptr: value.Pointer(),
		}

		if out, ok := seen[key]; ok {
			return out
		}

		out := reflect.MakeMapWithSize(value.Type(), value.Len())

		seen[key] = out

		for iter := value.MapRange(); iter.Next(); {
			out.SetMapIndex(iter.Key(), cloneValue(iter.Value(), seen))
		}

		return out
	case reflect.Pointer:
		if value.IsNil() {
			return value
		}

		key := cloneKey{
			typ: value.Type(),
			ptr: value.Pointer(),
		}

		if out, ok := seen[key]; ok {
			return out
		}

		out := reflect.New(value.Type().Elem())

		seen[key] = out

		out.Elem().Set(cloneValue(value.Elem(), seen))

		return out
	case reflect.Slice:
		if value.IsNil() {
			return value
		}

		key := cloneKey{
			typ: value.Type(),
			ptr: value.Pointer(),
			len: value.Len(),
			cap: value.Cap(),
		}

		if out, ok := seen[key]; ok {
			return out
		}

		out := reflect.MakeSlice(value.Type(), value.Len(), value.Cap())

		seen[key] = out

		for i := range value.Len() {
			out.Index(i).Set(cloneValue(value.Index(i), seen))
		}

		return out
	case reflect.Array:
		out := reflect.New(value.Type()).Elem()

		for i := range value.Len() {
			out.Index(i).Set(cloneValue(value.Index(i), seen))
		}

		return out
	case reflect.Struct:
		out := reflect.New(value.Type()).Elem()
		out.Set(value)

		for i := range value.NumField() {
			if value.Type().Field(i).IsExported() {
				out.Field(i).Set(cloneValue(value.Field(i), seen))
			}
		}

		return out
	default:
		return value
	}
}

func mergeValue(dst map[any]any, src reflect.Value, deep bool) {
	for iter := src.MapRange(); iter.Next(); {
		var (
			key   = iter.Key().Interface()
			value = iter.Value().Interface()
		)

		if !deep {
			dst[key] = value

			continue
		}

		sv, ok := MapValue(value)
		if !ok {
			dst[key] = value

			continue
		}

		dv, ok := dst[key].(map[any]any)
		if !ok {
			dv = make(map[any]any, sv.Len())
		}

		mergeValue(dv, sv, true)

		dst[key] = dv
	}
}
