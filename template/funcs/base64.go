package funcs

import (
	"encoding/base64"

	"github.com/JFAexe/pkg/convert"
	"github.com/JFAexe/pkg/template"
)

var _ NamespaceInit[Base64] = Base64Init

// Base64Namespace returns a function map exposing the [Base64] namespace
// as "base64".
func Base64Namespace() template.FuncMap {
	return template.FuncMap{
		"base64": NamespaceVariadic(Base64Init),
	}
}

// Base64Functions returns a function map binding every [Base64] method
// under the "base64" prefix.
func Base64Functions() template.FuncMap {
	var ns Base64

	return NamespaceFunctions("base64", ns)
}

// Base64Init implements the "base64" namespace dispatch: it encodes
// the first argument to base64, see [Base64.Encode].
func Base64Init(ns Base64, args []any) (any, error) {
	return ns.Encode(args[0]), nil
}

// Base64 provides functions for encoding and decoding base64 data.
//
// Calling the namespace itself encodes the piped value as base64,
// the same as [Base64.Encode].
//
// Signatures:
//
//	( value any ) -> string
type Base64 struct{}

// Encode encodes the piped value into a base64 string using the
// standard RFC 4648 alphabet with padding.
//
// The value is converted to a byte slice first: strings are used
// as their raw bytes, other values are converted to their string
// representation.
//
// Signatures:
//
//	( value any ) -> string
func (Base64) Encode(value any) string {
	return base64.StdEncoding.EncodeToString(convert.ToByteSlice(value))
}

// EncodeURL encodes the piped value into a base64 string using the
// URL- and filename-safe alphabet ("-" and "_" instead of "+" and "/").
//
// The value is converted to a byte slice first, see [Base64.Encode].
//
// Signatures:
//
//	( value any ) -> string
func (Base64) EncodeURL(value any) string {
	return base64.URLEncoding.EncodeToString(convert.ToByteSlice(value))
}

// Decode decodes the piped base64 string back into its original value.
//
// The standard alphabet is tried first, the URL-safe alphabet second;
// an error is returned when the value is not valid base64 in either
// encoding.
//
// Signatures:
//
//	( value any ) -> string
func (Base64) Decode(value any) (string, error) {
	str := convert.ToString(value)

	raw, err := base64.StdEncoding.DecodeString(str)
	if err != nil {
		if raw, err = base64.URLEncoding.DecodeString(str); err != nil {
			return "", err
		}
	}

	return string(raw), nil
}
