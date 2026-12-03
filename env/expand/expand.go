// Package expand expands shell-style "$NAME" and "${NAME}" references
// in strings against a pluggable Source.
package expand

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	// ErrUnset is returned by the ${NAME:?word} and ${NAME?word} operators
	// of [Expander.Expand] when the parameter is unset (or empty for ":?").
	ErrUnset = errors.New("parameter is null or not set")
	// ErrEmptyName is returned by [Expander.Expand] when a ${...} operator is
	// used with an empty variable name (e.g. "${:-word}").
	ErrEmptyName = errors.New("empty variable name")
	// ErrExpandDepth is returned by [Expander.Expand] when recursively
	// expanded values nest deeper than the internal depth limit.
	ErrExpandDepth = errors.New("expansion depth limit exceeded")
)

// Source is the minimal read-write contract for expansion: Lookup
// resolves names, Set applies the "=" and ":=" assignments.
//
// Lookup must return the value as stored; expansion is the job of
// [Expander.Expand], which would double-expand a source whose Lookup
// already expands. Lookup and Set must agree on key normalization: a
// value written by Set must be found by a lookup of an equivalent
// key.
//
// Do not pass a source whose Lookup returns expanded values, such as
// `env.Scope`; pass its underlying source instead.
type Source interface {
	Set(key, value string) error
	Lookup(key string) (string, bool)
}

const maxExpandDepth = 16

var expandOps = []string{
	":-", "-",
	":=", "=",
	":+", "+",
	":?", "?",
}

// Expander expands "$NAME" and "${NAME}" references against a
// [Source].
type Expander struct {
	source Source
	depth  int
}

// NewExpander returns an Expander that resolves references through
// source. A nil source yields an Expander whose Expand leaves values
// unchanged.
func NewExpander(source Source) *Expander {
	return &Expander{
		source: source,
	}
}

// Expand expands "$NAME" and "${NAME}" references in value using the
// Expander's source.
//
// Braced references support the shell-style operators ":-", "-",
// ":=", "=", ":+", "+", ":?" and "?", e.g. "${NAME:-fallback}". The word
// of an operator is expanded before use; ":=" and "=" assign the
// expanded word via [Source.Set], so escapes inside the word are
// consumed at assignment time.
//
// Values obtained from the source are expanded in turn, recursively.
// "$$" yields a literal "$"; a reference to an undefined variable
// expands to the empty string. Operators test the value as stored
// but return it expanded.
//
// The first unmatched "}" closes a ${...} expression, so nested
// references are balanced; an unterminated "${" is left unchanged,
// and so is a "$" that is not followed by a letter, "_", "{" or
// another "$".
//
// Nesting values deeper than the internal limit (currently 16) fails
// with [ErrExpandDepth]. The "${NAME:?word}" and "${NAME?word}"
// operators fail with [ErrUnset] when the parameter is unset (or
// empty for ":?"); an empty name inside "${...}" fails with
// [ErrEmptyName].
//
// A nil source leaves value unchanged. Expand does not modify the
// Expander and is safe for concurrent use, provided the source is.
func (e *Expander) Expand(value string) (string, error) {
	if e.source == nil {
		return value, nil
	}

	if e.depth > maxExpandDepth {
		return "", fmt.Errorf("%w (%d)", ErrExpandDepth, maxExpandDepth)
	}

	if !strings.Contains(value, "$") || value == "$" {
		return value, nil
	}

	var (
		out strings.Builder

		n = len(value)
	)

	out.Grow(n)

	for i := 0; i < n; {
		r, size := utf8.DecodeRuneInString(value[i:])
		if r != '$' {
			out.WriteString(value[i : i+size])

			i += size

			continue
		}

		if i+1 >= n {
			out.WriteByte('$')

			break
		}

		nr, ns := utf8.DecodeRuneInString(value[i+1:])

		if nr == '$' {
			out.WriteByte('$')

			i += 1 + ns

			continue
		}

		if nr == '{' {
			var (
				s     = i + 1 + ns
				j     = s
				depth = 1
				end   = -1
			)

			for j < n && end < 0 {
				rj, sj := utf8.DecodeRuneInString(value[j:])

				switch rj {
				case '{':
					depth++
				case '}':
					depth--

					if depth == 0 {
						end = j
					}
				}

				j += sj
			}

			if end < 0 {
				out.WriteString(value[i:])

				break
			}

			v, err := e.expandBrace(value[s:end])
			if err != nil {
				return "", err
			}

			out.WriteString(v)

			i = end + 1

			continue
		}

		if unicode.IsLetter(nr) || nr == '_' {
			var (
				s = i + 1
				j = s + ns
			)

			for j < n {
				rj, sj := utf8.DecodeRuneInString(value[j:])

				if !unicode.IsLetter(rj) && !unicode.IsDigit(rj) && rj != '_' {
					break
				}

				j += sj
			}

			v, err := e.fetch(value[s:j])
			if err != nil {
				return "", err
			}

			out.WriteString(v)

			i = j

			continue
		}

		out.WriteByte('$')

		i += size
	}

	return out.String(), nil
}

func (e *Expander) fetch(name string) (string, error) {
	v, ok := e.source.Lookup(name)
	if !ok {
		return "", nil
	}

	return e.expandValue(v)
}

func (e *Expander) expandValue(v string) (string, error) {
	return (&Expander{
		source: e.source,
		depth:  e.depth + 1,
	}).Expand(v)
}

func (e *Expander) expandBrace(expr string) (string, error) {
	var (
		op string

		idx = -1
	)

	for _, c := range expandOps {
		if i := strings.Index(expr, c); i >= 0 {
			if idx == -1 || i < idx {
				idx, op = i, c
			}
		}
	}

	if idx < 0 {
		name := strings.TrimSpace(expr)
		if name == "" {
			return "", ErrEmptyName
		}

		return e.fetch(name)
	}

	var (
		name = strings.TrimSpace(expr[:idx])
		word = expr[idx+len(op):]
	)

	if name == "" {
		return "", ErrEmptyName
	}

	var (
		val, ok = e.source.Lookup(name)
		unset   = !ok
		empty   = ok && val == ""
	)

	switch op {
	case ":-":
		if unset || empty {
			return e.Expand(word)
		}
	case "-":
		if unset {
			return e.Expand(word)
		}
	case ":=", "=":
		if unset || (op == ":=" && empty) {
			w, err := e.Expand(word)
			if err != nil {
				return "", err
			}

			if err := e.source.Set(name, w); err != nil {
				return "", fmt.Errorf("expand %s: %w", name, err)
			}

			return w, nil
		}
	case ":+":
		if !unset && !empty {
			return e.Expand(word)
		}

		return "", nil
	case "+":
		if !unset {
			return e.Expand(word)
		}

		return "", nil
	case "?", ":?":
		if unset || (op == ":?" && empty) {
			msg, err := e.Expand(word)
			if err != nil {
				return "", err
			}

			if msg == "" {
				return "", fmt.Errorf("%w: %s", ErrUnset, name)
			}

			return "", fmt.Errorf("%w: %s: %s", ErrUnset, name, msg)
		}
	}

	return e.expandValue(val)
}
