package funcs

import (
	"encoding/base32"

	"github.com/JFAexe/pkg/convert"
	"github.com/JFAexe/pkg/template"
)

var _ NamespaceInit[Base32] = Base32Init

// Base32Namespace returns a function map exposing the [Base32] namespace
// as "base32".
func Base32Namespace() template.FuncMap {
	return template.FuncMap{
		"base32": NamespaceVariadic(Base32Init),
	}
}

// Base32Functions returns a function map binding every [Base32] method
// under the "base32" prefix.
func Base32Functions() template.FuncMap {
	var ns Base32

	return NamespaceFunctions("base32", ns)
}

// Base32Init implements the "base32" namespace dispatch: it encodes
// the first argument to base32, see [Base32.Encode].
func Base32Init(ns Base32, args []any) (any, error) {
	return ns.Encode(args[0]), nil
}

// Base32 provides functions for encoding and decoding base32 data.
//
// Calling the namespace itself encodes the piped value as base32,
// the same as [Base32.Encode].
//
// Signatures:
//
//	( value any ) -> string
type Base32 struct{}

// Encode encodes the piped value into a base32 string using the
// standard RFC 4648 alphabet with padding.
//
// The value is converted to a byte slice first: strings are used
// as their raw bytes, other values are converted to their string
// representation.
//
// Signatures:
//
//	( value any ) -> string
func (Base32) Encode(value any) string {
	return base32.StdEncoding.EncodeToString(convert.ToByteSlice(value))
}

// EncodeHEX encodes the piped value into a base32 string using the
// alternative HEX alphabet ("0-9", "A-V") with padding.
//
// The value is converted to a byte slice first, see [Base32.Encode].
//
// Signatures:
//
//	( value any ) -> string
func (Base32) EncodeHEX(value any) string {
	return base32.HexEncoding.EncodeToString(convert.ToByteSlice(value))
}

// Decode decodes the piped base32 string back into its original value.
//
// The standard alphabet is tried first, the HEX alphabet second;
// an error is returned when the value is not valid base32 in either
// encoding.
//
// Signatures:
//
//	( value any ) -> string
func (Base32) Decode(value any) (string, error) {
	str := convert.ToString(value)

	raw, err := base32.StdEncoding.DecodeString(str)
	if err != nil {
		if raw, err = base32.HexEncoding.DecodeString(str); err != nil {
			return "", err
		}
	}

	return string(raw), nil
}
