package funcs

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math"
	"math/big"
	"reflect"
	"slices"
	"strings"

	"github.com/JFAexe/pkg/convert"
	"github.com/JFAexe/pkg/reflection"
	"github.com/JFAexe/pkg/template"
)

var (
	// ErrRandomExhausted is the base error of random generation failures.
	ErrRandomExhausted = errors.New("random generation failed")
	// ErrRandomFailed is reported when [crypto/rand] cannot be read.
	ErrRandomFailed = errors.New("failed to read crypto/rand")
	// ErrUpperNegativeOrZero is reported for a non-positive upper boundary.
	ErrUpperNegativeOrZero = errors.New("upper boundary must be greater than 0")
	// ErrLowerGreaterEqual is reported when the boundaries do not enclose
	// a range.
	ErrLowerGreaterEqual = errors.New("lower boundary must be less than upper boundary")
	// ErrRangeTooLarge is reported when the requested range cannot be
	// represented.
	ErrRangeTooLarge = errors.New("range is too large")
)

var one = big.NewInt(1)

// RandomNamespace returns a function map exposing the [Random] namespace
// as "random".
func RandomNamespace() template.FuncMap {
	return template.FuncMap{
		"random": Namespace[Random](),
	}
}

// RandomFunctions returns a function map binding every [Random] method
// under the "random" prefix.
func RandomFunctions() template.FuncMap {
	return NamespaceFunctions[Random]("random")
}

// Random provides cryptographically secure random values.
//
// All randomness comes from [crypto/rand]; the results cannot be seeded
// or repeated. Boundaries are half-open unless stated otherwise:
// the lower bound is included, the upper bound is not.
type Random struct{}

// Pick returns a random element.
//
// With a single argument the elements are taken from its slice or array
// elements, map values or exported struct fields. Otherwise every argument
// is a candidate; a single scalar argument is its own candidate. An empty
// selection is an error.
//
// Signatures:
//
//	( values ...any ) -> any
//
// Examples:
//
//	Random.Pick "a" "b" "c" -> a (one of the arguments)
//	List 1 2 3 | Random.Pick -> 2 (one of the elements)
func (Random) Pick(args ...any) (any, error) {
	if len(args) == 1 {
		rv := reflection.IndirectValue(args[0])
		if !rv.IsValid() {
			return nil, fmt.Errorf("%w: expected non-empty list, or map, or struct, or ...any", ErrValueRequired)
		}

		var values []any

		switch rv.Kind() {
		case reflect.Struct:
			values = make([]any, 0, rv.NumField())

			for _, field := range reflection.Fields(rv) {
				values = append(values, field.Interface())
			}
		case reflect.Map:
			values = make([]any, 0, rv.Len())

			for iter := rv.MapRange(); iter.Next(); {
				values = append(values, iter.Value().Interface())
			}
		case reflect.Array, reflect.Slice:
			values = make([]any, rv.Len())

			for i := range rv.Len() {
				values[i] = rv.Index(i).Interface()
			}
		default:
			values = convert.ToAnySlice(rv.Interface())
		}

		args = values
	}

	if len(args) == 0 {
		return nil, fmt.Errorf("%w: expected non-empty list, or map, or struct, or ...any", ErrValueRequired)
	}

	idx, err := randomInt64(int64(len(args)), false)
	if err != nil {
		return nil, err
	}

	return args[idx], nil
}

// Shuffle returns the elements of the piped value converted to a list
// in random order.
//
// Signatures:
//
//	( items any ) -> []any
//
// Examples:
//
//	List 1 2 3 | Random.Shuffle -> [2 3 1] (any order)
func (Random) Shuffle(items any) ([]any, error) {
	out := convert.ToAnySlice(items)

	for i := len(out) - 1; i > 0; i-- {
		j, err := randomInt64(int64(i+1), false)
		if err != nil {
			return nil, err
		}

		out[i], out[j] = out[j], out[i]
	}

	return out, nil
}

// Int returns a random integer.
//
// With no arguments the range is [0, MaxInt64); with one argument it is
// [0, upper). Two or more arguments define the range between the smallest
// and largest of them. Boundaries are validated: a non-positive upper, an
// empty range or an unrepresentable range is an error.
//
// Signatures:
//
//	( ) -> int64
//	( upper int ) -> int64
//	( bounds ...int ) -> int64
//
// Examples:
//
//	Random.Int 6 -> 3 (in [0, 6))
//	Random.Int 1 7 -> 4 (in [1, 7))
func (Random) Int(args ...any) (int64, error) {
	return randomInt64Range(convert.ToInt64Slice(args), false)
}

// IntInclusive returns a random integer with an inclusive upper
// boundary.
//
// The range rules are the same as in [Random.Int], except the upper
// bound may be returned.
//
// Signatures:
//
//	( ) -> int64
//	( upper int ) -> int64
//	( lower int, upper int ) -> int64
//
// Examples:
//
//	Random.IntInclusive 1 6 -> 4 (in [1, 6])
func (Random) IntInclusive(args ...any) (int64, error) {
	return randomInt64Range(convert.ToInt64Slice(args), true)
}

// Float returns a random float64.
//
// With no arguments the range is [0, 1); with one argument it is [0, upper).
// Two or more arguments define the range between the smallest and largest
// of them.
//
// Signatures:
//
//	( ) -> float64
//	( upper float64 ) -> float64
//	( bounds ...float64 ) -> float64
//
// Examples:
//
//	Random.Float -> 0.42 (in [0, 1))
//	Random.Float 10 -> 4.2 (in [0, 10))
func (Random) Float(args ...any) (float64, error) {
	return randomFloat64Range(convert.ToFloat64Slice(args), false)
}

// FloatInclusive returns a random float64 with an inclusive upper
// boundary, so 1 can be returned for the full range.
//
// Signatures:
//
//	( ) -> float64
//	( upper float64 ) -> float64
//	( lower float64, upper float64 ) -> float64
//
// Examples:
//
//	Random.FloatInclusive -> 0.42 (in [0, 1])
func (Random) FloatInclusive(args ...any) (float64, error) {
	return randomFloat64Range(convert.ToFloat64Slice(args), true)
}

// Bool returns a random boolean.
//
// The optional argument is the probability of true, from 0 to 1;
// without it both outcomes are equally likely.
//
// Signatures:
//
//	( ) -> bool
//	( probability float64 ) -> bool
//
// Examples:
//
//	Random.Bool -> true (50% chance)
//	Random.Bool 0.9 -> true (90% chance)
func (Random) Bool(args ...any) (bool, error) {
	switch fs := convert.ToFloat64Slice(args); len(fs) {
	case 0:
		return randomBool(0.5)
	default:
		return randomBool(fs[len(fs)-1])
	}
}

// String returns a random string of the given length.
//
// The characters are taken from the default set of letters, digits,
// dots and underscores ([a-zA-Z0-9._-]) unless overridden: a character
// class pattern such as "[a-f0-9]" or a Unicode class such as "\\p{L}"
// expands into its runes, any other non-regex argument is used as
// the literal set of runes. Two arguments define an inclusive range
// of runes.
//
// Signatures:
//
//	( length int ) -> string
//	( length int, charset any ) -> string
//	( length int, lower any, upper any ) -> string
//
// Examples:
//
//	Random.String 8 -> a_9bX2.q1 (from [a-zA-Z0-9._-])
//	Random.String 4 "abc" -> abca
//	Random.String 4 "a" "f" -> acdf
func (Random) String(length any, args ...any) (_ string, err error) {
	var set []rune

	switch len(args) {
	case 0:
		if set, err = runeCachedRegexSet("[a-zA-Z0-9._-]"); err != nil {
			return "", err
		}
	case 1:
		if set, err = runeCachedRegexSet(convert.ToString(args[0])); err != nil {
			set = convert.ToRuneSlice(args[0])
		}
	default:
		set = runeCachedRangeSet(args[0], args[1])
	}

	return randomString(convert.ToInt64(length), set)
}

// ASCII returns a random string of ASCII characters.
//
// Signatures:
//
//	( length int ) -> string
//
// Examples:
//
//	Random.ASCII 4 -> a#b2
func (Random) ASCII(length any) (string, error) {
	set, err := runeCachedRegexSet("[[:ascii:]]")
	if err != nil {
		return "", err
	}

	return randomString(convert.ToInt64(length), set)
}

// Alpha returns a random string of letters.
//
// Signatures:
//
//	( length int ) -> string
//
// Examples:
//
//	Random.Alpha 4 -> aBcD
func (Random) Alpha(length any) (string, error) {
	set, err := runeCachedRegexSet("[[:alpha:]]")
	if err != nil {
		return "", err
	}

	return randomString(convert.ToInt64(length), set)
}

// Numeric returns a random string of digits.
//
// Signatures:
//
//	( length int ) -> string
//
// Examples:
//
//	Random.Numeric 4 -> 0429
func (Random) Numeric(length any) (string, error) {
	set, err := runeCachedRegexSet("[[:digit:]]")
	if err != nil {
		return "", err
	}

	return randomString(convert.ToInt64(length), set)
}

// AlphaNumeric returns a random string of letters and digits.
//
// Signatures:
//
//	( length int ) -> string
//
// Examples:
//
//	Random.AlphaNumeric 4 -> a9b2
func (Random) AlphaNumeric(length any) (string, error) {
	set, err := runeCachedRegexSet("[[:alnum:]]")
	if err != nil {
		return "", err
	}

	return randomString(convert.ToInt64(length), set)
}

// Hex returns a random string of hexadecimal digits.
//
// Signatures:
//
//	( length int ) -> string
//
// Examples:
//
//	Random.Hex 8 -> 0a4f9d2b
func (Random) Hex(length any) (string, error) {
	set, err := runeCachedRegexSet("[[:xdigit:]]")
	if err != nil {
		return "", err
	}

	return randomString(convert.ToInt64(length), set)
}

// Graphic returns a random string of graphic (printable) characters.
//
// Signatures:
//
//	( length int ) -> string
//
// Examples:
//
//	Random.Graphic 4 -> a~9B
func (Random) Graphic(length any) (string, error) {
	set, err := runeCachedRegexSet("[[:graph:]]")
	if err != nil {
		return "", err
	}

	return randomString(convert.ToInt64(length), set)
}

func randomInt64Range(args []int64, inclusive bool) (int64, error) {
	switch len(args) {
	case 0:
		return randomInt64(math.MaxInt64, inclusive)
	case 1:
		upper := args[0]

		value, err := randomInt64(upper, inclusive)
		if err != nil {
			return 0, fmt.Errorf("%w: upper=%d", err, upper)
		}

		return value, nil
	default:
		var (
			lower = slices.Min(args)
			upper = slices.Max(args)
		)

		if d := uint64(upper) - uint64(lower); d > math.MaxInt64 {
			return 0, ErrRangeTooLarge
		}

		if !inclusive && lower == upper {
			return 0, fmt.Errorf("%w: lower=%d upper=%d", ErrLowerGreaterEqual, lower, upper)
		}

		offset, err := randomInt64(upper-lower, inclusive)
		if err != nil {
			return 0, fmt.Errorf("%w: lower=%d upper=%d", err, lower, upper)
		}

		return lower + offset, nil
	}
}

func randomFloat64Range(args []float64, inclusive bool) (float64, error) {
	switch len(args) {
	case 0:
		return randomFloat64(inclusive)
	case 1:
		upper := args[0]

		value, err := randomFloat64(inclusive)
		if err != nil {
			return 0, fmt.Errorf("%w: upper=%f", err, upper)
		}

		return value * upper, nil
	default:
		var (
			lower = slices.Min(args)
			upper = slices.Max(args)
			diff  = upper - lower
		)

		if math.IsInf(diff, 1) || math.IsNaN(diff) {
			return 0, ErrRangeTooLarge
		}

		if !inclusive && lower == upper {
			return 0, fmt.Errorf("%w: lower=%f upper=%f", ErrLowerGreaterEqual, lower, upper)
		}

		offset, err := randomFloat64(inclusive)
		if err != nil {
			return 0, fmt.Errorf("%w: lower=%f upper=%f", err, lower, upper)
		}

		return lower + offset*(upper-lower), nil
	}
}

func randomInt64(n int64, inclusive bool) (int64, error) {
	if n < 0 || (n == 0 && !inclusive) {
		return 0, ErrUpperNegativeOrZero
	}

	upper := big.NewInt(int64(n))

	if inclusive {
		upper.Add(upper, one)
	}

	value, err := rand.Int(rand.Reader, upper)
	if err != nil {
		return 0, fmt.Errorf("%w: %w", ErrRandomFailed, err)
	}

	return value.Int64(), nil
}

func randomFloat64(inclusive bool) (float64, error) {
	upper := new(big.Int).Lsh(one, 53)

	if inclusive {
		upper.Add(upper, one)
	}

	value, err := rand.Int(rand.Reader, upper)
	if err != nil {
		return 0, fmt.Errorf("%w: %w", ErrRandomFailed, err)
	}

	return float64(value.Int64()) / float64(1<<53), nil
}

func randomBool(p float64) (bool, error) {
	if p <= 0.0 {
		return false, nil
	}

	if p >= 1.0 {
		return true, nil
	}

	float, err := randomFloat64(false)
	if err != nil {
		return false, err
	}

	return float < p, nil
}

func randomString(length int64, set []rune) (string, error) {
	if length = convert.Clamp(length, 0, maxRangeLength); len(set) == 0 || length == 0 {
		return "", nil
	}

	var (
		setLen = len(set)
		width  = 1
	)

	for 1<<(8*width) < setLen {
		width++
	}

	var (
		wordMax = uint64(1) << (8 * width)
		lim     = wordMax - wordMax%uint64(setLen)

		builder strings.Builder
		buf     = make([]byte, 64*width)
		pos     = len(buf)
	)

	builder.Grow(int(length) * 4)

	for i := int64(0); i < length; {
		if pos+width > len(buf) {
			if _, err := rand.Read(buf); err != nil {
				return "", err
			}

			pos = 0
		}

		var word uint64

		for k := range width {
			word = word<<8 | uint64(buf[pos+k])
		}

		pos += width

		if word < lim {
			builder.WriteRune(set[int(word%uint64(setLen))])

			i++
		}
	}

	return builder.String(), nil
}
