package funcs

import (
	"fmt"

	"github.com/JFAexe/pkg/convert"
	"github.com/JFAexe/pkg/env"
	"github.com/JFAexe/pkg/env/dotenv"
	"github.com/JFAexe/pkg/template"
)

var _ NamespaceInit[Dotenv] = DotenvInit

// DotenvNamespace returns a function map exposing the [Dotenv] namespace
// as "dotenv" bound to the given scope.
func DotenvNamespace(scope env.Scope) template.FuncMap {
	return template.FuncMap{
		"dotenv": NamespaceVariadic(DotenvInit, Dotenv{
			Scope: scope,
		}),
	}
}

// DotenvFunctions returns a function map binding every [Dotenv] method
// under the "dotenv" prefix.
func DotenvFunctions(scope env.Scope) template.FuncMap {
	return NamespaceFunctions("dotenv", Dotenv{
		Scope: scope,
	})
}

// DotenvInit implements the "dotenv" namespace dispatch: it encodes
// the first argument into a .env string, see [Dotenv.Encode].
func DotenvInit(ns Dotenv, args []any) (any, error) {
	return ns.Encode(args[0])
}

// Dotenv provides functions for encoding and decoding .env data.
//
// Variable references in expanded operations are resolved against the scope
// supplied to [DotenvNamespace] and [DotenvFunctions].
//
// Calling the namespace with an argument encodes it into a .env string,
// the same as [Dotenv.Encode]. Without arguments it returns the namespace
// instance.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	Dotenv ( Map "KEY" "value" ) -> "KEY=\"value\"\n"
//	Map "KEY" "value" | Dotenv -> "KEY=\"value\"\n"
type Dotenv struct {
	Scope env.Scope
}

// Encode encodes the piped map into a .env string.
//
// Every value is written in double quotes, and the output ends with a
// newline. Variable references are preserved unexpanded, see
// [Dotenv.EncodeExpanded] for the expanding variant.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	Map "KEY" "$HOME/path" | Dotenv.Encode -> "KEY=\"$HOME/path\"\n"
func (Dotenv) Encode(value any) (string, error) {
	out, err := dotenv.Marshal(convert.ToMap(value, convert.ToString, convert.ToString), dotenv.WithEncoderExpand(false))
	if err != nil {
		return "", fmt.Errorf("failed to marshal .env: %w", err)
	}

	return string(out), nil
}

// EncodeExpanded encodes the piped map into a .env string, expanding
// variable references in values against the bound scope.
//
// Unlike [Dotenv.Encode], references within values are resolved recursively
// using the underlying source of the bound scope, like [Env.Expand]. The
// output ends with a newline.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	Map "KEY" "${DOCS_MISSING:-fallback}/path" | Dotenv.EncodeExpanded -> "KEY=\"fallback/path\"\n"
func (ns Dotenv) EncodeExpanded(value any) (string, error) {
	out, err := dotenv.Marshal(convert.ToMap(value, convert.ToString, convert.ToString), dotenv.WithEncoderExpand(true), dotenv.WithEncoderSource(ns.Scope.Source))
	if err != nil {
		return "", fmt.Errorf("failed to marshal .env: %w", err)
	}

	return string(out), nil
}

// Decode decodes the piped .env string into a map.
//
// Keys and values are returned as strings; comments and blank lines
// are ignored. Variable references within values are preserved
// as-is, see [Dotenv.DecodeExpanded] for the expanding variant.
//
// Signatures:
//
//	( value any ) -> map[string]string
//
// Examples:
//
//	Dotenv.Decode "KEY=value" -> map[KEY:value]
//	Dotenv.Decode "KEY=$OTHER" -> map[KEY:$OTHER]
//	Dotenv.Decode "# comment\nKEY=value" -> map[KEY:value]
func (Dotenv) Decode(value any) (env.Map, error) {
	var out env.Map

	if err := dotenv.Unmarshal(convert.ToByteSlice(value), &out, dotenv.WithDecoderExpand(false)); err != nil {
		return nil, fmt.Errorf("failed to unmarshal .env: %w", err)
	}

	return out, nil
}

// DecodeExpanded decodes the piped .env string into a map, expanding variable
// references in values against the bound scope.
//
// Unlike [Dotenv.Decode], references within values are resolved recursively
// using the underlying source of the bound scope as the fallback, while
// values defined in the same data are still available.
//
// Signatures:
//
//	( value any ) -> map[string]string
//
// Examples:
//
//	Dotenv.DecodeExpanded "KEY=${DOCS_MISSING:-fallback}/path" -> map[KEY:fallback/path]
//	Dotenv.DecodeExpanded "KEY=${MISSING:-fallback}" -> map[KEY:fallback]
func (ns Dotenv) DecodeExpanded(value any) (env.Map, error) {
	var out env.Map

	if err := dotenv.Unmarshal(convert.ToByteSlice(value), &out, dotenv.WithDecoderExpand(true), dotenv.WithDecoderSource(ns.Scope.Source)); err != nil {
		return nil, fmt.Errorf("failed to unmarshal .env: %w", err)
	}

	return out, nil
}
