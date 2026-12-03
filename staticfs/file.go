package staticfs

import (
	"fmt"
	"io"
	"io/fs"
)

var (
	_ fs.File       = (*FileHandle)(nil)
	_ io.ReadSeeker = (*FileHandle)(nil)
)

// FileHandle is an open handle to a regular file in an [FS].
//
// A handle is not safe for concurrent use.
//
// It implements [fs.File] and [io.ReadSeeker]. All operations on a
// closed handle return an error satisfying [fs.ErrClosed].
type FileHandle struct {
	entry  *Entry
	path   string
	offset int64
	closed bool
}

// Read implements [io.Reader].
//
// Data is served from the in-memory contents starting at the current
// offset. Read returns [io.EOF] once the offset reaches the end of the
// file. It is safe to call Read after the handle has been moved by
// [FileHandle.Seek].
func (f *FileHandle) Read(b []byte) (int, error) {
	if f.closed {
		return 0, &fs.PathError{
			Op:   "read",
			Path: f.path,
			Err:  fs.ErrClosed,
		}
	}

	if f.offset >= int64(len(f.entry.data)) {
		return 0, io.EOF
	}

	n := copy(b, f.entry.data[f.offset:])

	f.offset += int64(n)

	return n, nil
}

// Seek implements [io.Seeker].
//
// whence must be [io.SeekStart], [io.SeekCurrent] or [io.SeekEnd]. The
// resulting absolute offset may go past the end of the file; the next
// [FileHandle.Read] returns [io.EOF] in that case. A negative resulting
// offset or an unknown whence returns an error.
func (f *FileHandle) Seek(offset int64, whence int) (int64, error) {
	if f.closed {
		return 0, &fs.PathError{
			Op:   "seek",
			Path: f.path,
			Err:  fs.ErrClosed,
		}
	}

	var abs int64

	switch whence {
	case io.SeekStart:
		abs = offset
	case io.SeekCurrent:
		abs = f.offset + offset
	case io.SeekEnd:
		abs = int64(len(f.entry.data)) + offset
	default:
		return 0, &fs.PathError{
			Op:   "seek",
			Path: f.path,
			Err:  fmt.Errorf("invalid whence: %d", whence),
		}
	}

	if abs < 0 {
		return 0, &fs.PathError{
			Op:   "seek",
			Path: f.path,
			Err:  fmt.Errorf("negative seek position: %d", abs),
		}
	}

	f.offset = abs

	return abs, nil
}

// Close implements [fs.File]. Closing an already-closed handle returns
// an error satisfying [fs.ErrClosed].
func (f *FileHandle) Close() error {
	if f.closed {
		return &fs.PathError{
			Op:   "close",
			Path: f.path,
			Err:  fs.ErrClosed,
		}
	}

	f.closed = true

	return nil
}

// Stat implements [fs.File]. It returns the same info as [FS.Stat] for
// the underlying path.
func (f *FileHandle) Stat() (fs.FileInfo, error) {
	if f.closed {
		return nil, &fs.PathError{
			Op:   "stat",
			Path: f.path,
			Err:  fs.ErrClosed,
		}
	}

	return f.entry.Info()
}
