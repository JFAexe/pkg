package funcs

import (
	"os"

	"github.com/JFAexe/pkg/convert"
	"github.com/JFAexe/pkg/template"
)

// UtilFunctions returns a function map of standalone util
// functions not bound to a namespace.
func UtilFunctions() template.FuncMap {
	return template.FuncMap{
		"hostname": Hostname,
		"xor":      Xor,
	}
}

// Hostname returns the machine host name.
//
// Signatures:
//
//	( ) -> string
//
// Examples:
//
//	Hostname -> mycomputer.local
func Hostname() (string, error) {
	return os.Hostname()
}

// Xor combines the piped value with the key byte by byte, repeating
// the key as needed.
//
// Applying the same key twice restores the original value. An empty
// key returns the value unchanged. Note that XOR is not encryption:
// the result is not protected from analysis.
//
// Signatures:
//
//	( key any, value any ) -> string
//
// Examples:
//
//	Xor "key" "secret" -> (binary result)
//	Xor "key" ( Xor "key" "secret" ) -> secret
func Xor(key, value any) string {
	var (
		d = convert.ToByteSlice(value)
		k = convert.ToByteSlice(key)
	)

	if len(k) > 0 {
		for i := range d {
			d[i] ^= k[i%len(k)]
		}
	}

	return string(d)
}
