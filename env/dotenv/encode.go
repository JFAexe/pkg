package dotenv

import (
	"bytes"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"

	"github.com/JFAexe/pkg/env"
)

var quoteReplacer = strings.NewReplacer(`\`, `\\`, `"`, `\"`)

// EncoderOption configures an [Encoder] during construction with
// [NewEncoder].
type EncoderOption func(e *Encoder)

// WithEncoderSource sets the source used to expand "$NAME"
// references in values before writing.
//
// The default is the source of [env.Process], which reads from the
// process environment. Passing the zero [env.Source] makes every
// reference expand to the empty string.
func WithEncoderSource(source env.Source) EncoderOption {
	return func(e *Encoder) {
		e.source = source
	}
}

// WithEncoderExpand controls whether "$NAME" and "${NAME}" references
// in values are expanded before writing.
//
// Expansion is enabled by default.
func WithEncoderExpand(val bool) EncoderOption {
	return func(e *Encoder) {
		e.expand = val
	}
}

// Encoder writes environment variables to a .env-formatted stream.
//
// Every value is written in double quotes, with backslashes and double
// quotes escaped. Keys are sorted lexicographically by their original
// form and normalized with [env.ToKey] when written, so the output is
// deterministic for a given map.
//
// References are resolved through the configured source (the process
// environment by default), not through the map being encoded.
//
// The zero value is not usable; construct an Encoder with [NewEncoder].
type Encoder struct {
	w io.Writer

	source env.Source
	expand bool
}

// NewEncoder returns an Encoder writing to w.
//
// Expansion is enabled by default, using the source of [env.Process].
// Options are applied in order and can override both.
func NewEncoder(w io.Writer, options ...EncoderOption) *Encoder {
	e := &Encoder{
		w:      w,
		expand: true,
		source: env.Process.Source,
	}

	for _, option := range options {
		option(e)
	}

	return e
}

// Encode writes the contents of v to the underlying writer.
//
// v must be of type [env.Map] (that is, map[string]string); other types
// return an error. Keys are sorted lexicographically by their original
// form and normalized with [env.ToKey] when written, so the output is
// deterministic for a given map.
//
// If expansion is enabled, each value is passed through [env.RawExpand]
// with the configured source first.
func (e *Encoder) Encode(v any) error {
	m, ok := v.(env.Map)
	if !ok {
		return fmt.Errorf("encode requires map[string]string, got %T", v)
	}

	var buf bytes.Buffer

	for _, key := range slices.Sorted(maps.Keys(m)) {
		val := m[key]

		if e.expand {
			expanded, err := env.RawExpand(val, e.source)
			if err != nil {
				return fmt.Errorf("failed to expand value %#q: %w", val, err)
			}

			val = expanded
		}

		fmt.Fprintf(&buf, "%s=\"%s\"\n", env.ToKey(key), quoteReplacer.Replace(val))
	}

	if _, err := buf.WriteTo(e.w); err != nil {
		return fmt.Errorf("encoding error: %w", err)
	}

	return nil
}

// Marshal renders value in .env format and returns the resulting bytes.
//
// It is equivalent to [NewEncoder] over a buffer with the given
// options followed by [Encoder.Encode].
func Marshal(value env.Map, options ...EncoderOption) ([]byte, error) {
	buf := new(bytes.Buffer)

	if err := NewEncoder(buf, options...).Encode(value); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}
