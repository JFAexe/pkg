package funcs

import (
	"fmt"
	"regexp"

	"github.com/JFAexe/pkg/cache"
	"github.com/JFAexe/pkg/convert"
	"github.com/JFAexe/pkg/template"
)

var regexCache cache.Cache[string, *regexp.Regexp]

// RegexNamespace returns a function map exposing the [Regex] namespace
// as "regex".
func RegexNamespace() template.FuncMap {
	return template.FuncMap{
		"regex": Namespace[Regex](),
	}
}

// RegexFunctions returns a function map binding every [Regex] method
// under the "regex" prefix.
func RegexFunctions() template.FuncMap {
	var ns Regex

	return NamespaceFunctions("regex", ns)
}

// Regex provides functions for working with regular expressions.
//
// Patterns are compiled with the standard regexp package and cached,
// so repeated calls with the same pattern do not recompile it.
// Invalid patterns are reported as errors.
type Regex struct{}

// Escape returns the piped value with all regular expression
// metacharacters escaped.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	Regex.Escape "a.b+c" -> a\.b\+c
//	"1+1=2" | Regex.Escape -> 1\+1=2
func (Regex) Escape(value any) string {
	return regexp.QuoteMeta(convert.ToString(value))
}

// Match reports whether the piped value contains any match
// of the pattern.
//
// Signatures:
//
//	( regex any, value any ) -> bool
//
// Examples:
//
//	Regex.Match "^a+$" "aaa" -> true
//	"b2b" | Regex.Match "[0-9]+" -> true
func (Regex) Match(regex, value any) (bool, error) {
	exp, err := cachedRegex(convert.ToString(regex))
	if err != nil {
		return false, err
	}

	return exp.MatchString(convert.ToString(value)), nil
}

// Find returns the leftmost match of the pattern in the piped value,
// an empty string when there is none.
//
// Signatures:
//
//	( regex any, value any ) -> string
//
// Examples:
//
//	Regex.Find "[0-9]+" "a1b22" -> 1
//	"abc" | Regex.Find "[0-9]+" -> ""
func (Regex) Find(regex, value any) (string, error) {
	exp, err := cachedRegex(convert.ToString(regex))
	if err != nil {
		return "", err
	}

	return exp.FindString(convert.ToString(value)), nil
}

// FindAll returns the matches of the pattern in the piped value.
//
// A negative n returns all matches, zero or a positive n limits
// the amount.
//
// Signatures:
//
//	( regex any, n int, value any ) -> []string
//
// Examples:
//
//	Regex.FindAll "[0-9]+" -1 "a1b22c333" -> [1 22 333]
//	Regex.FindAll "[0-9]+" 2 "a1b22c333" -> [1 22]
func (Regex) FindAll(regex, n, value any) ([]string, error) {
	exp, err := cachedRegex(convert.ToString(regex))
	if err != nil {
		return make([]string, 0), err
	}

	return exp.FindAllString(convert.ToString(value), convert.ToInt(n)), nil
}

// Replace replaces the matches of the pattern in the piped value
// with the replacement.
//
// The replacement may reference capture groups with $name or $1.
//
// Signatures:
//
//	( regex any, replacement any, value any ) -> string
//
// Examples:
//
//	Regex.Replace "(a)b" "${1}c" "ab ab" -> ac ac
//	"a1b2" | Regex.Replace "[0-9]" "x" -> axbx
func (Regex) Replace(regex, replacement, value any) (string, error) {
	exp, err := cachedRegex(convert.ToString(regex))
	if err != nil {
		return "", err
	}

	return exp.ReplaceAllString(convert.ToString(value), convert.ToString(replacement)), nil
}

// ReplaceLiteral replaces the matches of the pattern in the piped
// value with the replacement taken literally.
//
// Unlike [Regex.Replace], $ references in the replacement
// have no special meaning.
//
// Signatures:
//
//	( regex any, replacement any, value any ) -> string
//
// Examples:
//
//	Regex.ReplaceLiteral "(a)" "$1x" "aa" -> $1x$1x
func (Regex) ReplaceLiteral(regex, replacement, value any) (string, error) {
	exp, err := cachedRegex(convert.ToString(regex))
	if err != nil {
		return "", err
	}

	return exp.ReplaceAllLiteralString(convert.ToString(value), convert.ToString(replacement)), nil
}

// Split splits the piped value around the matches of the pattern.
//
// A negative n splits into as many parts as possible, zero or
// a positive n limits the amount.
//
// Signatures:
//
//	( regex any, n int, value any ) -> []string
//
// Examples:
//
//	Regex.Split "," -1 "a,b,c" -> [a b c]
//	Regex.Split "[0-9]+" -1 "a1b22c" -> [a b c]
func (Regex) Split(regex, n, value any) ([]string, error) {
	exp, err := cachedRegex(convert.ToString(regex))
	if err != nil {
		return make([]string, 0), err
	}

	return exp.Split(convert.ToString(value), convert.ToInt(n)), nil
}

// Is exposes the predicate methods of the Regex namespace as a map,
// so they can be passed as predicates.
//
// Examples:
//
//	List "1a" "ab" | List.Filter Regex.Is.Match "^[0-9]" -> [1a]
func (ns Regex) Is() template.FuncMap {
	return template.FuncMap{
		"Match": ns.Match,
	}
}

func cachedRegex(regex string) (*regexp.Regexp, error) {
	return regexCache.LoadOrCompute(regex, func() (*regexp.Regexp, error) {
		exp, err := regexp.Compile(regex)
		if err != nil {
			return nil, fmt.Errorf("compile regex %#q: %w", regex, err)
		}

		return exp, nil
	})
}
