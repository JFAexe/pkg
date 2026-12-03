// Package mime provides helpers for working with MIME types and file
// extensions on top of the standard [mime] package.
package mime

import (
	"errors"
	"mime"
	"strings"
)

// ErrBadExtension is returned by [ParseExtension] when the input is
// empty after trimming whitespace.
var ErrBadExtension = errors.New("bad file extension")

// Map associates normalized file extensions (with a leading dot, lower
// case) with MIME types.
type Map = map[string]string

// BatchRegister registers each extension-to-type mapping in m with
// [mime.AddExtensionType].
//
// Extension keys are normalized with [ParseExtension] first. Iteration
// stops and the first error is returned; either a parse error from
// ParseExtension or an error from AddExtensionType, which also
// validates the MIME type value. Because map iteration order is
// unspecified, which entries were registered before the failure is not
// defined.
func BatchRegister(m Map) (err error) {
	for e, t := range m {
		if e, err = ParseExtension(e); err != nil {
			return err
		}

		if err := mime.AddExtensionType(e, t); err != nil {
			return err
		}
	}

	return nil
}

// ParseExtension normalizes a file extension.
//
// Leading and trailing whitespace is trimmed. If the result does not
// start with ".", one is prepended. The extension is lowercased. An
// empty or whitespace-only input returns [ErrBadExtension].
//
// Examples:
//
//	ParseExtension("txt")    // ".txt", nil
//	ParseExtension(".TXT")   // ".txt", nil
//	ParseExtension(" .md ")  // ".md",  nil
//	ParseExtension("")       // "",     ErrBadExtension
func ParseExtension(e string) (string, error) {
	if e = strings.TrimSpace(e); e == "" {
		return "", ErrBadExtension
	}

	if !strings.HasPrefix(e, ".") {
		e = "." + e
	}

	return strings.ToLower(e), nil
}
