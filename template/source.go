package template

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
)

type source struct {
	read  func(name string) ([]byte, error)
	stat  func(path string) (fs.FileInfo, error)
	glob  func(pattern string) ([]string, error)
	walk  func(root string) ([]string, error)
	base  func(name string) string
	clean func(path string) string
}

var osSource = source{
	read: os.ReadFile,
	stat: os.Stat,
	glob: func(pattern string) ([]string, error) {
		return doublestar.FilepathGlob(pattern, doublestar.WithFailOnIOErrors(), doublestar.WithFilesOnly())
	},
	walk: func(root string) ([]string, error) {
		return walkFiles(root, func(dir string, walk fs.WalkDirFunc) error { return filepath.WalkDir(dir, walk) })
	},
	base:  filepath.Base,
	clean: filepath.Clean,
}

func fsSource(fsys fs.FS) source {
	return source{
		read: func(name string) ([]byte, error) {
			return fs.ReadFile(fsys, name)
		},
		stat: func(p string) (fs.FileInfo, error) {
			return fs.Stat(fsys, p)
		},
		glob: func(pattern string) ([]string, error) {
			return doublestar.Glob(fsys, pattern, doublestar.WithFailOnIOErrors(), doublestar.WithFilesOnly())
		},
		walk: func(root string) ([]string, error) {
			return walkFiles(root, func(dir string, walk fs.WalkDirFunc) error { return fs.WalkDir(fsys, dir, walk) })
		},
		base: path.Base,
		clean: func(p string) string {
			if p = strings.TrimPrefix(path.Clean(filepath.ToSlash(p)), "/"); p == "" {
				p = "."
			}

			return p
		},
	}
}

func (s source) resolve(p string) ([]string, error) {
	if p = strings.TrimSpace(p); p == "" {
		return nil, nil
	}

	p = s.clean(p)

	switch info, err := s.stat(p); {
	case err == nil:
		switch {
		case info.Mode().IsRegular():
			return []string{p}, nil
		case info.IsDir():
			files, err := s.walk(p)
			if err != nil {
				return nil, fmt.Errorf("walk %#q: %w", p, err)
			}

			return files, nil
		default:
			return nil, fmt.Errorf("failed to parse path %#q: not a regular file or directory", p)
		}
	case errors.Is(err, fs.ErrNotExist) && strings.ContainsAny(p, "*?[]{}"):
		matches, err := s.glob(p)
		if err != nil {
			return nil, fmt.Errorf("failed to glob path %#q: %w", p, err)
		}

		if len(matches) == 0 {
			return nil, fmt.Errorf("failed to glob path %#q: %w", p, ErrNoMatches)
		}

		return matches, nil
	default:
		return nil, fmt.Errorf("template path %#q: %w", p, err)
	}
}

func walkFiles(root string, walker func(root string, fn fs.WalkDirFunc) error) (files []string, err error) {
	if err = walker(root, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}

		if d.Type().IsRegular() {
			files = append(files, p)
		}

		return nil
	}); err != nil {
		return nil, err
	}

	return files, nil
}
