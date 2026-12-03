// Package staticfs provides an in-memory, read-only [fs.FS]
// implementation built from a fixed set of files.
package staticfs

import (
	"cmp"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"
	"time"
)

var (
	// ErrIsDir is returned by [FS.ReadFile] when the requested path refers
	// to a directory. It wraps [fs.ErrInvalid].
	ErrIsDir = fmt.Errorf("%w: path is a directory", fs.ErrInvalid)
	// ErrIsFile is returned by [FS.ReadDir] when the requested path refers
	// to a regular file. It wraps [fs.ErrInvalid].
	ErrIsFile = fmt.Errorf("%w: path is a file", fs.ErrInvalid)
)

var (
	_ fs.FS         = (*FS)(nil)
	_ fs.ReadFileFS = (*FS)(nil)
	_ fs.ReadDirFS  = (*FS)(nil)
	_ fs.StatFS     = (*FS)(nil)
)

// File describes a single file to be placed in the in-memory
// filesystem.
//
// Path is cleaned with [path.Clean] and validated with [fs.ValidPath];
// forward slashes are used as separators, "." refers to the root and
// leading slashes are not allowed. Intermediate directories are
// synthesized automatically, so only the file path needs to be
// provided.
//
// Data is copied during construction; later mutation of the slice by
// the caller does not affect the filesystem.
type File struct {
	Path string
	Data []byte
	Time time.Time
}

// Option configures an [FS] during construction with [New].
type Option func(f *FS)

// WithOverwrite controls what happens when [New] encounters a path
// conflict.
//
// When allow is false (the default), adding a file whose path is already
// taken, or whose parent path is already a file, returns an error. When
// allow is true, later entries replace earlier ones:
//
//   - a file added under a path previously used by a directory removes
//     the directory and everything beneath it;
//   - directories synthesized along the parent chain replace any
//     conflicting regular files at those paths.
func WithOverwrite(allow bool) Option {
	return func(f *FS) {
		f.overwrite = allow
	}
}

// FS is an in-memory, read-only filesystem.
//
// The zero value is not usable; call [New] to construct an FS. FS is
// safe for concurrent use once constructed.
type FS struct {
	entries map[string]*Entry
	cache   map[string][]fs.DirEntry

	overwrite bool
}

// New constructs a read-only filesystem from the given files.
//
// Each [File] is added under its cleaned path, and any missing parent
// directories are synthesized on the fly. The root directory "." always
// exists, even when files is empty.
//
// By default duplicate paths and file/directory conflicts cause an
// error; see [WithOverwrite] for the alternative. Files are stored in
// the order they appear in files, but directory listings returned by
// [FS.ReadDir] and [DirHandle.ReadDir] are sorted by name.
func New(files []File, options ...Option) (*FS, error) {
	sfs := new(FS)

	for _, option := range options {
		option(sfs)
	}

	if err := sfs.init(files); err != nil {
		return nil, fmt.Errorf("failed to init fs: %w", err)
	}

	return sfs, nil
}

// Open implements [fs.FS].
//
// The returned [fs.File] is a [*FileHandle] for regular files and a
// [*DirHandle] for directories. Missing entries return an error
// satisfying [fs.ErrNotExist]; malformed names return an error
// satisfying [fs.ErrInvalid].
func (s *FS) Open(name string) (fs.File, error) {
	if name = path.Clean(name); !fs.ValidPath(name) {
		return nil, &fs.PathError{
			Op:   "open",
			Path: name,
			Err:  fs.ErrInvalid,
		}
	}

	if entry, ok := s.entries[name]; ok {
		if !entry.isDir {
			return &FileHandle{
				path:  name,
				entry: entry,
			}, nil
		}

		return &DirHandle{
			path: name,
			fs:   s,
		}, nil
	}

	return nil, &fs.PathError{
		Op:   "open",
		Path: name,
		Err:  fs.ErrNotExist,
	}
}

// ReadFile implements [fs.ReadFileFS].
//
// The returned slice is a fresh copy owned by the caller; mutating it
// does not affect the filesystem. Reading a directory returns an error
// that wraps [ErrIsDir].
func (s *FS) ReadFile(name string) ([]byte, error) {
	if name = path.Clean(name); !fs.ValidPath(name) {
		return nil, &fs.PathError{
			Op:   "readfile",
			Path: name,
			Err:  fs.ErrInvalid,
		}
	}

	entry, ok := s.entries[name]
	if !ok {
		return nil, &fs.PathError{
			Op:   "readfile",
			Path: name,
			Err:  fs.ErrNotExist,
		}
	}

	if entry.isDir {
		return nil, &fs.PathError{
			Op:   "readfile",
			Path: name,
			Err:  ErrIsDir,
		}
	}

	data := make([]byte, len(entry.data))

	copy(data, entry.data)

	return data, nil
}

// ReadDir implements [fs.ReadDirFS].
//
// Entries are returned sorted by name. The returned slice is a fresh
// copy; mutating it does not affect the filesystem. Reading a regular
// file returns an error that wraps [ErrIsFile].
func (s *FS) ReadDir(name string) ([]fs.DirEntry, error) {
	if name = path.Clean(name); !fs.ValidPath(name) {
		return nil, &fs.PathError{
			Op:   "readdir",
			Path: name,
			Err:  fs.ErrInvalid,
		}
	}

	entry, ok := s.entries[name]
	if !ok {
		return nil, &fs.PathError{
			Op:   "readdir",
			Path: name,
			Err:  fs.ErrNotExist,
		}
	}

	if !entry.isDir {
		return nil, &fs.PathError{
			Op:   "readdir",
			Path: name,
			Err:  ErrIsFile,
		}
	}

	var (
		cache = s.cache[name]
		out   = make([]fs.DirEntry, len(cache))
	)

	copy(out, cache)

	return out, nil
}

// Stat implements [fs.StatFS].
//
// The returned [fs.FileInfo] is an [*EntryInfo] backed by the file's
// [Entry]. ModTime is the time [New] was called, mode is 0555 for
// directories and 0444 for regular files.
func (s *FS) Stat(name string) (fs.FileInfo, error) {
	if name = path.Clean(name); !fs.ValidPath(name) {
		return nil, &fs.PathError{
			Op:   "stat",
			Path: name,
			Err:  fs.ErrInvalid,
		}
	}

	if entry, ok := s.entries[name]; ok {
		return &EntryInfo{
			entry: entry,
		}, nil
	}

	return nil, &fs.PathError{
		Op:   "stat",
		Path: name,
		Err:  fs.ErrNotExist,
	}
}

func (s *FS) init(files []File) error {
	now := time.Now()

	s.entries = map[string]*Entry{
		".": {
			name:  ".",
			isDir: true,
		},
	}

	for _, file := range files {
		var (
			clean    = path.Clean(file.Path)
			fileTime = now
		)

		if !file.Time.IsZero() {
			fileTime = file.Time
		}

		if clean == "." || !fs.ValidPath(clean) {
			return fmt.Errorf("invalid file path %#q: %w", file.Path, fs.ErrInvalid)
		}

		if e, exists := s.entries[clean]; exists {
			if !s.overwrite {
				if e.isDir {
					return fmt.Errorf("path conflict: cannot add %#q as a file because it is already a directory", clean)
				}

				return fmt.Errorf("duplicate file path: %#q", clean)
			}

			if e.isDir {
				prefix := clean + "/"

				for p := range s.entries {
					if p == clean || strings.HasPrefix(p, prefix) {
						delete(s.entries, p)
					}
				}
			}
		}

		for dir := path.Dir(clean); dir != "."; dir = path.Dir(dir) {
			if e, exists := s.entries[dir]; exists {
				if e.isDir {
					continue
				}

				if !s.overwrite {
					return fmt.Errorf("path conflict: cannot add %#q because %#q is already a file", clean, dir)
				}
			}

			s.entries[dir] = &Entry{
				name:  path.Base(dir),
				isDir: true,
			}
		}

		s.entries[clean] = &Entry{
			name: path.Base(clean),
			data: slices.Clone(file.Data),
			size: int64(len(file.Data)),
			time: fileTime,
		}
	}

	for p, e := range s.entries {
		if e.isDir {
			continue
		}

		t := e.time

		for dir := path.Dir(p); ; dir = path.Dir(dir) {
			d, ok := s.entries[dir]

			if !ok || !d.isDir {
				break
			}

			if d.time.IsZero() || t.Before(d.time) {
				d.time = t
			}

			if dir == "." {
				break
			}
		}
	}

	s.cache = make(map[string][]fs.DirEntry)

	for p, e := range s.entries {
		if p == "." {
			continue
		}

		dir := path.Dir(p)

		s.cache[dir] = append(s.cache[dir], e)
	}

	for _, entries := range s.cache {
		slices.SortFunc(entries, func(a, b fs.DirEntry) int { return cmp.Compare(a.Name(), b.Name()) })
	}

	return nil
}
