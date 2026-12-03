package convert

import (
	"cmp"
	"math"
	"unicode"
)

// Int is the set of signed integer types.
type Int interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64
}

// Uint is the set of unsigned integer types.
type Uint interface {
	~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr
}

// Float is the set of floating-point types.
type Float interface {
	~float32 | ~float64
}

// Clamp returns v limited to the range [mi, ma].
func Clamp[T cmp.Ordered](v, mi, ma T) T {
	return min(max(v, mi), ma)
}

// ClampFloat converts a float to an integer type with saturation.
//
// NaN yields 0; values at or below float64(mi) yield mi; values at or
// above float64(ma) yield ma. Values in between are truncated toward
// zero.
//
// Note: for I of uint64, values in the interval from just above
// 2^64-4096 up to (but not including) 2^64 are represented exactly
// enough to survive the Trunc step, so they are converted precisely
// rather than saturating.
func ClampFloat[I Int | Uint](v float64, mi, ma I) I {
	f := float64(v)

	if math.IsNaN(v) {
		return 0
	}

	if f <= float64(mi) {
		return mi
	}

	if f >= float64(ma) {
		return ma
	}

	return I(math.Trunc(f))
}

// SafeInt clamps v to the range of int.
func SafeInt[T Int](v T) int {
	return int(Clamp(int64(v), math.MinInt, math.MaxInt))
}

// SafeInt8 clamps v to the range of [int8].
func SafeInt8[T Int](v T) int8 {
	return int8(Clamp(int64(v), math.MinInt8, math.MaxInt8))
}

// SafeInt16 clamps v to the range of int16.
func SafeInt16[T Int](v T) int16 {
	return int16(Clamp(int64(v), math.MinInt16, math.MaxInt16))
}

// SafeInt32 clamps v to the range of int32.
func SafeInt32[T Int](v T) int32 {
	return int32(Clamp(int64(v), math.MinInt32, math.MaxInt32))
}

// SafeInt64 returns v as int64 unchanged.
func SafeInt64[T Int](v T) int64 {
	return int64(v)
}

// SafeIntToUint converts v to uint, saturating negatives to zero and
// clamping to the maximum of uint on 32-bit platforms.
func SafeIntToUint[T Int](v T) uint {
	return uint(min(uint64(max(v, 0)), math.MaxUint))
}

// SafeIntToUint8 clamps v to the range [0, [math.MaxUint8]].
func SafeIntToUint8[T Int](v T) uint8 {
	return uint8(Clamp(int64(v), 0, math.MaxUint8))
}

// SafeIntToUint16 clamps v to the range [0, [math.MaxUint16]].
func SafeIntToUint16[T Int](v T) uint16 {
	return uint16(Clamp(int64(v), 0, math.MaxUint16))
}

// SafeIntToUint32 clamps v to the range [0, [math.MaxUint32]].
func SafeIntToUint32[T Int](v T) uint32 {
	return uint32(Clamp(int64(v), 0, math.MaxUint32))
}

// SafeIntToUint64 converts v to uint64, saturating negatives to zero.
func SafeIntToUint64[T Int](v T) uint64 {
	return uint64(max(v, 0))
}

// SafeIntToFloat32 converts v to float32.
func SafeIntToFloat32[T Int](v T) float32 {
	return float32(v)
}

// SafeIntToFloat64 converts v to float64.
func SafeIntToFloat64[T Int](v T) float64 {
	return float64(v)
}

// SafeIntToRune clamps v to the Unicode range [0, [unicode.MaxRune]].
func SafeIntToRune[T Int](v T) rune {
	return int32(Clamp(int64(v), 0, unicode.MaxRune))
}

// SafeUint clamps v to the range of uint.
func SafeUint[T Uint](v T) uint {
	return uint(Clamp(uint64(v), 0, math.MaxUint))
}

// SafeUint8 clamps v to the range of uint8.
func SafeUint8[T Uint](v T) uint8 {
	return uint8(Clamp(uint64(v), 0, math.MaxUint8))
}

// SafeUint16 clamps v to the range of uint16.
func SafeUint16[T Uint](v T) uint16 {
	return uint16(Clamp(uint64(v), 0, math.MaxUint16))
}

// SafeUint32 clamps v to the range of uint32.
func SafeUint32[T Uint](v T) uint32 {
	return uint32(Clamp(uint64(v), 0, math.MaxUint32))
}

// SafeUint64 returns v as uint64.
func SafeUint64[T Uint](v T) uint64 {
	return uint64(v)
}

// SafeUintToInt clamps v to the range of int, including the 32-bit
// platforms where [math.MaxInt] is smaller than the uint range.
func SafeUintToInt[T Uint](v T) int {
	return int(min(uint64(v), math.MaxInt))
}

// SafeUintToInt8 clamps v to [0, [math.MaxInt8]].
func SafeUintToInt8[T Uint](v T) int8 {
	return int8(Clamp(uint64(v), 0, math.MaxInt8))
}

// SafeUintToInt16 clamps v to [0, [math.MaxInt16]].
func SafeUintToInt16[T Uint](v T) int16 {
	return int16(Clamp(uint64(v), 0, math.MaxInt16))
}

// SafeUintToInt32 clamps v to [0, [math.MaxInt32]].
func SafeUintToInt32[T Uint](v T) int32 {
	return int32(Clamp(uint64(v), 0, math.MaxInt32))
}

// SafeUintToInt64 clamps v to [0, [math.MaxInt64]].
func SafeUintToInt64[T Uint](v T) int64 {
	return int64(Clamp(uint64(v), 0, math.MaxInt64))
}

// SafeUintToRune clamps v to the Unicode range [0, [unicode.MaxRune]].
func SafeUintToRune[T Uint](v T) rune {
	return int32(Clamp(uint64(v), 0, unicode.MaxRune))
}

// SafeUintToFloat32 converts v to float32.
func SafeUintToFloat32[T Uint](v T) float32 {
	return float32(v)
}

// SafeUintToFloat64 converts v to float64.
func SafeUintToFloat64[T Uint](v T) float64 {
	return float64(v)
}

// SafeFloat32 converts v to float32.
//
// Finite values are clamped to ±[math.MaxFloat32].
// NaN and ±Inf yield 0.
func SafeFloat32[T Float](v T) float32 {
	return float32(Clamp(SafeFloat64(v), -math.MaxFloat32, math.MaxFloat32))
}

// SafeFloat64 converts v to float64.
//
// Finite values are returned unchanged.
// NaN and ±Inf yield 0.
func SafeFloat64[T Float](v T) float64 {
	f := float64(v)

	if math.IsNaN(f) || math.IsInf(f, 0) {
		return 0
	}

	return f
}

// SafeFloatToInt converts v to int with saturation.
//
// Values below and above the range are clamped.
// NaN and ±Inf yield 0.
func SafeFloatToInt[T Float](v T) int {
	return SafeInt(SafeFloatToInt64(v))
}

// SafeFloatToInt8 converts v to [int8] with saturation.
//
// Values below and above the range are clamped.
// NaN and ±Inf yield 0.
func SafeFloatToInt8[T Float](v T) int8 {
	return ClampFloat[int8](SafeFloat64(v), math.MinInt8, math.MaxInt8)
}

// SafeFloatToInt16 converts v to int16 with saturation.
//
// Values below and above the range are clamped.
// NaN and ±Inf yield 0.
func SafeFloatToInt16[T Float](v T) int16 {
	return ClampFloat[int16](SafeFloat64(v), math.MinInt16, math.MaxInt16)
}

// SafeFloatToInt32 converts v to int32 with saturation.
//
// Values below and above the range are clamped.
// NaN and ±Inf yield 0.
func SafeFloatToInt32[T Float](v T) int32 {
	return ClampFloat[int32](SafeFloat64(v), math.MinInt32, math.MaxInt32)
}

// SafeFloatToInt64 converts v to int64 with saturation.
//
// Values below and above the range are clamped.
// NaN and ±Inf yield 0.
func SafeFloatToInt64[T Float](v T) int64 {
	return ClampFloat[int64](SafeFloat64(v), math.MinInt64, math.MaxInt64)
}

// SafeFloatToUint converts v to uint with saturation.
//
// Values below and above the range are clamped.
// NaN and ±Inf yield 0.
func SafeFloatToUint[T Float](v T) uint {
	return SafeUint(SafeFloatToUint64(v))
}

// SafeFloatToUint8 converts v to uint8 with saturation.
//
// Values below and above the range are clamped.
// NaN and ±Inf yield 0.
func SafeFloatToUint8[T Float](v T) uint8 {
	return ClampFloat[uint8](SafeFloat64(v), 0, math.MaxUint8)
}

// SafeFloatToUint16 converts v to uint16 with saturation.
//
// Values below and above the range are clamped.
// NaN and ±Inf yield 0.
func SafeFloatToUint16[T Float](v T) uint16 {
	return ClampFloat[uint16](SafeFloat64(v), 0, math.MaxUint16)
}

// SafeFloatToUint32 converts v to uint32 with saturation.
//
// Values below and above the range are clamped.
// NaN and ±Inf yield 0.
func SafeFloatToUint32[T Float](v T) uint32 {
	return ClampFloat[uint32](SafeFloat64(v), 0, math.MaxUint32)
}

// SafeFloatToUint64 converts v to uint64 with saturation.
//
// Values below and above the range are clamped.
// NaN and ±Inf yield 0.
func SafeFloatToUint64[T Float](v T) uint64 {
	return ClampFloat[uint64](SafeFloat64(v), 0, math.MaxUint64)
}

// SafeFloatToRune converts v to a rune with saturation.
//
// Values below and above the range are clamped.
// NaN and ±Inf yield 0.
func SafeFloatToRune[T Float](v T) rune {
	return int32(Clamp(SafeFloatToInt32(v), 0, unicode.MaxRune))
}
