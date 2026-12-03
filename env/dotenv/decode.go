// Package dotenv reads and writes environment files in the ".env" format.
package dotenv

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"maps"
	"reflect"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/JFAexe/pkg/env"
)

var (
	// ErrBadKey is returned by [ParseKey] when the input normalizes to an
	// empty string.
	ErrBadKey = errors.New("bad key")
	// ErrUnmatchedQuote is returned by [ParseValue] when a quoted value is
	// not closed.
	ErrUnmatchedQuote = errors.New("unmatched quote in value")
	// ErrInvalidEncoding is returned by [ParseValue] when the input is not
	// valid UTF-8.
	ErrInvalidEncoding = errors.New("invalid utf-8 string")
)

// DecoderOption configures a [Decoder] during construction with
// [NewDecoder].
type DecoderOption func(d *Decoder)

// WithDecoderSource sets the source used to expand "$NAME" references
// in values.
//
// The default is the source of [env.Process], which reads from the
// process environment. Passing the zero [env.Source] disables the
// fallback, leaving only values defined in the same file.
func WithDecoderSource(source env.Source) DecoderOption {
	return func(d *Decoder) {
		d.source = source
	}
}

// WithDecoderExpand controls whether "$NAME" and "${NAME}" references
// in values are expanded.
//
// Expansion is enabled by default, using the source of [env.Process].
func WithDecoderExpand(val bool) DecoderOption {
	return func(d *Decoder) {
		d.expand = val
	}
}

// Decoder reads environment variables from a .env-formatted stream.
//
// The zero value is not usable; construct a Decoder with [NewDecoder].
//
// Values that open a quote but do not close it on the same line are
// continued on subsequent lines until a line that ends with the
// matching closing quote (escapes are honored, so \" does not
// terminate the value).
type Decoder struct {
	r io.Reader

	source env.Source
	expand bool
}

// NewDecoder returns a Decoder reading from r.
//
// Expansion is enabled by default, using the source of [env.Process].
// Options are applied in order and can override both.
func NewDecoder(r io.Reader, options ...DecoderOption) *Decoder {
	d := &Decoder{
		r:      r,
		expand: true,
		source: env.Process.Source,
	}

	for _, option := range options {
		option(d)
	}

	return d
}

// Decode reads the stream and stores the parsed variables in v.
//
// v must be a non-nil pointer to either a map with string key and
// value kinds (such as map[string]string) or an any; other types and
// nil pointers return an error. For a map target, a nil map is
// allocated, and the existing map is not cleared: entries not present
// in the stream are preserved. An any target is replaced entirely
// with the parsed map.
//
// Values that open a quote but do not close it on the same line are
// continued on subsequent lines until a line that ends with the
// matching closing quote (escapes are honored, so \" does not
// terminate the value). If the stream ends before the closing quote,
// the accumulated value is parsed as if the closing quote were
// present: escapes are honored and the surrounding quotes are
// removed. A value that cannot be parsed that way is kept as-is with
// the surrounding quotes stripped.
//
// Parsing and expansion errors abort the operation. On error, v is
// left unmodified.
//
// The input is read line by line; lines longer than 4 MiB abort the
// operation with the scanner's error.
func (d *Decoder) Decode(v any) error {
	if v == nil {
		return fmt.Errorf("cannot decode into nil value")
	}

	rv := reflect.ValueOf(v)

	if rv.Kind() != reflect.Pointer || rv.IsNil() {
		return fmt.Errorf("decode requires a non-nil pointer, got %T", v)
	}

	var (
		re = rv.Elem()
		et = re.Type()
	)

	switch et.Kind() {
	case reflect.Interface:
		if et.NumMethod() != 0 {
			return fmt.Errorf("only *any is supported as an interface target, got %T", v)
		}
	case reflect.Map:
		if et.Key().Kind() != reflect.String || et.Elem().Kind() != reflect.String {
			return fmt.Errorf("only types like map[string]string are supported, got %s", et)
		}
	default:
		return fmt.Errorf("only *map[string]string or *any is supported, got %T", v)
	}

	out, err := d.decode()
	if err != nil {
		return fmt.Errorf("failed to decode data: %w", err)
	}

	switch et.Kind() {
	case reflect.Interface:
		re.Set(reflect.ValueOf(out))
	case reflect.Map:
		if re.IsNil() {
			re.Set(reflect.MakeMap(et))
		}

		for k, val := range out {
			re.SetMapIndex(reflect.ValueOf(k).Convert(et.Key()), reflect.ValueOf(val).Convert(et.Elem()))
		}
	}

	return nil
}

func (d *Decoder) decode() (env.Map, error) {
	var (
		multiline    bool
		quote        rune
		multilineKey string
		rawValue     strings.Builder

		raw     = make(env.Map)
		scanner = bufio.NewScanner(d.r)
	)

	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)

	flush := func() {
		rawValue.WriteRune(quote)

		r := rawValue.String()

		parsed, err := ParseValue(r)
		if err != nil {
			parsed = strings.TrimSuffix(strings.TrimPrefix(r, string(quote)), string(quote))
		}

		raw[multilineKey] = parsed
	}

	for scanner.Scan() {
		line := scanner.Text()

		if multiline {
			trimmed := strings.TrimRight(line, " \t\r")

			if len(trimmed) == 0 {
				rawValue.WriteByte('\n')
				rawValue.WriteString(line)

				continue
			}

			last, size := utf8.DecodeLastRuneInString(trimmed)

			if last == quote && !isEscaped(trimmed, len(trimmed)-size) {
				rawValue.WriteByte('\n')
				rawValue.WriteString(trimmed[:len(trimmed)-size])

				flush()

				multiline = false
				multilineKey = ""
				quote = 0

				rawValue.Reset()
			} else {
				rawValue.WriteByte('\n')
				rawValue.WriteString(line)
			}

			continue
		}

		if line = strings.TrimSpace(line); line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}

		k, err := ParseKey(k)
		if err != nil {
			return nil, err
		}

		if v = strings.TrimSpace(v); v == "" {
			raw[k] = ""

			continue
		}

		if parsed, err := ParseValue(v); err == nil {
			raw[k] = parsed
		} else if errors.Is(err, ErrUnmatchedQuote) {
			multiline = true
			multilineKey = k
			quote = rune(v[0])

			rawValue.WriteString(v)
		} else {
			return nil, fmt.Errorf("parse %s: %w", k, err)
		}
	}

	if multiline {
		flush()
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	if !d.expand {
		return raw, nil
	}

	var (
		out    = make(env.Map, len(raw))
		source = env.NewOverlaySource(d.source, env.NewMapSource(raw))
	)

	for _, key := range slices.Sorted(maps.Keys(raw)) {
		val, err := env.RawExpand(raw[key], source)
		if err != nil {
			return nil, fmt.Errorf("expand %s: %w", key, err)
		}

		out[key] = val
	}

	return out, nil
}

// Unmarshal parses data as a .env file and stores the result in v.
//
// It is equivalent to [NewDecoder] over data with the given options
// followed by [Decoder.Decode].
func Unmarshal(data []byte, v any, options ...DecoderOption) error {
	if err := NewDecoder(bytes.NewReader(data), options...).Decode(v); err != nil {
		return err
	}

	return nil
}

// ParseMap normalizes keys and values of e without touching the process
// environment.
//
// Keys are passed through [ParseKey] and values through [ParseValue].
// Unlike [Decoder], no expansion is performed. The returned map is a
// fresh one; e is not modified.
func ParseMap(e env.Map) (m env.Map, err error) {
	m = make(env.Map, len(e))

	for key, val := range e {
		if key, err = ParseKey(key); err != nil {
			return nil, err
		}

		if val, err = ParseValue(val); err != nil {
			return nil, err
		}

		m[key] = val
	}

	return m, nil
}

// ParseKey normalizes s to an environment variable name with
// [env.ToKey].
//
// It returns [ErrBadKey] when the result would be empty (for example
// when s contains only whitespace).
func ParseKey(s string) (string, error) {
	if key := env.ToKey(s); key != "" {
		return key, nil
	}

	return "", ErrBadKey
}

// ParseValue parses a .env value.
//
// Invalid UTF-8 returns [ErrInvalidEncoding].
//
// If the first non-space character is a quote (' or "), the value is
// parsed as a quoted string: backslash escapes the following rune
// inside the quotes, the trailing content after the closing quote must
// be whitespace only, and an unclosed quote returns
// [ErrUnmatchedQuote].
//
// Otherwise the value is treated as unquoted:
//
//   - a "#" that starts the value or follows whitespace begins a
//     comment and ends parsing;
//   - "\\" escapes the following rune, so "\#" produces a literal "#"
//     and "\\" a literal backslash;
//   - surrounding whitespace is trimmed from the result.
//
// Nothing is escaped or stripped in unquoted values beyond the rules
// above.
func ParseValue(s string) (string, error) {
	if !utf8.ValidString(s) {
		return "", ErrInvalidEncoding
	}

	if s = strings.TrimSpace(s); s == "" {
		return s, nil
	}

	if s[0] == '"' || s[0] == '\'' {
		return parseQuotedValue(s)
	}

	var (
		escaped, spaceed bool
		builder          strings.Builder
		index            int
	)

	builder.Grow(len(s))

	for _, r := range s {
		if escaped {
			builder.WriteRune(r)

			escaped = false
			spaceed = unicode.IsSpace(r)

			index++

			continue
		}

		if r == '\\' {
			escaped = true
			spaceed = false

			index++

			continue
		}

		if r == '#' && (index == 0 || spaceed) {
			break
		}

		builder.WriteRune(r)

		spaceed = unicode.IsSpace(r)

		index++
	}

	return strings.TrimSpace(builder.String()), nil
}

func parseQuotedValue(s string) (string, error) {
	var (
		builder strings.Builder
		escaped bool

		quote, size = utf8.DecodeRuneInString(s)
		pos         = size
	)

	builder.Grow(len(s) - size)

	for pos < len(s) {
		r, w := utf8.DecodeRuneInString(s[pos:])

		if escaped {
			builder.WriteRune(r)

			escaped = false
			pos += w

			continue
		}

		if r == '\\' {
			escaped = true
			pos += w

			continue
		}

		if r == quote {
			if remaining := s[pos+w:]; remaining != "" && !isSpace(remaining) {
				return "", fmt.Errorf("unexpected characters after closing quote: %#q", remaining)
			}

			return builder.String(), nil
		}

		builder.WriteRune(r)

		pos += w
	}

	return "", ErrUnmatchedQuote
}

func isEscaped(s string, pos int) bool {
	if pos <= 0 {
		return false
	}

	var count int

	for i := pos - 1; i >= 0 && s[i] == '\\'; i-- {
		count++
	}

	return count%2 == 1
}

func isSpace(value string) bool {
	for _, r := range value {
		if !unicode.IsSpace(r) {
			return false
		}
	}

	return true
}
