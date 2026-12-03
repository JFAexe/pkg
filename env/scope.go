package env

import "errors"

// ErrNilSource is returned by [Scope.Set] and [Scope.Unset] when
// the Scope's source is nil, including the zero value. Reads in
// that state report every key as unset instead.
var ErrNilSource = errors.New("nil environment source")

// Process is the Scope used by the package-level functions. It is
// initialized over the process environment and may be reassigned,
// including to its zero value: a zero Scope reads as an empty
// environment and rejects writes with [ErrNilSource].
var Process = Scope{new(OSSource)}

// Scope is a set of environment operations over a [Source].
//
// A Scope is analogous to a [flag.FlagSet]: the package-level
// functions operate on [Process], and callers that need a separate
// namespace construct their own Scope.
//
// A Scope itself satisfies [Source], but its Lookup returns
// expanded values, while a source's Lookup returns the value as
// stored. When passing a Scope to [RawExpand] or to a wrapping
// source ([NewOverlaySource], [NewFilterSource], [NewViewSource]),
// pass the embedded [Scope.Source] instead, so that values are
// expanded exactly once.
//
// Methods on Scope are safe for concurrent use, provided the
// underlying source is.
type Scope struct {
	Source
}

// Expand expands "$NAME" and "${NAME}" references in value against
// the underlying source.
func (s Scope) Expand(value string) (string, error) {
	return RawExpand(value, s.Source)
}

// RawLookup returns the raw value of key, without expansion.
//
// Every key is normalized with [ToKey] by the underlying source.
//
// The second return is false if the variable is not defined or the
// source is nil.
func (s Scope) RawLookup(key string) (string, bool) {
	if s.Source == nil {
		return "", false
	}

	return s.Source.Lookup(key)
}

// Lookup returns the value of key with "$NAME" references expanded
// against the underlying source.
//
// key is normalized with [ToKey]; expansion errors are reported as an
// undefined variable (the second return is false). The error itself is
// discarded; use [RawExpand] directly to observe it.
func (s Scope) Lookup(key string) (string, bool) {
	v, ok := s.RawLookup(key)
	if !ok {
		return "", false
	}

	v, err := RawExpand(v, s.Source)
	if err != nil {
		return "", false
	}

	return v, true
}

// RawGet returns the raw value of key, or "" if it is not defined.
//
// It is equivalent to ignoring the boolean returned by [Scope.RawLookup].
func (s Scope) RawGet(key string) string {
	value, _ := s.RawLookup(key)

	return value
}

// Get returns the expanded value of key, or "" if it is not defined
// or expansion fails.
func (s Scope) Get(key string) string {
	value, _ := s.Lookup(key)

	return value
}

// RawOr returns the raw value of key, or fallback if the variable is not
// defined or its value is empty.
func (s Scope) RawOr(key, fallback string) string {
	if value, ok := s.RawLookup(key); ok && value != "" {
		return value
	}

	return fallback
}

// Or returns the expanded value of key, or fallback if the variable is not
// defined, its value is empty, or expansion fails.
func (s Scope) Or(key, fallback string) string {
	if value, ok := s.Lookup(key); ok && value != "" {
		return value
	}

	return fallback
}

// Set sets the variable named by key to value.
//
// key is normalized with [ToKey] by the underlying source.
func (s Scope) Set(key, value string) error {
	if s.Source == nil {
		return ErrNilSource
	}

	return s.Source.Set(key, value)
}

// BatchSet calls [Scope.Set] for each entry of m. Iteration stops and
// the first error is returned.
//
// Map iteration order is unspecified, so if two keys normalize to the
// same name, which one wins is not deterministic.
func (s Scope) BatchSet(m Map) error {
	for k, v := range m {
		if err := s.Set(k, v); err != nil {
			return err
		}
	}

	return nil
}

// Unset removes the variable named by key.
func (s Scope) Unset(key string) error {
	if s.Source == nil {
		return ErrNilSource
	}

	return s.Source.Unset(key)
}

// BatchUnset calls [Scope.Unset] for each key. Iteration stops and the
// first error is returned.
func (s Scope) BatchUnset(keys []string) error {
	for _, k := range keys {
		if err := s.Unset(k); err != nil {
			return err
		}
	}

	return nil
}

// IsSet reports whether key is defined in the underlying source.
//
// The result does not depend on the value being empty.
func (s Scope) IsSet(key string) bool {
	_, ok := s.RawLookup(key)

	return ok
}

// Environ returns a copy of the source's environment as a [Map],
// or an empty Map if the source is nil.
func (s Scope) Environ() Map {
	if s.Source == nil {
		return make(Map)
	}

	return s.Source.Environ()
}
