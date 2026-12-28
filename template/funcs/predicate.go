package funcs

import (
	"fmt"
	"slices"

	"github.com/JFAexe/pkg/convert"
	"github.com/JFAexe/pkg/reflection"
	"github.com/JFAexe/pkg/reflection/dynamic"
	"github.com/JFAexe/pkg/template"
)

type (
	// UnaryPredicate is a predicate accepting a single value.
	UnaryPredicate = func(any) bool
	// UnaryErrorPredicate is a predicate accepting a single value
	// and reporting a result with an optional error.
	UnaryErrorPredicate = func(any) (bool, error)
	// BinaryPredicate is a predicate accepting two values.
	BinaryPredicate = func(any, any) bool
	// BinaryErrorPredicate is a predicate accepting two values
	// and reporting a result with an optional error.
	BinaryErrorPredicate = func(any, any) (bool, error)
	// TernaryPredicate is a predicate accepting three values.
	TernaryPredicate = func(any, any, any) bool
	// TernaryErrorPredicate is a predicate accepting three values
	// and reporting a result with an optional error.
	TernaryErrorPredicate = func(any, any, any) (bool, error)
	// VariadicPredicate is a predicate accepting any number of values.
	VariadicPredicate = func(...any) bool
	// VariadicErrorPredicate is a predicate accepting any number
	// of values and reporting a result with an optional error.
	VariadicErrorPredicate = func(...any) (bool, error)
)

// PredicateNamespace returns a function map exposing the [Predicate] namespace
// as "predicate".
func PredicateNamespace() template.FuncMap {
	return template.FuncMap{
		"predicate": Namespace[Predicate](),
	}
}

// PredicateFunctions returns a function map binding every [Predicate] method
// under the "predicate" prefix.
func PredicateFunctions() template.FuncMap {
	var ns Predicate

	return NamespaceFunctions("predicate", ns)
}

// Predicate provides functions for composing predicates.
//
// The checked value comes last: bound arguments fill the parameters
// before it, e.g. one bound argument turns a binary predicate into
// a unary one.
//
// Composed predicates always have the UnaryErrorPredicate signature,
// func(value any) (bool, error), and can be passed wherever a predicate
// is accepted, e.g. by [List.Filter] or [List.Any].
//
// Namespaces expose their predicate methods as maps, e.g. [String.Is],
// so their binary and ternary methods become unary predicates through
// [Predicate.Bind] or by writing the predicate first and its bound
// arguments after it.
type Predicate struct{}

// And returns a predicate reporting true when every given predicate
// reports true for the value.
//
// All arguments must be unary predicates; an error of any predicate
// aborts the check.
//
// Signatures:
//
//	( predicates ...UnaryPredicate ) -> UnaryErrorPredicate
//	( predicates ...UnaryErrorPredicate ) -> UnaryErrorPredicate
//
// Examples:
//
//	List "ab" "cd" "ae" | List.Filter ( Predicate.And ( Predicate.Bind "a" ( String.Is.Prefix ) ) ( Predicate.Bind "b" ( String.Is.Suffix ) ) ) -> [ab]
func (Predicate) And(args ...any) (UnaryErrorPredicate, error) {
	preds, err := unaryPredicates(args)
	if err != nil {
		return nil, err
	}

	return combinePredicates(preds, true), nil
}

// Or returns a predicate reporting true when at least one of the
// given predicates reports true for the value.
//
// All arguments must be unary predicates; an error of any predicate
// aborts the check.
//
// Signatures:
//
//	( predicates ...UnaryPredicate ) -> UnaryErrorPredicate
//	( predicates ...UnaryErrorPredicate ) -> UnaryErrorPredicate
//
// Examples:
//
//	List 1 "a" true | List.Filter ( Predicate.Or Type.Is.String Type.Is.Bool ) -> [a true]
func (Predicate) Or(args ...any) (UnaryErrorPredicate, error) {
	preds, err := unaryPredicates(args)
	if err != nil {
		return nil, err
	}

	return combinePredicates(preds, false), nil
}

// Not returns a predicate reporting the negated result of the given
// unary predicate.
//
// Signatures:
//
//	( predicate UnaryPredicate ) -> UnaryErrorPredicate
//	( predicate UnaryErrorPredicate ) -> UnaryErrorPredicate
//
// Examples:
//
//	List 5 50 | List.Filter ( Predicate.Not ( Predicate.Bind 1 10 ( Math.Is.Between ) ) ) -> [50]
func (Predicate) Not(pred any) (UnaryErrorPredicate, error) {
	p, ok := unaryPredicate(pred)
	if !ok {
		return nil, fmt.Errorf("unsupported predicate type %T", pred)
	}

	return func(v any) (bool, error) {
		ok, err := p(v)
		if err != nil {
			return false, err
		}

		return !ok, nil
	}, nil
}

// Bind returns a predicate with the given arguments bound as leading
// arguments of the given predicate.
//
// The predicate comes last: bound arguments fill its parameters before
// the piped value, so a binary predicate becomes unary. At least one
// argument must be bound and their number must match the predicate:
// binary predicates take one bound argument, ternary ones two,
// variadic ones any number.
//
// Signatures:
//
//	( arg any, predicate BinaryPredicate ) -> UnaryErrorPredicate
//	( arg any, predicate BinaryErrorPredicate ) -> UnaryErrorPredicate
//	( arg1 any, arg2 any, predicate TernaryPredicate ) -> UnaryErrorPredicate
//	( arg1 any, arg2 any, predicate TernaryErrorPredicate ) -> UnaryErrorPredicate
//	( args ...any, predicate VariadicPredicate ) -> UnaryErrorPredicate
//	( args ...any, predicate VariadicErrorPredicate ) -> UnaryErrorPredicate
//
// Examples:
//
//	List "cat" "dog" | List.Filter ( Predicate.Bind "a" ( String.Is.Contains ) ) -> [cat]
//	List 1 5 50 | List.Filter ( Predicate.Bind 1 10 ( Math.Is.Between ) ) -> [1 5]
func (Predicate) Bind(args ...any) (UnaryErrorPredicate, error) {
	if len(args) < 2 {
		return nil, fmt.Errorf("%w: expected ...args, predicate", ErrValueRequired)
	}

	return bindPredicate(append(args[len(args)-1:], args[:len(args)-1]...))
}

// View returns a predicate applying the given unary predicate
// to the value of the piped item found at the given path.
//
// The predicate comes last and must be unary; at least one path
// element is required. Path elements are resolved with the same rules
// as in [Index]. Unresolvable paths yield false.
//
// Signatures:
//
//	( keys ...any, predicate UnaryPredicate ) -> UnaryErrorPredicate
//	( keys ...any, predicate UnaryErrorPredicate ) -> UnaryErrorPredicate
//
// Examples:
//
//	List ( Map "user" ( Map "age" 30 ) ) ( Map "user" ( Map "age" 9 ) ) | List.Filter ( Predicate.View "user" "age" ( Predicate.Bind 18 99 ( Math.Is.Between ) ) ) -> [map[user:map[age:30]]]
func (Predicate) View(args ...any) (UnaryErrorPredicate, error) {
	if len(args) < 2 {
		return nil, fmt.Errorf("%w: expected ...path, predicate", ErrValueRequired)
	}

	last, keys := popOne(args)

	if keys = listFlatten(keys); len(keys) == 0 {
		return nil, fmt.Errorf("%w: expected a non-empty path", ErrValueRequired)
	}

	pred, ok := unaryPredicate(last)
	if !ok {
		return nil, fmt.Errorf("unsupported predicate type %T", last)
	}

	return func(item any) (bool, error) {
		value, err := dynamic.Index(item, keys)
		if err != nil {
			return false, nil
		}

		return pred(value)
	}, nil
}

func combinePredicates(preds []UnaryErrorPredicate, identity bool) UnaryErrorPredicate {
	return func(v any) (bool, error) {
		for _, pred := range preds {
			ok, err := pred(v)
			if err != nil {
				return false, err
			}

			if ok != identity {
				return ok, nil
			}
		}

		return identity, nil
	}
}

func popPredicate(args []any) ([]any, UnaryErrorPredicate, error) {
	if len(args) == 0 {
		return nil, nil, fmt.Errorf("%w: expected predicate, collection", ErrValueRequired)
	}

	var (
		split = len(args) - 1
		arity = -1
	)

	switch args[0].(type) {
	case UnaryErrorPredicate, UnaryPredicate:
		arity = 0
	case BinaryErrorPredicate, BinaryPredicate:
		arity = 1
	case TernaryErrorPredicate, TernaryPredicate:
		arity = 2
	}

	if arity >= 0 && len(args) >= arity+1 {
		split = arity + 1
	}

	fn, err := bindPredicate(args[:split])
	if err != nil {
		return nil, nil, err
	}

	return listArgSlice(args[split:]), fn, nil
}

func bindPredicate(args []any) (UnaryErrorPredicate, error) {
	if len(args) == 0 {
		return func(v any) (bool, error) { return convert.ToBool(v), nil }, nil
	}

	var (
		pred  = args[0]
		fixed = args[1:]
	)

	switch p := pred.(type) {
	case VariadicErrorPredicate:
		return func(v any) (bool, error) { return p(append(slices.Clone(fixed), v)...) }, nil
	case VariadicPredicate:
		return func(v any) (bool, error) { return p(append(slices.Clone(fixed), v)...), nil }, nil
	}

	switch len(fixed) {
	case 0:
		if p, ok := unaryPredicate(pred); ok {
			return p, nil
		}

		return func(v any) (bool, error) { return reflection.Equal(v, pred), nil }, nil
	case 1:
		switch p := pred.(type) {
		case BinaryErrorPredicate:
			return func(v any) (bool, error) { return p(fixed[0], v) }, nil
		case BinaryPredicate:
			return func(v any) (bool, error) { return p(fixed[0], v), nil }, nil
		}
	case 2:
		switch p := pred.(type) {
		case TernaryErrorPredicate:
			return func(v any) (bool, error) { return p(fixed[0], fixed[1], v) }, nil
		case TernaryPredicate:
			return func(v any) (bool, error) { return p(fixed[0], fixed[1], v), nil }, nil
		}
	}

	return nil, fmt.Errorf("unsupported predicate type %T", pred)
}

func unaryPredicate(pred any) (UnaryErrorPredicate, bool) {
	switch p := pred.(type) {
	case UnaryErrorPredicate:
		return p, true
	case UnaryPredicate:
		return func(v any) (bool, error) { return p(v), nil }, true
	}

	return nil, false
}

func unaryPredicates(args []any) ([]UnaryErrorPredicate, error) {
	preds := make([]UnaryErrorPredicate, 0, len(args))

	for _, pred := range args {
		p, ok := unaryPredicate(pred)
		if !ok {
			return nil, fmt.Errorf("unsupported predicate type %T", pred)
		}

		preds = append(preds, p)
	}

	return preds, nil
}
