package funcs

import (
	"encoding/hex"

	"github.com/JFAexe/pkg/convert"
	"github.com/JFAexe/pkg/template"
)

var _ NamespaceInit[Hex] = HexInit

// HexNamespace returns a function map exposing the [Hex] namespace
// as "hex".
func HexNamespace() template.FuncMap {
	return template.FuncMap{
		"hex": NamespaceVariadic(HexInit),
	}
}

// HexFunctions returns a function map binding every [Hex] method under
// the "hex" prefix.
func HexFunctions() template.FuncMap {
	var ns Hex

	return NamespaceFunctions("hex", ns)
}

// HexInit implements the "hex" namespace dispatch: it encodes the
// first argument to hex, see [Hex.Encode].
func HexInit(ns Hex, args []any) (any, error) {
	return ns.Encode(args[0]), nil
}

// Hex provides functions for encoding and decoding hex data.
//
// Calling the namespace itself encodes the piped value as hex,
// the same as [Hex.Encode].
//
// Signatures:
//
//	( value any ) -> string
type Hex struct{}

// Encode encodes the piped value into a hex string using lowercase
// digits.
//
// The value is converted to a byte slice first: strings are used
// as their raw bytes, other values are converted to their string
// representation.
//
// Signatures:
//
//	( value any ) -> string
func (Hex) Encode(value any) string {
	return hex.EncodeToString(convert.ToByteSlice(value))
}

// Decode decodes the piped hex string back into its original value.
//
// Both upper and lower case hex digits are accepted. An error is
// returned when the string is not valid hex, e.g. has an odd length
// or contains non-hex characters.
//
// Signatures:
//
//	( value any ) -> string
func (Hex) Decode(value any) (string, error) {
	raw, err := hex.DecodeString(convert.ToString(value))
	if err != nil {
		return "", err
	}

	return string(raw), nil
}
