package funcs

import (
	"fmt"
	"math"
	"slices"

	"github.com/JFAexe/pkg/convert"
	"github.com/JFAexe/pkg/template"
)

// MathNamespace returns a function map exposing the [Math] namespace
// as "math".
func MathNamespace() template.FuncMap {
	return template.FuncMap{
		"math": Namespace[Math](),
	}
}

// MathFunctions returns a function map binding every [Math] method under
// the "math" prefix.
func MathFunctions() template.FuncMap {
	var ns Math

	return NamespaceFunctions("math", ns)
}

// Math provides arithmetic functions.
//
// Arguments are converted with [convert.ToFloat64], so numbers, strings
// and booleans are accepted. Invalid or missing values fall back to
// zero, results are always float64.
type Math struct{}

// Add returns the sum of the values.
//
// Lists are flattened, so both separate arguments and a single list
// are summed.
//
// Signatures:
//
//	( values ...any ) -> float64
//
// Examples:
//
//	Math.Add 1 2 3 -> 6
//	Math.Add ( List 1 2 ) 3 -> 6
//	1 | Math.Add 2 -> 3
func (Math) Add(values ...any) float64 {
	var sum float64

	for _, v := range values {
		for _, num := range convert.ToFloat64Slice(v) {
			sum += num
		}
	}

	return sum
}

// Sub returns the piped value minus y.
//
// Signatures:
//
//	( y any, x any ) -> float64
//
// Examples:
//
//	Math.Sub 3 10 -> 7
//	10 | Math.Sub 3 -> 7
func (Math) Sub(y, x any) float64 {
	return convert.ToFloat64(x) - convert.ToFloat64(y)
}

// Mul returns the product of the values.
//
// Lists are flattened. Without values 0 is returned.
//
// Signatures:
//
//	( values ...any ) -> float64
//
// Examples:
//
//	Math.Mul 2 3 4 -> 24
//	2 | Math.Mul 3 -> 6
func (Math) Mul(values ...any) float64 {
	var (
		res   = 1.0
		count = 0
	)

	for _, v := range values {
		for _, num := range convert.ToFloat64Slice(v) {
			res *= num

			count++
		}
	}

	if count == 0 {
		return 0
	}

	return res
}

// Div returns the piped value divided by y.
//
// Division by zero yields 0.
//
// Signatures:
//
//	( y any, x any ) -> float64
//
// Examples:
//
//	Math.Div 4 20 -> 5
//	20 | Math.Div 4 -> 5
//	10 | Math.Div 4 -> 2.5
func (Math) Div(y, x any) float64 {
	yf := convert.ToFloat64(y)

	if yf == 0 {
		return 0
	}

	return convert.ToFloat64(x) / yf
}

// Pow returns the piped value raised to the power of y.
//
// Signatures:
//
//	( y any, x any ) -> float64
//
// Examples:
//
//	Math.Pow 2 10 -> 100
//	10 | Math.Pow 2 -> 100
func (Math) Pow(y, x any) float64 {
	var (
		xf = convert.ToFloat64(x)
		yf = convert.ToFloat64(y)
	)

	if math.IsNaN(xf) || math.IsInf(yf, 0) {
		return 0
	}

	if yf == 0 {
		return 1
	}

	return math.Pow(xf, yf)
}

// Mod returns the floating-point remainder of the piped value
// divided by y; the result has the sign of x.
//
// Division by zero yields 0.
//
// Signatures:
//
//	( y any, x any ) -> float64
//
// Examples:
//
//	Math.Mod 3 10 -> 1
//	Math.Mod 3 -10 -> -1
func (Math) Mod(y, x any) float64 {
	var (
		xf = convert.ToFloat64(x)
		yf = convert.ToFloat64(y)
	)

	if yf == 0 || math.IsNaN(xf) || math.IsInf(yf, 0) {
		return 0
	}

	return math.Mod(xf, yf)
}

// Rem returns the IEEE 754 remainder of the piped value divided by y,
// rounding to the nearest even multiple.
//
// Unlike [Math.Mod] the result can be negative when x is closer
// to the next multiple of y.
//
// Signatures:
//
//	( y any, x any ) -> float64
//
// Examples:
//
//	Math.Rem 3 10 -> 1
//	Math.Rem 3 5 -> -1
func (Math) Rem(y, x any) float64 {
	var (
		xf = convert.ToFloat64(x)
		yf = convert.ToFloat64(y)
	)

	if yf == 0 || math.IsNaN(xf) || math.IsInf(yf, 0) {
		return 0
	}

	return math.Remainder(xf, yf)
}

// Round rounds the piped value to precision decimal places.
//
// With one argument the value is rounded to an integer.
// Returns an error when no value is provided or more than two
// arguments are given.
//
// Signatures:
//
//	( value any ) -> float64
//	( precision int, value any ) -> float64
//
// Examples:
//
//	Math.Round 3.7 -> 4
//	Math.Round 2 3.14159 -> 3.14
//	3.14159 | Math.Round 3 -> 3.142
func (Math) Round(args ...any) (float64, error) {
	var (
		v float64
		p int
	)

	switch len(args) {
	case 0:
		return 0, fmt.Errorf("%w: value, or precision, value", ErrValueRequired)
	case 1:
		v = convert.ToFloat64(args[0])
	case 2:
		v = convert.ToFloat64(args[1])
		p = convert.ToInt(args[0])
	default:
		return 0, fmt.Errorf("%w: max is 2", ErrTooManyArguments)
	}

	pow := math.Pow(10, convert.SafeIntToFloat64(p))

	if math.IsInf(pow, 0) || pow == 0 {
		return v, nil
	}

	return math.Round(v*pow) / pow, nil
}

// Floor returns the greatest integer value not greater than
// the piped value.
//
// Signatures:
//
//	( value any ) -> float64
//
// Examples:
//
//	Math.Floor 3.7 -> 3
//	Math.Floor -3.2 -> -4
func (Math) Floor(value any) float64 {
	return math.Floor(convert.ToFloat64(value))
}

// Ceil returns the least integer value not less than the piped value.
//
// Signatures:
//
//	( value any ) -> float64
//
// Examples:
//
//	Math.Ceil 3.2 -> 4
//	Math.Ceil -3.7 -> -3
func (Math) Ceil(value any) float64 {
	return math.Ceil(convert.ToFloat64(value))
}

// Abs returns the absolute value of the piped value.
//
// Signatures:
//
//	( value any ) -> float64
//
// Examples:
//
//	Math.Abs -5 -> 5
//	Math.Abs 5 -> 5
func (Math) Abs(value any) float64 {
	return math.Abs(convert.ToFloat64(value))
}

// Between reports whether the piped value falls into the inclusive
// range from minimum to maximum.
//
// Signatures:
//
//	( minimum any, maximum any, value any ) -> bool
//
// Examples:
//
//	Math.Between 1 10 5 -> true
//	5 | Math.Between 1 10 -> true
//	50 | Math.Between 1 10 -> false
func (Math) Between(minimum, maximum, value any) bool {
	v := convert.ToFloat64(value)

	return v >= convert.ToFloat64(minimum) && v <= convert.ToFloat64(maximum)
}

// Percent returns what percentage part makes of total.
//
// A zero total yields 0.
//
// Signatures:
//
//	( part any, total any ) -> float64
//
// Examples:
//
//	Math.Percent 25 200 -> 12.5
//	200 | Math.Percent 50 -> 25
func (Math) Percent(part, total any) float64 {
	t := convert.ToFloat64(total)

	if t == 0 || math.IsNaN(t) || math.IsInf(t, 0) {
		return 0
	}

	if r := (convert.ToFloat64(part) / t) * 100; !math.IsNaN(r) && !math.IsInf(r, 0) {
		return r
	}

	return 0
}

// Min returns the smallest of the values.
//
// Lists are flattened. Without values 0 is returned.
//
// Signatures:
//
//	( values ...any ) -> float64
//
// Examples:
//
//	Math.Min 3 1 2 -> 1
//	Math.Min ( List 3 1 ) 2 -> 1
func (Math) Min(values ...any) float64 {
	var s []float64

	for _, v := range values {
		s = append(s, convert.ToFloat64Slice(v)...)
	}

	if len(s) == 0 {
		return 0
	}

	return slices.Min(s)
}

// Max returns the largest of the values.
//
// Lists are flattened. Without values 0 is returned.
//
// Signatures:
//
//	( values ...any ) -> float64
//
// Examples:
//
//	Math.Max 3 1 2 -> 3
//	Math.Max ( List 3 1 ) 2 -> 3
func (Math) Max(values ...any) float64 {
	var s []float64

	for _, v := range values {
		s = append(s, convert.ToFloat64Slice(v)...)
	}

	if len(s) == 0 {
		return 0
	}

	return slices.Max(s)
}

// Clamp limits the piped value to the range from minimum to maximum.
//
// Signatures:
//
//	( minimum any, maximum any, value any ) -> float64
//
// Examples:
//
//	Math.Clamp 1 10 50 -> 10
//	Math.Clamp 1 10 -5 -> 1
//	50 | Math.Clamp 1 10 -> 10
func (Math) Clamp(minimum, maximum, value any) (result float64) {
	return convert.Clamp(convert.ToFloat64(value), convert.ToFloat64(minimum), convert.ToFloat64(maximum))
}

// Is exposes the predicate methods of the Math namespace as a map,
// so they can be passed as predicates.
//
// Examples:
//
//	List 5 50 | List.Filter Math.Is.Between 1 10 -> [5]
func (ns Math) Is() template.FuncMap {
	return template.FuncMap{
		"Between": ns.Between,
	}
}
