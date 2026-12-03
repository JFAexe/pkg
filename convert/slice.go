package convert

import (
	"fmt"
	"net/netip"
	"reflect"
	"slices"
	"strconv"
	"time"
	"uuid"

	"github.com/JFAexe/pkg/bytesize"
	"github.com/JFAexe/pkg/reflection"
)

// ToSlice converts value to a slice of type S with elements produced by
// fn.
//
// Behavior depends on the input:
//
//   - nil — empty slice;
//   - value whose dynamic type is exactly S — cloned; a nil S yields an
//     empty slice;
//   - invalid reflect.Value — empty slice;
//   - slice or array — elements are iterated in order; an element that
//     is already of the target element type is appended directly, any
//     other element is passed through fn;
//   - any other kind — single-element slice containing fn(value).
//
// ToSlice never returns an error. Use ToSliceDynamic when you need
// runtime type checking.
func ToSlice[T any, S []T](value any, fn ConvertFunc[T]) S {
	if value == nil {
		return make(S, 0)
	}

	if v, ok := value.(S); ok {
		if v == nil {
			return make(S, 0)
		}

		return slices.Clone(v)
	}

	rv := reflection.IndirectValue(value)
	if !rv.IsValid() {
		return make(S, 0)
	}

	switch rv.Kind() {
	case reflect.Slice, reflect.Array:
		var (
			out = make(S, 0, rv.Len())
			typ = reflect.TypeFor[T]()
		)

		for i := range rv.Len() {
			e := rv.Index(i)

			if e.Type() == typ {
				out = append(out, e.Interface().(T))
			} else {
				out = append(out, fn(e.Interface()))
			}
		}

		return out
	}

	return S{fn(value)}
}

// ToSliceDynamic converts value to a slice whose element type is given
// at runtime.
//
// Behavior depends on the input:
//
//   - nil — empty slice;
//   - invalid reflect.Value — empty slice;
//   - slice assignable to []vt — copied directly, without calling vf;
//     a nil slice yields an empty slice;
//   - slice or array — elements are iterated; an element already of
//     type vt is appended directly, any other element is passed through
//     vf;
//   - any other kind — single-element slice containing vf(value).
//
// A nil result from vf is replaced with the zero value of vt. A non-nil
// result whose type is not assignable to vt returns an error.
func ToSliceDynamic(value any, vf func(any) any, vt reflect.Type) (any, error) {
	empty := reflect.MakeSlice(reflect.SliceOf(vt), 0, 0)

	if value == nil {
		return empty.Interface(), nil
	}

	rv := reflection.IndirectValue(value)
	if !rv.IsValid() {
		return empty.Interface(), nil
	}

	if rv.Kind() == reflect.Slice && rv.Type().AssignableTo(reflect.SliceOf(vt)) {
		if rv.IsNil() {
			return empty.Interface(), nil
		}

		out := reflect.MakeSlice(reflect.SliceOf(vt), rv.Len(), rv.Len())

		reflect.Copy(out, rv)

		return out.Interface(), nil
	}

	var (
		out = empty
		set = func(e reflect.Value) error {
			if !e.IsValid() {
				e = reflect.Zero(vt)
			}
			if !e.Type().AssignableTo(vt) {
				return fmt.Errorf("type mismatch: got %s, want %s", e.Type(), vt)
			}
			out = reflect.Append(out, e)

			return nil
		}
	)

	switch rv.Kind() {
	case reflect.Slice, reflect.Array:
		for i := range rv.Len() {
			e := rv.Index(i)

			if e.Type() == vt {
				if err := set(e); err != nil {
					return nil, err
				}
			} else {
				if err := set(reflect.ValueOf(vf(e.Interface()))); err != nil {
					return nil, err
				}
			}
		}
	default:
		if err := set(reflect.ValueOf(vf(value))); err != nil {
			return nil, err
		}
	}

	return out.Interface(), nil
}

// ToAnySlice converts value to slice of any.
//
// See  [ToSlice] and [ToAny].
func ToAnySlice(value any) []any {
	return ToSlice(value, ToAny)
}

// ToBoolSlice converts value to slice of [bool].
//
// See [ToSlice] and [ToBool].
func ToBoolSlice(value any) []bool {
	return ToSlice(value, ToBool)
}

// ToStringSlice converts value to slice of [string].
//
// See [ToSlice] and [ToString].
func ToStringSlice(value any) []string {
	return ToSlice(value, ToString)
}

// ToIntSlice converts value to slice of int.
//
// See [ToSlice] and [ToInt].
func ToIntSlice(value any) []int {
	return ToSlice(value, ToInt)
}

// ToInt8Slice converts value to slice of [int8].
//
// See [ToSlice] and [ToInt8].
func ToInt8Slice(value any) []int8 {
	return ToSlice(value, ToInt8)
}

// ToInt16Slice converts value to slice of int16.
//
// See [ToSlice] and [ToInt16].
func ToInt16Slice(value any) []int16 {
	return ToSlice(value, ToInt16)
}

// ToInt32Slice converts value to slice of int32.
//
// See [ToSlice] and [ToInt32].
func ToInt32Slice(value any) []int32 {
	return ToSlice(value, ToInt32)
}

// ToInt64Slice converts value to slice of int64.
//
// See [ToSlice] and [ToInt64].
func ToInt64Slice(value any) []int64 {
	return ToSlice(value, ToInt64)
}

// ToUintSlice converts value to slice of uint.
//
// See [ToSlice] and [ToUint].
func ToUintSlice(value any) []uint {
	return ToSlice(value, ToUint)
}

// ToUint8Slice converts value to slice of uint8.
//
// See [ToSlice] and [ToUint8].
func ToUint8Slice(value any) []uint8 {
	return ToSlice(value, ToUint8)
}

// ToUint16Slice converts value to slice of uint16.
//
// See [ToSlice] and [ToUint16].
func ToUint16Slice(value any) []uint16 {
	return ToSlice(value, ToUint16)
}

// ToUint32Slice converts value to slice of uint32.
//
// See [ToSlice] and [ToUint32].
func ToUint32Slice(value any) []uint32 {
	return ToSlice(value, ToUint32)
}

// ToUint64Slice converts value to slice of uint64.
//
// See [ToSlice] and [ToUint64].
func ToUint64Slice(value any) []uint64 {
	return ToSlice(value, ToUint64)
}

// ToFloat32Slice converts value to slice of float32.
//
// See [ToSlice] and [ToFloat32].
func ToFloat32Slice(value any) []float32 {
	return ToSlice(value, ToFloat32)
}

// ToFloat64Slice converts value to slice of float64.
//
// See [ToSlice] and [ToFloat64].
func ToFloat64Slice(value any) []float64 {
	return ToSlice(value, ToFloat64)
}

// ToDurationSlice converts value to slice of [time.Duration].
//
// See [ToSlice] and [ToDuration].
func ToDurationSlice(value any) []time.Duration {
	return ToSlice(value, ToDuration)
}

// ToTimeSlice converts value to slice of [time.Time].
//
// See [ToSlice] and [ToTime].
func ToTimeSlice(value any) []time.Time {
	return ToSlice(value, ToTime)
}

// ToUUIDSlice converts value to slice of [uuid.UUID].
//
// See [ToSlice] and [ToUUID].
func ToUUIDSlice(value any) []uuid.UUID {
	return ToSlice(value, ToUUID)
}

// ToIPSlice converts value to slice of [netip.Addr].
//
// See [ToSlice] and [ToIP].
func ToIPSlice(value any) []netip.Addr {
	return ToSlice(value, ToIP)
}

// ToBytesizeSlice converts value to slice of [bytesize.Bytesize].
//
// See [ToSlice] and [ToBytesize].
func ToBytesizeSlice(value any) []bytesize.Bytesize {
	return ToSlice(value, ToBytesize)
}

// ToByteSlice converts value to slice of [byte].
//
// Behavior depends on the input:
//
//   - nil — empty slice;
//   - []byte — cloned;
//   - [string] — []byte(v);
//   - []rune — []byte(string(v));
//   - [uuid.UUID] — its 16 raw bytes;
//   - [netip.Addr] — cloned;
//   - numbers, bool — their textual form;
//   - anything else — []byte(ToString(value)).
//
// Note: ToByteSlice(123) is []byte("123"), while ToRuneSlice(123) is
// []rune{123}. Numbers are stringified here, not treated as code points.
func ToByteSlice(value any) []byte {
	switch v := value.(type) {
	case nil:
		return make([]byte, 0)
	case []byte:
		return slices.Clone(v)
	case string:
		return []byte(v)
	case []rune:
		return []byte(string(v))
	case int:
		return []byte(strconv.FormatInt(int64(v), 10))
	case int8:
		return []byte(strconv.FormatInt(int64(v), 10))
	case int16:
		return []byte(strconv.FormatInt(int64(v), 10))
	case int32:
		return []byte(strconv.FormatInt(int64(v), 10))
	case int64:
		return []byte(strconv.FormatInt(v, 10))
	case uint:
		return []byte(strconv.FormatUint(uint64(v), 10))
	case uint8:
		return []byte(strconv.FormatUint(uint64(v), 10))
	case uint16:
		return []byte(strconv.FormatUint(uint64(v), 10))
	case uint32:
		return []byte(strconv.FormatUint(uint64(v), 10))
	case uint64:
		return []byte(strconv.FormatUint(v, 10))
	case float32:
		return []byte(strconv.FormatFloat(float64(v), 'f', -1, 32))
	case float64:
		return []byte(strconv.FormatFloat(v, 'f', -1, 64))
	case bool:
		return []byte(strconv.FormatBool(v))
	case uuid.UUID:
		return v[:]
	case netip.Addr:
		return v.AsSlice()
	}

	return []byte(ToString(value))
}

// ToRuneSlice converts value to slice of rune.
//
// Behavior depends on the input:
//
//   - nil — empty slice;
//   - []rune — cloned;
//   - string — []rune(v);
//   - []byte — []rune(string(v));
//   - int, uint, float — single-rune slice via Safe*ToRune;
//   - invalid reflect.Value — empty slice;
//   - slice or array — elements are converted individually: numbers via
//     Safe*ToRune, strings via their first decoded rune, anything else
//     via ToRune;
//   - anything else — []rune(ToString(value)).
func ToRuneSlice(value any) []rune {
	switch v := value.(type) {
	case nil:
		return make([]rune, 0)
	case []rune:
		return slices.Clone(v)
	case string:
		return []rune(v)
	case []byte:
		return []rune(string(v))
	case int:
		return []rune{SafeIntToRune(v)}
	case int8:
		return []rune{SafeIntToRune(v)}
	case int16:
		return []rune{SafeIntToRune(v)}
	case int32:
		return []rune{SafeIntToRune(v)}
	case int64:
		return []rune{SafeIntToRune(v)}
	case uint:
		return []rune{SafeUintToRune(v)}
	case uint8:
		return []rune{SafeUintToRune(v)}
	case uint16:
		return []rune{SafeUintToRune(v)}
	case uint32:
		return []rune{SafeUintToRune(v)}
	case uint64:
		return []rune{SafeUintToRune(v)}
	case float32:
		return []rune{SafeFloatToRune(v)}
	case float64:
		return []rune{SafeFloatToRune(v)}
	}

	rv := reflection.IndirectValue(value)
	if !rv.IsValid() {
		return make([]rune, 0)
	}

	switch rv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return []rune{SafeIntToRune(rv.Int())}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return []rune{SafeUintToRune(rv.Uint())}
	case reflect.Float32, reflect.Float64:
		return []rune{SafeFloatToRune(rv.Float())}
	case reflect.Slice, reflect.Array:
		out := make([]rune, 0, rv.Len())

		for i := range rv.Len() {
			e := reflect.Indirect(rv.Index(i))

			if !e.IsValid() {
				continue
			}

			switch e.Kind() {
			case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
				out = append(out, SafeIntToRune(e.Int()))
			case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
				out = append(out, SafeUintToRune(e.Uint()))
			case reflect.Float32, reflect.Float64:
				out = append(out, SafeFloatToRune(e.Float()))
			case reflect.String:
				out = append(out, runeFromString(e.String()))
			default:
				out = append(out, ToRune(e.Interface()))
			}
		}

		return out
	}

	return []rune(ToString(value))
}
