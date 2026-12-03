package typemap

import (
	"bytes"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/JFAexe/pkg/mime"
)

// EncoderOption configures an [Encoder] during construction with
// [NewEncoder].
type EncoderOption func(e *Encoder)

// WithEncoderStripDot controls whether a leading dot is stripped from
// extensions before writing.
//
// Stripping is enabled by default, matching the common mime.types
// convention of writing extensions without the dot.
func WithEncoderStripDot(val bool) EncoderOption {
	return func(e *Encoder) {
		e.stripDot = val
	}
}

// Encoder writes a [mime.Map] as a typemap (mime.types-formatted)
// stream.
//
// Extensions are grouped by MIME type, one line per type, with all
// extensions for that type following it separated by single spaces.
// MIME type lines are sorted. Types are written verbatim,
// without normalization.
//
// When stripping is enabled, extensions that differ only by a
// leading dot collapse into one entry.
//
// The zero value is not usable; construct an Encoder with
// [NewEncoder].
type Encoder struct {
	w        io.Writer
	stripDot bool
}

// NewEncoder returns an Encoder writing to w.
//
// Extensions are sorted within each line and written
// without a leading dot by default.
func NewEncoder(w io.Writer, options ...EncoderOption) *Encoder {
	e := &Encoder{
		w:        w,
		stripDot: true,
	}

	for _, option := range options {
		option(e)
	}

	return e
}

// Encode writes the contents of v to the underlying writer.
//
// v must be of type [mime.Map] (that is, map[string]string); other
// types return an error. Each output line has the form:
//
//	<mime-type> <ext1> <ext2> ...
//
// Lines are separated by "\n"; a non-empty map always ends with a
// trailing newline, an empty map produces no output.
func (e *Encoder) Encode(v any) error {
	m, ok := v.(mime.Map)
	if !ok {
		return fmt.Errorf("encode requires Map or map[string]string, got %T", v)
	}

	grouped := make(map[string][]string)

	for ext, mt := range m {
		if e.stripDot {
			ext = strings.TrimPrefix(ext, ".")
		}

		if !slices.Contains(grouped[mt], ext) {
			grouped[mt] = append(grouped[mt], ext)
		}
	}

	mimes := make([]string, 0, len(grouped))

	for mt := range grouped {
		mimes = append(mimes, mt)
	}

	slices.Sort(mimes)

	var buf bytes.Buffer

	for i, mt := range mimes {
		if i > 0 {
			fmt.Fprint(&buf, "\n")
		}

		exts := grouped[mt]

		slices.Sort(exts)

		fmt.Fprint(&buf, mt)

		for _, ext := range exts {
			fmt.Fprint(&buf, " ", ext)
		}
	}

	if len(mimes) > 0 {
		fmt.Fprint(&buf, "\n")
	}

	if _, err := buf.WriteTo(e.w); err != nil {
		return fmt.Errorf("encoding error: %w", err)
	}

	return nil
}

// Marshal renders value in typemap format and returns the resulting
// bytes.
//
// It is equivalent to [NewEncoder] over a buffer with the given
// options followed by [Encoder.Encode].
func Marshal(value mime.Map, options ...EncoderOption) ([]byte, error) {
	buf := new(bytes.Buffer)

	if err := NewEncoder(buf, options...).Encode(value); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}
