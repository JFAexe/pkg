package funcs

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/JFAexe/pkg/bytesize"
	"github.com/JFAexe/pkg/convert"
	"github.com/JFAexe/pkg/template"
)

// BytesizeNamespace returns a function map exposing the [Bytesize] namespace
// as "bytesize".
func BytesizeNamespace() template.FuncMap {
	return template.FuncMap{
		"bytesize": Namespace[Bytesize](),
	}
}

// BytesizeFunctions returns a function map binding every [Bytesize] method
// under the "bytesize" prefix.
func BytesizeFunctions() template.FuncMap {
	return NamespaceFunctions[Bytesize]("bytesize")
}

// Bytesize provides functions for parsing, formatting and converting byte
// sizes.
//
// Values are converted with [convert.ToBytesize]: strings such as "1 KiB",
// numbers of bytes and other convertible values are accepted. Invalid input
// becomes zero bytes rather than an error.
type Bytesize struct{}

// Units returns a map of byte units keyed by unit name.
//
// Examples:
//
//	Bytesize.Units.Kilobyte -> 1KB
//	Bytesize.Units.Mebibyte -> 1MiB
func (Bytesize) Units() map[string]bytesize.Bytesize {
	return map[string]bytesize.Bytesize{
		"Byte":     bytesize.Byte,
		"Kilobyte": bytesize.Kilobyte,
		"Kibibyte": bytesize.Kibibyte,
		"Megabyte": bytesize.Megabyte,
		"Mebibyte": bytesize.Mebibyte,
		"Gigabyte": bytesize.Gigabyte,
		"Gibibyte": bytesize.Gibibyte,
		"Terabyte": bytesize.Terabyte,
		"Tebibyte": bytesize.Tebibyte,
		"Petabyte": bytesize.Petabyte,
		"Pebibyte": bytesize.Pebibyte,
		"Exabyte":  bytesize.Exabyte,
		"Exbibyte": bytesize.Exbibyte,
	}
}

// IsValid reports whether the piped value can be parsed as a byte size.
//
// The value is converted to a string and checked with the same rules as the
// bytesize parser: whitespace is ignored, suffixes are case-insensitive, and
// a bare number means bytes.
//
// Signatures:
//
//	( value any ) -> bool
//
// Examples:
//
//	Bytesize.IsValid "1 KiB" -> true
//	Bytesize.IsValid 1024 -> true
//	Bytesize.IsValid "nope" -> false
func (Bytesize) IsValid(value any) bool {
	return bytesize.IsValid(convert.ToString(value))
}

// IsDecimal reports whether the closest unit for the piped value is a
// decimal unit: Byte, Kilobyte, Megabyte, Gigabyte, Terabyte, Petabyte or
// Exabyte.
//
// Byte belongs to both unit families, so values below one kilobyte report
// true for both checks.
//
// Signatures:
//
//	( value any ) -> bool
//
// Examples:
//
//	Bytesize.IsDecimal 1000 -> true
//	Bytesize.IsDecimal 4096 -> false
func (Bytesize) IsDecimal(value any) bool {
	var (
		b = convert.ToBytesize(value)
		u = bytesize.ClosestDelimiter(b)
	)

	return u == bytesize.Byte || u == bytesize.ClosestDecimalDelimiter(b)
}

// IsBinary reports whether the closest unit for the piped value is a binary
// unit: Byte, Kibibyte, Mebibyte, Gibibyte, Tebibyte, Pebibyte or Exbibyte.
//
// Byte belongs to both unit families, so values below one kilobyte report
// true for both checks.
//
// Signatures:
//
//	( value any ) -> bool
//
// Examples:
//
//	Bytesize.IsBinary 1000 -> false
//	Bytesize.IsBinary "1 MiB" -> true
func (Bytesize) IsBinary(value any) bool {
	var (
		b = convert.ToBytesize(value)
		u = bytesize.ClosestDelimiter(b)
	)

	return u == bytesize.Byte || u != bytesize.ClosestDecimalDelimiter(b)
}

// Into returns the piped byte size as a ratio of the given unit.
//
// Both arguments are converted with [convert.ToBytesize]. A zero unit yields
// +Inf for a non-zero size and NaN for zero.
//
// Signatures:
//
//	( other any, value any ) -> float64
//
// Examples:
//
//	Bytesize.Into "1 KiB" 2048 -> 2
//	"2 KiB" | Bytesize.Into "1 KiB" -> 2
func (Bytesize) Into(other, value any) float64 {
	return convert.ToBytesize(value).Into(convert.ToBytesize(other))
}

// Unit returns the closest unit name for the piped byte size.
//
// When long is true, the full unit name is returned; otherwise the short
// suffix is used.
//
// Signatures:
//
//	( value any ) -> string
//	( long bool, value any ) -> string
//
// Examples:
//
//	Bytesize.Unit "10 KiB" -> KiB
//	Bytesize.Unit true "10 KiB" -> Kibibyte
//	Bytesize.Unit false "1 MB" -> MB
func (Bytesize) Unit(args ...any) string {
	var (
		value bytesize.Bytesize
		long  bool
	)

	if len(args) > 0 {
		item, rest := popOne(args)

		if value = convert.ToBytesize(item); value == 0 {
			if raw, ok := item.(string); ok {
				if unit := bytesizeUnitFromSuffix(raw); unit != 0 {
					value = unit
				}
			}
		}

		if len(rest) > 0 {
			long = convert.ToBool(rest[0])
		}
	}

	return value.Unit(long)
}

// Format formats the piped byte size with the given precision, unit and form.
//
// precision is the number of significant digits. An empty or unknown unit
// falls back to the closest delimiter. When long is true, the full unit name
// is used and pluralized unless the value is exactly one unit.
//
// Signatures:
//
//	( long any, unit any, precision any, value any ) -> string
//
// Examples:
//
//	Bytesize.Format false "KB" 2 2048 -> 2KB
//	Bytesize.Format true "KiB" 2 2048 -> 2 Kibibytes
//	Bytesize.Format false "" 2 1000 -> 1KB
func (Bytesize) Format(long, unit, precision, value any) string {
	return convert.ToBytesize(value).Format(convert.ToInt(precision), convert.ToBytesize(unit), convert.ToBool(long))
}

// Delimiter returns the closest unit for the piped byte size.
//
// If the value is an exact multiple of its closest decimal unit, a decimal
// unit is used. Otherwise values that are exact multiples of one kibibyte use
// binary units. Remaining values use the closest decimal unit. Values below
// one kilobyte, including zero, yield Byte.
//
// Signatures:
//
//	( value any ) -> bytesize.Bytesize
//
// Examples:
//
//	Bytesize.Delimiter 1000 -> 1KB
//	Bytesize.Delimiter 1024 -> 1KiB
//	Bytesize.Delimiter 10240 -> 1KiB
//	Bytesize.Delimiter "1 TB" -> 1TB
//	Bytesize.Delimiter "100000 TiB" -> 1PiB
func (Bytesize) Delimiter(value any) bytesize.Bytesize {
	return bytesize.ClosestDelimiter(convert.ToBytesize(value))
}

// DecimalDelimiter returns the closest decimal unit for the piped
// byte size: Byte, Kilobyte, Megabyte, Gigabyte, Terabyte, Petabyte or
// Exabyte.
//
// Values below one kilobyte, including zero, yield Byte.
//
// Signatures:
//
//	( value any ) -> bytesize.Bytesize
//
// Examples:
//
//	Bytesize.DecimalDelimiter 1000 -> 1KB
//	Bytesize.DecimalDelimiter 1024 -> 1KB
func (Bytesize) DecimalDelimiter(value any) bytesize.Bytesize {
	return bytesize.ClosestDecimalDelimiter(convert.ToBytesize(value))
}

// BinaryDelimiter returns the closest binary unit for the piped byte
// size: Byte, Kibibyte, Mebibyte, Gibibyte, Tebibyte, Pebibyte or Exbibyte.
//
// Values below one kibibyte, including zero, yield Byte.
//
// Signatures:
//
//	( value any ) -> bytesize.Bytesize
//
// Examples:
//
//	Bytesize.BinaryDelimiter 1000 -> 1B
//	Bytesize.BinaryDelimiter 1024 -> 1KiB
func (Bytesize) BinaryDelimiter(value any) bytesize.Bytesize {
	return bytesize.ClosestBinaryDelimiter(convert.ToBytesize(value))
}

// BySuffix returns the byte unit for a suffix such as "K", "KB", "KI",
// "KiB", "KILO" or "KIBI".
//
// The lookup is case-insensitive and accepts a trailing "B". Unknown and
// empty suffixes return Byte.
//
// Signatures:
//
//	( value any ) -> bytesize.Bytesize
//
// Examples:
//
//	Bytesize.BySuffix "KB" -> 1KB
//	Bytesize.BySuffix "KiB" -> 1KiB
//	Bytesize.BySuffix "nope" -> 1B
func (Bytesize) BySuffix(value any) bytesize.Bytesize {
	return max(bytesize.Byte, bytesize.UnitBySuffix(convert.ToString(value)))
}

// LongSuffix returns the long name of the closest unit for the piped value.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	Bytesize.LongSuffix "KiB" -> Kibibyte
//	Bytesize.LongSuffix 2048 -> Kibibyte
//	Bytesize.LongSuffix 1000 -> Kilobyte
func (Bytesize) LongSuffix(value any) string {
	return bytesize.LongSuffix(convert.ToBytesize(value))
}

// ShortSuffix returns the short suffix of the closest unit for the piped
// value.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	Bytesize.ShortSuffix "KiB" -> KiB
//	Bytesize.ShortSuffix 2048 -> KiB
//	Bytesize.ShortSuffix 1000 -> KB
func (Bytesize) ShortSuffix(value any) string {
	return bytesize.ShortSuffix(convert.ToBytesize(value))
}

// Is exposes the predicate methods of the Bytesize namespace as a map, so
// they can be passed as predicates, e.g. to List.Filter.
//
// Examples:
//
//	Bytesize.Is.Valid "1 KiB" -> true
//	List "1 KiB" "nope" | List.Filter Bytesize.Is.Valid -> [1 KiB]
func (ns Bytesize) Is() template.FuncMap {
	return template.FuncMap{
		"Valid":   ns.IsValid,
		"Decimal": ns.IsDecimal,
		"Binary":  ns.IsBinary,
	}
}

func bytesizeUnitFromSuffix(value string) bytesize.Bytesize {
	value = strings.TrimSpace(value)

	i := len(value)

	for i > 0 {
		r, size := utf8.DecodeLastRuneInString(value[:i])
		if !unicode.IsLetter(r) {
			break
		}

		i -= size
	}

	if i == len(value) {
		return 0
	}

	return bytesize.UnitBySuffix(value[i:])
}
