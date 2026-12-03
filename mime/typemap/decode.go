// Package typemap reads and writes Apache-style mime.types files.
package typemap

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	gomime "mime"
	"reflect"
	"strings"

	"github.com/JFAexe/pkg/mime"
)

// DecoderOption configures a [Decoder] during construction with
// [NewDecoder].
type DecoderOption func(d *Decoder)

// WithDecoderNormalize controls whether MIME types are normalized with
// [gomime.ParseMediaType].
//
// Normalization is enabled by default, which strips any parameters
// (such as "; charset=utf-8") and lowercases the type. When disabled,
// the type is taken verbatim from the file.
func WithDecoderNormalize(val bool) DecoderOption {
	return func(d *Decoder) {
		d.normalize = val
	}
}

// WithDecoderAddDot controls whether parsed extensions keep a leading
// dot.
//
// The flag is enabled by default, so "html" becomes ".html". When
// disabled, the dot is stripped back off, but extensions are still
// normalized by [mime.ParseExtension] (trimmed and lowercased). This is
// useful when reading conventional mime.types files, where extensions
// are typically written without the dot.
func WithDecoderAddDot(val bool) DecoderOption {
	return func(d *Decoder) {
		d.addDot = val
	}
}

// Decoder reads a typemap (mime.types-formatted) stream into a
// [mime.Map].
//
// The zero value is not usable; construct a Decoder with [NewDecoder].
type Decoder struct {
	r io.Reader

	normalize bool
	addDot    bool
}

// NewDecoder returns a Decoder reading from r.
//
// MIME type normalization is enabled by default; extensions are always
// normalized via [mime.ParseExtension] and then, unless
// [WithDecoderAddDot] is disabled, kept with a leading dot.
func NewDecoder(r io.Reader, options ...DecoderOption) *Decoder {
	d := &Decoder{
		r:         r,
		normalize: true,
		addDot:    true,
	}

	for _, option := range options {
		option(d)
	}

	return d
}

// Decode reads the stream and stores the parsed mappings in v.
//
// v must be a non-nil pointer to either a map with string key and
// value kinds (such as map[string]string) or an any; other types and
// nil pointers return an error. For a map target, a nil map is
// allocated, and the existing map is not cleared: entries not present
// in the stream are preserved. An any target is replaced entirely
// with the parsed map.
//
// Blank lines (empty or whitespace-only) and lines whose first
// non-whitespace character is "#" are skipped. For each remaining
// line, the first whitespace-separated field is treated as a MIME
// type and every following field as an extension. A line with fewer
// than two fields is silently skipped. Later lines overwrite earlier
// ones for the same normalized extension.
//
// Malformed extensions abort the operation. Malformed MIME types do
// as well, unless normalization is disabled with
// [WithDecoderNormalize]. On error, v is left unmodified.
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

func (d *Decoder) decode() (mime.Map, error) {
	var (
		out     = make(mime.Map)
		scanner = bufio.NewScanner(d.r)
	)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if len(line) == 0 || strings.HasPrefix(line, "#") {
			continue
		}

		fields := strings.Fields(line)

		if len(fields) < 2 {
			continue
		}

		t := fields[0]

		if d.normalize {
			parsed, _, err := gomime.ParseMediaType(t)
			if err != nil {
				return nil, err
			}

			t = parsed
		}

		for _, ext := range fields[1:] {
			e, err := mime.ParseExtension(ext)
			if err != nil {
				return nil, err
			}

			if !d.addDot {
				e = strings.TrimPrefix(e, ".")
			}

			out[e] = t
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return out, nil
}

// Unmarshal parses data as a typemap and stores the result in v.
//
// It is equivalent to [NewDecoder] over data with the given options
// followed by [Decoder.Decode].
func Unmarshal(data []byte, v any, options ...DecoderOption) error {
	return NewDecoder(bytes.NewReader(data), options...).Decode(v)
}

// Parse validates the entries of mimes and returns a fresh Map with
// both keys and values normalized.
//
// Extension keys are passed through [mime.ParseExtension]. MIME values are
// passed through [gomime.ParseMediaType]: any media-type parameters
// (such as "; charset=utf-8") are stripped and only the bare type is
// kept, lowercased as the standard library reports it. The original
// map is not modified.
//
// If several keys normalize to the same extension, which value
// survives is unspecified.
//
// On error, the partially built map is discarded and nil is returned.
func Parse(raw mime.Map) (_ mime.Map, err error) {
	m := make(mime.Map, len(raw))

	for e, t := range raw {
		if e, err = mime.ParseExtension(e); err != nil {
			return nil, err
		}

		if t, _, err = gomime.ParseMediaType(t); err != nil {
			return nil, err
		}

		m[e] = t
	}

	return m, nil
}
