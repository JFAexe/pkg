package funcs

import (
	"os"
	"path/filepath"

	"github.com/JFAexe/pkg/convert"
	"github.com/JFAexe/pkg/template"
)

// FileFunctions returns a function map binding [FileContent] as "file".
func FileFunctions() template.FuncMap {
	return template.FuncMap{
		"file": FileContent,
	}
}

// FileContent reads the file at the piped path and returns its contents.
//
// Relative paths are resolved against the process working directory.
// Returns an error when the file cannot be read.
//
// Signatures:
//
//	( path any ) -> string
//
// Examples:
//
//	FileContent "go.mod" -> (contents of go.mod)
//	"./go.mod" | FileContent -> (contents of go.mod)
//	FileContent "go.mod" | Convert.Bool -> true
//	FileContent "missing.txt" -> (error: open missing.txt: no such file or directory)
func FileContent(value any) (string, error) {
	abs, err := filepath.Abs(convert.ToString(value))
	if err != nil {
		return "", err
	}

	raw, err := os.ReadFile(abs)
	if err != nil {
		return "", err
	}

	return string(raw), nil
}
