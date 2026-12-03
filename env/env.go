// Package env provides helpers for reading and writing process
// environment variables with normalized keys, plus $-style variable
// expansion.
//
// A nil Source and a nil layer inside a wrapping source read as an
// empty environment: lookups miss and writes are dropped. The zero
// values of MapSource and OverlaySource initialize themselves
// on first write. A Scope with a nil source reads the same way
// and rejects writes with an error.
package env

import (
	"strings"
	"unicode"

	"github.com/JFAexe/pkg/env/expand"
)

// Map is a plain key/value map used by the batch helpers.
type Map = map[string]string

// Escape replaces every "$" in value with "$$", so that the result can
// be passed through [RawExpand] without triggering expansion.
func Escape(value string) string {
	return strings.ReplaceAll(value, "$", "$$")
}

// Unescape replaces every "$$" in value with "$", reversing [Escape].
//
// The replacement is not perfectly reversible when the input contains
// an odd number of consecutive dollars; Unescape is intended for
// strings produced by [Escape].
func Unescape(value string) string {
	return strings.ReplaceAll(value, "$$", "$")
}

// ToKey normalizes key to an environment variable name.
//
// Whitespace is trimmed, letters are uppercased, and every character
// that is not a letter or digit is replaced with "_". The transformation
// is applied rune by rune, so multi-byte characters are preserved if
// they satisfy [unicode.IsLetter].
//
// Examples:
//
//	ToKey("app.name")  // "APP_NAME"
//	ToKey(" path/to ") // "PATH_TO"
//	ToKey("café")      // "CAFÉ"
func ToKey(key string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToUpper(r)
		}

		return '_'
	}, strings.TrimSpace(key))
}

// RawExpand expands "$NAME" and "${NAME}" references in value using
// scope, without applying any normalization to the names.
//
// A literal "$" is written as "$$". An unterminated "${" is emitted
// verbatim, without error. When lookup returns false for a name, the
// reference is replaced with the empty string; the function does not
// treat undefined variables as an error. A nil lookup is treated as a
// function that reports every name as undefined.
//
// Errors come from the ${...} operators (see below): [ErrUnset] for
// ":?", [ErrEmptyName] for an empty variable name, and
// [ErrExpandDepth] when nested expansions exceed the depth limit.
//
// Inside "${...}" the shell-style operators are supported:
//
//	${NAME:-word}  word if NAME is unset or empty, else NAME's value
//	${NAME-word}   word if NAME is unset, else NAME's value
//	${NAME:=word}  like ":-", and word is assigned to NAME (via
//	               [Scope.Set] on the enclosing scope)
//	${NAME=word}   like "-", with the same assignment side effect
//	${NAME:+word}  word if NAME is set and non-empty, else ""
//	${NAME+word}   word if NAME is set, else ""
//	${NAME:?word}  error [ErrUnset] if NAME is unset or empty, with
//	               word (expanded) as the message
//	${NAME?word}   error [ErrUnset] if NAME is unset
//
// The values substituted from lookup are themselves expanded
// recursively, so a variable containing "$OTHER" is expanded too;
// "$$" inside a variable value acts as a literal dollar.
//
// A nil scope is replaced with [Process]; if [Process] is also nil,
// value is returned unchanged (every variable is treated as unset).
func RawExpand(value string, source expand.Source) (string, error) {
	if !strings.Contains(value, "$") {
		return value, nil
	}

	return expand.NewExpander(source).Expand(value)
}

// RawLookup returns the raw value of key using [Process].
func RawLookup(key string) (string, bool) {
	return Process.RawLookup(key)
}

// Lookup returns the value of key with "$NAME" references expanded
// using [Process].
func Lookup(key string) (string, bool) {
	return Process.Lookup(key)
}

// RawGet returns the raw value of key using [Process], or "" if it is
// not defined.
func RawGet(key string) string {
	return Process.RawGet(key)
}

// Get returns the expanded value of key using [Process], or "" if it
// is not defined or expansion fails.
func Get(key string) string {
	return Process.Get(key)
}

// RawOr returns the raw value of key using [Process], or fallback if the
// variable is not defined or its value is empty.
func RawOr(key, fallback string) string {
	return Process.RawOr(key, fallback)
}

// Or returns the expanded value of key using [Process], or fallback if the
// variable is not defined, its value is empty, or expansion fails.
func Or(key, fallback string) string {
	return Process.Or(key, fallback)
}

// Expand expands "$NAME" and "${NAME}" references in value using
// [Process].
func Expand(value string) (string, error) {
	return Process.Expand(value)
}

// Set sets the environment variable named by key to value using
// [Process].
func Set(key, value string) error {
	return Process.Set(key, value)
}

// BatchSet calls [Set] for each entry of m.
func BatchSet(m Map) error {
	return Process.BatchSet(m)
}

// Unset removes the environment variable named by key using [Process].
func Unset(key string) error {
	return Process.Unset(key)
}

// BatchUnset calls [Unset] for each key.
func BatchUnset(keys []string) error {
	return Process.BatchUnset(keys)
}

// IsSet reports whether key is defined using [Process].
func IsSet(key string) bool {
	return Process.IsSet(key)
}

// Environ returns a copy of the process environment as a [Map] using
// [Process].
func Environ() Map {
	return Process.Environ()
}
