package funcs

import (
	"bytes"
	"crypto/rand"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"

	"github.com/JFAexe/pkg/convert"
	"github.com/JFAexe/pkg/template"
)

const maxIncludeDepth = 16

// TemplateFunctions returns a function map of templating functions.
func TemplateFunctions[T template.Renderer](t T) template.FuncMap {
	return template.FuncMap{
		"include": Include(t),
		"inline":  Inline(t),
	}
}

// Include renders the named template from the parent template set
// and returns the output.
//
// With two arguments the first one is the context for the rendering.
// Include nesting is limited to 16 levels to prevent infinite recursion.
//
// The template must be defined in the same template set;
// the name is resolved using [template.Template.Lookup].
//
// Signatures:
//
//	( name string ) -> string
//	( context any, name string ) -> string
//
// Examples:
//
//	Include "header" -> HEADER
//	"greet" | Include ( Map "name" "tem" ) -> Hello, tem!
func Include[T template.Renderer](t T) func(args ...any) (string, error) {
	var depth atomic.Int32

	return func(args ...any) (string, error) {
		if depth.Load() >= maxIncludeDepth {
			return "", fmt.Errorf("include depth limit exceeded (%d)", maxIncludeDepth)
		}

		var (
			name string
			ctx  any
		)

		switch len(args) {
		case 0:
			return "", fmt.Errorf("%w: expected name, or context, name", ErrValueRequired)
		case 1:
			name = convert.ToString(args[0])
			ctx = make(map[any]any)
		case 2:
			name = convert.ToString(args[1])
			ctx = args[0]
		default:
			return "", fmt.Errorf("%w: expected name, or context, name", ErrTooManyArguments)
		}

		depth.Add(1)
		defer depth.Add(-1)

		return templateRender(template.Wrap(t), name, ctx)
	}
}

// Inline parses the piped template string and renders it with
// the function set of the parent template, returning the output.
//
// With two arguments the first one is the rendering context;
// additional leading arguments are options in "key=value" form.
//
// The string is parsed with the standard action delimiters
// unless overridden with the delims option ("delims=<left> <right>").
//
// Inline templates cannot be nested; calling inline inside an inline
// template is a runtime error.
//
// Supported options:
//   - delims: override left and right delimiters, separated by a space
//
// Signatures:
//
//	( template string ) -> string
//	( context any, template string ) -> string
//	( options ...string, context any, template string ) -> string
//
// Examples:
//
//	"2 + 2 = {{ Math.Add 2 2 }}" | Inline -> 2 + 2 = 4
//	"Hello, {{ . }}" | Inline "tem" -> Hello, tem
//	Inline "delims=<% %>" ( Map "name" "tem" ) "Hello, <% .name %>" -> Hello, tem
//	"{{ Math.Add 1 2 }}" | Inline -> 3
func Inline[T template.Renderer](t T) func(args ...any) (string, error) {
	return func(args ...any) (string, error) {
		var (
			left, right string
			tpl, ctx    any
			opts        []any
		)

		switch len(args) {
		case 0:
			return "", fmt.Errorf("%w: expected template, or context, template, or ...options, context, template", ErrValueRequired)
		case 1:
			tpl = args[0]
			ctx = make(map[any]any)
		case 2:
			tpl = args[1]
			ctx = args[0]
		default:
			tpl, ctx, opts = popTwo(args)
		}

		clone, err := template.Wrap(t).Clone()
		if err != nil {
			return "", fmt.Errorf("inline: %w", err)
		}

		for _, o := range opts {
			option := convert.ToString(o)

			opt, arg, ok := strings.Cut(option, "=")
			if !ok {
				return "", fmt.Errorf("inline: invalid option %#q (expected `key=value`)", o)
			}

			switch normalizeString(opt) {
			case "delims":
				delims := strings.Split(strings.TrimSpace(arg), " ")

				if len(delims) != 2 {
					return "", fmt.Errorf("inline: option delims expects `<left> <right>`, got %#q", arg)
				}

				left, right = strings.TrimSpace(delims[0]), strings.TrimSpace(delims[1])
			default:
				if _, err := clone.Option(option); err != nil {
					return "", fmt.Errorf("inline: unknown option %#q", opt)
				}
			}
		}

		clone.Delims(left, right)

		if _, err := clone.Funcs(template.FuncMap{
			"inline": func(...any) (string, error) {
				return "", errors.New("inline templates are restricted inside of inline templates")
			},
		}); err != nil {
			return "", fmt.Errorf("failed to update inline function reference: %w", err)
		}

		name := fmt.Sprint("inline_", strings.ToLower(rand.Text()))

		if clone, err = clone.New(name).Parse(convert.ToString(tpl)); err != nil {
			return "", fmt.Errorf("inline: %w", err)
		}

		return templateRender(clone, name, ctx)
	}
}

func templateRender[T template.Renderer](t *template.Template[T], name string, ctx any) (string, error) {
	if t = t.Lookup(name); t == nil {
		return "", fmt.Errorf("no template with name %#q found", name)
	}

	var buf bytes.Buffer

	if err := t.Execute(&buf, ctx); err != nil {
		return "", err
	}

	return buf.String(), nil
}
