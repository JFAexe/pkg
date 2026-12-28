package funcs

import (
	"fmt"
	gomime "mime"

	"github.com/JFAexe/pkg/convert"
	"github.com/JFAexe/pkg/mime"
	"github.com/JFAexe/pkg/mime/typemap"
	"github.com/JFAexe/pkg/template"
)

var _ NamespaceInit[MIME] = MIMEInit

// MIMENamespace returns a function map exposing the [MIME] namespace
// as "mime".
func MIMENamespace() template.FuncMap {
	return template.FuncMap{
		"mime": NamespaceVariadic(MIMEInit),
	}
}

// MIMEFunctions returns a function map binding every [MIME] method under
// the "mime" prefix.
func MIMEFunctions() template.FuncMap {
	return NamespaceFunctions[MIME]("mime")
}

// MIMEInit implements the "mime" namespace dispatch: it encodes the
// first argument as a mime.types map, see [MIME.Encode].
func MIMEInit(ns MIME, args []any) (any, error) {
	return ns.Encode(args[0])
}

// MIME provides functions for working with MIME types, file extensions
// and mime.types files.
//
// Encoding produces a mime.types mapping (extension to MIME type);
// decoding parses one. Lookup functions use the standard library MIME
// registry, which can be extended with [MIME.AddExtensionType] and
// [MIME.Register].
//
// Calling the namespace with an argument encodes it as a mime.types
// string, the same as [MIME.Encode]. Without arguments it returns the
// namespace instance.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	MIME ( Map ".html" "text/html" ) -> "text/html html\n"
//	Map ".html" "text/html" | MIME -> "text/html html\n"
type MIME struct{}

// Encode serializes the piped map as a mime.types document.
//
// Keys are extensions and values are MIME types. Extensions are grouped
// by MIME type, one line per type, with leading dots stripped by default
// following mime.types convention. The result is sorted by type and
// extension.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	MIME.Encode ( Map ".html" "text/html" ".htm" "text/html" ) -> "text/html htm html\n"
//	Map ".json" "application/json" | MIME.Encode -> "application/json json\n"
func (MIME) Encode(value any) (string, error) {
	out, err := typemap.Marshal(convert.ToMap(value, convert.ToString, convert.ToString))
	if err != nil {
		return "", fmt.Errorf("failed to marshal mime.types: %w", err)
	}

	return string(out), nil
}

// Decode parses the piped mime.types document into an extension to MIME
// type map.
//
// Blank lines and comments are ignored. Extensions are normalized by
// [mime.ParseExtension] and keep a leading dot by default; MIME types
// are normalized by the standard library parser with parameters
// stripped.
//
// Signatures:
//
//	( value any ) -> map[string]string
//
// Examples:
//
//	MIME.Decode "text/html html htm" -> map[.htm:text/html .html:text/html]
//	MIME.Decode "# comment\ntext/plain txt" -> map[.txt:text/plain]
func (MIME) Decode(value any) (mime.Map, error) {
	var out mime.Map

	if err := typemap.Unmarshal(convert.ToByteSlice(value), &out); err != nil {
		return nil, fmt.Errorf("failed to unmarshal mime.types: %w", err)
	}

	return out, nil
}

// Normalize normalizes a file extension: surrounding whitespace is
// trimmed, a leading dot is added when missing and the result is
// lowercased.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	MIME.ParseExtension "TXT" -> .txt
//	MIME.ParseExtension " .md " -> .md
func (MIME) Normalize(value any) (string, error) {
	return mime.ParseExtension(convert.ToString(value))
}

// NormalizeMap normalizes the piped extension to MIME type map.
//
// Extension keys are normalized by [mime.ParseExtension]; MIME values
// are normalized by the standard library parser with parameters
// stripped. The original map is not modified.
//
// Signatures:
//
//	( value any ) -> map[string]string
//
// Examples:
//
//	MIME.Parse ( Map "HTML" "Text/HTML; charset=utf-8" ) -> map[.html:text/html]
func (MIME) NormalizeMap(value any) (mime.Map, error) {
	out, err := typemap.Parse(convert.ToMap(value, convert.ToString, convert.ToString))
	if err != nil {
		return nil, fmt.Errorf("failed to parse mime.types: %w", err)
	}

	return out, nil
}

// TypeByExtension returns the MIME type associated with the piped file
// extension using the standard library registry.
//
// The extension is normalized with [MIME.ParseExtension] first. An
// unknown extension yields an empty string. Text types may include a
// charset parameter, e.g. "text/html; charset=utf-8".
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	MIME.TypeByExtension ".html" -> text/html; charset=utf-8
//	MIME.TypeByExtension "txt" -> text/plain; charset=utf-8
func (MIME) TypeByExtension(value any) (string, error) {
	ext, err := mime.ParseExtension(convert.ToString(value))
	if err != nil {
		return "", err
	}

	return gomime.TypeByExtension(ext), nil
}

// ExtensionsByType returns the file extensions associated with the piped
// MIME type in the standard library registry.
//
// The type may include parameters; they are ignored during lookup. The
// returned extensions include leading dots and are sorted. An unknown
// type yields an empty list.
//
// Signatures:
//
//	( value any ) -> []string
//
// Examples:
//
//	MIME.ExtensionsByType "text/html" -> [.ehtml .htm .html .shtml]
func (MIME) ExtensionsByType(value any) ([]string, error) {
	out, err := gomime.ExtensionsByType(convert.ToString(value))
	if err != nil {
		return nil, fmt.Errorf("failed to find extensions for %#q: %w", convert.ToString(value), err)
	}

	if out == nil {
		return make([]string, 0), nil
	}

	return out, nil
}
