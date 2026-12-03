package convert

import (
	"fmt"
	"net/netip"
	"reflect"
	"time"
	"uuid"

	"github.com/JFAexe/pkg/bytesize"
	"github.com/JFAexe/pkg/reflection"
)

// ToMap converts value to a map of type M with keys produced by kf and
// values by vf.
//
// Behavior depends on the input:
//
//   - nil — empty map;
//   - invalid reflect.Value — empty map;
//   - map — keys and values are passed through kf/vf unchanged;
//   - slice, array — the index is passed to kf, the element to vf;
//   - struct — the field name (as reported by [reflection.Fields]) is
//     passed to kf, the field value to vf;
//   - any other kind — single entry with key kf(0) and value vf(value).
//
// ToMap never returns an error: kf and vf are expected to be total and
// to produce values of the requested types. Use ToMapDynamic if you
// need type-checked conversion with errors.
func ToMap[K comparable, V any, M map[K]V](value any, kf ConvertKeyFunc[K], vf ConvertFunc[V]) M {
	if value == nil {
		return make(M)
	}

	rv := reflection.IndirectValue(value)
	if !rv.IsValid() {
		return make(M)
	}

	switch rv.Kind() {
	case reflect.Map:
		out := make(M, rv.Len())

		for iter := rv.MapRange(); iter.Next(); {
			out[kf(iter.Key().Interface())] = vf(iter.Value().Interface())
		}

		return out
	case reflect.Slice, reflect.Array:
		out := make(M, rv.Len())

		for i := range rv.Len() {
			out[kf(i)] = vf(rv.Index(i).Interface())
		}

		return out
	case reflect.Struct:
		out := make(M, rv.NumField())

		for name, field := range reflection.Fields(rv) {
			out[kf(name)] = vf(field.Interface())
		}

		return out
	}

	return M{kf(0): vf(value)}
}

// ToMapDynamic converts value to a map whose key and value types are
// given at runtime.
//
// Behavior mirrors ToMap, but kf and vf return any and their results are
// checked against kt and vt. Specifically:
//
//   - a key type that is not comparable returns an error;
//   - a nil result from kf or vf is replaced with the zero value of the
//     target type;
//   - a non-nil result whose type is not assignable to kt/vt returns an
//     error.
func ToMapDynamic(value any, kf, vf func(any) any, kt, vt reflect.Type) (any, error) {
	if !kt.Comparable() {
		return nil, fmt.Errorf("key type %s not comparable", kt)
	}

	rv := reflection.IndirectValue(value)
	if !rv.IsValid() {
		return reflect.MakeMap(reflect.MapOf(kt, vt)).Interface(), nil
	}

	var (
		out = reflect.MakeMap(reflect.MapOf(kt, vt))
		set = func(k any, v any) error {
			kv := reflect.ValueOf(kf(k))
			if !kv.IsValid() {
				kv = reflect.Zero(kt)
			}

			vv := reflect.ValueOf(vf(v))
			if !vv.IsValid() {
				vv = reflect.Zero(vt)
			}

			if !kv.Type().AssignableTo(kt) || !vv.Type().AssignableTo(vt) {
				return fmt.Errorf("type mismatch: got %s/%s, want %s/%s", kv.Type(), vv.Type(), kt, vt)
			}

			if !kv.Comparable() {
				return fmt.Errorf("converted map key of type %s is not comparable", kv.Type())
			}

			out.SetMapIndex(kv, vv)

			return nil
		}
	)

	switch rv.Kind() {
	case reflect.Map:
		for it := rv.MapRange(); it.Next(); {
			if err := set(it.Key().Interface(), it.Value().Interface()); err != nil {
				return nil, err
			}
		}
	case reflect.Slice, reflect.Array:
		for i := range rv.Len() {
			if err := set(i, rv.Index(i).Interface()); err != nil {
				return nil, err
			}
		}
	case reflect.Struct:
		for name, field := range reflection.Fields(rv) {
			if err := set(name, field.Interface()); err != nil {
				return nil, err
			}
		}
	default:
		if err := set(0, value); err != nil {
			return nil, err
		}
	}

	return out.Interface(), nil
}

// ToAnyMap converts value to map with any key and any value.
//
// See [ToMap] and [ToAny].
func ToAnyMap(value any) map[any]any {
	return ToMap(value, ToAny, ToAny)
}

// ToBoolMap converts value to map with any key and [bool] value.
//
// See [ToMap], [ToAny] and [ToBool].
func ToBoolMap(value any) map[any]bool {
	return ToMap(value, ToAny, ToBool)
}

// ToStringMap converts value to map with any key and [string] value.
//
// See [ToMap], [ToAny] and [ToString].
func ToStringMap(value any) map[any]string {
	return ToMap(value, ToAny, ToString)
}

// ToIntMap converts value to map with any key and int value.
//
// See [ToMap], [ToAny] and [ToInt].
func ToIntMap(value any) map[any]int {
	return ToMap(value, ToAny, ToInt)
}

// ToInt8Map converts value to map with any key and [int8] value.
//
// See [ToMap], [ToAny] and [ToInt8].
func ToInt8Map(value any) map[any]int8 {
	return ToMap(value, ToAny, ToInt8)
}

// ToInt16Map converts value to map with any key and int16 value.
//
// See [ToMap], [ToAny] and [ToInt16].
func ToInt16Map(value any) map[any]int16 {
	return ToMap(value, ToAny, ToInt16)
}

// ToInt32Map converts value to map with any key and int32 value.
//
// See [ToMap], [ToAny] and [ToInt32].
func ToInt32Map(value any) map[any]int32 {
	return ToMap(value, ToAny, ToInt32)
}

// ToInt64Map converts value to map with any key and int64 value.
//
// See [ToMap], [ToAny] and [ToInt64].
func ToInt64Map(value any) map[any]int64 {
	return ToMap(value, ToAny, ToInt64)
}

// ToUintMap converts value to map with any key and uint value.
//
// See [ToMap], [ToAny] and [ToUint].
func ToUintMap(value any) map[any]uint {
	return ToMap(value, ToAny, ToUint)
}

// ToUint8Map converts value to map with any key and uint8 value.
//
// See [ToMap], [ToAny] and [ToUint8].
func ToUint8Map(value any) map[any]uint8 {
	return ToMap(value, ToAny, ToUint8)
}

// ToUint16Map converts value to map with any key and uint16 value.
//
// See [ToMap], [ToAny] and [ToUint16].
func ToUint16Map(value any) map[any]uint16 {
	return ToMap(value, ToAny, ToUint16)
}

// ToUint32Map converts value to map with any key and uint32 value.
//
// See [ToMap], [ToAny] and [ToUint32].
func ToUint32Map(value any) map[any]uint32 {
	return ToMap(value, ToAny, ToUint32)
}

// ToUint64Map converts value to map with any key and uint64 value.
//
// See [ToMap], [ToAny] and [ToUint64].
func ToUint64Map(value any) map[any]uint64 {
	return ToMap(value, ToAny, ToUint64)
}

// ToFloat32Map converts value to map with any key and float32 value.
//
// See [ToMap], [ToAny] and [ToFloat32].
func ToFloat32Map(value any) map[any]float32 {
	return ToMap(value, ToAny, ToFloat32)
}

// ToFloat64Map converts value to map with any key and float64 value.
//
// See [ToMap], [ToAny] and [ToFloat64].
func ToFloat64Map(value any) map[any]float64 {
	return ToMap(value, ToAny, ToFloat64)
}

// ToDurationMap converts value to map with any key and [time.Duration] value.
//
// See [ToMap], [ToAny] and [ToDuration].
func ToDurationMap(value any) map[any]time.Duration {
	return ToMap(value, ToAny, ToDuration)
}

// ToTimeMap converts value to map with any key and [time.Time] value.
//
// See [ToMap], [ToAny] and [ToTime].
func ToTimeMap(value any) map[any]time.Time {
	return ToMap(value, ToAny, ToTime)
}

// ToUUIDMap converts value to map with any key and [uuid.UUID] value.
//
// See [ToMap], [ToAny] and [ToUUID].
func ToUUIDMap(value any) map[any]uuid.UUID {
	return ToMap(value, ToAny, ToUUID)
}

// ToIPMap converts value to map with any key and [netip.Addr] value.
//
// See [ToMap], [ToAny] and [ToIP].
func ToIPMap(value any) map[any]netip.Addr {
	return ToMap(value, ToAny, ToIP)
}

// ToBytesizeMap converts value to map with any key and [bytesize.Bytesize] value.
//
// See [ToMap], [ToAny] and [ToBytesize].
func ToBytesizeMap(value any) map[any]bytesize.Bytesize {
	return ToMap(value, ToAny, ToBytesize)
}

// ToByteMap converts value to map with any key and [byte] value.
//
// See [ToMap], [ToAny] and [ToByte].
func ToByteMap(value any) map[any]byte {
	return ToMap(value, ToAny, ToByte)
}

// ToRuneMap converts value to map with any key and rune value.
//
// See [ToMap], [ToAny] and [ToRune].
func ToRuneMap(value any) map[any]rune {
	return ToMap(value, ToAny, ToRune)
}
