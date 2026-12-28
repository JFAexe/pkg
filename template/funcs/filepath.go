package funcs

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/JFAexe/pkg/convert"
	"github.com/JFAexe/pkg/template"
	"github.com/bmatcuk/doublestar/v4"
)

// ErrEmptyPath is the base error of [Filepath.Walk],
// reported when no path is provided.
var ErrEmptyPath = errors.New("can't walk empty path")

// WalkInfo describes a single entry found by [Filepath.Walk].
type WalkInfo struct {
	// Name is the base name of the entry.
	Name string `json:"name" yaml:"name" toml:"name"`
	// Path is the walk root joined with the entry's relative path.
	Path string `json:"path" yaml:"path" toml:"path"`
	// RelPath is the entry's path relative to the walk root.
	RelPath string `json:"rel_path" yaml:"rel_path" toml:"rel_path"`
	// AbsPath is the absolute path of the entry.
	AbsPath string `json:"abs_path" yaml:"abs_path" toml:"abs_path"`
	// IsFile reports whether the entry is a regular file.
	IsFile bool `json:"is_file" yaml:"is_file" toml:"is_file"`
	// IsDir reports whether the entry is a directory.
	IsDir bool `json:"is_dir" yaml:"is_dir" toml:"is_dir"`
}

// FilepathNamespace returns a function map exposing the [Filepath] namespace
// as "filepath".
func FilepathNamespace() template.FuncMap {
	return template.FuncMap{
		"filepath": Namespace[Filepath](),
	}
}

// FilepathFunctions returns a function map binding every [Filepath] method
// under the "filepath" prefix.
func FilepathFunctions() template.FuncMap {
	return NamespaceFunctions[Filepath]("filepath")
}

// Filepath provides functions for path manipulation and file system
// inspection.
//
// Path arguments are converted to strings, so any value accepted by
// [convert.ToString] can be passed.
type Filepath struct{}

// WorkDir returns the absolute path of the current working directory.
// Returns an error when the working directory cannot be determined.
//
// Signatures:
//
//	( ) -> string
//
// Examples:
//
//	Filepath.WorkDir | Filepath.IsAbs -> true
func (Filepath) WorkDir() (string, error) {
	return os.Getwd()
}

// Separator returns the OS-specific path separator: "/" on Unix,
// "\" on Windows.
//
// Signatures:
//
//	( ) -> string
//
// Examples:
//
//	Filepath.Separator -> /
func (Filepath) Separator() string {
	return string(filepath.Separator)
}

// Clean returns the lexically cleaned piped path: extra separators,
// "." and ".." elements are resolved.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	Filepath.Clean "a//b/./c/../d" -> a/b/d
//	Filepath.Clean "./x" -> x
func (Filepath) Clean(value any) string {
	return filepath.Clean(convert.ToString(value))
}

// Abs returns an absolute representation of the piped path, resolved
// against the current working directory.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	Filepath.Abs "go.mod" | Filepath.IsAbs -> true
func (Filepath) Abs(value any) (string, error) {
	return filepath.Abs(convert.ToString(value))
}

// IsAbs reports whether the piped path is absolute.
//
// Signatures:
//
//	( value any ) -> bool
//
// Examples:
//
//	Filepath.IsAbs "/etc/hosts" -> true
//	Filepath.IsAbs "a/b" -> false
func (Filepath) IsAbs(value any) bool {
	return filepath.IsAbs(convert.ToString(value))
}

// Root returns the topmost directory of the piped path.
//
// On Windows the volume name is returned when present; otherwise
// the first path component is returned, the separator itself for
// absolute paths.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	Filepath.Root "/a/b/c" -> /
//	Filepath.Root "a/b/c" -> a
func (Filepath) Root(value any) string {
	str := convert.ToString(value)
	if str == "" {
		return ""
	}

	if vol := filepath.VolumeName(str); vol != "" {
		return vol
	}

	for {
		dir, _ := filepath.Split(str)

		if dir == "" || dir == str {
			break
		}

		str = filepath.Clean(dir)
	}

	if s := strings.TrimRight(str, `/\`); s != "" {
		return s
	}

	return str
}

// Base returns the last element of the piped path.
//
// Trailing separators are removed; an empty path yields ".", a path
// consisting only of separators yields the separator.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	Filepath.Base "a/b/c.txt" -> c.txt
//	Filepath.Base "a/b/" -> b
//	Filepath.Base "" -> .
func (Filepath) Base(value any) string {
	return filepath.Base(convert.ToString(value))
}

// Dir returns the directory part of the piped path: everything up to
// the last separator.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	Filepath.Dir "a/b/c.txt" -> a/b
//	Filepath.Dir "c.txt" -> .
func (Filepath) Dir(value any) string {
	return filepath.Dir(convert.ToString(value))
}

// Ext returns the extension of the piped path: the suffix beginning
// at the final dot of the last element, dot included.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	Filepath.Ext "a/b/c.txt" -> .txt
//	Filepath.Ext "archive.tar.gz" -> .gz
//	Filepath.Ext "noext" -> ""
func (Filepath) Ext(value any) string {
	return filepath.Ext(convert.ToString(value))
}

// TrimExt removes the extension from the piped path, leaving the rest
// of the path untouched.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	Filepath.TrimExt "a/b/c.txt" -> a/b/c
//	Filepath.TrimExt "archive.tar.gz" -> archive.tar
//	Filepath.TrimExt "noext" -> noext
func (Filepath) TrimExt(value any) string {
	str := convert.ToString(value)
	if str == "" {
		return ""
	}

	var (
		name = filepath.Base(str)
		ext  = filepath.Ext(name)
	)

	if ext == "" || ext == name {
		return str
	}

	return strings.TrimSuffix(str, ext)
}

// Join joins any number of path elements into a single path, separated by the
// OS-specific separator, and cleans the result. Empty elements are ignored.
// A single list argument is used as the element list; nested lists are not
// flattened.
//
// Signatures:
//
//	( values ...any ) -> string
//	( values []any ) -> string
//
// Examples:
//
//	Filepath.Join "a" "b" "c.txt" -> a/b/c.txt
//	Filepath.Join "a//b" "./c" -> a/b/c
//	List "a" "b" | Filepath.Join -> a/b
func (Filepath) Join(values ...any) string {
	return filepath.Join(convert.ToStringSlice(listArgSlice(values))...)
}

// Split splits the piped path right after the final separator into
// the directory and the file part.
//
// Signatures:
//
//	( value any ) -> *DirFile
//
// Examples:
//
//	Filepath.Split "a/b/c.txt" -> a/b/c.txt
//	Filepath.Split "a/b/c.txt" | Index "file" -> c.txt
func (Filepath) Split(value any) *DirFile {
	dir, file := filepath.Split(convert.ToString(value))

	return &DirFile{
		Dir:  dir,
		File: file,
	}
}

// Rel returns the piped path relative to the root, so that joining
// the root with the result reaches the value.
//
// An error is returned when the paths cannot be made relative to
// each other, e.g. different volumes on Windows.
//
// Signatures:
//
//	( root any, value any ) -> string
//
// Examples:
//
//	Filepath.Rel "a/b" "a/b/c/d" -> c/d
//	Filepath.Rel "a/b" "a/x" -> ../x
func (Filepath) Rel(root, value any) (string, error) {
	return filepath.Rel(convert.ToString(root), convert.ToString(value))
}

// ToSlash replaces the OS-specific separator with "/".
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	Filepath.ToSlash "a/b/c" -> a/b/c
func (Filepath) ToSlash(value any) string {
	return filepath.ToSlash(convert.ToString(value))
}

// FromSlash replaces "/" with the OS-specific separator.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	Filepath.FromSlash "a/b/c" -> a/b/c
func (Filepath) FromSlash(value any) string {
	return filepath.FromSlash(convert.ToString(value))
}

// Volume returns the leading volume name of the piped path,
// e.g. "C:" on Windows; an empty string on Unix.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	Filepath.Volume "/a/b" -> ""
func (Filepath) Volume(value any) string {
	return filepath.VolumeName(convert.ToString(value))
}

// Match reports whether the piped name matches the shell-like pattern.
//
// The pattern supports "*", "?", character classes "[...]", braces
// "{alt1,alt2}" and the doublestar extension "**" matching any number
// of path levels; "*" never matches the separator, "**" does.
//
// Signatures:
//
//	( pattern any, name any ) -> bool
//
// Examples:
//
//	Filepath.Match "*.go" "main.go" -> true
//	Filepath.Match "src/**/*.go" "src/a/b/main.go" -> true
//	Filepath.Match "{a,b}.txt" "b.txt" -> true
//	Filepath.Match "?" "ab" -> false
func (Filepath) Match(pattern, name any) (bool, error) {
	return doublestar.PathMatch(convert.ToString(pattern), convert.ToString(name))
}

// Glob returns the paths of the files and directories matching
// the shell-like pattern.
//
// The pattern supports the same syntax as [Filepath.Match], including
// "**" for recursive matching. Matching is done relative to the
// current working directory.
//
// Signatures:
//
//	( pattern any ) -> []string
//
// Examples:
//
//	Filepath.Glob "*.md" -> [README.md]
//	Filepath.Glob "src/**/*.go" -> [src/main.go src/a/util.go]
func (Filepath) Glob(pattern any) ([]string, error) {
	return doublestar.FilepathGlob(convert.ToString(pattern))
}

// Walk walks the file tree under the target and returns an entry
// for every file and directory found.
//
// The target may end with a glob pattern; without pattern characters
// the whole tree below it is walked. When the optional first argument
// is true, directories are skipped and only regular files are
// returned.
//
// Signatures:
//
//	( target any ) -> []WalkInfo
//	( skip bool, target any ) -> []WalkInfo
//
// Examples:
//
//	Filepath.Walk "src" | List.Last | Index "rel_path" -> main.go
//	Filepath.Walk true "src" | List.First | Index "rel_path" -> a/util.go
func (Filepath) Walk(args ...any) ([]WalkInfo, error) {
	var (
		target string
		skip   bool
	)

	switch len(args) {
	case 0:
		return nil, ErrValueRequired
	case 1:
		target = convert.ToString(args[0])
	case 2:
		target = convert.ToString(args[1])
		skip = convert.ToBool(args[0])
	default:
		return nil, fmt.Errorf("%w: max is 2", ErrTooManyArguments)
	}

	if target = strings.TrimSpace(target); target == "" {
		return nil, ErrEmptyPath
	}

	wd, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("failed to get working directory: %w", err)
	}

	var (
		entries       = make([]WalkInfo, 0)
		root, pattern = doublestar.SplitPattern(target)
	)

	if !strings.ContainsAny(pattern, "*^!?[]{}") {
		root = filepath.Join(root, pattern)
		pattern = "**"
	}

	if err := doublestar.GlobWalk(os.DirFS(filepath.Clean(root)), pattern, func(value string, d fs.DirEntry) (e error) {
		if skip && d.IsDir() {
			return nil
		}

		entry := WalkInfo{
			Name:    d.Name(),
			Path:    filepath.Join(root, value),
			RelPath: value,
			IsFile:  d.Type().IsRegular(),
			IsDir:   d.IsDir(),
		}

		if filepath.IsAbs(entry.Path) {
			entry.AbsPath = filepath.Clean(entry.Path)
		} else {
			entry.AbsPath = filepath.Join(wd, entry.Path)
		}

		entries = append(entries, entry)

		return nil
	}); err != nil {
		return nil, err
	}

	return entries, nil
}

// Exists reports whether a file or directory exists at the piped path.
//
// Signatures:
//
//	( value any ) -> bool
//
// Examples:
//
//	Filepath.Exists "go.mod" -> true
//	Filepath.Exists "missing.txt" -> false
func (Filepath) Exists(value any) bool {
	_, ok := filepathStat(value)

	return ok
}

// IsDir reports whether a directory exists at the piped path.
//
// Signatures:
//
//	( value any ) -> bool
//
// Examples:
//
//	Filepath.IsDir "src" -> true
//	Filepath.IsDir "go.mod" -> false
func (Filepath) IsDir(value any) bool {
	info, ok := filepathStat(value)

	return ok && info.IsDir()
}

// IsFile reports whether a regular file exists at the piped path.
//
// Signatures:
//
//	( value any ) -> bool
//
// Examples:
//
//	Filepath.IsFile "go.mod" -> true
//	Filepath.IsFile "src" -> false
func (Filepath) IsFile(value any) bool {
	info, ok := filepathStat(value)

	return ok && info.Mode().IsRegular()
}

// IsSymlink reports whether a symbolic link exists at the piped path.
//
// Signatures:
//
//	( value any ) -> bool
//
// Examples:
//
//	Filepath.IsSymlink "latest" -> true
//	Filepath.IsSymlink "missing" -> false
func (Filepath) IsSymlink(value any) bool {
	str := convert.ToString(value)

	if strings.TrimSpace(str) == "" {
		return false
	}

	info, err := os.Lstat(filepath.Clean(str))

	return err == nil && info.Mode()&fs.ModeSymlink != 0
}

// Is exposes the predicate methods of the Filepath namespace as a map,
// so they can be passed as predicates.
//
// Examples:
//
//	List "README.md" "missing.txt" | List.Filter Filepath.Is.Exists -> [README.md]
//	List "." "README.md" | List.Filter Filepath.Is.Dir -> [.]
func (ns Filepath) Is() template.FuncMap {
	return template.FuncMap{
		"Abs":     ns.IsAbs,
		"Match":   ns.Match,
		"Exists":  ns.Exists,
		"Dir":     ns.IsDir,
		"File":    ns.IsFile,
		"Symlink": ns.IsSymlink,
	}
}

func filepathStat(value any) (fs.FileInfo, bool) {
	str := convert.ToString(value)
	if strings.TrimSpace(str) == "" {
		return nil, false
	}

	info, err := os.Stat(filepath.Clean(str))

	return info, err == nil
}
