package funcs

import (
	"path"
	"strings"

	"github.com/bmatcuk/doublestar/v4"

	"github.com/JFAexe/pkg/convert"
	"github.com/JFAexe/pkg/template"
)

// DirFile stores the directory and file parts of a path.
type DirFile struct {
	// Dir is the directory part, including any trailing separator.
	Dir string `json:"dir" yaml:"dir" toml:"dir"`
	// File is the file name part.
	File string `json:"file" yaml:"file" toml:"file"`
}

// String joins the dir and file parts back into a path.
func (p DirFile) String() string {
	return p.Dir + p.File
}

// PathNamespace returns a function map exposing the [Path] namespace
// as "path".
func PathNamespace() template.FuncMap {
	return template.FuncMap{
		"path": Namespace[Path](),
	}
}

// PathFunctions returns a function map binding every [Path] method under
// the "path" prefix.
func PathFunctions() template.FuncMap {
	var ns Path

	return NamespaceFunctions("path", ns)
}

// Path provides functions for manipulating slash-separated paths
// with the standard path package rules.
//
// Arguments are converted with [convert.ToString]; the functions never
// touch the filesystem.
type Path struct{}

// Separator returns the path separator character.
//
// Signatures:
//
//	( ) -> string
//
// Examples:
//
//	Path.Separator -> /
func (Path) Separator() string {
	return "/"
}

// Clean returns the shortest path equivalent to the piped one
// by lexical processing.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	Path.Clean "a//b/../c" -> a/c
//	"/a/./b" | Path.Clean -> /a/b
func (Path) Clean(value any) string {
	return path.Clean(convert.ToString(value))
}

// IsAbs reports whether the piped path is absolute.
//
// Signatures:
//
//	( value any ) -> bool
//
// Examples:
//
//	Path.IsAbs "/a/b" -> true
//	Path.IsAbs "a/b" -> false
func (Path) IsAbs(value any) bool {
	return path.IsAbs(convert.ToString(value))
}

// Root returns the top-most directory of the piped path:
// "/" for absolute paths, the first segment otherwise.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	Path.Root "/a/b/c" -> /
//	Path.Root "a/b/c" -> a
//	Path.Root "file.txt" -> file.txt
func (Path) Root(value any) string {
	str := convert.ToString(value)
	if str == "" {
		return ""
	}

	for len(str) > 1 {
		dir, _ := path.Split(str)

		if dir == "" {
			break
		}

		str = path.Clean(dir)
	}

	return str
}

// Base returns the last element of the piped path.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	Path.Base "/a/b/c.txt" -> c.txt
//	Path.Base "/" -> /
func (Path) Base(value any) string {
	return path.Base(convert.ToString(value))
}

// Dir returns all but the last element of the piped path,
// typically its directory.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	Path.Dir "/a/b/c.txt" -> /a/b
//	Path.Dir "c.txt" -> .
func (Path) Dir(value any) string {
	return path.Dir(convert.ToString(value))
}

// Ext returns the file name extension of the piped path,
// including the leading dot.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	Path.Ext "/a/b/c.txt" -> .txt
//	Path.Ext "/a/b/c" -> ""
func (Path) Ext(value any) string {
	return path.Ext(convert.ToString(value))
}

// TrimExt removes the extension from the last element of the piped
// path.
//
// Dotfiles such as ".bashrc" are left unchanged.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	Path.TrimExt "/a/b/c.txt" -> /a/b/c
//	Path.TrimExt "/a/.bashrc" -> /a/.bashrc
func (Path) TrimExt(value any) string {
	str := convert.ToString(value)
	if str == "" {
		return ""
	}

	var (
		name = path.Base(str)
		ext  = path.Ext(name)
	)

	if ext == "" || ext == name {
		return str
	}

	return strings.TrimSuffix(str, ext)
}

// Join joins the path elements with the separator,
// cleaning the result.
//
// Lists are flattened, so both separate arguments and lists
// of elements are accepted.
//
// Signatures:
//
//	( values ...any ) -> string
//
// Examples:
//
//	Path.Join "a" "b" "c.txt" -> a/b/c.txt
//	Path.Join ( List "a" "b" ) -> a/b
func (Path) Join(values ...any) string {
	return path.Join(convert.ToStringSlice(listConcat(values))...)
}

// Split splits the piped path into its directory and file parts.
//
// The returned DirFile has Dir and File fields, the String method
// joins them back.
//
// Signatures:
//
//	( value any ) -> *DirFile
//
// Examples:
//
//	Path.Split "a/b/c.txt" -> a/b/c.txt
//	Path.Split "/main.go" -> /main.go
func (Path) Split(value any) *DirFile {
	dir, file := path.Split(convert.ToString(value))

	return &DirFile{
		Dir:  dir,
		File: file,
	}
}

// Match reports whether the piped name matches the glob pattern.
//
// The pattern supports doublestar syntax: ** matches any number
// of path segments, * matches within one segment.
//
// Signatures:
//
//	( pattern any, name any ) -> bool
//
// Examples:
//
//	Path.Match "**/*.go" "a/b/main.go" -> true
//	"main.go" | Path.Match "*.go" -> true
//	Path.Match "*.go" "a/b/main.go" -> false
func (Path) Match(pattern, name any) (bool, error) {
	return doublestar.Match(convert.ToString(pattern), convert.ToString(name))
}

// Is exposes the predicate methods of the Path namespace as a map,
// so they can be passed as predicates.
//
// Examples:
//
//	List "/a" "b" | List.Filter Path.Is.Abs -> [/a]
//	List "a.go" "b.txt" | List.Filter Path.Is.Match "*.go" -> [a.go]
func (ns Path) Is() template.FuncMap {
	return template.FuncMap{
		"Abs":   ns.IsAbs,
		"Match": ns.Match,
	}
}
