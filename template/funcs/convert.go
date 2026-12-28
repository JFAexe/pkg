package funcs

import (
	"fmt"
	"net/netip"
	"reflect"
	"time"
	"uuid"

	"github.com/JFAexe/pkg/bytesize"
	"github.com/JFAexe/pkg/convert"
	"github.com/JFAexe/pkg/reflection"
	"github.com/JFAexe/pkg/template"
)

// ConvertNamespace returns a function map exposing the [Convert] namespace
// as "to".
func ConvertNamespace() template.FuncMap {
	return template.FuncMap{
		"to": Namespace[Convert](),
	}
}

// ConvertFunctions returns a function map binding every [Convert] method
// under the "to" prefix.
func ConvertFunctions() template.FuncMap {
	return NamespaceFunctions[Convert]("to")
}

// Convert provides functions for converting values between different types.
//
// Scalar conversions accept any input and attempt to interpret it as the target type:
// strings are parsed, numbers are cast, and other values fall back to zero values.
//
// List and map conversions accept collections and apply element-wise conversion,
// optionally using custom converter functions.
type Convert struct{}

// Any converts the piped value to the any type.
//
// This is useful for normalizing values before further processing.
//
// Signatures:
//
//	( value any ) -> any
//
// Examples:
//
//	42 | Convert.Any -> 42
//	Convert.Any "text" -> text
func (Convert) Any(value any) any {
	return convert.ToAny(value)
}

// Bool converts the piped value to a boolean.
//
// The following values are considered true: true, non-zero numbers,
// non-empty strings (case-insensitive "true", "t", "yes", "y", "1", and
// any other non-empty string that converts to a non-zero number),
// and non-empty collections. Everything else is false.
//
// Signatures:
//
//	( value any ) -> bool
//
// Examples:
//
//	Convert.Bool "true" -> true
//	1 | Convert.Bool -> true
//	0 | Convert.Bool -> false
//	Convert.Bool "" -> false
//	Convert.Bool "yes" -> true
func (Convert) Bool(value any) bool {
	return convert.ToBool(value)
}

// String converts the piped value to a string.
//
// Numbers are formatted in their natural representation, booleans become
// "true" or "false", and nil becomes "". Other types use their default
// string representation via [fmt.Sprint].
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	Convert.String 42 -> 42
//	Convert.String 3.14 -> 3.14
//	true | Convert.String -> true
//	List 1 2 3 | Convert.String -> [1 2 3]
func (Convert) String(value any) string {
	return convert.ToString(value)
}

// Rune converts the piped value to a rune.
//
// Strings are interpreted as their first rune; numbers are interpreted
// as rune code points.
//
// Signatures:
//
//	( value any ) -> rune
//
// Examples:
//
//	Convert.Rune "A" -> 65
//	Convert.Rune 65 -> 65
//	"hello" | Convert.Rune -> 104
func (Convert) Rune(value any) rune {
	return convert.ToRune(value)
}

// Int converts the piped value to an int.
//
// Strings accept Go integer literal syntax, including decimal, 0x, 0o and 0b
// prefixes. Floating-point inputs are truncated toward zero. Out-of-range
// values are clamped to the range of int, and booleans become 1 or 0.
//
// Signatures:
//
//	( value any ) -> int
//
// Examples:
//
//	Convert.Int "42" -> 42
//	Convert.Int "0x10" -> 16
//	Convert.Int 3.7 -> 3
//	true | Convert.Int -> 1
func (Convert) Int(value any) int {
	return convert.ToInt(value)
}

// Uint converts the piped value to a uint.
//
// Strings accept Go integer literal syntax, including decimal, 0x, 0o and 0b
// prefixes. Floating-point inputs are truncated toward zero. Negative inputs
// yield zero, and values above the uint range are clamped to its maximum.
//
// Signatures:
//
//	( value any ) -> uint
//
// Examples:
//
//	Convert.Uint "42" -> 42
//	Convert.Uint "0b11" -> 3
//	3.7 | Convert.Uint -> 3
func (Convert) Uint(value any) uint {
	return convert.ToUint(value)
}

// Float converts the piped value to a float64.
//
// Strings are parsed as floating-point numbers, integers are widened,
// and booleans become 1.0 or 0.0.
//
// Signatures:
//
//	( value any ) -> float64
//
// Examples:
//
//	Convert.Float "3.14" -> 3.14
//	Convert.Float 42 -> 42
//	true | Convert.Float -> 1
func (Convert) Float(value any) float64 {
	return convert.ToFloat64(value)
}

// Duration converts the piped value to a [time.Duration].
//
// Strings are parsed using [time.ParseDuration] (e.g. "1h30m", "500ms"),
// integers are interpreted as nanoseconds, and floats are interpreted
// as seconds.
//
// Signatures:
//
//	( value any ) -> time.Duration
//
// Examples:
//
//	Convert.Duration "1h30m" -> 1h30m0s
//	5000000000 | Convert.Duration -> 5s
//	"500ms" | Convert.Duration -> 500ms
func (Convert) Duration(value any) time.Duration {
	return convert.ToDuration(value)
}

// Time converts the piped value to a [time.Time].
//
// Strings are parsed using several common layouts (RFC3339, RFC1123,
// "2006-01-02", "2006-01-02 15:04:05", etc.); integers are interpreted
// as Unix timestamps in seconds.
//
// Signatures:
//
//	( value any ) -> time.Time
//
// Examples:
//
//	Convert.Time "2026-09-15" -> 2026-09-15 00:00:00 +0000 UTC
//	"2026-09-15T10:30:00Z" | Convert.Time -> 2026-09-15 10:30:00 +0000 UTC
//	Convert.Time 1705315800 -> 2024-01-15 10:50:00 +0000 UTC
func (Convert) Time(value any) time.Time {
	return convert.ToTime(value)
}

// UUID converts the piped value to a UUID.
//
// Strings are parsed using the standard UUID format.
//
// Signatures:
//
//	( value any ) -> uuid.UUID
//
// Examples:
//
//	Convert.UUID "550e8400-e29b-41d4-a716-446655440000" -> 550e8400-e29b-41d4-a716-446655440000
func (Convert) UUID(value any) uuid.UUID {
	return convert.ToUUID(value)
}

// IP converts the piped value to a [netip.Addr].
//
// Strings are parsed as IPv4 or IPv6 addresses.
//
// Signatures:
//
//	( value any ) -> netip.Addr
//
// Examples:
//
//	Convert.IP "192.168.1.1" -> 192.168.1.1
//	"::1" | Convert.IP -> ::1
func (Convert) IP(value any) netip.Addr {
	return convert.ToIP(value)
}

// Bytesize converts the piped value to a byte size.
//
// The result is formatted with two significant digits. Powers of two use
// binary units (KiB, MiB, ...), other values use decimal units.
//
// Signatures:
//
//	( value any ) -> bytesize.Bytesize
//
// Examples:
//
//	Convert.Bytesize "10 kB" -> 10KB
//	Convert.Bytesize 2048 -> 2.0KiB
//	Convert.Bytesize 100 -> 100B
func (Convert) Bytesize(value any) bytesize.Bytesize {
	return convert.ToBytesize(value)
}

// List converts a value to a list.
//
// With no arguments it returns an empty list. Without a converter, each
// element of the input collection is passed through unchanged. With a
// converter, each element is passed through it and the result is a slice
// whose element type is the converter's result type.
//
// A converter may also return (T, error); an error result becomes the zero
// value of T.
//
// Signatures:
//
//	( ) -> []any
//	( value any ) -> []any
//	( converter func(any) T ) -> []T
//	( converter func(any) T, value any ) -> []T
//
// Examples:
//
//	Convert.List nil -> []
//	Convert.List -> []
//	List 1 "2" true | Convert.List -> [1 2 true]
//	List 1 2 3 | Convert.List Convert.Type.String -> [1 2 3] ([]string)
//	Convert.List Convert.Type.String ( List 1 2 3 ) -> [1 2 3]
func (Convert) List(args ...any) (any, error) {
	switch len(args) {
	case 0:
		return make([]any, 0), nil
	case 1:
		if arg := args[0]; !reflection.IsFunc(arg) {
			return convert.ToSlice(arg, convert.ToAny), nil
		}

		return convertList(make([]any, 0), args[0])
	case 2:
		return convertList(args[1], args[0])
	default:
		return nil, ErrTooManyArguments
	}
}

// Bools converts the piped value to a list of booleans.
//
// Each element of the piped collection is converted using [Convert.Bool] semantics.
//
// Signatures:
//
//	( value any ) -> []bool
//
// Examples:
//
//	List "true" "false" 1 0 | Convert.Bools -> [true false true false]
func (Convert) Bools(value any) []bool {
	return convert.ToSlice(value, convert.ToBool)
}

// Strings converts the piped value to a list of strings.
//
// Each element of the piped collection is converted using [Convert.String] semantics.
//
// Signatures:
//
//	( value any ) -> []string
//
// Examples:
//
//	List 1 2 3 true | Convert.Strings -> [1 2 3 true]
//	"a,b,c" | Convert.Strings -> [a,b,c]
func (Convert) Strings(value any) []string {
	return convert.ToSlice(value, convert.ToString)
}

// Ints converts the piped value to a list of integers.
//
// Each element of the piped collection is converted using [Convert.Int] semantics.
//
// Signatures:
//
//	( value any ) -> []int
//
// Examples:
//
//	List "1" "2" 3.7 | Convert.Ints -> [1 2 3]
//	List 1 2 3 | Convert.Ints -> [1 2 3]
func (Convert) Ints(value any) []int {
	return convert.ToSlice(value, convert.ToInt)
}

// Uints converts the piped value to a list of unsigned integers.
//
// Each element of the piped collection is converted using [Convert.Uint] semantics.
//
// Signatures:
//
//	( value any ) -> []uint
//
// Examples:
//
//	List "1" "2" 3 | Convert.Uints -> [1 2 3]
func (Convert) Uints(value any) []uint {
	return convert.ToSlice(value, convert.ToUint)
}

// Floats converts the piped value to a list of float64 values.
//
// Each element of the piped collection is converted using [Convert.Float] semantics.
//
// Signatures:
//
//	( value any ) -> []float64
//
// Examples:
//
//	List "1.5" 2 3 | Convert.Floats -> [1.5 2 3]
func (Convert) Floats(value any) []float64 {
	return convert.ToSlice(value, convert.ToFloat64)
}

// Durations converts the piped value to a list of durations.
//
// Each element of the piped collection is converted using [Convert.Duration] semantics.
//
// Signatures:
//
//	( value any ) -> []time.Duration
//
// Examples:
//
//	List "1h" "30m" "500ms" | Convert.Durations -> [1h0m0s 30m0s 500ms]
func (Convert) Durations(value any) []time.Duration {
	return convert.ToSlice(value, convert.ToDuration)
}

// Times converts the piped value to a list of times.
//
// Each element of the piped collection is converted using [Convert.Time] semantics.
//
// Signatures:
//
//	( value any ) -> []time.Time
//
// Examples:
//
//	List "2024-01-15" "2024-06-01" | Convert.Times -> [2024-01-15 00:00:00 +0000 UTC 2024-06-01 00:00:00 +0000 UTC]
func (Convert) Times(value any) []time.Time {
	return convert.ToSlice(value, convert.ToTime)
}

// UUIDs converts the piped value to a list of UUIDs.
//
// Each element of the piped collection is converted using [Convert.UUID] semantics.
//
// Signatures:
//
//	( value any ) -> []uuid.UUID
//
// Examples:
//
//	List "550e8400-e29b-41d4-a716-446655440000" | Convert.UUIDs -> [550e8400-e29b-41d4-a716-446655440000]
func (Convert) UUIDs(value any) []uuid.UUID {
	return convert.ToSlice(value, convert.ToUUID)
}

// IPs converts the piped value to a list of [netip.Addr] values.
//
// Each element of the piped collection is converted using [Convert.IP] semantics.
//
// Signatures:
//
//	( value any ) -> []netip.Addr
//
// Examples:
//
//	List "192.168.1.1" "10.0.0.1" | Convert.IPs -> [192.168.1.1 10.0.0.1]
func (Convert) IPs(value any) []netip.Addr {
	return convert.ToSlice(value, convert.ToIP)
}

// Bytesizes converts the piped value to a list of byte sizes.
//
// Each element of the piped collection is converted using
// [Convert.Bytesize] semantics.
//
// Signatures:
//
//	( value any ) -> []bytesize.Bytesize
//
// Examples:
//
//	List "10 kB" 2048 | Convert.Bytesizes -> [10KB 2.0KiB]
func (Convert) Bytesizes(value any) []bytesize.Bytesize {
	return convert.ToBytesizeSlice(value)
}

// Runes converts the piped value to a list of runes.
//
// Strings and []byte are split into runes. Numbers become a single rune code
// point; slices and arrays convert each element; other values are converted to
// a string and split into runes.
//
// Signatures:
//
//	( value any ) -> []rune
//
// Examples:
//
//	Convert.Runes "hello" -> [104 101 108 108 111]
//	Convert.Runes 65 -> [65]
func (Convert) Runes(value any) []rune {
	return convert.ToRuneSlice(value)
}

// Bytes converts the piped value to a byte slice.
//
// Strings contribute their raw bytes, []byte is cloned, []rune is converted
// through string, UUID and [netip.Addr] contribute their raw bytes, numbers and
// booleans are stringified, and any other value is converted with
// Convert.String before taking its bytes.
//
// Signatures:
//
//	( value any ) -> []byte
//
// Examples:
//
//	Convert.Bytes "hello" -> [104 101 108 108 111]
//	Convert.Bytes 123 -> [49 50 51]
func (Convert) Bytes(value any) []byte {
	return convert.ToByteSlice(value)
}

// Map converts a value to a map.
//
// Without converters, keys and values are passed through unchanged.
// Converters determine the result map's key and value types. With a value
// argument, the first converter applies to keys and an optional second
// converter applies to values. A single converter without a value converts
// the values of an empty map; a single converter with a value converts the
// keys of that value.
//
// Signatures:
//
//	( ) -> map[any]any
//	( value any ) -> map[any]any
//	( valueFn func(any) V ) -> map[any]V
//	( keyFn func(any) K, value any ) -> map[K]any
//	( keyFn func(any) K, valueFn func(any) V ) -> map[K]V
//	( keyFn func(any) K, valueFn func(any) V, value any ) -> map[K]V
//
// Examples:
//
//	Convert.Map nil -> map[]
//	Map 1 "a" | Convert.Map Convert.Type.String -> map[1:a]
//	Convert.Map Convert.Type.Any Convert.Type.Int ( Map "a" "1" ) -> map[a:1]
//	Convert.Map Convert.Type.String Convert.Type.Int -> map[]
func (Convert) Map(args ...any) (any, error) {
	switch len(args) {
	case 0:
		return make(map[any]any, 0), nil
	case 1:
		if arg := args[0]; !reflection.IsFunc(arg) {
			return convert.ToMap(arg, convert.ToAny, convert.ToAny), nil
		}

		return convertMap(make(map[string]any, 0), convert.ToAny, args[0])
	case 2:
		if !reflection.IsFunc(args[0]) {
			return nil, fmt.Errorf("expected func(any) T, got %T", args[0])
		}

		var (
			vf  = args[1]
			out = any(make(map[string]any, 0))
		)

		if !reflection.IsFunc(vf) {
			out = vf
			vf = convert.ToAny
		}

		return convertMap(out, args[0], vf)
	case 3:
		return convertMap(args[2], args[0], args[1])
	default:
		return nil, ErrTooManyArguments
	}
}

// BoolMap converts the piped value to a map with any keys and bool values.
//
// Each value of the piped map is converted using [Convert.Bool] semantics.
//
// Signatures:
//
//	( value any ) -> map[any]bool
//
// Examples:
//
//	Map "a" "true" "b" 0 | Convert.BoolMap -> map[a:true b:false]
func (Convert) BoolMap(value any) map[any]bool {
	return convert.ToMap(value, convert.ToAny, convert.ToBool)
}

// StringMap converts the piped value to a map with any keys and string values.
//
// Each value of the piped map is converted using [Convert.String] semantics.
//
// Signatures:
//
//	( value any ) -> map[any]string
//
// Examples:
//
//	Map "a" 1 "b" 2.5 | Convert.StringMap -> map[a:1 b:2.5]
func (Convert) StringMap(value any) map[any]string {
	return convert.ToMap(value, convert.ToAny, convert.ToString)
}

// IntMap converts the piped value to a map with any keys and int values.
//
// Each value of the piped map is converted using [Convert.Int] semantics.
//
// Signatures:
//
//	( value any ) -> map[any]int
//
// Examples:
//
//	Map "a" "1" "b" 2.7 | Convert.IntMap -> map[a:1 b:2]
func (Convert) IntMap(value any) map[any]int {
	return convert.ToMap(value, convert.ToAny, convert.ToInt)
}

// UintMap converts the piped value to a map with any keys and uint values.
//
// Each value of the piped map is converted using [Convert.Uint] semantics.
//
// Signatures:
//
//	( value any ) -> map[any]uint
//
// Examples:
//
//	Map "a" "1" "b" 2 | Convert.UintMap -> map[a:1 b:2]
func (Convert) UintMap(value any) map[any]uint {
	return convert.ToMap(value, convert.ToAny, convert.ToUint)
}

// FloatMap converts the piped value to a map with any keys and float values.
//
// Each value of the piped map is converted using [Convert.Float] semantics.
//
// Signatures:
//
//	( value any ) -> map[any]float64
//
// Examples:
//
//	Map "a" "1.5" "b" 2 | Convert.FloatMap -> map[a:1.5 b:2]
func (Convert) FloatMap(value any) map[any]float64 {
	return convert.ToMap(value, convert.ToAny, convert.ToFloat64)
}

// DurationMap converts the piped value to a map with any keys and duration values.
//
// Each value of the piped map is converted using [Convert.Duration] semantics.
//
// Signatures:
//
//	( value any ) -> map[any]time.Duration
//
// Examples:
//
//	Map "a" "1h" "b" "30m" | Convert.DurationMap -> map[a:1h0m0s b:30m0s]
func (Convert) DurationMap(value any) map[any]time.Duration {
	return convert.ToMap(value, convert.ToAny, convert.ToDuration)
}

// TimeMap converts the piped value to a map with any keys and time values.
//
// Each value of the piped map is converted using [Convert.Time] semantics.
//
// Signatures:
//
//	( value any ) -> map[any]time.Time
//
// Examples:
//
//	Map "a" "2024-01-15" | Convert.TimeMap -> map[a:2024-01-15 00:00:00 +0000 UTC]
func (Convert) TimeMap(value any) map[any]time.Time {
	return convert.ToMap(value, convert.ToAny, convert.ToTime)
}

// UUIDMap converts the piped value to a map with any keys and UUID values.
//
// Each value of the piped map is converted using [Convert.UUID] semantics.
//
// Signatures:
//
//	( value any ) -> map[any]uuid.UUID
//
// Examples:
//
//	Map "id" "550e8400-e29b-41d4-a716-446655440000" | Convert.UUIDMap -> map[id:550e8400-e29b-41d4-a716-446655440000]
func (Convert) UUIDMap(value any) map[any]uuid.UUID {
	return convert.ToMap(value, convert.ToAny, convert.ToUUID)
}

// IPMap converts the piped value to a map with any keys and [netip.Addr] values.
//
// Each value of the piped map is converted using [Convert.IP] semantics.
//
// Signatures:
//
//	( value any ) -> map[any]netip.Addr
//
// Examples:
//
//	Map "host" "192.168.1.1" | Convert.IPMap -> map[host:192.168.1.1]
func (Convert) IPMap(value any) map[any]netip.Addr {
	return convert.ToMap(value, convert.ToAny, convert.ToIP)
}

// BytesizeMap converts the piped value to a map with any keys and byte size
// values.
//
// Each value of the piped map is converted using Convert.Bytesize semantics.
//
// Signatures:
//
//	( value any ) -> map[any]bytesize.Bytesize
//
// Examples:
//
//	Map "a" "10 kB" | Convert.BytesizeMap -> map[a:10KB]
func (Convert) BytesizeMap(value any) map[any]bytesize.Bytesize {
	return convert.ToBytesizeMap(value)
}

// Type returns the conversion functions of the Convert namespace as a map
// keyed by method name, for use as arguments to [Convert.List],
// [Convert.Map] and [Convert.Chain].
//
// Examples:
//
//	Type.IsFunc Convert.Type.String -> true
//	Convert.List Convert.Type.String ( List.New 1 2 ) -> [1 2]
func (ns Convert) Type() any {
	return map[string]any{
		"Any":         ns.Any,
		"Bool":        ns.Bool,
		"String":      ns.String,
		"Rune":        ns.Rune,
		"Int":         ns.Int,
		"Uint":        ns.Uint,
		"Float":       ns.Float,
		"Duration":    ns.Duration,
		"Time":        ns.Time,
		"UUID":        ns.UUID,
		"IP":          ns.IP,
		"Bytesize":    ns.Bytesize,
		"List":        ns.List,
		"Bools":       ns.Bools,
		"Strings":     ns.Strings,
		"Ints":        ns.Ints,
		"Uints":       ns.Uints,
		"Floats":      ns.Floats,
		"Durations":   ns.Durations,
		"Times":       ns.Times,
		"UUIDs":       ns.UUIDs,
		"IPs":         ns.IPs,
		"Bytesizes":   ns.Bytesizes,
		"Runes":       ns.Runes,
		"Bytes":       ns.Bytes,
		"Map":         ns.Map,
		"BoolMap":     ns.BoolMap,
		"StringMap":   ns.StringMap,
		"IntMap":      ns.IntMap,
		"UintMap":     ns.UintMap,
		"FloatMap":    ns.FloatMap,
		"DurationMap": ns.DurationMap,
		"TimeMap":     ns.TimeMap,
		"UUIDMap":     ns.UUIDMap,
		"IPMap":       ns.IPMap,
		"BytesizeMap": ns.BytesizeMap,
	}
}

// Chain composes converter functions into a single function, applied left
// to right: the output of each function becomes the input of the next.
//
// Each converter must have the shape func(any) T, or func(any) (T, error).
// An error result becomes nil before the next step. Without a final value
// the function returns a callable; with a final non-function value it applies
// the chain immediately.
//
// Signatures:
//
//	( converters ...func(any) T ) -> func(any) any
//	( converters ...func(any) T, value any ) -> any
//
// Examples:
//
//	"3.7" | Convert.Chain Convert.Type.Float Convert.Type.Int -> 3
//	Convert.Chain Convert.Type.String Convert.Type.Rune "A" -> 65
//	List "3.7" "2.7" | Convert.Chain Convert.Type.Floats Convert.Type.Ints -> [3 2]
func (Convert) Chain(args ...any) (any, error) {
	var (
		value    any
		hasValue bool
	)

	if len(args) > 0 && !reflection.IsFunc(args[len(args)-1]) {
		value, hasValue = args[len(args)-1], true
		args = args[:len(args)-1]
	}

	links := make([]func(any) any, 0, len(args))

	for i, fn := range args {
		link, _, err := convertAdapt(fn)
		if err != nil {
			return nil, fmt.Errorf("chain function %d: %w", i, err)
		}

		links = append(links, link)
	}

	if hasValue {
		for _, link := range links {
			value = link(value)
		}

		return value, nil
	}

	return func(v any) any {
		for _, link := range links {
			v = link(v)
		}

		return v
	}, nil
}

func convertList(l, v any) (any, error) {
	vf, vt, err := convertAdapt(v)
	if err != nil {
		return nil, err
	}

	return convert.ToSliceDynamic(l, vf, vt)
}

func convertMap(m, k, v any) (any, error) {
	kf, kt, err := convertAdapt(k)
	if err != nil {
		return nil, fmt.Errorf("key converter: %w", err)
	}

	vf, vt, err := convertAdapt(v)
	if err != nil {
		return nil, fmt.Errorf("value converter: %w", err)
	}

	return convert.ToMapDynamic(m, kf, vf, kt, vt)
}

var (
	anyType   = reflect.TypeFor[any]()
	errorType = reflect.TypeFor[error]()
)

func convertAdapt(v any) (func(any) any, reflect.Type, error) {
	fn := reflection.IndirectValue(v)

	if fn.Kind() != reflect.Func || fn.IsNil() {
		return nil, nil, fmt.Errorf("expected a non-nil converter function, got %T", v)
	}

	typ := fn.Type()

	if typ.NumIn() != 1 {
		return nil, nil, fmt.Errorf("unsupported function shape: %v", typ)
	}

	var (
		param    = typ.In(0)
		variadic = typ.IsVariadic()
	)

	if !variadic && param != anyType {
		return nil, nil, fmt.Errorf("expected func(any) T, got %v", typ)
	}

	wantErr := typ.NumOut() == 2 && typ.Out(1) == errorType
	if typ.NumOut() != 1 && !wantErr {
		return nil, nil, fmt.Errorf("unsupported function shape: %v", typ)
	}

	return func(value any) any {
		var args []reflect.Value

		if variadic {
			args = convertSpread(value, param.Elem())
		} else {
			args = []reflect.Value{
				convertCoerce(reflect.ValueOf(value), param),
			}
		}

		out := fn.Call(args)

		if wantErr && !out[1].IsNil() {
			return nil
		}

		return out[0].Interface()
	}, typ.Out(0), nil
}

func convertSpread(value any, elem reflect.Type) []reflect.Value {
	v := reflect.ValueOf(value)

	if v.Kind() != reflect.Slice {
		return []reflect.Value{convertCoerce(v, elem)}
	}

	args := make([]reflect.Value, v.Len())

	for i := range args {
		args[i] = convertCoerce(v.Index(i), elem)
	}

	return args
}

func convertCoerce(v reflect.Value, target reflect.Type) reflect.Value {
	for v.IsValid() {
		if v.Type().AssignableTo(target) {
			return v
		}

		if v.CanConvert(target) {
			return v.Convert(target)
		}

		if v.Kind() != reflect.Interface {
			break
		}

		v = v.Elem()
	}

	return reflect.Zero(target)
}
