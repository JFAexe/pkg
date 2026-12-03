package fileserver

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"io"
	"io/fs"
)

// ArchiveFormats maps the names of the supported archive formats to
// their descriptors. The names serve as [DownloadQuery] parameter
// values and as the keys of the Archives maps exposed to templates.
var ArchiveFormats = map[string]ArchiveType{
	"zip": {
		MIME:      "application/zip",
		Extension: "zip",
		Init: func(w io.Writer) Archiver {
			return &zipper{
				w: zip.NewWriter(w),
			}
		},
	},
	"tgz": {
		MIME:      "application/gzip",
		Extension: "tar.gz",
		Init: func(w io.Writer) Archiver {
			gz := gzip.NewWriter(w)

			return &gzipper{
				gw: gz,
				tw: tar.NewWriter(gz),
			}
		},
	},
}

// ArchiveType describes a supported archive format.
type ArchiveType struct {
	MIME      string
	Extension string
	Init      func(io.Writer) Archiver
}

// Archiver writes an archive stream entry by entry.
type Archiver interface {
	io.Closer
	Dir(info fs.FileInfo, name string) error
	File(info fs.FileInfo, name string, r io.Reader) error
}

type zipper struct {
	w *zip.Writer
}

func (a *zipper) Close() error {
	return a.w.Close()
}

func (a *zipper) Dir(info fs.FileInfo, name string) error {
	header, err := zip.FileInfoHeader(info)
	if err != nil {
		return err
	}

	header.Name = name + "/"

	_, err = a.w.CreateHeader(header)

	return err
}

func (a *zipper) File(info fs.FileInfo, name string, r io.Reader) error {
	header, err := zip.FileInfoHeader(info)
	if err != nil {
		return err
	}

	header.Name = name
	header.Method = zip.Deflate

	out, err := a.w.CreateHeader(header)
	if err != nil {
		return err
	}

	_, err = io.Copy(out, r)

	return err
}

type gzipper struct {
	gw *gzip.Writer
	tw *tar.Writer
}

func (a *gzipper) Close() error {
	if err := a.tw.Close(); err != nil {
		return err
	}

	return a.gw.Close()
}

func (a *gzipper) Dir(info fs.FileInfo, name string) error {
	return a.header(info, name+"/")
}

func (a *gzipper) File(info fs.FileInfo, name string, r io.Reader) error {
	if err := a.header(info, name); err != nil {
		return err
	}

	_, err := io.Copy(a.tw, r)

	return err
}

func (a *gzipper) header(info fs.FileInfo, name string) error {
	hdr, err := tar.FileInfoHeader(info, "")
	if err != nil {
		return err
	}

	hdr.Name = name

	return a.tw.WriteHeader(hdr)
}
