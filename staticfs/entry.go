package staticfs

import (
	"io/fs"
	"time"
)

var (
	_ fs.DirEntry = (*Entry)(nil)
	_ fs.FileInfo = (*EntryInfo)(nil)
)

// Entry is a single node in an [FS] tree.
//
// Entry implements [fs.DirEntry]. It is an internal representation used
// both for directories and regular files; the isDir flag distinguishes
// the two. For regular files, data holds the file contents and size is
// len(data).
type Entry struct {
	name  string
	size  int64
	isDir bool
	data  []byte
	time  time.Time
}

// Name returns the base name of the entry.
func (e *Entry) Name() string {
	return e.name
}

// IsDir reports whether the entry is a directory.
func (e *Entry) IsDir() bool {
	return e.isDir
}

// Type returns the entry's type bits. It is [fs.ModeDir] for
// directories and 0 for regular files; permission bits are supplied by
// [EntryInfo.Mode] instead.
func (e *Entry) Type() fs.FileMode {
	if e.isDir {
		return fs.ModeDir
	}

	return 0
}

// Info returns an [fs.FileInfo] describing the entry.
func (e *Entry) Info() (fs.FileInfo, error) {
	return &EntryInfo{
		entry: e,
	}, nil
}

// EntryInfo is an [fs.FileInfo] view of an [Entry].
//
// It is returned by [FS.Stat], [FileHandle.Stat], [DirHandle.Stat] and
// [Entry.Info].
type EntryInfo struct {
	entry *Entry
}

// Name returns the base name of the entry.
func (i *EntryInfo) Name() string {
	return i.entry.name
}

// Size returns the length of the file contents in bytes. For
// directories the value is 0.
func (i *EntryInfo) Size() int64 {
	return i.entry.size
}

// Mode returns the entry's permissions combined with its type bits:
// 0555 for directories and 0444 for regular files, OR-ed with
// [fs.ModeDir] where appropriate.
func (i *EntryInfo) Mode() fs.FileMode {
	m := fs.FileMode(0444)

	if i.entry.isDir {
		m = 0555
	}

	return i.entry.Type() | m
}

// ModTime returns the time [New] was called.
func (i *EntryInfo) ModTime() time.Time {
	return i.entry.time
}

// IsDir reports whether the entry is a directory.
func (i *EntryInfo) IsDir() bool {
	return i.entry.isDir
}

// Sys returns nil. The in-memory entries carry no OS-specific data.
func (i *EntryInfo) Sys() any {
	return nil
}
