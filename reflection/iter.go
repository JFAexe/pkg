package reflection

import (
	"iter"
	"reflect"
	"strings"
)

// StructTags lists struct tags consulted by [Fields], in priority
// order. The first tag that yields a non-empty name wins.
var StructTags = []string{
	"json",
	"yaml",
	"toml",
}

// Fields iterates over the exported fields of struct v.
//
// The iteration order is the declaration order of the struct type.
// Each field is yielded with the name it is addressed by, which is
// taken from the first matching tag in [StructTags] (see [StructTags])
// or falls back to the Go field name.
//
// Tag handling follows the usual conventions:
//
//   - a tag value of "-" (with or without a trailing ",...") skips
//     the field entirely;
//   - a name followed by ",..." uses only the part before the comma;
//   - an empty tag, or a tag with an empty name and options
//     (e.g. ",omitempty"), leaves the Go field name in place;
//
// If v is not a struct, nothing is yielded. Fields is the iterator
// form of [ResolveField] and is used by both [Lookup] and [Values].
func Fields(v any) iter.Seq2[string, reflect.Value] {
	rv := IndirectValue(v)

	if rv.Kind() != reflect.Struct {
		return func(func(string, reflect.Value) bool) {}
	}

	return func(yield func(name string, field reflect.Value) bool) {
		typ := rv.Type()

		for i := range typ.NumField() {
			field := typ.Field(i)

			if !field.IsExported() {
				continue
			}

			var (
				name = field.Name
				skip = false
			)

			for _, tag := range StructTags {
				val := field.Tag.Get(tag)

				if val == "" {
					continue
				}

				if before, _, ok := strings.Cut(val, ","); ok {
					val = before
				}

				if val == "-" {
					skip = true

					break
				}

				if val != "" {
					name = val

					break
				}
			}

			if skip {
				continue
			}

			if !yield(name, rv.Field(i)) {
				break
			}
		}
	}
}

// Values iterates over the elements of v.
//
// Pointers and interfaces are unwrapped first; see [IndirectValue].
// The iteration depends on the kind of the unwrapped value:
//
//   - slice, array: elements in index order;
//   - map: values in unspecified order (Go's map iteration order);
//   - struct: exported field values in declaration order (the name
//     rules are documented on [Fields]).
//
// Nil slices, maps, pointers, interfaces, strings and any other
// unsupported kind yield nothing.
func Values(v any) iter.Seq[any] {
	switch rv := IndirectValue(v); rv.Kind() {
	case reflect.Slice, reflect.Array:
		return func(yield func(any) bool) {
			for i := range rv.Len() {
				if !yield(rv.Index(i).Interface()) {
					return
				}
			}
		}
	case reflect.Map:
		return func(yield func(any) bool) {
			for iter := rv.MapRange(); iter.Next(); {
				if !yield(iter.Value().Interface()) {
					return
				}
			}
		}
	case reflect.Struct:
		return func(yield func(any) bool) {
			for _, field := range Fields(rv) {
				if !yield(field.Interface()) {
					return
				}
			}
		}
	default:
		return func(func(any) bool) {}
	}
}
