// Package cache provides a generic, concurrency-safe, single-flight cache.
package cache

import (
	"errors"
	"fmt"
	"sync"
)

// ErrNilCompute is returned by [Cache.LoadOrCompute] when the provided
// compute func is nil. It is wrapped with the offending key, so check
// for it with [errors.Is].
var ErrNilCompute = errors.New("nil compute func")

// ComputeFunc produces a value of type V.
//
// Called once per cache entry; concurrent callers share the result.
//
// It may be called again for the same key after a failure or
// [Cache.Delete] — potentially concurrently with a still-running
// earlier call.
type ComputeFunc[V any] func() (V, error)

type entry[V any] struct {
	sync.Once
	val V
	err error
}

// Cache is a concurrency-safe, single-flight cache.
//
// The zero value is ready for use. Must not be copied after first use.
//
// Entries live until explicitly deleted or until their computation
// fails. There is no expiration or size-based eviction.
type Cache[K comparable, V any] struct {
	m sync.Map
}

// LoadOrCompute returns the value for key, computing it if necessary.
//
// Concurrent callers for the same key block and share one computation,
// including its error: callers waiting on a failed computation receive
// the same error, but the entry is removed afterwards, so later calls
// retry.
//
// A nil compute func returns the zero V and an [ErrNilCompute] error
// without touching the cache.
//
// On error, the returned value is whatever compute returned alongside
// the error (its zero value in the usual case) and must be ignored.
// A recovered panic is converted to an error containing the panic
// value; the stack trace is discarded.
//
// If V is a reference type, callers share the value and must not mutate it.
func (c *Cache[K, V]) LoadOrCompute(key K, compute ComputeFunc[V]) (V, error) {
	if compute == nil {
		var zero V

		return zero, fmt.Errorf("cache: %w for key %v", ErrNilCompute, key)
	}

	loaded, ok := c.m.Load(key)
	if !ok {
		loaded, _ = c.m.LoadOrStore(key, new(entry[V]))
	}

	value := loaded.(*entry[V])

	value.Do(func() {
		defer func() {
			if r := recover(); r != nil {
				value.err = fmt.Errorf("cache: compute panic for %v: %v", key, r)
			}
		}()

		value.val, value.err = compute()
	})

	if value.err != nil {
		c.m.CompareAndDelete(key, value)
	}

	return value.val, value.err
}

// Delete removes the entry for key, if any.
//
// It does not cancel an in-flight computation: a concurrent
// [Cache.LoadOrCompute] may compute the same key again, and the
// first result will be discarded.
func (c *Cache[K, V]) Delete(key K) {
	c.m.Delete(key)
}

// Len returns the number of entries currently in the cache.
//
// Not a consistent snapshot under concurrent modification.
// It is an O(n) operation.
func (c *Cache[K, V]) Len() (n int) {
	c.m.Range(func(_, _ any) bool { n++; return true })

	return n
}
