// Package convert provides loose, non-panicking type conversion between
// Go values.
package convert

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"net/netip"
	"reflect"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
	"uuid"

	"github.com/JFAexe/pkg/bytesize"
	"github.com/JFAexe/pkg/reflection"
)

var TimeLayouts = []string{
	time.DateTime,
	time.RFC3339,
	time.RFC3339Nano,
	time.RFC1123,
	time.RFC1123Z,
	time.ANSIC,
	time.UnixDate,
	time.RubyDate,
	time.DateOnly,
	time.TimeOnly,
}

type (
	ConvertFunc[T any]           func(any) T // ConvertFunc is a converter from an arbitrary value to T.
	ConvertKeyFunc[K comparable] func(any) K // ConvertKeyFunc is a converter from an arbitrary value to a map key K.
)

// ToAny returns v unchanged.
func ToAny(v any) any {
	return v
}

// ToBool converts value to bool.
//
// False:
//
//   - nil;
//   - false;
//   - zero numbers, NaN;
//   - zero-length slices and maps;
//   - zero [time.Time];
//   - [uuid.Nil];
//   - invalid or unspecified [netip.Addr].
//
// True:
//
//   - true;
//   - non-zero numbers, including ±Inf;
//   - non-zero [time.Duration].
//
// Strings are first tried with strconv.ParseBool ("1", "t", "true", ...);
// any other non-empty string yields true. []byte and []rune are parsed
// the same way as strings. [json.Number] stringifies to its literal form
// and is then parsed as a string. error and [fmt.Stringer] are converted
// via their string form and then parsed the same way.
//
// Inputs not covered above are stringified with ToString and then
// parsed as a string; only values that stringify to "" yield false.
func ToBool(value any) bool {
	if value == nil {
		return false
	}

	switch v := value.(type) {
	case bool:
		return v
	case int:
		return v != 0
	case int8:
		return v != 0
	case int16:
		return v != 0
	case int32:
		return v != 0
	case int64:
		return v != 0
	case uint:
		return v != 0
	case uint8:
		return v != 0
	case uint16:
		return v != 0
	case uint32:
		return v != 0
	case uint64:
		return v != 0
	case float32:
		return v == v && v != 0
	case float64:
		return v == v && v != 0
	case string:
		return boolFromString(v)
	case []byte:
		return boolFromString(string(v))
	case []rune:
		return boolFromString(string(v))
	case time.Duration:
		return v != 0
	case time.Time:
		return !v.UTC().IsZero()
	case uuid.UUID:
		return v != uuid.Nil()
	case netip.Addr:
		return v.IsValid() && !v.IsUnspecified()
	case bytesize.Bytesize:
		return v != 0
	case error:
		return boolFromString(safeError(v))
	case fmt.Stringer:
		return boolFromString(safeStringer(v))
	}

	rv := reflection.IndirectValue(value)
	if !rv.IsValid() {
		return false
	}

	switch rv.Kind() {
	case reflect.Bool:
		return rv.Bool()
	case reflect.String:
		return boolFromString(rv.String())
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return rv.Int() != 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return rv.Uint() != 0
	case reflect.Float32, reflect.Float64:
		f := rv.Float()

		return f == f && f != 0
	case reflect.Slice, reflect.Map:
		return rv.Len() != 0
	}

	return boolFromString(ToString(value))
}

// ToString converts value to a string.
//
// Formatting per kind:
//
//   - integers — base 10;
//   - floats — shortest round-trippable digits in fixed
//     (non-exponential) notation ([strconv.FormatFloat] with precision
//     -1); note that large and small magnitudes are never written in
//     exponent form (e.g. 1e21 becomes a long digit string);
//   - bool — [strconv.FormatBool];
//   - [time.Time] — UTC, RFC 3339;
//   - []byte, []rune — converted to string as-is;
//   - slice or array whose type is convertible to string — converted
//     directly;
//   - error, [fmt.Stringer] — their own String()/Error();
//   - anything else — [fmt.Sprint].
//
// A nil input returns "".
func ToString(value any) string {
	if value == nil {
		return ""
	}

	switch v := value.(type) {
	case string:
		return v
	case []byte:
		return string(v)
	case []rune:
		return string(v)
	case int:
		return strconv.FormatInt(int64(v), 10)
	case int8:
		return strconv.FormatInt(int64(v), 10)
	case int16:
		return strconv.FormatInt(int64(v), 10)
	case int32:
		return strconv.FormatInt(int64(v), 10)
	case int64:
		return strconv.FormatInt(v, 10)
	case uint:
		return strconv.FormatUint(uint64(v), 10)
	case uint8:
		return strconv.FormatUint(uint64(v), 10)
	case uint16:
		return strconv.FormatUint(uint64(v), 10)
	case uint32:
		return strconv.FormatUint(uint64(v), 10)
	case uint64:
		return strconv.FormatUint(v, 10)
	case float32:
		return strconv.FormatFloat(float64(v), 'f', -1, 32)
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(v)
	case netip.Addr:
		if v.IsValid() {
			return v.String()
		}

		return ""
	case netip.Prefix:
		if v.IsValid() {
			return v.String()
		}

		return ""
	case time.Time:
		return v.UTC().Format(time.RFC3339)
	case error:
		return v.Error()
	case fmt.Stringer:
		return safeStringer(v)
	}

	rv := reflection.IndirectValue(value)
	if !rv.IsValid() {
		return ""
	}

	switch rv.Kind() {
	case reflect.String:
		return rv.String()
	case reflect.Bool:
		return strconv.FormatBool(rv.Bool())
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(rv.Int(), 10)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return strconv.FormatUint(rv.Uint(), 10)
	case reflect.Float32:
		return strconv.FormatFloat(rv.Float(), 'f', -1, 32)
	case reflect.Float64:
		return strconv.FormatFloat(rv.Float(), 'f', -1, 64)
	case reflect.Slice, reflect.Array:
		if rv.Type().ConvertibleTo(reflect.TypeFor[string]()) {
			return rv.Convert(reflect.TypeFor[string]()).String()
		}
	}

	return fmt.Sprint(value)
}

// ToByte converts value to a single byte.
//
// Input handling:
//
//   - numbers — clamped to the range [0, [math.MaxUint8]] via the
//     Safe*ToUint8 helpers;
//   - string, []byte — the first byte;
//   - []rune — its first element, saturated to [0, [math.MaxUint8]];
//   - nil, empty string or empty slice — 0;
//   - error, [fmt.Stringer] — via their string form, then as above.
//
// Unsupported inputs fall back to conversion via string.
func ToByte(value any) byte {
	if value == nil {
		return 0
	}

	switch v := value.(type) {
	case int:
		return SafeIntToUint8(v)
	case int8:
		return SafeIntToUint8(v)
	case int16:
		return SafeIntToUint8(v)
	case int32:
		return SafeIntToUint8(v)
	case int64:
		return SafeIntToUint8(v)
	case uint:
		return SafeUint8(v)
	case uint8:
		return v
	case uint16:
		return SafeUint8(v)
	case uint32:
		return SafeUint8(v)
	case uint64:
		return SafeUint8(v)
	case float32:
		return SafeFloatToUint8(v)
	case float64:
		return SafeFloatToUint8(v)
	case string:
		if len(v) > 0 {
			return v[0]
		}

		return 0
	case []byte:
		if len(v) > 0 {
			return v[0]
		}

		return 0
	case []rune:
		if len(v) > 0 {
			return SafeIntToUint8(int64(v[0]))
		}

		return 0
	case error:
		return ToByte(safeError(v))
	case fmt.Stringer:
		return ToByte(safeStringer(v))
	}

	rv := reflection.IndirectValue(value)
	if !rv.IsValid() {
		return 0
	}

	switch rv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return SafeIntToUint8(rv.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return SafeUint8(rv.Uint())
	case reflect.Float32, reflect.Float64:
		return SafeFloatToUint8(rv.Float())
	case reflect.String:
		if s := rv.String(); len(s) > 0 {
			return s[0]
		}
	}

	return ToByte(ToString(value))
}

// ToRune converts value to a single rune.
//
// Input handling:
//
//   - numbers — clamped to the Unicode range [0, [unicode.MaxRune]] via
//     the Safe*ToRune helpers;
//   - string, []byte — the first decoded UTF-8 rune;
//   - []rune — its first element;
//   - nil, empty string or empty slice — 0;
//   - error, [fmt.Stringer] — via their string form, then as above.
//
// Unsupported inputs fall back to conversion via string.
func ToRune(value any) rune {
	if value == nil {
		return 0
	}

	switch v := value.(type) {
	case int:
		return SafeIntToRune(v)
	case int8:
		return SafeIntToRune(v)
	case int16:
		return SafeIntToRune(v)
	case int32:
		return SafeIntToRune(v)
	case int64:
		return SafeIntToRune(v)
	case uint:
		return SafeUintToRune(v)
	case uint8:
		return SafeUintToRune(v)
	case uint16:
		return SafeUintToRune(v)
	case uint32:
		return SafeUintToRune(v)
	case uint64:
		return SafeUintToRune(v)
	case float32:
		return SafeFloatToRune(v)
	case float64:
		return SafeFloatToRune(v)
	case string:
		return runeFromString(v)
	case []byte:
		if len(v) > 0 {
			r, _ := utf8.DecodeRune(v)

			return r
		}

		return 0
	case []rune:
		if len(v) > 0 {
			return v[0]
		}

		return 0
	case error:
		return ToRune(safeError(v))
	case fmt.Stringer:
		return ToRune(safeStringer(v))
	}

	rv := reflection.IndirectValue(value)
	if !rv.IsValid() {
		return 0
	}

	switch rv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return SafeIntToRune(rv.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return SafeUintToRune(rv.Uint())
	case reflect.Float32, reflect.Float64:
		return SafeFloatToRune(rv.Float())
	case reflect.String:
		return runeFromString(rv.String())
	}

	return ToRune(ToString(value))
}

// ToInt converts value to int with saturation.
func ToInt(value any) int {
	return SafeInt(ToInt64(value))
}

// ToInt8 converts value to int8 with saturation.
func ToInt8(value any) int8 {
	return SafeInt8(ToInt64(value))
}

// ToInt16 converts value to int16 with saturation.
func ToInt16(value any) int16 {
	return SafeInt16(ToInt64(value))
}

// ToInt32 converts value to int32 with saturation.
func ToInt32(value any) int32 {
	return SafeInt32(ToInt64(value))
}

// ToInt64 converts value to int64.
//
// Special cases:
//
//   - bool — 1 for true, 0 for false;
//   - [json.Number] — Int64 first, then Float64; if both fail, the
//     number is parsed as a string (see below);
//   - [time.Duration] — its nanosecond count;
//   - [time.Time] — its Unix seconds (UTC);
//   - [netip.Addr] — the big-endian uint32 of its IPv4 form (an
//     IPv4-mapped IPv6 address counts as IPv4), or 0 for anything else.
//
// Strings accept:
//
//   - integers in Go literal syntax: decimal, or base-prefixed with
//     "0b", "0o" or "0x"; a leading "0" without a prefix is treated as
//     octal;
//   - unsigned literals, saturated to [math.MaxInt64];
//   - floats.
//
// Unparseable input yields 0.
func ToInt64(value any) int64 {
	if value == nil {
		return 0
	}

	switch v := value.(type) {
	case int:
		return int64(v)
	case int8:
		return int64(v)
	case int16:
		return int64(v)
	case int32:
		return int64(v)
	case int64:
		return v
	case uint:
		return SafeUintToInt64(v)
	case uint8:
		return SafeUintToInt64(v)
	case uint16:
		return SafeUintToInt64(v)
	case uint32:
		return SafeUintToInt64(v)
	case uint64:
		return SafeUintToInt64(v)
	case float32:
		return SafeFloatToInt64(v)
	case float64:
		return SafeFloatToInt64(v)
	case bool:
		if v {
			return 1
		}

		return 0
	case json.Number:
		if i, err := v.Int64(); err == nil {
			return i
		}

		if f, err := v.Float64(); err == nil {
			return SafeFloatToInt64(f)
		}
	case string:
		return int64FromString(v)
	case []byte:
		return int64FromString(string(v))
	case []rune:
		return int64FromString(string(v))
	case time.Duration:
		return int64(v)
	case time.Time:
		return v.UTC().Unix()
	case netip.Addr:
		if ip4 := v.Unmap(); ip4.Is4() {
			b := ip4.As4()

			return int64(binary.BigEndian.Uint32(b[:]))
		}

		return 0
	case bytesize.Bytesize:
		return SafeUintToInt64(v)
	case error:
		return ToInt64(safeError(v))
	case fmt.Stringer:
		return ToInt64(safeStringer(v))
	}

	rv := reflection.IndirectValue(value)
	if !rv.IsValid() {
		return 0
	}

	switch rv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return rv.Int()
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return SafeUintToInt64(rv.Uint())
	case reflect.Float32, reflect.Float64:
		return SafeFloatToInt64(rv.Float())
	case reflect.String:
		return int64FromString(rv.String())
	}

	return int64FromString(ToString(value))
}

// ToUint converts value to uint with saturation.
func ToUint(value any) uint {
	return SafeUint(ToUint64(value))
}

// ToUint8 converts value to uint8 with saturation.
func ToUint8(value any) uint8 {
	return SafeUint8(ToUint64(value))
}

// ToUint16 converts value to uint16 with saturation.
func ToUint16(value any) uint16 {
	return SafeUint16(ToUint64(value))
}

// ToUint32 converts value to uint32 with saturation.
func ToUint32(value any) uint32 {
	return SafeUint32(ToUint64(value))
}

// ToUint64 converts value to uint64.
//
// Special cases:
//
//   - bool — 1 for true, 0 for false;
//   - [json.Number] — Int64 (saturated) first, then Float64; if both fail, the
//     number is parsed as a string (see below);
//   - [time.Duration] — its nanosecond count;
//   - [time.Time] — its Unix seconds (UTC);
//   - [netip.Addr] — the big-endian uint32 of its IPv4 form (an
//     IPv4-mapped IPv6 address counts as IPv4), or 0 for anything else;
//   - negative inputs — saturate to 0.
//
// Strings accept the same forms as ToInt64.
func ToUint64(value any) uint64 {
	if value == nil {
		return 0
	}

	switch v := value.(type) {
	case int:
		return SafeIntToUint64(v)
	case int8:
		return SafeIntToUint64(v)
	case int16:
		return SafeIntToUint64(v)
	case int32:
		return SafeIntToUint64(v)
	case int64:
		return SafeIntToUint64(v)
	case uint:
		return uint64(v)
	case uint8:
		return uint64(v)
	case uint16:
		return uint64(v)
	case uint32:
		return uint64(v)
	case uint64:
		return v
	case float32:
		return SafeFloatToUint64(v)
	case float64:
		return SafeFloatToUint64(v)
	case bool:
		if v {
			return 1
		}

		return 0
	case json.Number:
		if i, err := v.Int64(); err == nil {
			return SafeIntToUint64(i)
		}

		if f, err := v.Float64(); err == nil {
			return SafeFloatToUint64(f)
		}
	case string:
		return uint64FromString(v)
	case []byte:
		return uint64FromString(string(v))
	case []rune:
		return uint64FromString(string(v))
	case time.Duration:
		return SafeIntToUint64(v)
	case time.Time:
		return SafeIntToUint64(v.UTC().Unix())
	case netip.Addr:
		if ip4 := v.Unmap(); ip4.Is4() {
			b := ip4.As4()

			return uint64(binary.BigEndian.Uint32(b[:]))
		}

		return 0
	case bytesize.Bytesize:
		return SafeUint64(v)
	case error:
		return ToUint64(safeError(v))
	case fmt.Stringer:
		return ToUint64(safeStringer(v))
	}

	rv := reflection.IndirectValue(value)
	if !rv.IsValid() {
		return 0
	}

	switch rv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return SafeIntToUint64(rv.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return rv.Uint()
	case reflect.Float32, reflect.Float64:
		return SafeFloatToUint64(rv.Float())
	case reflect.String:
		return uint64FromString(rv.String())
	}

	return uint64FromString(ToString(value))
}

// ToFloat32 converts value to float32.
//
// NaN and ±Inf are mapped to 0; finite values are clamped to
// ±[math.MaxFloat32].
func ToFloat32(value any) float32 {
	return SafeFloat32(ToFloat64(value))
}

// ToFloat64 converts value to float64.
//
// Special cases:
//
//   - bool — 1 for true, 0 for false;
//   - json.Number — Float64;
//   - time.Duration — nanoseconds as a float;
//   - time.Time — Unix seconds (UTC) as a float.
//
// Strings accept:
//
//   - floats;
//   - integers in Go literal syntax (see [ToInt64]);
//   - unsigned literals.
//
// NaN and ±Inf yield 0; unparseable input yields 0.
func ToFloat64(value any) float64 {
	if value == nil {
		return 0
	}

	switch v := value.(type) {
	case int:
		return SafeIntToFloat64(v)
	case int8:
		return SafeIntToFloat64(v)
	case int16:
		return SafeIntToFloat64(v)
	case int32:
		return SafeIntToFloat64(v)
	case int64:
		return SafeIntToFloat64(v)
	case uint:
		return SafeUintToFloat64(v)
	case uint8:
		return SafeUintToFloat64(v)
	case uint16:
		return SafeUintToFloat64(v)
	case uint32:
		return SafeUintToFloat64(v)
	case uint64:
		return SafeUintToFloat64(v)
	case float32:
		return SafeFloat64(v)
	case float64:
		return SafeFloat64(v)
	case bool:
		if v {
			return 1
		}

		return 0
	case json.Number:
		if f, err := v.Float64(); err == nil {
			return SafeFloat64(f)
		}
	case string:
		return float64FromString(v)
	case []byte:
		return float64FromString(string(v))
	case []rune:
		return float64FromString(string(v))
	case time.Duration:
		return SafeIntToFloat64(v)
	case time.Time:
		return SafeIntToFloat64(v.UTC().Unix())
	case bytesize.Bytesize:
		return SafeUintToFloat64(v)
	case error:
		return ToFloat64(safeError(v))
	case fmt.Stringer:
		return ToFloat64(safeStringer(v))
	}

	rv := reflection.IndirectValue(value)
	if !rv.IsValid() {
		return 0
	}

	switch rv.Kind() {
	case reflect.Float32, reflect.Float64:
		return SafeFloat64(rv.Float())
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return SafeIntToFloat64(rv.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return SafeUintToFloat64(rv.Uint())
	case reflect.String:
		return float64FromString(rv.String())
	}

	return float64FromString(ToString(value))
}

// ToDuration converts value to [time.Duration].
//
// Numeric inputs:
//
//   - [time.Duration] — returned unchanged;
//   - [time.Time] — duration since the Unix epoch;
//   - [json.Number] — Int64 as nanoseconds first, then Float64 as seconds;
//   - ints — nanoseconds;
//   - uints — nanoseconds, saturated to [math.MaxInt64];
//   - floats — seconds; NaN, ±Inf and values overflowing
//     int64 nanoseconds are saturated (see [SafeFloatToInt64]).
//
// Note the asymmetry: ToDuration(1) is 1ns, but ToDuration(1.0) is 1s.
//
// Strings are tried in order:
//
//  1. [time.ParseDuration];
//  2. integer nanoseconds in Go literal syntax (see [ToInt64]);
//  3. float seconds.
//
// bool yields one second for true and zero for false. Nil and
// unsupported inputs yield 0.
func ToDuration(value any) time.Duration {
	if value == nil {
		return 0
	}

	switch v := value.(type) {
	case time.Duration:
		return v
	case time.Time:
		return v.UTC().Sub(time.Unix(0, 0).UTC())
	case int:
		return time.Duration(v)
	case int8:
		return time.Duration(v)
	case int16:
		return time.Duration(v)
	case int32:
		return time.Duration(v)
	case int64:
		return time.Duration(v)
	case uint:
		return time.Duration(SafeUintToInt64(v))
	case uint8:
		return time.Duration(SafeUintToInt64(v))
	case uint16:
		return time.Duration(SafeUintToInt64(v))
	case uint32:
		return time.Duration(SafeUintToInt64(v))
	case uint64:
		return time.Duration(SafeUintToInt64(v))
	case float32:
		return durationFromFloat(SafeFloat64(v))
	case float64:
		return durationFromFloat(SafeFloat64(v))
	case bool:
		if v {
			return time.Second
		}

		return 0
	case json.Number:
		if i, err := v.Int64(); err == nil {
			return time.Duration(i)
		}

		if f, err := v.Float64(); err == nil {
			return durationFromFloat(f)
		}
	case bytesize.Bytesize:
		return durationFromFloat(SafeUintToFloat64(v))
	case string:
		return durationFromString(v)
	case []byte:
		return durationFromString(string(v))
	case []rune:
		return durationFromString(string(v))
	case error:
		return ToDuration(safeError(v))
	case fmt.Stringer:
		return ToDuration(safeStringer(v))
	}

	rv := reflection.IndirectValue(value)
	if !rv.IsValid() {
		return 0
	}

	switch rv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return time.Duration(rv.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return time.Duration(SafeUintToInt64(rv.Uint()))
	case reflect.Float32, reflect.Float64:
		return durationFromFloat(rv.Float())
	}

	return durationFromString(ToString(value))
}

// ToTime converts value to time.Time in UTC.
//
// Numeric inputs:
//
//   - [time.Time] — returned unchanged;
//   - [time.Duration] — nanoseconds via time.Unix(0, n);
//   - [json.Number] — Int64 as Unix seconds first, then Float64 with a
//     fractional part;
//   - ints — Unix seconds;
//   - uints — Unix seconds, saturated to math.MaxInt64;
//   - floats — Unix seconds with a fractional part.
//
// Strings are tried in order:
//
//  1. the layouts in timeLayouts (time.DateTime, RFC 3339 and friends);
//  2. integer Unix seconds in Go literal syntax (see [ToInt64]);
//  3. float Unix seconds.
//
// bool yields time.Unix(1, 0).UTC() for true and the zero Time for
// false. Nil and unsupported inputs yield the zero Time.
func ToTime(value any) time.Time {
	if value == nil {
		return time.Time{}
	}

	switch v := value.(type) {
	case time.Time:
		return v
	case time.Duration:
		return time.Unix(0, int64(v)).UTC()
	case int:
		return time.Unix(int64(v), 0).UTC()
	case int8:
		return time.Unix(int64(v), 0).UTC()
	case int16:
		return time.Unix(int64(v), 0).UTC()
	case int32:
		return time.Unix(int64(v), 0).UTC()
	case int64:
		return time.Unix(v, 0).UTC()
	case uint:
		return time.Unix(SafeUintToInt64(v), 0).UTC()
	case uint8:
		return time.Unix(SafeUintToInt64(v), 0).UTC()
	case uint16:
		return time.Unix(SafeUintToInt64(v), 0).UTC()
	case uint32:
		return time.Unix(SafeUintToInt64(v), 0).UTC()
	case uint64:
		return time.Unix(SafeUintToInt64(v), 0).UTC()
	case float32:
		return unixTimeFromFloat(SafeFloat64(v))
	case float64:
		return unixTimeFromFloat(SafeFloat64(v))
	case bool:
		if v {
			return time.Unix(1, 0).UTC()
		}

		return time.Time{}
	case json.Number:
		if i, err := v.Int64(); err == nil {
			return time.Unix(i, 0).UTC()
		}

		if f, err := v.Float64(); err == nil {
			return unixTimeFromFloat(f)
		}
	case bytesize.Bytesize:
		return time.Unix(SafeUintToInt64(v), 0).UTC()
	case string:
		return timeFromString(v)
	case []byte:
		return timeFromString(string(v))
	case []rune:
		return timeFromString(string(v))
	case error:
		return ToTime(safeError(v))
	case fmt.Stringer:
		return ToTime(safeStringer(v))
	}

	rv := reflection.IndirectValue(value)
	if !rv.IsValid() {
		return time.Time{}
	}

	switch rv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return time.Unix(rv.Int(), 0).UTC()
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return time.Unix(SafeUintToInt64(rv.Uint()), 0).UTC()
	case reflect.Float32, reflect.Float64:
		return unixTimeFromFloat(rv.Float())
	}

	return timeFromString(ToString(value))
}

// ToUUID converts value to [uuid.UUID].
//
// Accepted inputs:
//
//   - [uuid.UUID] — returned unchanged;
//   - []byte, or slice/array of bytes of length 16 — copied verbatim;
//   - any other []byte, string, []rune, error, [fmt.Stringer] — parsed
//     with [uuid.Parse].
//
// Nil and unparseable inputs yield uuid.Nil.
func ToUUID(value any) uuid.UUID {
	if value == nil {
		return uuid.Nil()
	}

	switch v := value.(type) {
	case uuid.UUID:
		return v
	case string:
		return uuidFromString(v)
	case []byte:
		if len(v) == 16 {
			var u uuid.UUID

			copy(u[:], v)

			return u
		}

		return uuidFromString(string(v))
	case []rune:
		return uuidFromString(string(v))
	case error:
		return uuidFromString(safeError(v))
	case fmt.Stringer:
		return uuidFromString(safeStringer(v))
	}

	rv := reflection.IndirectValue(value)
	if !rv.IsValid() {
		return uuid.Nil()
	}

	switch rv.Kind() {
	case reflect.String:
		return uuidFromString(rv.String())
	case reflect.Array, reflect.Slice:
		if rv.Len() == 16 && rv.Type().Elem().Kind() == reflect.Uint8 {
			return uuidFromBytes(rv)
		}
	}

	return uuidFromString(ToString(value))
}

// ToIP converts value to [netip.Addr].
//
// The result is always unmapped: an IPv4-mapped IPv6 address becomes
// a plain IPv4 address.
//
// Accepted inputs:
//
//   - [netip.Addr] — returned unmapped;
//   - any integer type — in [0, 0xFFFFFFFF] the IPv4 address with this
//     big-endian value; outside that range — the zero [netip.Addr];
//   - string, []rune — parsed with [netip.ParseAddr] (a "%zone"
//     suffix is allowed);
//   - []byte of length 4 or 16 — used as the address bytes via
//     [netip.AddrFrom4] / [netip.AddrFrom16];
//   - []byte of any other length — parsed as text;
//   - error, [fmt.Stringer] — via their string form.
//
// Nil and unparseable inputs yield the zero [netip.Addr], for which
// [netip.Addr.IsValid] reports false.
func ToIP(value any) netip.Addr {
	if value == nil {
		return netip.Addr{}
	}

	switch v := value.(type) {
	case netip.Addr:
		return v.Unmap()
	case int, int32, int64:
		if i := ToInt64(value); i >= 0 && i <= 0xFFFFFFFF {
			return ipFromNumber(SafeIntToUint64(i))
		}
	case uint, uint32, uint64:
		if u := ToUint64(value); u <= 0xFFFFFFFF {
			return ipFromNumber(u)
		}
	case string:
		return ipFromString(v)
	case []byte:
		if len(v) == 4 {
			return netip.AddrFrom4([4]byte(v))
		}

		if len(v) == 16 {
			return netip.AddrFrom16([16]byte(v)).Unmap()
		}

		return ipFromString(string(v))
	case []rune:
		return ipFromString(string(v))
	case error:
		return ipFromString(safeError(v))
	case fmt.Stringer:
		return ipFromString(safeStringer(v))
	}

	rv := reflection.IndirectValue(value)
	if !rv.IsValid() {
		return netip.Addr{}
	}

	switch rv.Kind() {
	case reflect.String:
		return ipFromString(rv.String())
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if i := rv.Int(); i >= 0 && i <= 0xFFFFFFFF {
			return ipFromNumber(SafeIntToUint64(i))
		}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		if u := rv.Uint(); u <= 0xFFFFFFFF {
			return ipFromNumber(u)
		}
	}

	return ipFromString(ToString(value))
}

// ToIPPrefix converts value to [netip.Prefix].
//
// Accepted inputs:
//
//   - [netip.Prefix] — returned with its address unmapped;
//   - [netip.Addr] — a single-host prefix (/32 or /128);
//   - string, []byte, []rune — parsed with netip.ParsePrefix
//     ("192.0.2.0/24"); host bits are not required to be zero;
//   - error, [fmt.Stringer] — via their string form.
//
// Nil and unparseable inputs yield the zero Prefix.
func ToIPPrefix(value any) netip.Prefix {
	if value == nil {
		return netip.Prefix{}
	}

	switch v := value.(type) {
	case netip.Prefix:
		a := v.Addr().Unmap()

		if !a.IsValid() || (a.Is4() && v.Bits() > 32) {
			return netip.Prefix{}
		}

		return netip.PrefixFrom(a, v.Bits())
	case netip.Addr:
		a := v.Unmap()

		if !a.IsValid() {
			return netip.Prefix{}
		}

		return netip.PrefixFrom(a, a.BitLen())
	case string:
		return ipPrefixFromString(v)
	case []byte:
		return ipPrefixFromString(string(v))
	case []rune:
		return ipPrefixFromString(string(v))
	case error:
		return ipPrefixFromString(safeError(v))
	case fmt.Stringer:
		return ipPrefixFromString(safeStringer(v))
	}

	return ipPrefixFromString(ToString(value))
}

// ToBytesize converts value to bytesize.Bytesize.
//
// Numeric inputs are treated as a number of bytes:
//
//   - ints — negative values saturate to 0;
//   - uints — used as-is;
//   - floats — truncated toward zero; NaN, ±Inf and negatives
//     yield 0;
//   - bool — 1 for true, 0 for false.
//
// Strings, []byte and []rune are first parsed with [bytesize.Parse],
// which accepts both plain numbers ("1024") and human-readable forms
// ("1KB", "1KiB", "1 KiB"). If that fails, the string is parsed as a
// plain integer or float using the same rules as [ToInt64]. error and
// [fmt.Stringer] are converted via their string form first.
//
// Nil, unparseable and unsupported inputs yield 0.
func ToBytesize(value any) bytesize.Bytesize {
	if value == nil {
		return 0
	}

	switch v := value.(type) {
	case bytesize.Bytesize:
		return v
	case int:
		return bytesize.Bytesize(SafeIntToUint64(v))
	case int8:
		return bytesize.Bytesize(SafeIntToUint64(v))
	case int16:
		return bytesize.Bytesize(SafeIntToUint64(v))
	case int32:
		return bytesize.Bytesize(SafeIntToUint64(v))
	case int64:
		return bytesize.Bytesize(SafeIntToUint64(v))
	case uint:
		return bytesize.Bytesize(v)
	case uint8:
		return bytesize.Bytesize(v)
	case uint16:
		return bytesize.Bytesize(v)
	case uint32:
		return bytesize.Bytesize(v)
	case uint64:
		return bytesize.Bytesize(v)
	case float32:
		return bytesize.Bytesize(SafeFloatToUint64(v))
	case float64:
		return bytesize.Bytesize(SafeFloatToUint64(v))
	case bool:
		if v {
			return 1
		}

		return 0
	case string:
		return byteSizeFromString(v)
	case []byte:
		return byteSizeFromString(string(v))
	case []rune:
		return byteSizeFromString(string(v))
	case error:
		return ToBytesize(safeError(v))
	case fmt.Stringer:
		return ToBytesize(safeStringer(v))
	}

	rv := reflection.IndirectValue(value)
	if !rv.IsValid() {
		return 0
	}

	switch rv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return bytesize.Bytesize(SafeIntToUint64(rv.Int()))
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return bytesize.Bytesize(rv.Uint())
	case reflect.Float32, reflect.Float64:
		return bytesize.Bytesize(SafeFloatToUint64(rv.Float()))
	case reflect.String:
		return byteSizeFromString(rv.String())
	}

	return byteSizeFromString(ToString(value))
}

func safeError(v error) string {
	if rv := reflect.ValueOf(v); rv.Kind() == reflect.Pointer && rv.IsNil() {
		return ""
	}

	return v.Error()
}

func safeStringer(v fmt.Stringer) string {
	if rv := reflect.ValueOf(v); rv.Kind() == reflect.Pointer && rv.IsNil() {
		return ""
	}

	return v.String()
}

func boolFromString(s string) bool {
	if b, err := strconv.ParseBool(s); err == nil {
		return b
	}

	return s != ""
}

func runeFromString(s string) rune {
	if s != "" {
		r, _ := utf8.DecodeRuneInString(s)

		return r
	}

	return 0
}

func int64FromString(s string) int64 {
	if i, err := strconv.ParseInt(s, 0, 64); err == nil {
		return i
	}

	if u, err := strconv.ParseUint(s, 0, 64); err == nil {
		return SafeUintToInt64(u)
	}

	if f, err := strconv.ParseFloat(s, 64); err == nil {
		return SafeFloatToInt64(f)
	}

	return 0
}

func uint64FromString(s string) uint64 {
	if u, err := strconv.ParseUint(s, 0, 64); err == nil {
		return u
	}

	if i, err := strconv.ParseInt(s, 0, 64); err == nil {
		return SafeIntToUint64(i)
	}

	if f, err := strconv.ParseFloat(s, 64); err == nil {
		return SafeFloatToUint64(f)
	}

	return 0
}

func float64FromString(s string) float64 {
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		return SafeFloat64(f)
	}

	if i, err := strconv.ParseInt(s, 0, 64); err == nil {
		return SafeIntToFloat64(i)
	}

	if u, err := strconv.ParseUint(s, 0, 64); err == nil {
		return SafeUintToFloat64(u)
	}

	return 0
}

func durationFromFloat(f float64) time.Duration {
	return time.Duration(SafeFloatToInt64(f * float64(time.Second)))
}

func durationFromString(s string) time.Duration {
	if d, err := time.ParseDuration(s); err == nil {
		return d
	}

	if i, err := strconv.ParseInt(s, 0, 64); err == nil {
		return time.Duration(i)
	}

	if u, err := strconv.ParseUint(s, 0, 64); err == nil {
		return time.Duration(SafeUintToInt64(u))
	}

	if f, err := strconv.ParseFloat(s, 64); err == nil {
		return durationFromFloat(f)
	}

	return 0
}

func timeFromString(s string) time.Time {
	for _, layout := range TimeLayouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t
		}
	}

	if i, err := strconv.ParseInt(s, 0, 64); err == nil {
		return time.Unix(i, 0).UTC()
	}

	if u, err := strconv.ParseUint(s, 0, 64); err == nil {
		return time.Unix(SafeUintToInt64(u), 0).UTC()
	}

	if f, err := strconv.ParseFloat(s, 64); err == nil {
		return unixTimeFromFloat(f)
	}

	return time.Time{}
}

func unixTimeFromFloat(f float64) time.Time {
	f = SafeFloat64(f)

	s := SafeFloatToInt64(f)

	return time.Unix(s, unixNsec(s, f)).UTC()
}

func unixNsec(s int64, f float64) int64 {
	if f >= float64(math.MaxInt64) || f <= float64(math.MinInt64) {
		return 0
	}

	nsec := int64((f - float64(s)) * 1e9)

	if (s == math.MaxInt64 && nsec > 0) || (s == math.MinInt64 && nsec < 0) {
		return 0
	}

	return nsec
}

func uuidFromString(s string) uuid.UUID {
	if u, err := uuid.Parse(s); err == nil {
		return u
	}

	return uuid.Nil()
}

func uuidFromBytes(rv reflect.Value) uuid.UUID {
	var u uuid.UUID

	for i := range u {
		u[i] = byte(rv.Index(i).Uint())
	}

	return u
}

func ipFromString(s string) netip.Addr {
	a, err := netip.ParseAddr(s)
	if err != nil {
		return netip.Addr{}
	}

	return a.Unmap()
}

func ipFromNumber(v uint64) netip.Addr {
	var b [4]byte

	binary.BigEndian.PutUint32(b[:], SafeUint32(v))

	return netip.AddrFrom4(b)
}

func ipPrefixFromString(s string) netip.Prefix {
	p, err := netip.ParsePrefix(strings.TrimSpace(s))
	if err != nil {
		return netip.Prefix{}
	}

	a := p.Addr().Unmap()

	if a.Is4() && p.Bits() > 32 {
		return netip.Prefix{}
	}

	return netip.PrefixFrom(a, p.Bits())
}

func byteSizeFromString(s string) bytesize.Bytesize {
	if bs, err := bytesize.Parse(s); err == nil {
		return bs
	}

	return bytesize.Bytesize(uint64FromString(s))
}
