package env

import (
	"maps"
	"os"
	"strings"
	"sync"

	"github.com/JFAexe/pkg/env/expand"
)

var (
	_ Source = (*OSSource)(nil)
	_ Source = (*MapSource)(nil)
	_ Source = (*FilterSource)(nil)
	_ Source = (*ReadonlySource)(nil)
	_ Source = (*ViewSource)(nil)
	_ Source = (*OverlaySource)(nil)
)

// Source is a read-write environment provider.
//
// Keys are normalized with [ToKey] by each implementation. Environ
// returns a fresh map owned by the caller; implementations must not
// share it. The map is never nil.
type Source interface {
	expand.Source
	Unset(key string) error
	Environ() Map
}

// OSSource is a [Source] backed by the process environment.
//
// Safe for concurrent use.
type OSSource struct{}

func (*OSSource) Set(key string, value string) error {
	return os.Setenv(ToKey(key), value)
}

func (*OSSource) Unset(key string) error {
	return os.Unsetenv(ToKey(key))
}

func (*OSSource) Lookup(key string) (string, bool) {
	return os.LookupEnv(ToKey(key))
}

func (*OSSource) Environ() Map {
	var (
		raw = os.Environ()
		out = make(Map, len(raw))
	)

	for _, e := range raw {
		k, v, _ := strings.Cut(e, "=")

		out[ToKey(k)] = v
	}

	return out
}

// MapSource is a [Source] backed by an in-memory map.
//
// The zero value is ready to use.
//
// Safe for concurrent use.
type MapSource struct {
	mu          sync.Mutex
	environment Map
}

// NewMapSource returns a MapSource seeded with the given maps,
// merged in order, later maps winning, with keys normalized by
// [ToKey]. With no arguments it yields an empty source.
func NewMapSource(m ...Map) Source {
	e := make(Map)

	for _, s := range m {
		for k, v := range s {
			e[ToKey(k)] = v
		}
	}

	return &MapSource{
		environment: e,
	}
}
func (s *MapSource) Set(key string, value string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.init()

	s.environment[ToKey(key)] = value

	return nil
}

func (s *MapSource) Unset(key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.environment, ToKey(key))

	return nil
}

func (s *MapSource) Lookup(key string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	value, ok := s.environment[ToKey(key)]

	return value, ok
}

func (s *MapSource) Environ() Map {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.environment == nil {
		return make(Map)
	}

	return maps.Clone(s.environment)
}

func (s *MapSource) init() {
	if s.environment == nil {
		s.environment = make(Map)
	}
}

// FilterSource restricts an underlying [Source] to a subset of keys.
//
// In whitelist mode only the listed keys are visible; in blacklist
// mode all keys are visible except the listed ones. Reads, writes
// and unsets outside the subset behave as if the key did not exist:
// lookups miss, writes are dropped.
//
// A nil underlying source behaves as an empty environment: reads
// miss, writes are dropped.
//
// Safe for concurrent use, provided the underlying source is.
type FilterSource struct {
	underlying Source
	keys       map[string]struct{}
	white      bool
}

// NewFilterSource returns a FilterSource over source. A nil list is
// equivalent to an empty one.
func NewFilterSource(source Source, keys []string, whitelist bool) Source {
	s := &FilterSource{
		underlying: source,
		keys:       make(map[string]struct{}),
		white:      whitelist,
	}

	for _, key := range keys {
		s.keys[ToKey(key)] = struct{}{}
	}

	return s
}

func (s *FilterSource) Set(key string, value string) error {
	if s.underlying == nil || !s.allowed(key) {
		return nil
	}

	return s.underlying.Set(key, value)
}

func (s *FilterSource) Unset(key string) error {
	if s.underlying == nil || !s.allowed(key) {
		return nil
	}

	return s.underlying.Unset(key)
}

func (s *FilterSource) Lookup(key string) (string, bool) {
	if s.underlying == nil || !s.allowed(key) {
		return "", false
	}

	return s.underlying.Lookup(key)
}

func (s *FilterSource) Environ() Map {
	if s.underlying == nil {
		return make(Map)
	}

	out := s.underlying.Environ()

	for key := range out {
		if !s.allowed(key) {
			delete(out, key)
		}
	}

	return out
}

func (s *FilterSource) allowed(key string) bool {
	_, ok := s.keys[ToKey(key)]

	return ok == s.white
}

// ReadonlySource wraps a [Source] and ignores writes.
//
// A nil underlying source behaves as an empty environment.
//
// Safe for concurrent use, provided the underlying source is.
type ReadonlySource struct {
	underlying Source
}

// NewReadonlySource returns a ReadonlySource over source.
func NewReadonlySource(source Source) Source {
	return &ReadonlySource{
		underlying: source,
	}
}

func (s *ReadonlySource) Set(key string, value string) error {
	return nil
}

func (s *ReadonlySource) Unset(key string) error {
	return nil
}

func (s *ReadonlySource) Lookup(key string) (string, bool) {
	if s.underlying == nil {
		return "", false
	}

	return s.underlying.Lookup(key)
}

func (s *ReadonlySource) Environ() Map {
	if s.underlying == nil {
		return make(Map)
	}

	return s.underlying.Environ()
}

// ViewSource presents a view [Source] over a base one.
//
// Reads resolve view-first, then base. A successful write goes to
// the base and drops the key from the view, so later reads observe
// the new base value; Unset removes the key from both. With a nil
// base the source is a read-only projection of the view and writes
// are dropped; a nil view makes it base-only. Errors come only from
// the underlying sources.
//
// The base and the view must be distinct, and neither may contain
// the other, directly or transitively.
//
// Safe for concurrent use, provided the underlying sources are.
type ViewSource struct {
	mu         sync.Mutex
	base, view Source
}

// NewViewSource returns a ViewSource over base and view.
func NewViewSource(base, view Source) Source {
	return &ViewSource{
		base: base,
		view: view,
	}
}

func (s *ViewSource) Set(key, value string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if key = ToKey(key); s.base == nil {
		return nil
	}

	if err := s.base.Set(key, value); err != nil {
		return err
	}

	if s.view != nil {
		return s.view.Unset(key)
	}

	return nil
}

func (s *ViewSource) Unset(key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if key = ToKey(key); s.view != nil {
		if err := s.view.Unset(key); err != nil {
			return err
		}
	}

	if s.base != nil {
		return s.base.Unset(key)
	}

	return nil
}

func (s *ViewSource) Lookup(key string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if key = ToKey(key); s.view != nil {
		if value, ok := s.view.Lookup(key); ok {
			return value, true
		}
	}

	if s.base != nil {
		if value, ok := s.base.Lookup(key); ok {
			return value, true
		}
	}

	return "", false
}

func (s *ViewSource) Environ() Map {
	s.mu.Lock()
	defer s.mu.Unlock()

	out := make(Map)

	if s.base != nil {
		maps.Copy(out, s.base.Environ())
	}

	if s.view != nil {
		maps.Copy(out, s.view.Environ())
	}

	return out
}

// OverlaySource layers a mutable overlay on top of a base [Source].
//
// The zero value is ready to use.
//
// Reads resolve overlay-first, then base. Writes go to the overlay
// only. Unset records a tombstone so the base cannot make the key
// visible again; Set clears it. The base is never modified. With a
// nil overlay, Set discards the value and the key stays hidden;
// Unset records only a tombstone. A nil base is an empty
// environment.
//
// The base and the overlay must be distinct, and neither may contain
// the other, directly or transitively. Layering several overlays
// over one base is fine.
//
// Safe for concurrent use, provided the base and the overlay are.
type OverlaySource struct {
	mu            sync.Mutex
	base, overlay Source
	removed       map[string]struct{}
}

// NewOverlaySource returns an OverlaySource over base and overlay.
func NewOverlaySource(base, overlay Source) Source {
	return &OverlaySource{
		base:    base,
		overlay: overlay,
		removed: make(map[string]struct{}),
	}
}

func (s *OverlaySource) Set(key string, value string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if key = ToKey(key); s.overlay == nil {
		return nil
	}

	if err := s.overlay.Set(key, value); err != nil {
		return err
	}

	delete(s.removed, key)

	return nil
}

func (s *OverlaySource) Unset(key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.init()

	if key = ToKey(key); s.overlay != nil {
		if err := s.overlay.Unset(key); err != nil {
			return err
		}
	}

	s.removed[key] = struct{}{}

	return nil
}

func (s *OverlaySource) Lookup(key string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	key = ToKey(key)

	if _, ok := s.removed[key]; ok {
		return "", false
	}

	if s.overlay != nil {
		if value, ok := s.overlay.Lookup(key); ok {
			return value, true
		}
	}

	if s.base != nil {
		if value, ok := s.base.Lookup(key); ok {
			return value, true
		}
	}

	return "", false
}

func (s *OverlaySource) Environ() Map {
	s.mu.Lock()
	defer s.mu.Unlock()

	out := make(Map)

	if s.base != nil {
		maps.Copy(out, s.base.Environ())
	}

	for key := range s.removed {
		delete(out, key)
	}

	if s.overlay != nil {
		maps.Copy(out, s.overlay.Environ())
	}

	return out
}

func (s *OverlaySource) init() {
	if s.removed == nil {
		s.removed = make(map[string]struct{})
	}
}
