// Package template provides a generic wrapper over text/template and
// html/template.
package template

import (
	"errors"
	"fmt"
	html "html/template"
	"io"
	"io/fs"
	text "text/template"
)

var (
	// ErrNoMatches is returned by a glob pattern that matches no files.
	ErrNoMatches = errors.New("pattern matches no files")
	// ErrNoFiles is returned by [Template.ParseOS] and [Template.ParseFS]
	// when the combined set of resolved paths is empty.
	ErrNoFiles = errors.New("no files to parse")
)

type (
	// FuncMap is the function map type shared by text and html templates.
	FuncMap = text.FuncMap
	// TextRenderer is the underlying engine of a text template, as
	// accepted by [Template]'s type parameter.
	TextRenderer = *text.Template
	// HTMLRenderer is the underlying engine of an HTML template, as
	// accepted by [Template]'s type parameter.
	HTMLRenderer = *html.Template
	// TextTemplate is a [Template] backed by [*text.Template].
	TextTemplate = *Template[TextRenderer]
	// HTMLTemplate is a [Template] backed by [*html.Template].
	HTMLTemplate = *Template[HTMLRenderer]
)

// Executor is the execution contract shared by both template engines:
// every [Template] wrapper satisfies it.
type Executor interface {
	Execute(w io.Writer, data any) error
}

// Renderer is the constraint for the underlying template renderer.
type Renderer interface {
	TextRenderer | HTMLRenderer
}

// Template is a generic wrapper around a text or html template.
//
// Methods that mutate the underlying template (such as [Template.Parse],
// [Template.Funcs], [Template.Delims] and [Template.Option]) modify the
// receiver in place and return it, matching the behaviour of the
// standard library. To obtain an independent copy, use [Template.Clone].
type Template[R Renderer] struct {
	tpl R
	ops *operations[R]
}

// Wrap returns a [Template] wrapping an existing text or html template.
//
// It panics if t is nil. Use Wrap when you already have a template from
// elsewhere and want to call the wrapper methods on it. The engine type
// is inferred from the argument.
func Wrap[R Renderer](t R) *Template[R] {
	if t == nil {
		panic("template: cannot wrap nil template")
	}

	return &Template[R]{
		tpl: t,
		ops: operationsFor[R](),
	}
}

// New creates a new empty template with the given name.
//
// The engine is inferred from the type argument, so callers normally
// use [NewText] or [NewHTML] instead.
func New[R Renderer](name string) *Template[R] {
	o := operationsFor[R]()

	return &Template[R]{
		tpl: o.New(name),
		ops: o,
	}
}

// NewText creates a new text template with the given name.
func NewText(name string) TextTemplate {
	return New[*text.Template](name)
}

// NewHTML creates a new HTML template with the given name.
func NewHTML(name string) HTMLTemplate {
	return New[*html.Template](name)
}

// New associates a new template with the given name and returns it,
// sharing the receiver's underlying namespace. It is the equivalent of
// [*text.Template.New] / [*html.Template.New].
func (t *Template[R]) New(name string) *Template[R] {
	return &Template[R]{
		tpl: t.ops.Sub(t.tpl, name),
		ops: t.ops,
	}
}

// Underlying returns the wrapped template value.
//
// The result can be passed to code that works with the standard
// library directly.
func (t *Template[R]) Underlying() R {
	return t.tpl
}

// Clone returns an independent copy of the template, including all
// associated templates.
//
// It is the equivalent of [*text.Template.Clone] / [*html.Template.Clone].
func (t *Template[R]) Clone() (*Template[R], error) {
	tpl, err := t.ops.Clone(t.tpl)
	if err != nil {
		return nil, err
	}

	return &Template[R]{
		tpl: tpl,
		ops: t.ops,
	}, nil
}

// Name returns the name of the template.
func (t *Template[R]) Name() string {
	return t.ops.Name(t.tpl)
}

// Delims sets the action delimiters to left and right.
func (t *Template[R]) Delims(left, right string) *Template[R] {
	t.tpl = t.ops.Delims(t.tpl, left, right)

	return t
}

// MustOption sets the given options on the template.
//
// Options are the same strings accepted by
// [*text.Template.Option] / [*html.Template.Option]. It panics if the
// standard library rejects an option.
func (t *Template[R]) MustOption(options ...string) *Template[R] {
	t.tpl = t.ops.Option(t.tpl, options...)

	return t
}

// Option safely sets the given options on the template.
//
// A panic from the standard library is recovered and returned as an
// error; on panic the returned template is nil. The receiver itself
// is left unchanged only when the panic happens before any mutation;
// templates defined earlier remain associated (see [Template.Parse]).
//
// Options are the same strings accepted by
// [*text.Template.Option] / [*html.Template.Option].
func (t *Template[R]) Option(options ...string) (_ *Template[R], err error) {
	defer func() {
		if v := recover(); v != nil {
			err = fmt.Errorf("failed to set template option: %s", v)
		}
	}()

	t.tpl = t.ops.Option(t.tpl, options...)

	return t, nil
}

// MustFuncs adds the given functions to the template's function map.
//
// It is the equivalent of [*text.Template.Funcs] / [*html.Template.Funcs].
// It panics if the standard library rejects an option.
func (t *Template[R]) MustFuncs(funcs ...FuncMap) *Template[R] {
	for _, f := range funcs {
		t.tpl = t.ops.Funcs(t.tpl, f)
	}

	return t
}

// Funcs safely adds the given functions to the template's function map.
//
// A panic from the standard library is recovered and returned as an
// error; on panic the returned template is nil. The receiver itself
// is left unchanged only when the panic happens before any mutation;
// templates defined earlier remain associated (see [Template.Parse]).
//
// It is the equivalent of [*text.Template.Funcs] / [*html.Template.Funcs].
func (t *Template[R]) Funcs(funcs ...FuncMap) (_ *Template[R], err error) {
	defer func() {
		if v := recover(); v != nil {
			err = fmt.Errorf("failed to add template funcs: %s", v)
		}
	}()

	for _, f := range funcs {
		t.tpl = t.ops.Funcs(t.tpl, f)
	}

	return t, nil
}

// Templates returns the set of templates associated with this one,
// including the receiver itself.
//
// The order is not specified.
func (t *Template[R]) Templates() []*Template[R] {
	var (
		list = t.ops.Templates(t.tpl)
		out  = make([]*Template[R], len(list))
	)

	for i, tpl := range list {
		out[i] = &Template[R]{
			tpl: tpl,
			ops: t.ops,
		}
	}

	return out
}

// Lookup returns the template with the given name, or nil if no such
// template is associated. The result shares the receiver's underlying
// namespace.
func (t *Template[R]) Lookup(name string) *Template[R] {
	if tpl := t.ops.Lookup(t.tpl, name); tpl != nil {
		return &Template[R]{
			tpl: tpl,
			ops: t.ops,
		}
	}

	return nil
}

// Execute applies the template to data and writes the output to w.
//
// It is the equivalent of [*text.Template.Execute] / [*html.Template.Execute].
func (t *Template[R]) Execute(w io.Writer, data any) error {
	return t.ops.Execute(t.tpl, w, data)
}

// ExecuteTemplate applies the template with the given name to data and
// writes the output to w.
//
// It is the equivalent of [*text.Template.ExecuteTemplate]
// / [*html.Template.ExecuteTemplate].
func (t *Template[R]) ExecuteTemplate(w io.Writer, name string, data any) error {
	return t.ops.ExecuteTemplate(t.tpl, w, name, data)
}

// Parse parses src and associates the resulting templates with the
// receiver. It returns the receiver for chaining, or nil and an error
// if parsing failed.
//
// On failure, the receiver's pointer is unchanged, but — as in the
// standard library — any templates defined in src before the error
// remain associated with the receiver's namespace.
func (t *Template[R]) Parse(src string) (*Template[R], error) {
	tpl, err := t.ops.Parse(t.tpl, src)
	if err != nil {
		return nil, err
	}

	t.tpl = tpl

	return t, nil
}

// ParseOS parses templates from the local filesystem.
//
// Each path in paths is resolved by [Template.ParseFS]'s rules:
//
//   - a regular file is parsed directly;
//   - a directory is walked recursively and every regular file inside
//     is parsed;
//   - a glob pattern (containing "*", "?", "[" or "{") is expanded via
//     doublestar; a pattern matching no files yields [ErrNoMatches].
//
// Whitespace-only paths are ignored. If no files are found at all, the
// method returns [ErrNoFiles].
//
// Parsing is not transactional: files processed before a failing one
// remain associated with the receiver.
func (t *Template[R]) ParseOS(paths ...string) (*Template[R], error) {
	return t.parsePaths(osSource, paths...)
}

// ParseFS parses templates from an [fs.FS].
//
// Each path in paths is resolved by [Template.ParseOS]'s rules, with
// two differences:
//
//   - paths are always forward-slash and relative to the filesystem
//     root (a leading "/" is ignored);
//   - errors reading or walking the filesystem are reported from the
//     underlying fs implementation.
//
// If no files are found at all, the method returns [ErrNoFiles].
//
// Parsing is not transactional: files processed before a failing one
// remain associated with the receiver.
func (t *Template[R]) ParseFS(fsys fs.FS, paths ...string) (*Template[R], error) {
	return t.parsePaths(fsSource(fsys), paths...)
}

func (t *Template[R]) parsePaths(src source, paths ...string) (*Template[R], error) {
	var names []string

	for _, p := range paths {
		resolved, err := src.resolve(p)
		if err != nil {
			return nil, err
		}

		names = append(names, resolved...)
	}

	if len(names) == 0 {
		return nil, ErrNoFiles
	}

	receiver := t.ops.Name(t.tpl)

	for _, name := range names {
		data, err := src.read(name)
		if err != nil {
			return nil, fmt.Errorf("read %#q: %w", name, err)
		}

		target := t.tpl

		if base := src.base(name); base != receiver {
			target = t.ops.Sub(t.tpl, base)
		}

		if _, err := t.ops.Parse(target, string(data)); err != nil {
			return nil, fmt.Errorf("parse %#q: %w", name, err)
		}
	}

	return t, nil
}
