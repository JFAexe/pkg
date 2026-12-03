package staticfs

import (
	"io"
	"io/fs"
)

var (
	_ fs.File        = (*DirHandle)(nil)
	_ fs.ReadDirFile = (*DirHandle)(nil)
)

// DirHandle is an open handle to a directory in an [FS].
//
// A handle is not safe for concurrent use.
//
// It implements [fs.File] and [fs.ReadDirFile]. ReadDir reads the
// directory's entries in the order returned by [FS.ReadDir], keeping
// track of the current offset. All operations on a closed handle return
// an error satisfying [fs.ErrClosed].
type DirHandle struct {
	fs     *FS
	path   string
	offset int64
	closed bool
}

// Read implements [fs.File].
//
// Directories do not support byte-level reads; Read returns an error
// satisfying [ErrIsDir].
func (d *DirHandle) Read(_ []byte) (int, error) {
	if d.closed {
		return 0, &fs.PathError{
			Op:   "read",
			Path: d.path,
			Err:  fs.ErrClosed,
		}
	}

	return 0, &fs.PathError{
		Op:   "read",
		Path: d.path,
		Err:  ErrIsDir,
	}
}

// Close implements [fs.File]. Closing an already-closed handle returns
// an error satisfying [fs.ErrClosed].
func (d *DirHandle) Close() error {
	if d.closed {
		return &fs.PathError{
			Op:   "close",
			Path: d.path,
			Err:  fs.ErrClosed,
		}
	}

	d.closed = true

	return nil
}

// Stat implements [fs.File]. It delegates to [FS.Stat] for the
// directory's path.
func (d *DirHandle) Stat() (fs.FileInfo, error) {
	if d.closed {
		return nil, &fs.PathError{
			Op:   "stat",
			Path: d.path,
			Err:  fs.ErrClosed,
		}
	}

	return d.fs.Stat(d.path)
}

// ReadDir implements [fs.ReadDirFile].
//
// With n <= 0, all remaining entries are returned in a single call.
// With n > 0, at most n entries are returned; when the directory is
// exhausted, ReadDir returns no entries together with [io.EOF].
func (d *DirHandle) ReadDir(n int) ([]fs.DirEntry, error) {
	if d.closed {
		return nil, &fs.PathError{
			Op:   "readdir",
			Path: d.path,
			Err:  fs.ErrClosed,
		}
	}

	var (
		cache = d.fs.cache[d.path]
		size  = int64(len(cache))
	)

	if d.offset >= size {
		if n > 0 {
			return nil, io.EOF
		}

		return []fs.DirEntry{}, nil
	}

	end := size

	if n > 0 {
		end = min(d.offset+int64(n), end)
	}

	var (
		sli = cache[d.offset:end]
		out = make([]fs.DirEntry, len(sli))
	)

	copy(out, sli)

	d.offset = end

	return out, nil
}
