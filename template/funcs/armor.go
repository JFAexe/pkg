package funcs

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/JFAexe/pkg/armor"
	"github.com/JFAexe/pkg/convert"
	"github.com/JFAexe/pkg/reflection"
	"github.com/JFAexe/pkg/template"
)

// Common armor block types.
var ArmorCommonTypes = map[string]any{
	"Age":                "AGE ENCRYPTED FILE",
	"Certificate":        "CERTIFICATE",
	"CertificateRequest": "CERTIFICATE REQUEST",
	"PrivateKey":         "PRIVATE KEY",
	"PublicKey":          "PUBLIC KEY",
	"PGP": map[string]any{
		"Signature":  "PGP SIGNATURE",
		"Message":    "PGP MESSAGE",
		"PublicKey":  "PGP PUBLIC KEY BLOCK",
		"PrivateKey": "PGP PRIVATE KEY BLOCK",
	},
}

var _ NamespaceInit[Armor] = ArmorInit

// ArmorNamespace returns a function map exposing the [Armor] namespace
// as "armor".
func ArmorNamespace() template.FuncMap {
	return template.FuncMap{
		"armor": NamespaceVariadic(ArmorInit),
	}
}

// ArmorFunctions returns a function map binding every [Armor] method under
// the "armor" prefix.
func ArmorFunctions() template.FuncMap {
	return NamespaceFunctions[Armor]("armor")
}

// ArmorInit implements the "armor" namespace dispatch: it armors the
// arguments as plain PEM, see [Armor.Encode].
func ArmorInit(ns Armor, args []any) (any, error) {
	return ns.Encode(args...)
}

// Armor provides functions for PEM armoring arbitrary payloads, in the
// spirit of OpenPGP ASCII armor.
//
// [Armor.Encode] produces plain PEM: a "-----BEGIN type-----" line,
// optional headers, base64 data wrapped at 64 characters and the END
// line, with CRLF line endings. [Armor.EncodeSum] adds an OpenPGP CRC-24
// checksum line ("=XXXX") before the END line.
//
// Calling the namespace with arguments armors the piped value, the same
// as [Armor.Encode]. Without arguments it returns the namespace instance.
//
// Signatures:
//
//	( data any ) -> string
//	( type string, data any ) -> string
//	( type string, headers map, data any ) -> string
//
// Examples:
//
//	Armor "payload" -> -----BEGIN DATA----- ...
//	Armor "SECRET" "payload" -> -----BEGIN SECRET----- ...
//	Armor "SECRET" ( Map "Version" "1" ) "payload"
type Armor struct{}

// Encode armors the payload as plain PEM, see [Armor].
//
// The type defaults to "DATA". Headers are written following
// [encoding/pem] order: "Proc-Type" first when present, the remaining
// headers sorted by key. Header keys must be printable ASCII without
// colons, values must be printable ASCII. Leading and trailing whitespace
// around header keys and values is not preserved when decoding. No blank
// line is written when there are no headers.
//
// Signatures:
//
//	( data any ) -> string
//	( type string, data any ) -> string
//	( type string, headers map, data any ) -> string
//
// Examples:
//
//	Armor.Encode "payload" -> -----BEGIN DATA----- ...
//	Armor.Encode "SECRET" "payload" -> -----BEGIN SECRET----- ...
//	Armor.Encode "SECRET" ( Map "Version" "1" ) "payload"
func (Armor) Encode(args ...any) (string, error) {
	return armorEncode(args, false)
}

// EncodeSum armors the payload like [Armor.Encode], adding an OpenPGP
// CRC-24 checksum line before the END line.
//
// The resulting armor has the RFC 4880 shape with a checksum. It is
// accepted by [Armor.Decode] and by OpenPGP tooling.
//
// Signatures:
//
//	( data any ) -> string
//	( type string, data any ) -> string
//	( type string, headers map, data any ) -> string
//
// Examples:
//
//	Armor.EncodeSum "payload" -> -----BEGIN DATA----- ...
//	Armor.EncodeSum "SECRET" "payload" -> -----BEGIN SECRET----- ...
//	Armor.EncodeSum "SECRET" ( Map "Version" "1" ) "payload"
func (Armor) EncodeSum(args ...any) (string, error) {
	return armorEncode(args, true)
}

// Decode dearmors the first block of the piped text and returns its
// payload.
//
// An OpenPGP CRC-24 checksum line is verified when present, a mismatch is
// an error. Plain PEM without a checksum is decoded as is. Headers are
// not returned, see [Armor.Headers]. Any blocks after the first one and
// other trailing data are ignored.
//
// Signatures:
//
//	( data any ) -> string
//	( type string, data any ) -> string
//
// Examples:
//
//	Armor.Decode "-----BEGIN DATA----- ... -----END DATA-----" -> payload
//	Armor.Decode "SECRET" .blob -> payload
func (Armor) Decode(args ...any) (string, error) {
	var (
		kind string
		data []byte
	)

	switch len(args) {
	case 0:
		return "", fmt.Errorf("%w: expected data, or type, data", ErrValueRequired)
	case 1:
		data = convert.ToByteSlice(args[0])
	case 2:
		kind = convert.ToString(args[0])
		data = convert.ToByteSlice(args[1])
	default:
		return "", fmt.Errorf("%w: expected data, or type, data", ErrTooManyArguments)
	}

	block, err := armor.Decode(data)
	if err != nil {
		return "", err
	}

	if kind = strings.TrimSpace(kind); kind != "" && !strings.EqualFold(block.Type, kind) {
		return "", fmt.Errorf("%w: got %#q, expected %#q", armor.ErrInvalidValue, block.Type, kind)
	}

	return string(block.Bytes), nil
}

// DecodeAll dearmors every block of the piped text and returns its
// payloads in input order.
//
// An OpenPGP CRC-24 checksum line is verified when present, a mismatch is
// an error. Plain PEM without a checksum is decoded as is. Headers are
// not returned. Data outside blocks is ignored. Optional arguments before
// data set the accepted block types, case-insensitive; every block must
// match one of them. Types can be passed separately or as a single list.
//
// Signatures:
//
//	( data any ) -> []string
//	( types ...any, data any ) -> []string
//	( types []any, data any ) -> []string
//
// Examples:
//
//	Armor.DecodeAll .blob -> [payload1 payload2]
//	Armor.DecodeAll "SECRET" .blob -> [payload]
//	Armor.DecodeAll "SECRET" "MESSAGE" .blob -> [payload1 payload2]
//	Armor.DecodeAll ( List "SECRET" "MESSAGE" ) .blob -> [payload1 payload2]
func (Armor) DecodeAll(args ...any) ([]string, error) {
	if len(args) == 0 {
		return nil, fmt.Errorf("%w: expected data, or types..., data", ErrValueRequired)
	}

	var (
		data  = convert.ToByteSlice(args[len(args)-1])
		kinds []string
	)

	if len(args) > 1 {
		for _, kind := range convert.ToStringSlice(listArgSlice(args[:len(args)-1])) {
			if kind = strings.TrimSpace(kind); kind != "" {
				kinds = append(kinds, kind)
			}
		}
	}

	blocks, err := armor.DecodeAll(data)
	if err != nil {
		return nil, err
	}

	out := make([]string, len(blocks))

	for i, block := range blocks {
		if len(kinds) > 0 && !armorMatchesBlockType(block.Type, kinds) {
			return nil, fmt.Errorf("%w: block %d has type %#q, expected one of %q", armor.ErrInvalidValue, i, block.Type, joinStrings(slices.Values(kinds)))
		}

		out[i] = string(block.Bytes)
	}

	return out, nil
}

// Common returns commonly used armor block types keyed by short names.
// The result is a deep copy, editing it does not affect the namespace.
//
// Signatures:
//
//	( ) -> map[string]any
//
// Examples:
//
//	Armor.Common.Age -> AGE ENCRYPTED FILE
//	Armor.Common.PGP.Message -> PGP MESSAGE
func (Armor) Common() map[string]any {
	return reflection.Clone(ArmorCommonTypes)
}

// Type returns the type of the first armored block, e.g. "PGP MESSAGE".
//
// Signatures:
//
//	( data any ) -> string
//
// Examples:
//
//	Armor.Type .blob -> DATA
func (Armor) Type(value any) (string, error) {
	block, err := armor.Decode(convert.ToByteSlice(value))
	if err != nil {
		return "", err
	}

	return block.Type, nil
}

// Headers returns the headers of the first armored block. The result is
// a copy, editing it does not change the armor.
//
// Signatures:
//
//	( data any ) -> map[string]string
//
// Examples:
//
//	Armor.Headers .blob -> map[Version:1]
//	range $key, $value := Armor.Headers .blob
func (Armor) Headers(value any) (map[string]string, error) {
	block, err := armor.Decode(convert.ToByteSlice(value))
	if err != nil {
		return nil, err
	}

	return maps.Clone(block.Headers), nil
}

// Header returns a single header of the first armored block. A missing
// key yields an empty string.
//
// Signatures:
//
//	( data any, key string ) -> string
//
// Examples:
//
//	Armor.Header .blob "Version" -> 1
func (Armor) Header(value, key any) (string, error) {
	block, err := armor.Decode(convert.ToByteSlice(value))
	if err != nil {
		return "", err
	}

	return block.Headers[convert.ToString(key)], nil
}

// AddHeaders merges the given headers into the first armored block and
// re-armors it: existing headers are kept, same-named ones are overridden,
// the type and the payload are preserved, the checksum is recomputed.
//
// Signatures:
//
//	( data any, headers map ) -> string
//
// Examples:
//
//	Armor.AddHeaders .blob ( Map "Version" "2" )
func (Armor) AddHeaders(value, headers any) (string, error) {
	block, err := armor.Decode(convert.ToByteSlice(value))
	if err != nil {
		return "", err
	}

	merged := make(map[string]string, len(block.Headers)+8)

	maps.Copy(merged, block.Headers)
	maps.Copy(merged, convert.ToMap(headers, convert.ToString, convert.ToString))

	return armor.Encode(block.Type, block.Bytes, merged, true)
}

// Checksum returns the OpenPGP CRC-24 checksum of the piped data formatted as
// an armor checksum line.
//
// Signatures:
//
//	( data any ) -> string
func (Armor) Checksum(value any) string {
	return armor.Checksum(convert.ToByteSlice(value))
}

// Verify reports whether the piped armor is intact: every block is
// decodable and, when a block has a CRC-24 checksum line, it matches the
// payload. An input without any decodable block or with malformed armor
// is an error, a checksum mismatch yields false.
//
// Signatures:
//
//	( data any ) -> bool
func (Armor) Verify(value any) (bool, error) {
	return armor.Verify(convert.ToByteSlice(value))
}

func armorEncode(args []any, checksum bool) (string, error) {
	var (
		kind    = "DATA"
		data    []byte
		headers map[string]string
	)

	switch len(args) {
	case 0:
		return "", fmt.Errorf("%w: expected data, or type, data, or type, headers, data", ErrValueRequired)
	case 1:
		data = convert.ToByteSlice(args[0])
	case 2:
		kind = convert.ToString(args[0])
		data = convert.ToByteSlice(args[1])
	case 3:
		kind = convert.ToString(args[0])
		headers = convert.ToMap(args[1], convert.ToString, convert.ToString)
		data = convert.ToByteSlice(args[2])
	default:
		return "", fmt.Errorf("%w: expected data, or type, data, or type, headers, data", ErrTooManyArguments)
	}

	return armor.Encode(strings.TrimSpace(kind), data, headers, checksum)
}

func armorMatchesBlockType(kind string, accepted []string) bool {
	for _, candidate := range accepted {
		if strings.EqualFold(kind, candidate) {
			return true
		}
	}

	return false
}
