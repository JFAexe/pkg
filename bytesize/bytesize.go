// Package bytesize provides an easy byte-size representation.
package bytesize

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"
)

// Bytesize represents byte size.
type Bytesize uint64

// Byte is a single byte.
const Byte Bytesize = 1

// Decimal amount of bytes.
const (
	Kilobyte = Byte * 1e3
	Megabyte = Byte * 1e6
	Gigabyte = Byte * 1e9
	Terabyte = Byte * 1e12
	Petabyte = Byte * 1e15
	Exabyte  = Byte * 1e18
)

// Binary amount of bytes.
const (
	Kibibyte = Byte << (10 * (iota + 1))
	Mebibyte
	Gibibyte
	Tebibyte
	Pebibyte
	Exbibyte
)

// Parse parses a byte size from a human-readable string.
//
// All whitespace is ignored. The numeric part must be a valid number
// literal accepted by [strconv.ParseFloat], which includes exponent
// notation (e.g. "1e3" is 1000 bytes) and underscores (e.g. "1_000");
// negative values are rejected. The suffix is case-insensitive. If the
// string contains no digits, it is treated as a bare suffix and the
// size of that unit is returned (e.g. "KB" yields [Kilobyte]).
//
// Supported units (decimal and binary):
//
//   - [Byte]
//   - [Kilobyte], [Kibibyte]
//   - [Megabyte], [Mebibyte]
//   - [Gigabyte], [Gibibyte]
//   - [Terabyte], [Tebibyte]
//   - [Petabyte], [Pebibyte]
//   - [Exabyte],  [Exbibyte]
//
// Supported suffix forms (per prefix, case-insensitive):
//
//   - kibibytes, kibibyte - long plural / long
//   - kibytes,   kibyte   - short prefix with byte
//   - kibis,     kibi     - long prefix plural / long prefix
//   - kibs,      kib      - short plural / short
//   - kis,       ki       - short prefix plural / short prefix
//
// A bare "B", "BYTE" or "BYTES" suffix (with or without a trailing "S")
// means bytes. An empty suffix (i.e. a number with no unit) also means
// bytes. The trailing "S" is stripped as part of plural-form handling,
// which means suffixes like "S" or "SB" are also accepted as bytes;
// do not rely on this.
//
// Returns an error on empty input, unparseable or negative number,
// unknown suffix, fractional bytes, or a value that does not fit
// into uint64. Note that values within 2048 of the uint64 upper
// bound may be rejected due to float64 rounding. Error messages
// quote the original input string.
func Parse(value string) (Bytesize, error) {
	if value = stripSpace(value); value == "" {
		return 0, fmt.Errorf("invalid input %#q", value)
	}

	sep := strings.LastIndexAny(value, ".0123456789")

	if sep == -1 {
		if unit := unitBySuffix(stripSuffix(value)); unit != 0 {
			return unit, nil
		}

		return 0, fmt.Errorf("invalid input %#q", value)
	}

	num := value[:sep+1]

	size, err := strconv.ParseFloat(num, 64)
	if err != nil {
		return 0, fmt.Errorf("can't parse %#q", num)
	}

	if size < 0 {
		return 0, fmt.Errorf("invalid size %#q", value)
	}

	var (
		suf  = value[sep+1:]
		unit = unitBySuffix(stripSuffix(suf))
	)

	if unit == 0 {
		return 0, fmt.Errorf("invalid suffix %#q", suf)
	}

	if unit > Byte {
		size *= float64(unit)
	}

	if size != math.Trunc(size) {
		return 0, fmt.Errorf("fractional bytes %#q are not allowed", value)
	}

	if size >= float64(1<<64) {
		return 0, fmt.Errorf("size %#q overflows", value)
	}

	return Bytesize(size), nil
}

// MustParse does the same thing as [Parse], but panics on error.
func MustParse(value string) Bytesize {
	result, err := Parse(value)
	if err != nil {
		panic(err)
	}

	return result
}

// IsValid checks whether string is a valid [Bytesize].
func IsValid(value string) bool {
	_, err := Parse(value)

	return err == nil
}

// ClosestDelimiter returns closest delimiter.
//
// If value is an exact multiple of its closest decimal delimiter, the decimal
// delimiter is used. Otherwise values that are exact multiples of [Kibibyte]
// use a binary delimiter. Remaining values use the closest decimal delimiter.
// Values below [Kibibyte], including zero, yield [Byte].
func ClosestDelimiter(value Bytesize) Bytesize {
	decimal := ClosestDecimalDelimiter(value)

	if value%decimal == 0 {
		return decimal
	}

	if value >= Kibibyte && value%Kibibyte == 0 {
		return ClosestBinaryDelimiter(value)
	}

	return decimal
}

// ClosestDecimalDelimiter returns closest decimal delimiter.
func ClosestDecimalDelimiter(value Bytesize) Bytesize {
	switch {
	case value >= Exabyte:
		return Exabyte
	case value >= Petabyte:
		return Petabyte
	case value >= Terabyte:
		return Terabyte
	case value >= Gigabyte:
		return Gigabyte
	case value >= Megabyte:
		return Megabyte
	case value >= Kilobyte:
		return Kilobyte
	default:
		return Byte
	}
}

// ClosestBinaryDelimiter returns closest binary delimiter.
func ClosestBinaryDelimiter(value Bytesize) Bytesize {
	switch {
	case value >= Exbibyte:
		return Exbibyte
	case value >= Pebibyte:
		return Pebibyte
	case value >= Tebibyte:
		return Tebibyte
	case value >= Gibibyte:
		return Gibibyte
	case value >= Mebibyte:
		return Mebibyte
	case value >= Kibibyte:
		return Kibibyte
	default:
		return Byte
	}
}

// UnitBySuffix returns unit size by suffix.
//
// The suffix is case-insensitive; a trailing "S" (plural form) is
// ignored. Accepts the short forms ("K", "KI", "KIB", ...) and the
// long forms ("KILO", "KIBI", "KIBIBYTE", "KIBIBYTES", ...), see
// [Parse] for the full list.
//
// Returns 0 if suffix is not supported.
func UnitBySuffix(suf string) Bytesize {
	return unitBySuffix(stripSuffix(stripSpace(suf)))
}

func unitBySuffix(suf string) Bytesize {
	switch suf {
	case "EXBI", "EI":
		return Exbibyte
	case "EXA", "E":
		return Exabyte
	case "PEBI", "PI":
		return Pebibyte
	case "PETA", "P":
		return Petabyte
	case "TEBI", "TI":
		return Tebibyte
	case "TERA", "T":
		return Terabyte
	case "GIBI", "GI":
		return Gibibyte
	case "GIGA", "G":
		return Gigabyte
	case "MEBI", "MI":
		return Mebibyte
	case "MEGA", "M":
		return Megabyte
	case "KIBI", "KI":
		return Kibibyte
	case "KILO", "K":
		return Kilobyte
	case "B", "":
		return Byte
	default:
		return 0
	}
}

// LongSuffix returns the long name of the closest delimiter for unit.
//
// The closest delimiter is selected with [ClosestDelimiter], so values such
// as 2048 yield "Kibibyte" even though 2048 is not itself a unit constant.
func LongSuffix(unit Bytesize) string {
	switch ClosestDelimiter(unit) {
	case Exbibyte:
		return "Exbibyte"
	case Exabyte:
		return "Exabyte"
	case Pebibyte:
		return "Pebibyte"
	case Petabyte:
		return "Petabyte"
	case Tebibyte:
		return "Tebibyte"
	case Terabyte:
		return "Terabyte"
	case Gibibyte:
		return "Gibibyte"
	case Gigabyte:
		return "Gigabyte"
	case Mebibyte:
		return "Mebibyte"
	case Megabyte:
		return "Megabyte"
	case Kibibyte:
		return "Kibibyte"
	case Kilobyte:
		return "Kilobyte"
	default:
		return "Byte"
	}
}

// ShortSuffix returns the short suffix of the closest delimiter for unit.
//
// The closest delimiter is selected with [ClosestDelimiter], so values such
// as 2048 yield "KiB" even though 2048 is not itself a unit constant.
func ShortSuffix(unit Bytesize) string {
	switch ClosestDelimiter(unit) {
	case Exbibyte:
		return "EiB"
	case Exabyte:
		return "EB"
	case Pebibyte:
		return "PiB"
	case Petabyte:
		return "PB"
	case Tebibyte:
		return "TiB"
	case Terabyte:
		return "TB"
	case Gibibyte:
		return "GiB"
	case Gigabyte:
		return "GB"
	case Mebibyte:
		return "MiB"
	case Megabyte:
		return "MB"
	case Kibibyte:
		return "KiB"
	case Kilobyte:
		return "KB"
	default:
		return "B"
	}
}

// Into converts the [Bytesize] value into its ratio relative to another [Bytesize].
//
// If unit is zero, returns +Inf for non-zero value and NaN for zero value.
func (b Bytesize) Into(unit Bytesize) float64 {
	return float64(b) / float64(unit)
}

// Unit returns the closest unit name for the value.
//
// When long is true, the full unit name is returned; otherwise the short
// suffix is used.
func (b Bytesize) Unit(long bool) string {
	unit := ClosestDelimiter(b)

	if long {
		return LongSuffix(unit)
	}

	return ShortSuffix(unit)
}

// Split returns the value expressed in the closest unit together with that
// unit.
//
// The value is the ratio of b to the returned unit; use [Bytesize.Unit] or
// [Bytesize.Format] to render the unit name.
func (b Bytesize) Split() (value float64, unit Bytesize) {
	unit = ClosestDelimiter(b)

	return b.Into(unit), unit
}

// Format formats the value with the given precision, unit and form.
//
// A zero or unsupported unit selects the closest delimiter. precision is the
// number of significant digits to display; non-positive values format the
// number as a rounded integer. When long is true, the full unit name is used
// and pluralized unless the value is exactly one unit.
func (b Bytesize) Format(precision int, unit Bytesize, long bool) string {
	switch unit {
	case Byte, Kilobyte, Kibibyte, Megabyte, Mebibyte, Gigabyte, Gibibyte, Terabyte, Tebibyte, Petabyte, Pebibyte, Exabyte, Exbibyte:
	default:
		unit = ClosestDelimiter(b)
	}

	var (
		suf string

		num = b.Into(unit)
	)

	if long {
		suf = " " + LongSuffix(unit)

		if num != 1.0 {
			suf += "s"
		}
	} else {
		suf = ShortSuffix(unit)
	}

	if num == 0 {
		return "0" + suf
	}

	var number string

	if precision <= 0 {
		number = strconv.FormatFloat(math.Round(num), 'f', 0, 64)
	} else {
		var (
			exp   = int(math.Floor(math.Log10(math.Abs(num))))
			scale = math.Pow(10, float64(precision-1-exp))
		)

		number = strconv.FormatFloat(math.Round(num*scale)/scale, 'f', max(precision-1-exp, 0), 64)
	}

	if strings.ContainsRune(number, '.') {
		number = strings.TrimRight(number, "0")
		number = strings.TrimSuffix(number, ".")
	}

	return number + suf
}

// String returns the [Bytesize] in a default human-readable form.
func (b Bytesize) String() string {
	return b.Format(2, 0, false)
}

// Get returns the [Bytesize] value as an any.
func (b Bytesize) Get() any {
	return b
}

// Set parses the given string as [Bytesize].
//
// Parsing behavior is the same as [Parse].
func (b *Bytesize) Set(s string) error {
	result, err := Parse(s)
	if err != nil {
		return err
	}

	*b = result

	return nil
}

// MarshalText serializes the [Bytesize] into its default string representation.
func (b Bytesize) MarshalText() ([]byte, error) {
	return []byte(b.String()), nil
}

// UnmarshalText parses the given text as a [Bytesize] value.
func (b *Bytesize) UnmarshalText(text []byte) error {
	return b.Set(string(text))
}

func stripSuffix(str string) string {
	str = strings.ToUpper(str)
	str = strings.TrimSuffix(str, "S")
	str = strings.TrimSuffix(str, "BYTE")
	str = strings.TrimSuffix(str, "B")

	return str
}

func stripSpace(str string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}

		return r
	}, str)
}
