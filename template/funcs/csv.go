package funcs

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/JFAexe/pkg/convert"
	"github.com/JFAexe/pkg/template"
)

var _ NamespaceInit[CSV] = CSVInit

// CSVNamespace returns a function map exposing the [CSV] namespace as "csv".
func CSVNamespace() template.FuncMap {
	return template.FuncMap{
		"csv": NamespaceVariadic(CSVInit),
	}
}

// CSVFunctions returns a function map binding every [CSV] method under
// the "csv" prefix.
func CSVFunctions() template.FuncMap {
	var ns CSV

	return NamespaceFunctions("csv", ns)
}

// CSVInit implements the "csv" namespace dispatch: it forwards its arguments
// to [CSV.Encode], including the optional delimiter form.
func CSVInit(ns CSV, args []any) (any, error) {
	return ns.Encode(args...)
}

// CSV provides functions for encoding and decoding CSV data.
//
// Decoding treats the first line as the header line and maps every
// following line onto it, returning a list of maps with string keys
// and values.
//
// Calling the namespace itself encodes the piped value as CSV,
// the same as [CSV.Encode].
//
// Signatures:
//
//	( value any ) -> string
//	( delim rune, value any ) -> string
//
// Examples:
//
//	CSV "hello" -> "0\nhello\n"
//	CSV ";" "hello" -> "0\nhello\n"
//	CSV.Decode "name,age\nAlice,30" -> [map[age:30 name:Alice]]
//	CSV.Decode "name,age\nAlice,30" | CSV.Encode -> "0\n[map[age:30 name:Alice]]\n"
type CSV struct{}

// Encode writes the piped value into a CSV string with an optional
// field delimiter, comma by default.
//
// The value is converted to its string form and written as a single
// data row under the auto-generated "0" header.
//
// Signatures:
//
//	( value any ) -> string
//	( delim rune, value any ) -> string
//
// Examples:
//
//	CSV.Encode "hello" -> "0\nhello\n"
//	CSV.Encode ";" "hello" -> "0\nhello\n"
//	Map "a" 1 | CSV.Encode -> "0\nmap[a:1]\n"
func (CSV) Encode(args ...any) (string, error) {
	var (
		value string

		delim = ','
	)

	switch len(args) {
	case 0:
		return "", fmt.Errorf("%w: expected data, or delim, data", ErrValueRequired)
	case 1:
		value = convert.ToString(args[0])
	case 2:
		value = convert.ToString(args[1])
		delim = convert.ToRune(args[0])
	default:
		return "", fmt.Errorf("%w: expected data, or delim, data", ErrTooManyArguments)
	}

	var b bytes.Buffer

	w := csv.NewWriter(&b)
	w.Comma = convert.ToRune(delim)

	d := convert.ToSlice(value, func(v any) map[string]string {
		return convert.ToMap(v, convert.ToString, convert.ToString)
	})

	if len(d) == 0 {
		return "", nil
	}

	var (
		headers = slices.Sorted(maps.Keys(d[0]))
		records = make([][]string, 0, len(d)+1)
	)

	records = append(records, headers)

	for _, row := range d {
		record := make([]string, len(headers))

		for i, h := range headers {
			record[i] = row[h]
		}

		records = append(records, record)
	}

	if err := w.WriteAll(records); err != nil {
		return "", fmt.Errorf("failed to marshal csv: %w", err)
	}

	return b.String(), nil
}

// Decode decodes the piped CSV string into a list of maps.
//
// The first line is treated as the header line and becomes the keys
// of every map; the following lines provide the values. An optional
// first argument sets the field delimiter, comma by default.
// Leading spaces around fields are trimmed.
//
// Returns an error when the data is not valid CSV.
//
// Signatures:
//
//	( value any ) -> []map[string]string
//	( delim rune, value any ) -> []map[string]string
//
// Examples:
//
//	CSV.Decode "name,age\nAlice,30" -> [map[age:30 name:Alice]]
//	"name;age\nAlice;30" | CSV.Decode ";" -> [map[age:30 name:Alice]]
//	CSV.Decode "name,age" -> []
func (CSV) Decode(args ...any) ([]map[string]string, error) {
	var (
		value string

		delim = ','
	)

	switch len(args) {
	case 0:
		return nil, fmt.Errorf("%w: expected data, or delim, data", ErrValueRequired)
	case 1:
		value = convert.ToString(args[0])
	case 2:
		value = convert.ToString(args[1])
		delim = convert.ToRune(args[0])
	default:
		return nil, fmt.Errorf("%w: expected data, or delim, data", ErrTooManyArguments)
	}

	r := csv.NewReader(strings.NewReader(value))
	r.Comma = delim
	r.TrimLeadingSpace = true

	records, err := r.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal csv: %w", err)
	}

	if len(records) == 0 {
		return make([]map[string]string, 0), nil
	}

	var (
		headers = records[0]
		result  = make([]map[string]string, 0, len(records))
	)

	for _, row := range records[1:] {
		record := make(map[string]string)

		for i, val := range row {
			if i < len(headers) {
				record[headers[i]] = val
			}
		}

		result = append(result, record)
	}

	return result, nil
}
