// Package funcs provides additional functions and namespaces for templates.
// Its registration functions return function maps for use with text and
// HTML templates.
package funcs

import (
	"errors"
	"maps"
	"reflect"
	"slices"
	"strings"

	"github.com/JFAexe/pkg/convert"
	"github.com/JFAexe/pkg/reflection"
	"github.com/JFAexe/pkg/template"
)

var (
	// ErrValueRequired is the base error reported by namespace dispatch
	// functions when the required value argument is missing.
	ErrValueRequired = errors.New("value is required")
	// ErrTooManyArguments is the base error reported by namespace dispatch
	// functions when more arguments are supplied than expected.
	ErrTooManyArguments = errors.New("too many arguments")
)

const maxRangeLength = 1 << 20

// NamespaceInit is the dispatch function of a variadic namespace:
// it receives the namespace instance and the call arguments and
// returns the call result.
type NamespaceInit[T any] func(T, []any) (any, error)

// Namespace returns a factory creating a namespace instance of type T.
//
// The first non-zero value from base is used as the instance, which
// allows binding preconfigured namespaces, e.g. with a preset scope.
// The instance is returned on every call, the factory takes no
// arguments.
func Namespace[T comparable](base ...T) func() any {
	ns := coalesceZero(base)

	return func() any {
		return ns
	}
}

// NamespaceVariadic returns a factory creating a variadic namespace
// function of type T.
//
// Called without arguments the function returns the namespace instance,
// with arguments it dispatches to fn. The first non-zero value from
// base is used as the instance.
func NamespaceVariadic[T any](fn NamespaceInit[T], base ...T) func(...any) (any, error) {
	ns := coalesceZero(base)

	return func(args ...any) (any, error) {
		if len(args) == 0 || fn == nil {
			return ns, nil
		}

		return fn(ns, args)
	}
}

// NamespaceFunctions returns a function map binding every method of
// the instance as prefix + method name, e.g. the "to" prefix and the
// Bool method become "toBool".
func NamespaceFunctions(prefix string, instance any) template.FuncMap {
	var (
		val = reflection.IndirectValue(instance)
		typ = val.Type()
		out = make(template.FuncMap, typ.NumMethod())
	)

	prefix = strings.TrimSpace(prefix)

	for i := range typ.NumMethod() {
		out[prefix+typ.Method(i).Name] = val.Method(i).Interface()
	}

	return out
}

func coalesceZero[T any](possible []T) T {
	for _, p := range possible {
		if v := reflect.ValueOf(p); v.IsValid() && !v.IsZero() {
			return p
		}
	}

	var zero T

	return zero
}

func normalizeString(value any) string {
	return strings.ToLower(strings.TrimSpace(convert.ToString(value)))
}

func joinKeys[M ~map[string]V, V any](m M) string {
	return strings.Join(slices.Sorted(maps.Keys(m)), ", ")
}

func popOne(args []any) (first any, rest []any) {
	return args[len(args)-1], args[:len(args)-1]
}

func popTwo(args []any) (first, second any, rest []any) {
	return args[len(args)-1], args[len(args)-2], args[:len(args)-2]
}
