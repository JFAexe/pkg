package funcs

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"

	"github.com/JFAexe/pkg/convert"
	"github.com/JFAexe/pkg/template"
)

var _ NamespaceInit[JSON] = JSONInit

// JSONNamespace returns a function map exposing the [JSON] namespace
// as "json".
func JSONNamespace() template.FuncMap {
	return template.FuncMap{
		"json": NamespaceVariadic(JSONInit),
	}
}

// JSONFunctions returns a function map binding every [JSON] method under
// the "json" prefix.
func JSONFunctions() template.FuncMap {
	var ns JSON

	return NamespaceFunctions("json", ns)
}

// JSONInit implements the "json" namespace dispatch: it returns the
// pretty-encoded JSON of the first argument, see [JSON.EncodePretty].
func JSONInit(ns JSON, args []any) (any, error) {
	return ns.EncodePretty(args[0])
}

// JSON provides functions for encoding and decoding JSON.
//
// Calling the namespace itself encodes the piped value as pretty-printed
// JSON, the same as [JSON.EncodePretty].
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	JSON "text" -> "text"
type JSON struct{}

// Encode serializes the piped value as a compact JSON string.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	JSON.Encode ( Map "a" ( List 1 2 ) ) -> {"a":[1,2]}
//	JSON.Encode "text" -> "text"
func (JSON) Encode(value any) (string, error) {
	out, err := json.Marshal(value)
	if err != nil {
		return "", fmt.Errorf("failed to marshal json: %w", err)
	}

	return string(out), nil
}

// EncodePretty serializes the piped value as a JSON string indented
// with two spaces.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	JSON.EncodePretty ( Map "a" 1 ) -> "{\n  \"a\": 1\n}"
func (JSON) EncodePretty(value any) (string, error) {
	out, err := json.Marshal(value, jsontext.Multiline(true), jsontext.WithIndent("  "))
	if err != nil {
		return "", fmt.Errorf("failed to marshal json: %w", err)
	}

	return string(out), nil
}

// Decode parses the piped JSON document and returns the resulting
// value: maps, lists, strings, numbers, booleans and nil.
//
// Signatures:
//
//	( value any ) -> any
//
// Examples:
//
//	JSON.Decode "{\"a\":1}" -> map[a:1]
//	JSON.Decode "[1,2]" -> [1 2]
//	JSON.Decode "oops" -> error: failed to unmarshal json: ...
func (JSON) Decode(value any) (any, error) {
	var out any

	if err := json.Unmarshal(convert.ToByteSlice(value), &out); err != nil {
		return nil, fmt.Errorf("failed to unmarshal json: %w", err)
	}

	return out, nil
}
