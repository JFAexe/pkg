package funcs

import (
	"errors"
	"fmt"
	"regexp/syntax"
	"strings"
	"unicode"

	"github.com/JFAexe/pkg/cache"
	"github.com/JFAexe/pkg/convert"
	"github.com/JFAexe/pkg/template"
)

// ErrEmptyRegex is returned when a rune-set pattern is empty after trimming whitespace.
var ErrEmptyRegex = errors.New("empty regexp")

var (
	runeRangeCache cache.Cache[runeRange, []rune]
	runeRegexCache cache.Cache[string, []rune]
)

type runeRange struct{ lo, hi rune }

// RuneNamespace returns a function map exposing the [Rune] namespace
// as "rune".
func RuneNamespace() template.FuncMap {
	return template.FuncMap{
		"rune": Namespace[Rune](),
	}
}

// RuneFunctions returns a function map binding every [Rune] method
// under the "rune" prefix.
func RuneFunctions() template.FuncMap {
	return NamespaceFunctions[Rune]("rune")
}

// Rune provides functions for building character sets.
//
// A set is a slice of runes expanded from a range or a simple regular
// expression character class; only graphic (printable) runes are kept.
// Sets are cached, so repeated calls do not re-expand them.
type Rune struct{}

// RangeSet returns all graphic runes between lower and upper,
// inclusive in either order.
//
// Signatures:
//
//	( lower any, upper any ) -> []rune
//
// Examples:
//
//	Rune.RangeSet "a" "e" -> [97 98 99 100 101]
//	Rune.RangeSet "e" "a" -> [97 98 99 100 101]
func (Rune) RangeSet(lower, upper any) []rune {
	return runeCachedRangeSet(lower, upper)
}

// RegexSet expands a simple character class pattern into its runes.
//
// Supported patterns are single character classes such as "[a-f0-9]",
// POSIX classes such as "[[:alpha:]]", and Unicode classes such as
// "\\p{L}"; a single rune is returned as a one-element set. Complex
// patterns are an error.
//
// Signatures:
//
//	( pattern any ) -> []rune
//
// Examples:
//
//	Rune.RegexSet "[a-c]" -> [97 98 99]
//	Rune.RegexSet "\\p{Han}" -> [19968 19969 ...] (thousands of runes)
func (Rune) RegexSet(pattern any) ([]rune, error) {
	return runeCachedRegexSet(strings.TrimSpace(convert.ToString(pattern)))
}

func runeCachedRangeSet(lower, upper any) []rune {
	var (
		lr  = convert.ToRune(lower)
		ur  = convert.ToRune(upper)
		lo  = min(lr, ur)
		hi  = max(lr, ur)
		key = runeRange{lo, hi}
	)

	set, _ := runeRangeCache.LoadOrCompute(key, func() ([]rune, error) {
		return runeExpandRange(lo, hi), nil
	})

	return set
}

func runeCachedRegexSet(key string) ([]rune, error) {
	key = strings.TrimSpace(key)
	if key == "" {
		return nil, fmt.Errorf("failed to compute set: %w", ErrEmptyRegex)
	}

	return runeRegexCache.LoadOrCompute(key, func() ([]rune, error) {
		if s := runeFromUnicode(key); s != nil {
			return s, nil
		}

		set, err := runeSyntaxSet(key)
		if err != nil {
			return nil, fmt.Errorf("failed to compute set: %w", err)
		}

		return set, nil
	})
}

func runeSyntaxSet(pattern string) ([]rune, error) {
	re, err := syntax.Parse(pattern, syntax.Perl)
	if err != nil {
		return nil, fmt.Errorf("parse regex %#q: %w", pattern, err)
	}

	re = re.Simplify()

	for re.Op == syntax.OpCapture && len(re.Sub) > 0 {
		re = re.Sub[0]
	}

	switch re.Op {
	case syntax.OpCharClass:
		var runes []rune

		for i := 0; i+1 < len(re.Rune); i += 2 {
			runes = append(runes, runeExpandRange(re.Rune[i], re.Rune[i+1])...)
		}

		return runes, nil
	case syntax.OpLiteral:
		if len(re.Rune) != 1 {
			return nil, fmt.Errorf("multi-character literal %#q not supported", pattern)
		}

		return []rune{re.Rune[0]}, nil
	case syntax.OpAnyChar, syntax.OpAnyCharNotNL:
		return runeCachedRangeSet(0, unicode.MaxRune), nil
	default:
		return nil, fmt.Errorf("pattern %#q is not a simple character set (op: %s)", pattern, re.Op)
	}
}

func runeFromUnicode(pattern string) []rune {
	switch {
	case strings.HasPrefix(pattern, `[\p{`) && strings.HasSuffix(pattern, `}]`):
		pattern = pattern[4 : len(pattern)-2]
	case strings.HasPrefix(pattern, `\p{`) && strings.HasSuffix(pattern, `}`):
		pattern = pattern[3 : len(pattern)-1]
	default:
		return nil
	}

	if pattern == "" {
		return nil
	}

	if rt, ok := unicode.Scripts[pattern]; ok {
		return runeExpandTable(rt)
	}

	if rt, ok := unicode.Categories[pattern]; ok {
		return runeExpandTable(rt)
	}

	if rt, ok := unicode.Properties[pattern]; ok {
		return runeExpandTable(rt)
	}

	return nil
}

func runeExpandRange(lo, hi rune) []rune {
	runes := make([]rune, 0, int(hi-lo)/4+16)

	for r := lo; r <= hi; r++ {
		if unicode.IsGraphic(r) {
			runes = append(runes, r)
		}
	}

	return runes
}

func runeExpandTable(rt *unicode.RangeTable) []rune {
	if rt == nil {
		return nil
	}

	var runes []rune

	for _, r := range rt.R16 {
		for c := rune(r.Lo); c <= rune(r.Hi); c += rune(r.Stride) {
			if unicode.IsGraphic(c) {
				runes = append(runes, c)
			}
		}
	}

	for _, r := range rt.R32 {
		for c := rune(r.Lo); c <= rune(r.Hi); c += rune(r.Stride) {
			if unicode.IsGraphic(c) {
				runes = append(runes, c)
			}
		}
	}

	return runes
}
