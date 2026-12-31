package funcs

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"

	"github.com/JFAexe/pkg/convert"
	"github.com/JFAexe/pkg/template"
)

var (
	singleQuoteReplacer   = strings.NewReplacer(`\"`, `"`, `'`, `\'`)
	singleQuoteUnreplacer = strings.NewReplacer(`\'`, `'`, `"`, `\"`)
	stringCaser           = cases.Title(language.Und)
)

// StringNamespace returns a function map exposing the [String] namespace
// as "string".
func StringNamespace() template.FuncMap {
	return template.FuncMap{
		"string": Namespace[String](),
	}
}

// StringFunctions returns a function map binding every [String] method
// under the "string" prefix.
func StringFunctions() template.FuncMap {
	return NamespaceFunctions[String]("string")
}

// String provides string manipulation functions.
//
// All methods accept any type as input and convert it to string
// using the [convert] package. Rune based functions count runes, not bytes.
type String struct{}

// Quote wraps the piped value in double quotes, escaping the contents
// Go-style when needed.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	String.Quote "text" -> "text"
//	String.Quote "say \"hi\"" -> "say \"hi\""
func (String) Quote(value any) string {
	return fmt.Sprintf("%q", convert.ToString(value))
}

// Unquote reverses [String.Quote], parsing a double-quoted Go string
// literal and returning its contents.
//
// The piped value is returned unchanged when it is not a valid
// double-quoted string literal.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	String.Unquote "\"text\"" -> text
//	String.Unquote "\"say \\\"hi\\\"" -> say "hi"
func (String) Unquote(value any) string {
	raw := convert.ToString(value)

	if strings.HasPrefix(raw, `"`) {
		if out, err := strconv.Unquote(raw); err == nil {
			return out
		}
	}

	return raw
}

// Squote wraps the piped value in single quotes, escaping embedded
// single quotes Go-style.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	String.Squote "text" -> 'text'
//	String.Squote "it's" -> 'it\'s'
func (String) Squote(value any) string {
	quoted := fmt.Sprintf("%q", convert.ToString(value))

	return fmt.Sprint("'", singleQuoteReplacer.Replace(quoted[1:len(quoted)-1]), "'")
}

// Unsquote reverses [String.Squote], parsing a single-quoted string and
// decoding its Go-style escapes.
//
// The piped value is returned unchanged when it is not wrapped in single
// quotes or cannot be decoded.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	String.Unsquote "'text'" -> text
//	String.Unsquote "'it\\'s'" -> it's
func (String) Unsquote(value any) string {
	raw := convert.ToString(value)

	if len(raw) < 2 || raw[0] != '\'' || raw[len(raw)-1] != '\'' {
		return raw
	}

	if out, err := strconv.Unquote(`"` + singleQuoteUnreplacer.Replace(raw[1:len(raw)-1]) + `"`); err == nil {
		return out
	}

	return raw
}

// Bquote wraps the piped value in backticks.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	String.Bquote "text" -> `text`
func (String) Bquote(value any) string {
	return fmt.Sprintf("`%s`", convert.ToString(value))
}

// Unbquote reverses [String.Bquote], removing the outer backticks
// without interpreting the contents.
//
// The piped value is returned unchanged when it is not wrapped in backticks.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	String.Unbquote "`text`" -> text
func (String) Unbquote(value any) string {
	raw := convert.ToString(value)

	if len(raw) < 2 || raw[0] != '`' || raw[len(raw)-1] != '`' {
		return raw
	}

	return raw[1 : len(raw)-1]
}

// EqualFold reports whether the piped value and other are equal under
// Unicode case-folding.
//
// Signatures:
//
//	( other any, value any ) -> bool
//
// Examples:
//
//	String.EqualFold "HELLO" "hello" -> true
//	"text" | String.EqualFold "TEXT" -> true
func (String) EqualFold(other, value any) bool {
	return strings.EqualFold(convert.ToString(value), convert.ToString(other))
}

// ToValidUTF8 replaces every run of invalid UTF-8 bytes in the piped
// value with the replacement.
//
// Valid input is returned unchanged.
//
// Signatures:
//
//	( replacement any, value any ) -> string
//
// Examples:
//
//	String.ToValidUTF8 "?" "abc" -> abc
func (String) ToValidUTF8(replacement, value any) string {
	return strings.ToValidUTF8(convert.ToString(value), convert.ToString(replacement))
}

// Lower converts all Unicode letters in the piped value to their
// lower case.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	String.Lower "HeLLo" -> hello
//	"ПРИВЕТ" | String.Lower -> привет
func (String) Lower(value any) string {
	return strings.ToLower(convert.ToString(value))
}

// Upper converts all Unicode letters in the piped value to their
// upper case.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	String.Upper "hello" -> HELLO
//	"привет" | String.Upper -> ПРИВЕТ
func (String) Upper(value any) string {
	return strings.ToUpper(convert.ToString(value))
}

// Title cases the piped value as a title, uppercasing the first
// letter of every word.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	String.Title "hello world" -> Hello World
//	"hello-world" | String.Title -> Hello-World
func (String) Title(value any) string {
	return stringCaser.String(convert.ToString(value))
}

// Cut splits the piped value around the first occurrence of separator
// and returns the parts before and after it.
//
// When the separator is missing, the second part is empty.
//
// Signatures:
//
//	( separator any, value any ) -> []string
//
// Examples:
//
//	String.Cut "," "a,b,c" -> [a b,c]
//	"a,b,c" | String.Cut "," -> [a b,c]
func (String) Cut(separator, value any) []string {
	before, after, _ := strings.Cut(convert.ToString(value), convert.ToString(separator))

	return []string{before, after}
}

// CutPrefix removes the prefix from the piped value,
// returning it unchanged when the prefix is missing.
//
// Signatures:
//
//	( prefix any, value any ) -> string
//
// Examples:
//
//	String.CutPrefix "a-" "a-b" -> b
//	String.CutPrefix "x-" "a-b" -> a-b
func (String) CutPrefix(prefix, value any) string {
	after, _ := strings.CutPrefix(convert.ToString(value), convert.ToString(prefix))

	return after
}

// CutSuffix removes the suffix from the piped value,
// returning it unchanged when the suffix is missing.
//
// Signatures:
//
//	( suffix any, value any ) -> string
//
// Examples:
//
//	String.CutSuffix ".txt" "a.txt" -> a
//	String.CutSuffix ".md" "a.txt" -> a.txt
func (String) CutSuffix(suffix, value any) string {
	before, _ := strings.CutSuffix(convert.ToString(value), convert.ToString(suffix))

	return before
}

// CutLast splits the piped value around the last occurrence of
// separator and returns the parts before and after it.
//
// When the separator is missing, the first part is the whole value.
//
// Signatures:
//
//	( separator any, value any ) -> []string
//
// Examples:
//
//	String.CutLast "," "a,b,c" -> [a,b c]
//	"a,b,c" | String.CutLast "," -> [a,b c]
func (String) CutLast(separator, value any) []string {
	before, after, _ := strings.CutLast(convert.ToString(value), convert.ToString(separator))

	return []string{before, after}
}

// TrimSpace removes leading and trailing whitespace from the piped
// value.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	String.TrimSpace "  a  " -> a
//	"\ta\n" | String.TrimSpace -> a
func (String) TrimSpace(value any) string {
	return strings.TrimSpace(convert.ToString(value))
}

// Trim removes any leading and trailing runes of cutset from
// the piped value.
//
// Signatures:
//
//	( cutset any, value any ) -> string
//
// Examples:
//
//	String.Trim "_" "_a_" -> a
//	"_a_" | String.Trim "_" -> a
func (String) Trim(cutset, value any) string {
	return strings.Trim(convert.ToString(value), convert.ToString(cutset))
}

// TrimLeft removes any leading runes of cutset from the piped value.
//
// Signatures:
//
//	( cutset any, value any ) -> string
//
// Examples:
//
//	String.TrimLeft "_" "_a_" -> a_
func (String) TrimLeft(cutset, value any) string {
	return strings.TrimLeft(convert.ToString(value), convert.ToString(cutset))
}

// TrimRight removes any trailing runes of cutset from the piped
// value.
//
// Signatures:
//
//	( cutset any, value any ) -> string
//
// Examples:
//
//	String.TrimRight "_" "_a_" -> _a
func (String) TrimRight(cutset, value any) string {
	return strings.TrimRight(convert.ToString(value), convert.ToString(cutset))
}

// TrimPrefix removes the prefix from the piped value,
// returning it unchanged when the prefix is missing.
//
// Signatures:
//
//	( prefix any, value any ) -> string
//
// Examples:
//
//	String.TrimPrefix "a-" "a-b" -> b
func (String) TrimPrefix(prefix, value any) string {
	return strings.TrimPrefix(convert.ToString(value), convert.ToString(prefix))
}

// TrimSuffix removes the suffix from the piped value,
// returning it unchanged when the suffix is missing.
//
// Signatures:
//
//	( suffix any, value any ) -> string
//
// Examples:
//
//	String.TrimSuffix ".txt" "a.txt" -> a
func (String) TrimSuffix(suffix, value any) string {
	return strings.TrimSuffix(convert.ToString(value), convert.ToString(suffix))
}

// HasPrefix reports whether the piped value starts with prefix.
//
// Signatures:
//
//	( prefix any, value any ) -> bool
//
// Examples:
//
//	String.HasPrefix "a-" "a-b" -> true
//	"a-b" | String.HasPrefix "b-" -> false
func (String) HasPrefix(prefix, value any) bool {
	return strings.HasPrefix(convert.ToString(value), convert.ToString(prefix))
}

// HasSuffix reports whether the piped value ends with suffix.
//
// Signatures:
//
//	( suffix any, value any ) -> bool
//
// Examples:
//
//	String.HasSuffix ".txt" "a.txt" -> true
//	"a.txt" | String.HasSuffix ".md" -> false
func (String) HasSuffix(suffix, value any) bool {
	return strings.HasSuffix(convert.ToString(value), convert.ToString(suffix))
}

// Contains reports whether the piped value contains subvalue.
//
// Signatures:
//
//	( subvalue any, value any ) -> bool
//
// Examples:
//
//	String.Contains "b" "abc" -> true
//	"abc" | String.Contains "x" -> false
func (String) Contains(subvalue, value any) bool {
	return strings.Contains(convert.ToString(value), convert.ToString(subvalue))
}

// ContainsAny reports whether the piped value contains any rune
// of charset.
//
// Signatures:
//
//	( charset any, value any ) -> bool
//
// Examples:
//
//	String.ContainsAny "xyz" "abc" -> false
//	String.ContainsAny "b" "abc" -> true
func (String) ContainsAny(charset, value any) bool {
	return strings.ContainsAny(convert.ToString(value), convert.ToString(charset))
}

// Count returns the amount of non-overlapping occurrences of
// subvalue in the piped value.
//
// An empty subvalue counts one more than the amount of runes.
//
// Signatures:
//
//	( subvalue any, value any ) -> int
//
// Examples:
//
//	String.Count "a" "banana" -> 3
//	"banana" | String.Count "an" -> 2
func (String) Count(subvalue, value any) int {
	return strings.Count(convert.ToString(value), convert.ToString(subvalue))
}

// Replace replaces every occurrence of old with new in the piped
// value.
//
// Signatures:
//
//	( old any, new any, value any ) -> string
//
// Examples:
//
//	String.Replace "a" "o" "banana" -> bonono
//	"banana" | String.Replace "na" "x" -> baxx
func (String) Replace(old, new, value any) string {
	return strings.ReplaceAll(convert.ToString(value), convert.ToString(old), convert.ToString(new))
}

// ReplaceN replaces at most count occurrences of old with new in
// the piped value.
//
// A negative count replaces every occurrence.
//
// Signatures:
//
//	( old any, new any, count int, value any ) -> string
//
// Examples:
//
//	String.ReplaceN "a" "o" 2 "banana" -> bonona
//	"banana" | String.ReplaceN "a" "o" -1 -> bonono
func (String) ReplaceN(old, new, count, value any) string {
	return strings.Replace(convert.ToString(value), convert.ToString(old), convert.ToString(new), convert.ToInt(count))
}

// Repeat returns the piped value repeated count times.
//
// A non-positive count yields an empty string.
//
// Signatures:
//
//	( count int, value any ) -> string
//
// Examples:
//
//	String.Repeat 3 "ab" -> ababab
//	"ab" | String.Repeat 2 -> abab
func (String) Repeat(count, value any) string {
	return strings.Repeat(convert.ToString(value), max(0, convert.ToInt(count)))
}

// Split slices the piped value into all substrings separated by
// separator and returns a slice of the substrings between those
// separators.
//
// If separator is empty, Split splits after each UTF-8 sequence.
// If both separator and value are empty, Split returns an empty slice.
//
// Signatures:
//
//	( separator any, value any ) -> []string
//
// Examples:
//
//	String.Split "," "a,b,c" -> [a b c]
//	"a,b,c" | String.Split "," -> [a b c]
func (String) Split(separator, value any) []string {
	return strings.Split(convert.ToString(value), convert.ToString(separator))
}

// SplitN slices the piped value into at most count substrings
// separated by separator.
//
// A negative count means no limit; the last substring contains
// the unsplit remainder.
//
// Signatures:
//
//	( separator any, count int, value any ) -> []string
//
// Examples:
//
//	String.SplitN "," 2 "a,b,c" -> [a b,c]
//	"a,b,c" | String.SplitN "," -1 -> [a b c]
func (String) SplitN(separator, count, value any) []string {
	return strings.SplitN(convert.ToString(value), convert.ToString(separator), convert.ToInt(count))
}

// SplitAfter slices the piped value into substrings after each
// occurrence of separator, keeping the separators.
//
// Signatures:
//
//	( separator any, value any ) -> []string
//
// Examples:
//
//	String.SplitAfter "," "a,b,c" -> [a, b, c]
func (String) SplitAfter(separator, value any) []string {
	return strings.SplitAfter(convert.ToString(value), convert.ToString(separator))
}

// SplitAfterN slices the piped value into at most count substrings
// after each occurrence of separator, keeping the separators.
//
// Signatures:
//
//	( separator any, count int, value any ) -> []string
//
// Examples:
//
//	String.SplitAfterN "," 2 "a,b,c" -> [a, b,c]
func (String) SplitAfterN(separator, count, value any) []string {
	return strings.SplitAfterN(convert.ToString(value), convert.ToString(separator), convert.ToInt(count))
}

// Join joins the values with separator into a single string.
//
// Lists are flattened one level deep, so both separate arguments and
// lists of elements are accepted.
//
// Signatures:
//
//	( separator any, values ...any ) -> string
//
// Examples:
//
//	String.Join "-" "a" "b" "c" -> a-b-c
//	String.Join "" "a" "b" "c" -> abc
//	String.Join "-" "a" ( List "b" "c" ) -> a-b-c
//	List "b" "c" | String.Join "-" "a" -> a-b-c
func (String) Join(separator any, values ...any) string {
	return strings.Join(convert.ToStringSlice(listFlatten(values)), convert.ToString(separator))
}

// Fields splits the piped value around each run of whitespace
// and returns the substrings.
//
// Signatures:
//
//	( value any ) -> []string
//
// Examples:
//
//	String.Fields "a  b\nc" -> [a b c]
//	"  a  " | String.Fields -> [a]
func (String) Fields(value any) []string {
	return strings.Fields(convert.ToString(value))
}

// Chunk splits the piped value into chunks of at most size runes.
//
// A non-positive size or an empty value yields no chunks.
//
// Signatures:
//
//	( size int, value any ) -> []string
//
// Examples:
//
//	String.Chunk 2 "abcdef" -> [ab cd ef]
//	"abcdef" | String.Chunk 4 -> [abcd ef]
func (String) Chunk(size, value any) []string {
	var (
		str = convert.ToString(value)
		n   = convert.ToInt(size)
	)

	if str == "" || n <= 0 {
		return nil
	}

	total := utf8.RuneCountInString(str)

	if n >= total {
		return []string{str}
	}

	chunks := make([]string, 0, total/n+1)

	var (
		start, count int
	)

	for i := 0; i < len(str); {
		_, w := utf8.DecodeRuneInString(str[i:])

		i += w
		count++

		if count == n {
			chunks = append(chunks, str[start:i])

			start = i
			count = 0
		}
	}

	if start < len(str) {
		chunks = append(chunks, str[start:])
	}

	return chunks
}

// Truncate keeps at most length runes of the piped value.
//
// A positive length keeps the leading runes, a negative length keeps
// the trailing runes; values shorter than length are returned
// unchanged.
//
// Signatures:
//
//	( length int, value any ) -> string
//
// Examples:
//
//	String.Truncate 3 "hello" -> hel
//	String.Truncate -2 "hello" -> lo
//	String.Truncate 10 "hello" -> hello
func (String) Truncate(length, value any) string {
	var (
		str  = convert.ToString(value)
		size = convert.ToInt(length)
	)

	if str == "" {
		return str
	}

	var (
		count, start int

		total    = utf8.RuneCountInString(str)
		keep     = total + size
		negative = size < 0 && keep > 0
		positive = size >= 0 && total > size
		end      = len(str)
	)

	for i, w := 0, 0; i < len(str); i += w {
		_, w = utf8.DecodeRuneInString(str[i:])

		if negative && count == keep {
			start = i

			break
		}

		if positive && count == size {
			end = i

			break
		}

		count++
	}

	return str[start:end]
}

// IndentWith prefixes every non-empty line of the piped value with
// the indent repeated level times.
//
// Each non-empty line is followed by a newline. An empty value or a
// non-positive level is returned unchanged.
//
// Signatures:
//
//	( level int, indent any, value any ) -> string
//
// Examples:
//
//	String.IndentWith 1 "--" "a\nb" -> "--a\n--b\n"
func (String) IndentWith(level, indent, value any) string {
	var (
		str = convert.ToString(value)
		ind = convert.ToString(indent)
		lvl = convert.ToInt(level)
	)

	if lvl <= 0 || str == "" {
		return str
	}

	var (
		builder strings.Builder

		newlines = strings.Count(str, "\n")
		prefix   = strings.Repeat(ind, lvl)
	)

	builder.Grow(len(str) + len(prefix)*newlines)

	for part := range strings.SplitSeq(str, "\n") {
		if !stringIsSpace(part) {
			builder.WriteString(prefix)
			builder.WriteString(part)
		}

		builder.WriteByte('\n')
	}

	return builder.String()
}

// Indent prefixes every non-empty line of the piped value with level spaces.
//
// Each non-empty line is followed by a newline. An empty value or a
// non-positive level is returned unchanged.
//
// Signatures:
//
//	( level int, value any ) -> string
//
// Examples:
//
//	String.Indent 1 "a\nb" -> " a\n b\n"
func (f String) Indent(level, value any) string {
	return f.IndentWith(level, " ", value)
}

// IndentWithN prefixes every non-empty line of the piped value with
// the indent repeated level times, adding a leading newline when
// the result does not start with one.
//
// Signatures:
//
//	( level int, indent any, value any ) -> string
//
// Examples:
//
//	String.IndentWithN 1 "--" "a" -> "\n--a\n"
func (f String) IndentWithN(level, indent, value any) string {
	str := f.IndentWith(level, indent, value)

	if stringIsSpace(str) || strings.HasPrefix(str, "\n") {
		return str
	}

	return "\n" + str
}

// IndentN prefixes every non-empty line of the piped value with level
// spaces, adding a leading newline when the result does not start
// with one.
//
// Signatures:
//
//	( level int, value any ) -> string
//
// Examples:
//
//	String.IndentN 1 "a" -> "\n a\n"
func (f String) IndentN(level, value any) string {
	return f.IndentWithN(level, " ", value)
}

// Fold hard-wraps the piped value into lines of at most length
// runes.
//
// Signatures:
//
//	( length int, value any ) -> string
//
// Examples:
//
//	String.Fold 3 "abcdef" -> "abc\ndef"
func (f String) Fold(length, value any) string {
	return f.FoldBy(length, "", value)
}

// FoldBy hard-wraps the piped value into lines of at most length
// runes, preferring to break right after the last separator within
// the line when there is one.
//
// Signatures:
//
//	( length int, separator any, value any ) -> string
//
// Examples:
//
//	String.FoldBy 3 "," "ab,cd,ef" -> "ab\ncd\nef"
//	String.FoldBy 5 " " "hello world" -> "hello\n worl\nd"
func (String) FoldBy(length, separator, value any) string {
	var (
		str = convert.ToString(value)
		lnt = convert.ToInt(length)
		sep = convert.ToString(separator)
	)

	if lnt <= 0 || str == "" {
		return str
	}

	total := utf8.RuneCountInString(str)

	if total <= lnt {
		return str
	}

	var (
		start, count int
		builder      strings.Builder

		size = len(str)
	)

	builder.Grow(len(str) + utf8.RuneCountInString(str)/lnt)

	for i := 0; i < size; {
		_, w := utf8.DecodeRuneInString(str[i:])

		i += w

		count++

		if count < lnt {
			continue
		}

		if j := strings.LastIndex(str[start:i], sep); j > 0 {
			builder.WriteString(str[start : start+j])

			start += j + len(sep)
			count = utf8.RuneCountInString(str[start:i])
		} else {
			builder.WriteString(str[start:i])

			start = i
			count = 0
		}

		if start < len(str) {
			builder.WriteByte('\n')
		}
	}

	if start < size {
		builder.WriteString(str[start:])
	}

	return builder.String()
}

// TrimTrailingSpace removes trailing whitespace from every line of
// the piped value.
//
// Empty lines are preserved.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	String.TrimTrailingSpace "a   \nb\t" -> "a\nb\n"
func (String) TrimTrailingSpace(value any) string {
	str := convert.ToString(value)

	if str == "" {
		return str
	}

	var builder strings.Builder

	builder.Grow(len(str))

	for part := range strings.SplitSeq(str, "\n") {
		if !stringIsSpace(part) {
			builder.WriteString(strings.TrimRightFunc(part, unicode.IsSpace))
		}

		builder.WriteByte('\n')
	}

	return builder.String()
}

// Is exposes the predicate methods of the String namespace as a map,
// so they can be passed as predicates.
//
// Examples:
//
//	List "cat" "dog" | List.Filter String.Is.Contains "a" -> [cat]
//	List "cat" "dog" | List.Filter ( Predicate.Bind "at" String.Is.Suffix ) -> [cat]
func (ns String) Is() template.FuncMap {
	return template.FuncMap{
		"EqualFold":   ns.EqualFold,
		"Prefix":      ns.HasPrefix,
		"Suffix":      ns.HasSuffix,
		"Contains":    ns.Contains,
		"ContainsAny": ns.ContainsAny,
	}
}

func stringIsSpace(value string) bool {
	for _, r := range value {
		if !unicode.IsSpace(r) {
			return false
		}
	}

	return true
}
