package dynamic

import (
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"github.com/JFAexe/pkg/reflection"
)

var (
	// ErrEmptyQuery is returned by [Query] when an argument is empty
	// after trimming surrounding whitespace.
	ErrEmptyQuery = errors.New("empty query")
	// ErrOpenQuote is returned by [Query] when a quoted bracket key
	// has no closing quote.
	ErrOpenQuote = errors.New("unterminated quoted key")
)

type queryKind uint8

const (
	queryKey queryKind = iota
	queryIndex
	queryAll
	querySlice
)

type queryResult struct {
	value     any
	collected bool
	found     bool
}

type queryOperation struct {
	kind     queryKind
	key      string
	index    int64
	start    int64
	end      int64
	hasStart bool
	hasEnd   bool
	optional bool
	flatten  bool
}

func (op queryOperation) String() string {
	switch op.kind {
	case queryKey:
		return op.key
	case queryIndex:
		return fmt.Sprintf("[%d]", op.index)
	case queryAll:
		if !op.flatten {
			return "[*]"
		}

		return "[]"
	case querySlice:
		var left, right string

		if op.hasStart {
			left = strconv.FormatInt(op.start, 10)
		}

		if op.hasEnd {
			right = strconv.FormatInt(op.end, 10)
		}

		return "[" + left + ":" + right + "]"
	default:
		return "?"
	}
}

// Query resolves a jq-like path in the value and returns the result.
//
// Query arguments are joined into a single path: each argument is parsed
// as query text, so "lists[].inner" and separate "lists[]" "inner" parts
// are equivalent. A lone "." addresses the value itself; a leading dot
// before the first segment is optional.
//
// A path is a sequence of segments separated by dots. A segment is a map
// key, struct field name or list index, resolved like [Index]. Segments
// may be followed by brackets:
//
//	[]            iterate and flatten nested results into one list
//	[*]           iterate and keep each nested result as one element
//	[n]           select one element; negative values count from the end
//	[start:end]   select a range; either bound may be omitted
//	["key"]       select a key literally, allowing dots and spaces
//
// Any segment or bracket expression may be followed by ? to make it
// optional: when it cannot be resolved, the element is skipped during
// [] or [*] iteration, and a top-level miss yields no value and false.
// Quoted keys accept double-quoted Go escapes or single quotes with a
// backslash escaping the next character.
//
// A query with [] or [*] returns a list of collected values. [] merges
// the results of nested iterations into the same list, while [*] keeps
// each nested result as a single element. Both iterate slices, arrays,
// maps and structs; map iteration order is unspecified, no sorting is
// performed. Ordinary list-valued fields are left intact: the two forms
// differ only in how nested iteration results are merged. A query
// without [] or [*] returns the resolved value. Indexing a string
// returns one character, slicing a string returns a substring.
//
// Returns an error when the query is malformed or a required segment
// cannot be resolved; the error wraps the failing segment and its cause.
// [ErrEmptyQuery] and [ErrOpenQuote] can be matched with [errors.Is].
func Query(value any, args []string) (any, bool, error) {
	var ops []queryOperation

	for _, arg := range args {
		parsed, err := queryParse(arg)
		if err != nil {
			return nil, false, err
		}

		ops = append(ops, parsed...)
	}

	res, err := queryEval(value, ops)
	if err != nil {
		return nil, false, err
	}

	return res.value, res.found, nil
}

func queryParse(query string) ([]queryOperation, error) {
	if query = strings.TrimSpace(query); query == "" {
		return nil, ErrEmptyQuery
	}

	if query = strings.TrimPrefix(query, "."); query == "" {
		return nil, nil
	}

	var ops []queryOperation

	for i := 0; i < len(query); {
		switch query[i] {
		case '?':
			return nil, fmt.Errorf("unexpected '?' at offset %d", i)
		case '.':
			return nil, fmt.Errorf("empty segment at offset %d", i)
		}

		var op queryOperation

		if query[i] == '[' {
			inner, next, err := queryScanBracket(query, i)
			if err != nil {
				return nil, err
			}

			if op, err = queryParseBracket(inner); err != nil {
				return nil, err
			}

			i = next
		} else {
			start := i

			for i < len(query) && query[i] != '.' && query[i] != '[' && query[i] != '?' {
				i++
			}

			op = queryOperation{
				kind: queryKey,
				key:  query[start:i],
			}
		}

		if i < len(query) && query[i] == '?' {
			op.optional = true

			i++

			if i < len(query) && query[i] == '?' {
				return nil, fmt.Errorf("unexpected '?' at offset %d", i)
			}

			if i < len(query) && query[i] != '.' && query[i] != '[' {
				return nil, fmt.Errorf("expected '.' or '[' at offset %d", i)
			}
		}

		ops = append(ops, op)

		if i == len(query) {
			break
		}

		if query[i] == '[' {
			continue
		}

		if query[i] != '.' {
			return nil, fmt.Errorf("expected '.' at offset %d", i)
		}

		i++

		if i == len(query) {
			return nil, errors.New("trailing '.'")
		}

		if query[i] == '[' {
			return nil, fmt.Errorf("unexpected '[' after '.' at offset %d", i)
		}
	}

	return ops, nil
}

func queryScanBracket(s string, start int) (string, int, error) {
	var quote byte

	for i := start + 1; i < len(s); i++ {
		c := s[i]

		if quote != 0 {
			if c == '\\' {
				i++
			}

			if c == quote {
				quote = 0
			}

			continue
		}

		switch c {
		case '"', '\'':
			quote = c
		case ']':
			return s[start+1 : i], i + 1, nil
		}
	}

	if quote != 0 {
		return "", 0, fmt.Errorf("bracket at offset %d: %w", start, ErrOpenQuote)
	}

	return "", 0, fmt.Errorf("unclosed '[' at offset %d", start)
}

func queryParseBracket(inner string) (queryOperation, error) {
	switch inner = strings.TrimSpace(inner); inner {
	case "":
		return queryOperation{
			kind:    queryAll,
			flatten: true,
		}, nil
	case "*":
		return queryOperation{
			kind: queryAll,
		}, nil
	}

	if key, quoted, err := queryUnquoteKey(inner); quoted {
		if err != nil {
			return queryOperation{}, err
		}

		return queryOperation{
			kind: queryKey,
			key:  key,
		}, nil
	}

	if strings.Contains(inner, ":") {
		return queryParseSlice(inner)
	}

	index, err := strconv.ParseInt(inner, 10, 64)
	if err != nil {
		return queryOperation{}, fmt.Errorf("invalid index %q: %w", inner, err)
	}

	return queryOperation{
		kind:  queryIndex,
		index: index,
	}, nil
}

func queryUnquoteKey(s string) (string, bool, error) {
	if len(s) < 2 {
		return "", false, nil
	}

	switch s[0] {
	case '"':
		if s[len(s)-1] != '"' {
			return "", true, ErrOpenQuote
		}

		key, err := strconv.Unquote(s)
		if err != nil {
			return "", true, fmt.Errorf("invalid quoted key: %w", err)
		}

		return key, true, nil
	case '\'':
		if s[len(s)-1] != '\'' {
			return "", true, ErrOpenQuote
		}

		var b strings.Builder

		for i := 1; i < len(s)-1; i++ {
			if s[i] == '\\' && i+1 < len(s)-1 {
				i++
			}

			b.WriteByte(s[i])
		}

		return b.String(), true, nil
	}

	return "", false, nil
}

func queryParseSlice(inner string) (queryOperation, error) {
	left, right, ok := strings.Cut(inner, ":")
	if !ok {
		return queryOperation{}, fmt.Errorf("invalid slice %q", inner)
	}

	if strings.Contains(right, ":") {
		return queryOperation{}, fmt.Errorf("invalid slice %q: too many ':'", inner)
	}

	op := queryOperation{
		kind: querySlice,
	}

	if left = strings.TrimSpace(left); left != "" {
		n, err := strconv.ParseInt(left, 10, 64)
		if err != nil {
			return queryOperation{}, fmt.Errorf("invalid slice start %q: %w", left, err)
		}

		op.start, op.hasStart = n, true
	}

	if right = strings.TrimSpace(right); right != "" {
		n, err := strconv.ParseInt(right, 10, 64)
		if err != nil {
			return queryOperation{}, fmt.Errorf("invalid slice end %q: %w", right, err)
		}

		op.end, op.hasEnd = n, true
	}

	return op, nil
}

func queryEval(value any, ops []queryOperation) (queryResult, error) {
	if len(ops) == 0 {
		return queryResult{
			value: value,
			found: true,
		}, nil
	}

	op := ops[0]

	switch op.kind {
	case queryKey, queryIndex, querySlice:
		next, err := queryLookup(value, op)
		if err != nil {
			return queryFail(op, err)
		}

		return queryEval(next, ops[1:])
	case queryAll:
		rv := reflection.IndirectValue(value)
		if !rv.IsValid() {
			return queryFail(op, fmt.Errorf("cannot iterate over %v", value))
		}

		switch rv.Kind() {
		case reflect.Slice, reflect.Array, reflect.Map, reflect.Struct:
		default:
			return queryFail(op, fmt.Errorf("cannot iterate over %s", rv.Kind()))
		}

		out := make([]any, 0)

		for elem := range reflection.Values(rv) {
			res, err := queryEval(elem, ops[1:])
			if err != nil {
				return queryResult{}, err
			}

			if !res.found {
				continue
			}

			if res.collected && op.flatten {
				out = append(out, res.value.([]any)...)
			} else {
				out = append(out, res.value)
			}
		}

		return queryResult{
			value:     out,
			collected: true,
			found:     true,
		}, nil
	}

	return queryResult{}, errors.New("unknown query operation")
}

func queryLookup(value any, op queryOperation) (any, error) {
	switch op.kind {
	case queryIndex:
		return queryIndexValue(value, op.index)
	case querySlice:
		return querySliceValue(value, op)
	}

	next, err := reflection.Lookup(value, op.key)
	if err != nil {
		return nil, err
	}

	return next.Interface(), nil
}

func queryFail(op queryOperation, err error) (queryResult, error) {
	if op.optional {
		return queryResult{}, nil
	}

	return queryResult{}, fmt.Errorf("%s: %w", op, err)
}

func queryIndexValue(value any, index int64) (any, error) {
	switch rv := reflection.IndirectValue(value); rv.Kind() {
	case reflect.String:
		runes := []rune(rv.String())

		if index < 0 {
			index += int64(len(runes))
		}

		if index < 0 || index >= int64(len(runes)) {
			return nil, reflection.ErrOutOfRange
		}

		return string(runes[index]), nil
	case reflect.Slice, reflect.Array:
		if index < 0 {
			index += int64(rv.Len())
		}
	}

	next, err := reflection.Lookup(value, index)
	if err != nil {
		return nil, err
	}

	return next.Interface(), nil
}

func querySliceValue(value any, op queryOperation) (any, error) {
	var args []any

	if op.hasStart {
		args = append(args, op.start)
	} else if op.hasEnd {
		args = append(args, int64(0))
	}

	if op.hasEnd {
		args = append(args, op.end)
	}

	return Slice(value, args)
}
