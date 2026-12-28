package funcs

import (
	"github.com/JFAexe/pkg/reflection"
	"github.com/JFAexe/pkg/template"
)

// TypeNamespace returns a function map exposing the [Type] namespace
// as "type".
func TypeNamespace() template.FuncMap {
	return template.FuncMap{
		"type": Namespace[Type](),
	}
}

// TypeFunctions returns a function map binding every [Type] method under
// the "type" prefix.
func TypeFunctions() template.FuncMap {
	var ns Type

	return NamespaceFunctions("value", ns)
}

// Type provides type inspection functions reporting the dynamic type
// of the piped value.
//
// The checks are kind based: IsInt matches signed integers, IsUint
// unsigned, IsFloat floats, and IsNumber combines the three. IsList
// matches slices and arrays, complex numbers are not numbers.
type Type struct{}

// IsBool reports whether the piped value is a bool.
//
// Signatures:
//
//	( value any ) -> bool
//
// Examples:
//
//	Type.IsBool true -> true
//	Type.IsBool "true" -> false
func (Type) IsBool(value any) bool {
	return reflection.IsBool(value)
}

// IsString reports whether the piped value is a string.
//
// Signatures:
//
//	( value any ) -> bool
//
// Examples:
//
//	Type.IsString "text" -> true
//	Type.IsString 42 -> false
func (Type) IsString(value any) bool {
	return reflection.IsString(value)
}

// IsInt reports whether the piped value is a signed integer.
//
// Signatures:
//
//	( value any ) -> bool
//
// Examples:
//
//	Type.IsInt 42 -> true
//	Type.IsInt 3.14 -> false
func (Type) IsInt(value any) bool {
	return reflection.IsInt(value)
}

// IsUint reports whether the piped value is an unsigned integer.
//
// Signatures:
//
//	( value any ) -> bool
//
// Examples:
//
//	Convert.Uint 42 | Type.IsUint -> true
//	Convert.Uint 42 | Type.IsInt -> false
func (Type) IsUint(value any) bool {
	return reflection.IsUint(value)
}

// IsFloat reports whether the piped value is a floating-point number.
//
// Signatures:
//
//	( value any ) -> bool
//
// Examples:
//
//	Type.IsFloat 3.14 -> true
//	Type.IsFloat 42 -> false
func (Type) IsFloat(value any) bool {
	return reflection.IsFloat(value)
}

// IsNumber reports whether the piped value is a signed, unsigned
// or floating-point number.
//
// Signatures:
//
//	( value any ) -> bool
//
// Examples:
//
//	Type.IsNumber 42 -> true
//	Type.IsNumber 3.14 -> true
//	Type.IsNumber "42" -> false
func (Type) IsNumber(value any) bool {
	return reflection.IsNumber(value)
}

// IsList reports whether the piped value is a slice or an array.
//
// Signatures:
//
//	( value any ) -> bool
//
// Examples:
//
//	Type.IsList ( List 1 2 ) -> true
//	Type.IsList ( Map "a" 1 ) -> false
func (Type) IsList(value any) bool {
	return reflection.IsSlice(value)
}

// IsMap reports whether the piped value is a map.
//
// Signatures:
//
//	( value any ) -> bool
//
// Examples:
//
//	Type.IsMap ( Map "a" 1 ) -> true
//	Type.IsMap ( List 1 2 ) -> false
func (Type) IsMap(value any) bool {
	return reflection.IsMap(value)
}

// IsStruct reports whether the piped value is a struct.
//
// Signatures:
//
//	( value any ) -> bool
//
// Examples:
//
//	Type.IsStruct ( Time.Zone ( Time.Now ) ) -> true
//	Type.IsStruct ( Map "a" 1 ) -> false
func (Type) IsStruct(value any) bool {
	return reflection.IsStruct(value)
}

// IsFunc reports whether the piped value is a func.
//
// Signatures:
//
//	( value any ) -> bool
//
// Examples:
//
//	Type.IsFunc Convert.Type.String -> true
//	Type.IsFunc "Upper" -> false
func (Type) IsFunc(value any) bool {
	return reflection.IsFunc(value)
}

// Is exposes the predicate methods of the Type namespace as a map,
// so they can be passed as predicates.
//
// Examples:
//
//	List 1 "a" true | List.Filter Type.Is.String -> [a]
//	List 1 "a" true | List.Filter ( Predicate.Not Type.Is.Number ) -> [a true]
func (ns Type) Is() template.FuncMap {
	return template.FuncMap{
		"Bool":   ns.IsBool,
		"Int":    ns.IsInt,
		"Uint":   ns.IsUint,
		"Float":  ns.IsFloat,
		"Number": ns.IsNumber,
		"String": ns.IsString,
		"List":   ns.IsList,
		"Map":    ns.IsMap,
		"Struct": ns.IsStruct,
		"Func":   ns.IsFunc,
	}
}
