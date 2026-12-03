package reflection

import "reflect"

// IndirectValue unwraps pointers and interfaces until it reaches a
// concrete value or an invalid reflect.Value.
//
// value may be a plain Go value or a reflect.Value; the latter is
// used as-is. Nil pointers and nil interfaces resolve to an invalid
// reflect.Value. The zero reflect.Value from a previous IndirectValue
// call is safe to pass in: it returns itself.
func IndirectValue(value any) reflect.Value {
	v, ok := value.(reflect.Value)
	if !ok {
		v = reflect.ValueOf(value)
	}

	for {
		switch v.Kind() {
		case reflect.Pointer, reflect.Interface:
			if v.IsNil() {
				return reflect.Value{}
			}

			v = v.Elem()
		default:
			return v
		}
	}
}

// Zero returns the zero value of value's type as an any.
//
// A nil input returns nil, since there is no type to construct a zero
// value from. Pointers and interfaces are not unwrapped: Zero(&x)
// returns a nil *T of the same type as &x. A non-nil interface holding
// a nil pointer yields the zero value of the concrete pointer type.
func Zero(value any) any {
	if value == nil {
		return nil
	}

	return reflect.Zero(reflect.TypeOf(value)).Interface()
}

// IsZero reports whether value is zero for its type.
//
// Pointers and interfaces are unwrapped first; nil and invalid values
// are considered zero. Unlike [IsEmpty], a non-nil empty slice or map
// is not zero, since it has a non-zero header.
func IsZero(value any) bool {
	v := IndirectValue(value)

	return !v.IsValid() || v.IsZero()
}

// IsEmpty reports whether value is empty.
//
// Empty is a broader notion than zero: slices, arrays and maps are
// empty when their length is zero, and every other kind falls back to
// [IsZero]. A nil or invalid value is considered empty.
func IsEmpty(value any) bool {
	v := IndirectValue(value)
	if !v.IsValid() {
		return true
	}

	switch v.Kind() {
	case reflect.Slice, reflect.Array, reflect.Map:
		return v.Len() == 0
	}

	return v.IsZero()
}

// IsBool reports whether value is a bool.
func IsBool(v any) bool {
	_, ok := BoolValue(v)

	return ok
}

// IsString reports whether value is a string.
func IsString(v any) bool {
	_, ok := StringValue(v)

	return ok
}

// IsInt reports whether value is a signed integer kind.
func IsInt(v any) bool {
	_, ok := IntValue(v)

	return ok
}

// IsUint reports whether value is an unsigned integer kind.
func IsUint(v any) bool {
	_, ok := UintValue(v)

	return ok
}

// IsFloat reports whether value is a floating-point kind.
func IsFloat(v any) bool {
	_, ok := FloatValue(v)

	return ok
}

// IsNumber reports whether value is a signed integer, unsigned
// integer or floating-point kind.
//
// Complex kinds are not considered numbers.
func IsNumber(v any) bool {
	_, ok := NumberValue(v)

	return ok
}

// IsSlice reports whether value is a slice or array.
func IsSlice(v any) bool {
	_, ok := SliceValue(v)

	return ok
}

// IsMap reports whether value is a map.
func IsMap(v any) bool {
	_, ok := MapValue(v)

	return ok
}

// IsStruct reports whether value is a struct.
func IsStruct(v any) bool {
	_, ok := StructValue(v)

	return ok
}

// IsFunc reports whether value is a func.
func IsFunc(v any) bool {
	_, ok := FuncValue(v)

	return ok
}

// BoolValue returns value as a reflect.Value of kind Bool.
//
// The second return is false if value is not a bool after unwrapping.
func BoolValue(v any) (reflect.Value, bool) {
	if rv := IndirectValue(v); rv.IsValid() && rv.Kind() == reflect.Bool {
		return rv, true
	}

	return reflect.Value{}, false
}

// StringValue returns value as a reflect.Value of kind String.
//
// The second return is false if value is not a string after unwrapping.
func StringValue(v any) (reflect.Value, bool) {
	if rv := IndirectValue(v); rv.IsValid() && rv.Kind() == reflect.String {
		return rv, true
	}

	return reflect.Value{}, false
}

// IntValue returns value as a reflect.Value of signed integer kind.
//
// The second return is false if value is not a signed integer after
// unwrapping.
func IntValue(v any) (reflect.Value, bool) {
	if rv := IndirectValue(v); rv.IsValid() && rv.CanInt() {
		return rv, true
	}

	return reflect.Value{}, false
}

// UintValue returns value as a reflect.Value of unsigned integer kind.
//
// The second return is false if value is not an unsigned integer after
// unwrapping.
func UintValue(v any) (reflect.Value, bool) {
	if rv := IndirectValue(v); rv.IsValid() && rv.CanUint() {
		return rv, true
	}

	return reflect.Value{}, false
}

// FloatValue returns value as a reflect.Value of floating-point kind.
//
// The second return is false if value is not a float after unwrapping.
func FloatValue(v any) (reflect.Value, bool) {
	if rv := IndirectValue(v); rv.IsValid() && rv.CanFloat() {
		return rv, true
	}

	return reflect.Value{}, false
}

// NumberValue returns value as a reflect.Value of any numeric kind.
//
// The second return is false if value is not numeric after unwrapping.
func NumberValue(v any) (reflect.Value, bool) {
	if rv := IndirectValue(v); rv.IsValid() && (rv.CanInt() || rv.CanUint() || rv.CanFloat()) {
		return rv, true
	}

	return reflect.Value{}, false
}

// SliceValue returns value as a reflect.Value of slice or array kind.
//
// The second return is false if value is neither after unwrapping.
func SliceValue(v any) (reflect.Value, bool) {
	if rv := IndirectValue(v); rv.IsValid() && (rv.Kind() == reflect.Slice || rv.Kind() == reflect.Array) {
		return rv, true
	}

	return reflect.Value{}, false
}

// MapValue returns value as a reflect.Value of map kind.
//
// The second return is false if value is not a map after unwrapping.
func MapValue(v any) (reflect.Value, bool) {
	if rv := IndirectValue(v); rv.IsValid() && rv.Kind() == reflect.Map {
		return rv, true
	}

	return reflect.Value{}, false
}

// StructValue returns value as a reflect.Value of struct kind.
//
// The second return is false if value is not a struct after unwrapping.
func StructValue(v any) (reflect.Value, bool) {
	if rv := IndirectValue(v); rv.IsValid() && rv.Kind() == reflect.Struct {
		return rv, true
	}

	return reflect.Value{}, false
}

// FuncValue returns value as a reflect.Value of func kind.
//
// The second return is false if value is not a func after unwrapping.
func FuncValue(v any) (reflect.Value, bool) {
	if rv := IndirectValue(v); rv.IsValid() && rv.Kind() == reflect.Func {
		return rv, true
	}

	return reflect.Value{}, false
}
