package funcs

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"io"

	"github.com/JFAexe/pkg/convert"
	"github.com/JFAexe/pkg/template"
	"github.com/goccy/go-yaml"
)

var _ NamespaceInit[YAML] = YAMLInit

// YAMLNamespace returns a function map exposing the [YAML] namespace
// as "yaml".
func YAMLNamespace() template.FuncMap {
	return template.FuncMap{
		"yaml": NamespaceVariadic(YAMLInit),
	}
}

// YAMLFunctions returns a function map binding every [YAML] method under
// the "yaml" prefix.
func YAMLFunctions() template.FuncMap {
	return NamespaceFunctions[YAML]("yaml")
}

// YAMLInit implements the "yaml" namespace dispatch: it encodes the
// first argument to YAML, see [YAML.Encode].
func YAMLInit(ns YAML, args []any) (any, error) {
	return ns.Encode(args[0])
}

// YAML provides functions for encoding and decoding YAML data.
//
// Multiline strings are written with literal block style, byte slices
// are written as !!binary scalars with base64 content. Flow style is
// available via [YAML.EncodeFlow].
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	YAML ( Map "name" "Alice" ) -> "name: Alice\n"
//	Map "name" "Alice" | YAML -> "name: Alice\n"
type YAML struct{}

// Encode encodes the piped value into a YAML string.
//
// Mappings, sequences and scalars are encoded per YAML rules. Multiline
// strings are written using literal block style (|) instead of quoted
// strings with escapes. Byte slices are written as !!binary scalars
// with the base64-encoded content.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	YAML.Encode ( Map "name" "Alice" ) -> "name: Alice\n"
//	List 1 2 3 | YAML.Encode -> "- 1\n- 2\n- 3\n"
//	YAML.Encode "line1\nline2" -> "|-\n  line1\n  line2\n"
func (YAML) Encode(value any) (string, error) {
	out, err := yaml.MarshalWithOptions(value, yaml.UseLiteralStyleIfMultiline(true), yaml.CustomMarshaler(yamlBinaryMarshaler))
	if err != nil {
		return "", fmt.Errorf("failed to marshal yaml: %w", err)
	}

	return string(out), nil
}

// EncodeFlow encodes the piped value into a YAML string using flow
// style: collections are written inline in JSON-like form instead of
// indented blocks.
//
// Multiline strings still use literal block style and byte slices are
// written as !!binary scalars, see [YAML.Encode].
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	YAML.EncodeFlow ( Map "a" 1 "b" ( List 1 2 ) ) -> "{a: 1, b: [1, 2]}\n"
//	List 1 2 3 | YAML.EncodeFlow -> "[1, 2, 3]\n"
func (YAML) EncodeFlow(value any) (string, error) {
	out, err := yaml.MarshalWithOptions(value, yaml.Flow(true), yaml.UseLiteralStyleIfMultiline(true), yaml.CustomMarshaler(yamlBinaryMarshaler))
	if err != nil {
		return "", fmt.Errorf("failed to marshal yaml: %w", err)
	}

	return string(out), nil
}

// Decode decodes the piped YAML string into a Go value.
//
// Mappings become map[string]any with stringified keys, sequences become
// []any, and scalars are converted per YAML rules. Duplicate map keys are
// allowed, the last value wins. Returns an error when the value is not valid
// YAML.
//
// Signatures:
//
//	( value any ) -> any
//
// Examples:
//
//	YAML.Decode "a: 1\nb: text" -> map[a:1 b:text]
//	YAML.Decode "- 1\n- 2" -> [1 2]
//	"name: Alice" | YAML.Decode -> map[name:Alice]
func (YAML) Decode(value any) (any, error) {
	var out any

	if err := yaml.UnmarshalWithOptions(convert.ToByteSlice(value), &out, yaml.AllowDuplicateMapKey(), yaml.CustomUnmarshaler(yamlBinaryUnmarshaler)); err != nil {
		return nil, fmt.Errorf("failed to unmarshal yaml: %w", err)
	}

	return out, nil
}

// DecodeAll decodes every YAML document in the piped string into Go values.
//
// Documents separated by "---" are decoded in input order. Decoding rules
// match [YAML.Decode]: mappings become map[string]any, sequences become
// []any, and duplicate map keys are allowed with the last value winning.
// Empty input yields an empty list. Returns an error when any document is
// not valid YAML; on error no partial result is returned.
//
// Signatures:
//
//	( value any ) -> []any
//
// Examples:
//
//	YAML.DecodeAll "a: 1\n---\nb: 2" -> [map[a:1] map[b:2]]
//	YAML.DecodeAll "" -> []
func (YAML) DecodeAll(value any) ([]any, error) {
	var (
		dec = yaml.NewDecoder(bytes.NewReader(convert.ToByteSlice(value)), yaml.AllowDuplicateMapKey(), yaml.CustomUnmarshaler(yamlBinaryUnmarshaler))
		out = make([]any, 0)
	)

	for {
		var doc any

		if err := dec.Decode(&doc); err != nil {
			if errors.Is(err, io.EOF) {
				break
			}

			return nil, fmt.Errorf("failed to unmarshal yaml: %w", err)
		}

		out = append(out, doc)
	}

	return out, nil
}

func yamlBinaryMarshaler(b []byte) ([]byte, error) {
	var buf bytes.Buffer

	buf.WriteString(`!!binary "`)
	buf.Write(base64.StdEncoding.AppendEncode(nil, b))
	buf.WriteByte('"')

	return buf.Bytes(), nil
}

func yamlBinaryUnmarshaler(d *[]byte, r []byte) error {
	var s string

	if err := yaml.Unmarshal(r, &s); err != nil {
		return err
	}

	*d = []byte(s)

	return nil
}
