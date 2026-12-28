package funcs

import (
	"encoding/binary"
	"reflect"
	"time"
	"uuid"

	"github.com/JFAexe/pkg/convert"
	"github.com/JFAexe/pkg/reflection"
	"github.com/JFAexe/pkg/template"
)

// UUIDNamespace returns a function map exposing the [UUID] namespace
// as "uuid".
func UUIDNamespace() template.FuncMap {
	return template.FuncMap{
		"uuid": Namespace[UUID](),
	}
}

// UUIDFunctions returns a function map binding every [UUID] method under
// the "uuid" prefix.
func UUIDFunctions() template.FuncMap {
	var ns UUID

	return NamespaceFunctions("uuid", ns)
}

// UUID provides functions for working with UUIDs.
//
// Arguments are converted with [convert.ToUUID]: [uuid.UUID] values,
// 16-byte sequences and strings are accepted, invalid input yields
// the nil UUID rather than an error.
type UUID struct{}

// Nil returns the nil UUID,
// 00000000-0000-0000-0000-000000000000.
//
// Signatures:
//
//	( ) -> uuid.UUID
//
// Examples:
//
//	UUID.Nil -> 00000000-0000-0000-0000-000000000000
func (UUID) Nil() uuid.UUID {
	return uuid.Nil()
}

// Max returns the max UUID,
// ffffffff-ffff-ffff-ffff-ffffffffffff.
//
// Signatures:
//
//	( ) -> uuid.UUID
//
// Examples:
//
//	UUID.Max -> ffffffff-ffff-ffff-ffff-ffffffffffff
func (UUID) Max() uuid.UUID {
	return uuid.Max()
}

// V4 returns a new random version 4 UUID.
//
// Signatures:
//
//	( ) -> uuid.UUID
//
// Examples:
//
//	UUID.V4 -> 1f8b4c1e-9a0b-4c2d-8e3f-6a7b8c9d0e1f (random)
func (UUID) V4() uuid.UUID {
	return uuid.NewV4()
}

// V7 returns a new time-ordered version 7 UUID.
//
// Signatures:
//
//	( ) -> uuid.UUID
//
// Examples:
//
//	UUID.V7 -> 0192f0a1-2b3c-7d4e-8f5a-6b7c8d9e0f1a (random)
func (UUID) V7() uuid.UUID {
	return uuid.NewV7()
}

// Version returns the version nibble of the piped UUID:
// e.g. 0 for the nil UUID, 4 for random and 7 for time-ordered ones.
//
// Signatures:
//
//	( value any ) -> int
//
// Examples:
//
//	UUID.Version ( UUID.Nil ) -> 0
//	UUID.Version ( UUID.V7 ) -> 7
func (UUID) Version(value any) int {
	return convert.ToInt(convert.ToUUID(value)[6] >> 4)
}

// Time returns the creation time embedded in a version 7 UUID,
// the zero time for other versions.
//
// Signatures:
//
//	( value any ) -> time.Time
//
// Examples:
//
//	UUID.Time ( UUID.V7 ) -> 2025-06-01 12:00:00 +0000 UTC (roughly now)
//	UUID.Time ( UUID.Nil ) -> 0001-01-01 00:00:00 +0000 UTC
func (ns UUID) Time(value any) time.Time {
	if u := convert.ToUUID(value); ns.IsV7(u) {
		return time.UnixMilli(int64(binary.BigEndian.Uint64(u[:8]) >> 16)).UTC()
	}

	return time.Time{}
}

// IsValid reports whether the piped value is a UUID: a [uuid.UUID],
// a 16-byte sequence, or a string parseable by [uuid.Parse].
//
// Signatures:
//
//	( value any ) -> bool
//
// Examples:
//
//	UUID.IsValid "0192f0a1-2b3c-7d4e-8f5a-6b7c8d9e0f1a" -> true
//	UUID.IsValid "not-a-uuid" -> false
func (UUID) IsValid(value any) bool {
	if value == nil {
		return false
	}

	if _, ok := value.(uuid.UUID); ok {
		return true
	}

	if rv := reflection.IndirectValue(value); rv.IsValid() {
		switch rv.Kind() {
		case reflect.Array, reflect.Slice:
			if rv.Len() == 16 && rv.Type().Elem().Kind() == reflect.Uint8 {
				return true
			}
		}
	}

	_, err := uuid.Parse(convert.ToString(value))

	return err == nil
}

// IsNil reports whether the piped value is a valid UUID equal
// to the nil UUID.
//
// Signatures:
//
//	( value any ) -> bool
//
// Examples:
//
//	UUID.IsNil "00000000-0000-0000-0000-000000000000" -> true
//	UUID.IsNil ( UUID.V4 ) -> false
func (ns UUID) IsNil(value any) bool {
	return ns.IsValid(value) && convert.ToUUID(value) == uuid.Nil()
}

// IsMax reports whether the piped value is a valid UUID equal
// to the max UUID.
//
// Signatures:
//
//	( value any ) -> bool
//
// Examples:
//
//	UUID.IsMax "ffffffff-ffff-ffff-ffff-ffffffffffff" -> true
//	UUID.IsMax ( UUID.Nil ) -> false
func (ns UUID) IsMax(value any) bool {
	return ns.IsValid(value) && convert.ToUUID(value) == uuid.Max()
}

// IsV4 reports whether the piped value is a version 4 UUID.
//
// Signatures:
//
//	( value any ) -> bool
//
// Examples:
//
//	UUID.IsV4 ( UUID.V4 ) -> true
//	UUID.IsV4 ( UUID.V7 ) -> false
func (ns UUID) IsV4(value any) bool {
	return ns.Version(value) == 4
}

// IsV7 reports whether the piped value is a version 7 UUID.
//
// Signatures:
//
//	( value any ) -> bool
//
// Examples:
//
//	UUID.IsV7 ( UUID.V7 ) -> true
//	UUID.IsV7 ( UUID.V4 ) -> false
func (ns UUID) IsV7(value any) bool {
	return ns.Version(value) == 7
}

// IsEqual reports whether the piped UUID equals other.
//
// Signatures:
//
//	( other any, value any ) -> bool
//
// Examples:
//
//	UUID.IsEqual ( UUID.Nil ) "00000000-0000-0000-0000-000000000000" -> true
func (UUID) IsEqual(other, value any) bool {
	return convert.ToUUID(value).Compare(convert.ToUUID(other)) == 0
}

// IsBefore reports whether the piped UUID sorts before other.
//
// Signatures:
//
//	( other any, value any ) -> bool
//
// Examples:
//
//	UUID.IsBefore ( UUID.Max ) ( UUID.Nil ) -> true
func (UUID) IsBefore(other, value any) bool {
	return convert.ToUUID(value).Compare(convert.ToUUID(other)) < 0
}

// IsAfter reports whether the piped UUID sorts after other.
//
// Signatures:
//
//	( other any, value any ) -> bool
//
// Examples:
//
//	UUID.IsAfter ( UUID.Nil ) ( UUID.Max ) -> true
func (UUID) IsAfter(other, value any) bool {
	return convert.ToUUID(value).Compare(convert.ToUUID(other)) > 0
}

// Is exposes the predicate methods of the UUID namespace as a map,
// so they can be passed as predicates.
//
// Examples:
//
//	List UUID.Nil "oops" | List.Filter UUID.Is.Nil -> [00000000-0000-0000-0000-000000000000]
//	List UUID.Nil UUID.Max | List.Filter UUID.Is.Equal UUID.Nil -> [00000000-0000-0000-0000-000000000000]
func (ns UUID) Is() template.FuncMap {
	return template.FuncMap{
		"Valid":  ns.IsValid,
		"Nil":    ns.IsNil,
		"Max":    ns.IsMax,
		"V4":     ns.IsV4,
		"V7":     ns.IsV7,
		"Equal":  ns.IsEqual,
		"Before": ns.IsBefore,
		"After":  ns.IsAfter,
	}
}
