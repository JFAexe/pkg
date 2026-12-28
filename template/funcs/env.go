package funcs

import (
	"github.com/JFAexe/pkg/convert"
	"github.com/JFAexe/pkg/env"
	"github.com/JFAexe/pkg/template"
)

var _ NamespaceInit[Env] = EnvInit

// EnvNamespace returns a function map exposing the [Env] namespace
// as "env" bound to the given scope.
func EnvNamespace(scope env.Scope) template.FuncMap {
	return template.FuncMap{
		"env": NamespaceVariadic(EnvInit, Env{
			Scope: scope,
		}),
	}
}

// EnvFunctions returns a function map binding every [Env] method under
// the "env" prefix.
func EnvFunctions(scope env.Scope) template.FuncMap {
	return NamespaceFunctions("env", Env{
		Scope: scope,
	})
}

// EnvInit implements the "env" namespace dispatch: it returns the value
// of the environment variable named by the first argument, see [Env.Get].
func EnvInit(ns Env, args []any) (any, error) {
	return ns.Get(convert.ToStringSlice(args)[0]), nil
}

// Env provides functions for working with environment variables.
//
// Values are read from the scope supplied to [EnvNamespace] and
// [EnvFunctions]. Set, Unset, BatchSet and BatchUnset modify that scope
// and return an empty string.
//
// Variable values may contain nested references which are expanded
// recursively (up to 16 levels) by [Env.Get] and [Env.Or], but not
// by [Env.RawGet] and [Env.RawOr].
//
// Keys are normalized with [Env.ToKey]: surrounding whitespace is trimmed,
// letters are uppercased, and all non-alphanumeric characters are replaced
// with underscores.
//
// Calling the namespace with a key returns the value of that variable, the
// same as [Env.Get]. Without arguments it returns the namespace instance.
//
// Signatures:
//
//	( key any ) -> string
//
// Examples:
//
//	Env.Set "DOCS_VAR" "hello" -> ""
//	Env "DOCS_VAR" -> hello
//	"DOCS_VAR" | Env -> hello
//	Env "MISSING_VAR" -> ""
type Env struct {
	// Scope is the environment source used by the namespace.
	Scope env.Scope
}

// Escape replaces dollar signs in the piped value with double dollar signs
// so the value can be safely embedded into another value that will undergo
// [Env.Expand] processing.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	Env.Escape "cost: $5" -> cost: $$5
//	Env.Escape "no dollars" -> no dollars
func (Env) Escape(value any) string {
	return env.Escape(convert.ToString(value))
}

// Unescape reverses [Env.Escape], replacing double dollar signs back
// to single dollar signs.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	Env.Unescape "cost: $$5" -> cost: $5
//	Env.Unescape "$$" -> $
func (Env) Unescape(value any) string {
	return env.Unescape(convert.ToString(value))
}

// ToKey normalizes the piped value into a valid environment variable
// key: surrounding whitespace is trimmed, letters are uppercased,
// and all non-alphanumeric characters are replaced with underscores.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	Env.ToKey "hello world" -> HELLO_WORLD
//	Env.ToKey "my-app.name" -> MY_APP_NAME
//	Env.ToKey "  spaces  " -> SPACES
//	Env.ToKey "mixed-Case_key" -> MIXED_CASE_KEY
func (Env) ToKey(value any) string {
	return env.ToKey(convert.ToString(value))
}

// RawExpand expands "$NAME" and "${NAME}" references in value using
// the piped map as the lookup source, without applying any
// normalization to names.
//
// Unlike [Env.Expand], lookups go to the supplied map rather than
// the scope bound to the namespace. The scope bound by [EnvNamespace]
// is ignored.
//
// Returns an error for malformed expressions and failed ${VAR:?msg} checks.
//
// Signatures:
//
//	( m any, value any ) -> string
//
// Examples:
//
//	Env.RawExpand ( Map "who" "world" ) "hi $who" -> hi world
func (ns Env) RawExpand(m any, value any) (string, error) {
	return env.RawExpand(convert.ToString(value), env.NewMapSource(convert.ToMap(m, convert.ToString, convert.ToString)))
}

// Expand substitutes variable references in the piped value using
// the bound scope.
//
// The following forms are recognized:
//
//	$VAR    simple reference
//	${VAR}  braced reference
//	$$      literal dollar sign
//
// Within braces, POSIX-style operators are supported:
//
//	${VAR:-word}  use word when VAR is unset or empty
//	${VAR-word}   use word when VAR is unset
//	${VAR:=word}  assign word to VAR when unset or empty, use word
//	${VAR=word}   assign word to VAR when unset, use word
//	${VAR:+word}  use word when VAR is set and non-empty, empty otherwise
//	${VAR+word}   use word when VAR is set (even if empty), empty otherwise
//	${VAR:?msg}   fail with msg when VAR is unset or empty
//	${VAR?msg}    fail with msg when VAR is unset
//
// The word and msg parts are themselves subject to expansion.
// References within resolved values are expanded recursively, up to
// 16 levels of nesting.
//
// Returns an error for malformed expressions and failed ${VAR:?msg} checks.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	Env.Set "DOCS_HOME" "/home/docs" -> ""
//	Env.Set "DOCS_EMPTY" "" -> ""
//	Env.Expand "Home is $DOCS_HOME" -> Home is /home/docs
//	Env.Expand "Cost: $$5" -> Cost: $5
//	Env.Expand "${DOCS_MISSING:-dumb}" -> dumb
//	Env.Expand "${DOCS_MISSING-fallback}" -> fallback
//	Env.Expand "${DOCS_EMPTY:-fallback}" -> fallback
//	Env.Expand "${DOCS_EMPTY-fallback}" -> ""
//	Env.Expand "${DOCS_HOME:+set}" -> set
//	Env.Expand "${DOCS_MISSING:+set}" -> ""
//	Env.Expand "${DOCS_MISSING:?must be set}" -> error: parameter is null or not set: DOCS_MISSING: must be set
//	Env.Expand "${DOCS_ASSIGN:=default}" -> default
func (ns Env) Expand(value any) (string, error) {
	return ns.Scope.Expand(convert.ToString(value))
}

// Get returns the value of the environment variable key,
// or an empty string when it is not set.
//
// Nested references within the value are expanded recursively,
// up to 16 levels of nesting.
//
// This is the same as calling the namespace directly.
//
// Signatures:
//
//	( key any ) -> string
//
// Examples:
//
//	Env.Get "DOCS_VAR" -> hello
//	"DOCS_VAR" | Env.Get -> hello
//	Env.Get "MISSING_VAR" -> ""
func (ns Env) Get(key any) string {
	return ns.Scope.Get(convert.ToString(key))
}

// RawGet returns the raw value of the environment variable key
// without any expansion, or an empty string when it is not set.
//
// Unlike [Env.Get], nested references within the value are
// returned as-is.
//
// Signatures:
//
//	( key any ) -> string
//
// Examples:
//
//	Env.Set "DOCS_RAW" "$DOCS_HOME/path" -> ""
//	Env.RawGet "DOCS_RAW" -> $DOCS_HOME/path
func (ns Env) RawGet(key any) string {
	return ns.Scope.RawGet(convert.ToString(key))
}

// RawOr returns the raw value of the environment variable key,
// or fallback when it is not set or empty.
//
// Like [Env.RawGet], nested references within the value are
// returned as-is.
//
// Signatures:
//
//	( default any, key any ) -> string
//
// Examples:
//
//	Env.RawOr "fallback" "DOCS_RAW" -> $DOCS_HOME/path
//	Env.RawOr "fallback" "MISSING_VAR" -> fallback
func (ns Env) RawOr(fallback, key any) string {
	return ns.Scope.RawOr(convert.ToString(key), convert.ToString(fallback))
}

// Or returns the value of the environment variable key,
// or fallback when it is not set or empty.
//
// Unlike [Env.RawOr], nested references within the value are
// expanded recursively, up to 16 levels of nesting.
//
// Signatures:
//
//	( default any, key any ) -> string
//
// Examples:
//
//	Env.Or "fallback" "DOCS_VAR" -> hello
//	Env.Or "fallback" "MISSING_VAR" -> fallback
func (ns Env) Or(fallback, key any) string {
	return ns.Scope.Or(convert.ToString(key), convert.ToString(fallback))
}

// IsSet reports whether the environment variable key is set
// in the bound scope.
//
// A variable set to an empty string is still considered set.
//
// Signatures:
//
//	( key any ) -> bool
//
// Examples:
//
//	Env.IsSet "DOCS_VAR" -> true
//	Env.IsSet "MISSING_VAR" -> false
func (ns Env) IsSet(key any) bool {
	return ns.Scope.IsSet(convert.ToString(key))
}

// Set sets the environment variable key to value and returns
// an empty string.
//
// Returns an error when the bound scope rejects the write.
//
// Signatures:
//
//	( key any, value any ) -> string
//
// Examples:
//
//	Env.Set "DOCS_VAR" "hello" -> ""
//	Env.Set "do var" "value" -> ""
func (ns Env) Set(key, value any) (string, error) {
	return "", ns.Scope.Set(convert.ToString(key), convert.ToString(value))
}

// BatchSet sets multiple environment variables from the piped map
// and returns an empty string.
//
// Returns an error when the bound scope rejects the write.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	Env.BatchSet ( Map "DOCS_A" "1" "DOCS_B" "2" ) -> ""
func (ns Env) BatchSet(m any) (string, error) {
	return "", ns.Scope.BatchSet(convert.ToMap(m, convert.ToString, convert.ToString))
}

// Unset removes the environment variable key from the bound scope and returns
// an empty string.
//
// Returns an error when the bound scope rejects the write.
//
// Signatures:
//
//	( key any ) -> string
//
// Examples:
//
//	Env.Unset "do var" -> ""
func (ns Env) Unset(key any) (string, error) {
	return "", ns.Scope.Unset(convert.ToString(key))
}

// BatchUnset removes multiple environment variables and returns
// an empty string.
//
// Keys can be passed as separate arguments or as a single list.
// Nested lists are not flattened. Returns an error when the bound scope
// rejects the write.
//
// Signatures:
//
//	( keys ...any ) -> string
//	( keys []any ) -> string
//
// Examples:
//
//	Env.BatchUnset "DOCS_A" "DOCS_B" -> ""
//	List "DOCS_A" "DOCS_B" | Env.BatchUnset -> ""
func (ns Env) BatchUnset(keys ...any) (string, error) {
	return "", ns.Scope.BatchUnset(convert.ToStringSlice(listArgSlice(keys)))
}

// Map returns a snapshot of the current bound scope as a map.
//
// Keys are normalized and values are returned raw, without expansion
// of nested references.
//
// Signatures:
//
//	( ) -> map[string]string
//
// Examples:
//
//	Env.Set "DOCS_X" "7" -> ""
//	Env.Map | IndexOr "DOCS_X" "missing" -> 7
func (ns Env) Map() env.Map {
	return ns.Scope.Environ()
}

// Is exposes the predicate methods of the Env namespace as a map, so they
// can be passed as predicates.
//
// Examples:
//
//	Env.Set "DOCS_VAR" "1" -> ""
//	List "DOCS_VAR" "DOCS_MISSING" | List.Filter Env.Is.Set -> [DOCS_VAR]
func (ns Env) Is() template.FuncMap {
	return template.FuncMap{
		"Set": ns.IsSet,
	}
}
