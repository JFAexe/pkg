package funcs

import (
	"fmt"

	"github.com/JFAexe/pkg/convert"
	"github.com/JFAexe/pkg/template"
	"github.com/pelletier/go-toml/v2"
)

var _ NamespaceInit[TOML] = TOMLInit

// TOMLNamespace returns a function map exposing the [TOML] namespace
// as "toml".
func TOMLNamespace() template.FuncMap {
	return template.FuncMap{
		"toml": NamespaceVariadic(TOMLInit),
	}
}

// TOMLFunctions returns a function map binding every [TOML] method under
// the "toml" prefix.
func TOMLFunctions() template.FuncMap {
	var ns TOML

	return NamespaceFunctions("toml", ns)
}

// TOMLInit implements the "toml" namespace dispatch: it returns the
// TOML encoding of the first argument, see [TOML.Encode].
func TOMLInit(ns TOML, args []any) (any, error) {
	return ns.Encode(args[0])
}

// TOML provides functions for encoding and decoding TOML.
//
// Calling the namespace with an argument encodes it as TOML, the same as
// [TOML.Encode]. Without arguments it returns the namespace instance.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	TOML ( Map "a" 1 ) -> "a = 1\n"
type TOML struct{}

// Encode serializes the piped value as a TOML document.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	TOML.Encode ( Map "a" 1 ) -> "a = 1\n"
//	TOML.Encode "text" -> error: failed to marshal toml: ...
func (TOML) Encode(value any) (string, error) {
	out, err := toml.Marshal(value)
	if err != nil {
		return "", fmt.Errorf("failed to marshal toml: %w", err)
	}

	return string(out), nil
}

// Decode parses the piped TOML document and returns the resulting
// value: maps, lists, strings, numbers, booleans and times.
//
// Signatures:
//
//	( value any ) -> any
//
// Examples:
//
//	TOML.Decode "a = 1" -> map[a:1]
//	TOML.Decode "a = oops" -> error: failed to unmarshal toml: ...
func (TOML) Decode(value any) (any, error) {
	var out any

	if err := toml.Unmarshal(convert.ToByteSlice(value), &out); err != nil {
		return nil, fmt.Errorf("failed to unmarshal toml: %w", err)
	}

	return out, nil
}
