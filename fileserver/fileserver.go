// Package fileserver provides an HTTP file server that serves files from
// an [fs.FS] and renders directory listings using a customizable HTML
// template.
package fileserver

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"mime"
	"net/http"
	"net/url"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/JFAexe/pkg/bytesize"
	"github.com/JFAexe/pkg/template"
)

// ErrNilFS is returned by [New] when the root filesystem is nil.
var ErrNilFS = errors.New("fs is nil")

var _ http.Handler = (*FileServer)(nil)

const (
	// DownloadQuery is the URL query parameter that switches the response
	// to a file attachment or a directory archive (see [ServeHTTP]). It
	// is honored only when [WithDownload] is enabled.
	DownloadQuery = "download"
	// DefaultRootLabel is the label used for the root breadcrumb when
	// [WithRootLabel] is not given or its value is empty.
	DefaultRootLabel = "~"
	// DefaultTimeFormat is the [time.Time.Format] layout used to render
	// entry times in directory listings when [WithTimeFormat] is not
	// given or its value is empty.
	DefaultTimeFormat = "2006-01-02 15:04"
	// DefaultTemplate is the built-in HTML template used to render
	// directory listings when [WithTemplate] is not given.
	DefaultTemplate = `<!DOCTYPE html>
<html>
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>{{ .Name }}</title>
  <style>
    :root { --fg: #121212; --bg: #e8e8e8; --pad-x: 3rem; --pad-y: 2rem; --maxw: 64em; font-family: monospace; font-size: clamp(10px, 0.625vw, 20px); color-scheme: light; color: var(--fg); background: var(--bg); }
    html { scroll-behavior: smooth; overflow-x: hidden; scrollbar-gutter: stable both-edges }
    body { margin: 0 auto var(--pad-y); padding: 0 var(--pad-x); max-width: var(--maxw); font: 1.4rem/1.4 monospace, monospace; word-break: break-all; }
    header { position: sticky; top: 0; z-index: 1; background: var(--bg); padding: var(--pad-y) 0 1rem; }
    .crumbs { display: flex; flex-wrap: nowrap; align-items: baseline; overflow-x: auto; overscroll-behavior-x: contain; font-size: 2em; white-space: nowrap; font-weight: bolder; }
    .crumbs > * { flex: none; }
    .crumbs > .sep:nth-last-child(1) { scroll-initial-target: nearest; }
    .crumbs span.sep { margin: 0 0.6rem; }
    .list { display: grid; grid-template-columns: minmax(0, 1fr) auto auto; column-gap: 2.4rem; margin: 0; padding: 0; list-style: none; font-size: 1.4em; }
    .list li { display: contents; }
    .list a { display: grid; grid-template-columns: subgrid; grid-column: 1 / -1; align-items: center; padding: 0 1rem; color: inherit; text-decoration: none; }
    .list .name { min-width: 0; overflow: hidden; text-overflow: ellipsis; text-overflow: "..."; white-space: nowrap; }
    .list .size, .list .time { font-size: 0.75em; text-align: right; }
    a, a:visited { color: inherit; text-decoration: none; }
    a:hover { background: var(--fg); color: var(--bg); }
    @media (prefers-color-scheme: dark) {
      :root { color-scheme: dark; --fg: #e8e8e8; --bg: #121212; }
    }
    @media (pointer: fine) {
      html { scrollbar-width: thin; scrollbar-color: var(--fg) transparent; scrollbar-gutter: stable both-edges; }
    }
    @media (pointer: coarse) {
      .list a { padding: 0.4rem 1rem; }
    }
    @media (max-width: 640px) {
      :root { --pad-x: 1.2rem; --pad-y: 1.2rem; }
      .crumbs { font-size: 1.5em; }
      .list { font-size: 1.15em; column-gap: 1.2rem; }
    }
    @media (max-width: 420px) {
      .list { grid-template-columns: minmax(0, 1fr) auto; }
      .list .time { display: none; }
    }
  </style>
</head>
<body>
  <header>
    <div class="crumbs">
    {{- range $i, $c := .Crumbs -}}
    {{- if $c.Disable -}}{{ $c.Name }}{{- else -}}<a href="{{ $c.URL }}">{{ $c.Name }}</a>{{- end -}}<span class="sep">/</span>
    {{- end -}}
    </div>
  </header>
  <ul class="list">
  {{- range .Entries -}}
    <li><a href="{{ .URL }}">
      <span class="name" title="{{ .Name }}">{{ .Name }}</span>
      <span class="size">{{ if not .IsDir }}{{ .Size }}{{ end }}</span>
      <span class="time">{{ .Time }}</span>
    </a></li>
  {{- end -}}
  </ul>
</body>
</html>`
)

type dir struct {
	Name     string
	Crumbs   []crumb
	Entries  []entry
	Archives map[string]string
}

type crumb struct {
	URL     string
	Name    string
	Disable bool
}

type entry struct {
	URL      string
	Name     string
	Size     bytesize.Bytesize
	Time     string
	IsDir    bool
	Download string
	Archives map[string]string
}

type httpOpen func(name string) (http.File, error)

func (f httpOpen) Open(name string) (fs.File, error) {
	return f(name)
}

// Option configures a [FileServer] during construction with [New].
type Option func(s *FileServer) error

// WithBasePath sets the URL path prefix under which the file server is
// mounted.
//
// The prefix is normalized: surrounding whitespace and slashes are
// trimmed, and a single leading "/" is added. An empty or slash-only
// value is treated as "no prefix" and stored as "".
func WithBasePath(p string) Option {
	return func(s *FileServer) error {
		s.basePath = normalizeBasePath(p)

		return nil
	}
}

// WithTrustProxy controls whether the server trusts the
// X-Forwarded-Prefix header.
//
// The header is consulted only when no base path is configured via
// [WithBasePath]. If the header contains multiple comma-separated
// values, only the first is used; each value is normalized the same way
// as [WithBasePath].
func WithTrustProxy(trust bool) Option {
	return func(s *FileServer) error {
		s.trustProxy = trust

		return nil
	}
}

// WithCacheControl sets the Cache-Control header value for responses.
//
// The value is trimmed of surrounding whitespace. An empty value
// disables the header. When set, the header is sent with every
// response produced after the header stage: files, redirects,
// directory listings, archives and error pages from listing or
// streaming. Earlier failures (405, base-path mismatch, open and
// stat errors) are sent without it.
func WithCacheControl(value string) Option {
	return func(s *FileServer) error {
		s.cacheControl = strings.TrimSpace(value)

		return nil
	}
}

// WithDownload controls whether the server allows users to fetch files
// and directories via the [DownloadQuery] parameter: file attachments,
// directory archives and the download links exposed to templates
// (entry.Download, entry.Archives and dir.Archives).
//
// Download handling is disabled by default.
func WithDownload(enable bool) Option {
	return func(s *FileServer) error {
		s.download = enable

		return nil
	}
}

// WithTemplate sets the HTML template used to render directory listings.
//
// The template is parsed once, during [New]. A parse error aborts
// construction and is returned wrapped as "failed to parse template".
//
// The template is executed with a value exposing the following fields:
//
//   - Name (string) — the directory label: the root label followed by
//     the request path, with a trailing "/";
//   - Crumbs — breadcrumb list, root first; each crumb exposes
//     URL (string), Name (string) and Disable (bool, true for the
//     current directory, rendered without a link);
//   - Entries — list of entries sorted directories-first, then
//     case-insensitively by name; each entry exposes URL (string,
//     percent-encoded, with a trailing "/" for directories),
//     Name (string, with a trailing "/" for directories),
//     Size ([bytesize.Bytesize], zero for directories),
//     Time (string, the entry's modification time rendered as
//     described in [WithTimeFormat], "-" for a zero time), IsDir (bool),
//     Download (string, URL for downloading the file as-is, set for
//     files only when [WithDownload] is enabled) and Archives
//     (map[string]string of archive format name to URL, set for
//     directories only when [WithDownload] is enabled);
//   - Archives — map[string]string of supported archive format name to
//     the archive URL of the current directory, set when [WithDownload]
//     is enabled; the keys are the names from [ArchiveFormats].
//
// The template must produce the full HTML document.
func WithTemplate(src string) Option {
	return func(s *FileServer) (err error) {
		if s.template, err = template.NewHTML("viewer").Parse(src); err != nil {
			return fmt.Errorf("failed to parse template: %w", err)
		}

		return nil
	}
}

// WithRootLabel sets the label used for the root breadcrumb.
//
// The value is trimmed of surrounding whitespace. Defaults to
// [DefaultRootLabel] if the trimmed value is empty.
func WithRootLabel(r string) Option {
	return func(s *FileServer) error {
		if r = strings.TrimSpace(r); r == "" {
			r = DefaultRootLabel
		}

		s.rootLabel = r

		return nil
	}
}

// WithTimeFormat sets the [time.Time.Format] layout used to render
// entry times in directory listings.
//
// Times are rendered in UTC. The value is trimmed of surrounding
// whitespace; an empty value is treated as [DefaultTimeFormat]. The
// layout is not validated: an invalid one is rendered literally.
func WithTimeFormat(f string) Option {
	return func(s *FileServer) error {
		if f = strings.TrimSpace(f); f == "" {
			f = DefaultTimeFormat
		}

		s.timeFormat = f

		return nil
	}
}

// FileServer is an [http.Handler] that serves files from an [fs.FS] and
// renders directory listings as HTML.
//
// Construct a FileServer with [New]. The zero value is not usable.
type FileServer struct {
	filesystem   http.FileSystem
	template     template.HTMLTemplate
	rootLabel    string
	timeFormat   string
	basePath     string
	cacheControl string
	trustProxy   bool
	download     bool
}

// New constructs a [FileServer] rooted at the given filesystem.
//
// Root [fs.FS] must not be nil; otherwise New returns an error wrapping
// [ErrNilFS]. The filesystem is wrapped with [http.FS], so any
// implementation of [fs.FS] is accepted.
//
// Unless overridden by [WithTemplate], the built-in [DefaultTemplate]
// is used for directory listings.
func New(root fs.FS, options ...Option) (*FileServer, error) {
	if root == nil {
		return nil, fmt.Errorf("fileserver: %w", ErrNilFS)
	}

	s := &FileServer{
		filesystem: http.FS(root),
		rootLabel:  DefaultRootLabel,
		timeFormat: DefaultTimeFormat,
	}

	if err := WithTemplate(DefaultTemplate)(s); err != nil {
		return nil, err
	}

	for _, option := range options {
		if err := option(s); err != nil {
			return nil, err
		}
	}

	return s, nil
}

// ServeHTTP implements [http.Handler].
//
// The request path is stripped of the configured base path (or the
// X-Forwarded-Prefix header, when [WithTrustProxy] is enabled) before
// being passed to the filesystem. Requests that do not start with the
// base path from [WithBasePath] are answered with 404. A prefix taken
// from X-Forwarded-Prefix does not enforce this: a non-matching path
// falls back to being served with its full path.
//
// Methods other than GET and HEAD receive 405 with an Allow header.
//
// Files are served with [http.ServeContent]; directories are redirected
// to a trailing-slash URL with 307 (StatusTemporaryRedirect) and then
// rendered with the configured template. If the directory's ModTime is
// non-zero, Last-Modified is set and a matching If-Modified-Since
// request is answered with 304. Conditional requests via If-None-Match
// are not supported; no ETag is ever sent.
//
// The [DownloadQuery] query parameter alters responses, but only when
// [WithDownload] is enabled; otherwise it is ignored. For a file, the
// presence of the parameter — with any value or none — adds
// Content-Disposition: attachment, so the browser downloads the file
// as-is; ranges and conditional requests still apply. For a directory,
// a non-empty value naming a supported archive format ("zip", "tgz")
// streams the directory tree as an archive attachment instead of the
// HTML listing; an absent or empty parameter renders the listing.
//
// When [WithCacheControl] is configured, the Cache-Control header is
// sent with every response, including redirects and directory listings.
//
// HEAD requests are handled like GET: responses carry full headers,
// including Content-Length for directory listings, but no body.
//
// Directory entry names in listings are percent-encoded in URLs;
// listings are sent with X-Content-Type-Options: nosniff.
//
// Errors from the filesystem are mapped by the following rules:
//
//   - [fs.ErrNotExist] or [fs.ErrInvalid] — 404;
//   - [fs.ErrPermission] — 403;
//   - anything else — 500.
func (s *FileServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var (
		query  = r.URL.Query()
		upath  = r.URL.Path
		prefix = s.basePath
		header = w.Header()
	)

	if prefix == "" && s.trustProxy {
		prefix = forwardedPrefix(r)
	}

	if prefix != "" {
		if stripped, ok := cutPrefix(upath, prefix); ok {
			upath = stripped
		} else if s.basePath != "" {
			http.NotFound(w, r)

			return
		}
	}

	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		header.Set("Allow", "GET, HEAD")

		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)

		return
	}

	f, err := s.filesystem.Open(path.Clean(upath))
	if err != nil {
		writeError(w, err)

		return
	}
	defer f.Close() //nolint:errcheck

	info, err := f.Stat()
	if err != nil {
		writeError(w, err)

		return
	}

	if s.cacheControl != "" {
		header.Set("Cache-Control", s.cacheControl)
	}

	if !info.IsDir() {
		if s.download && query.Has(DownloadQuery) {
			header.Set("Content-Disposition", disposition(info.Name()))
		}

		http.ServeContent(w, r, info.Name(), info.ModTime(), f)

		return
	}

	if !strings.HasSuffix(upath, "/") {
		u := *r.URL
		u.Path = prefix + upath + "/"
		u.RawPath = ""

		http.Redirect(w, r, u.String(), http.StatusTemporaryRedirect)

		return
	}

	if s.download && query.Has(DownloadQuery) {
		s.serveArchive(w, r, upath)

		return
	}

	if m := info.ModTime(); !m.IsZero() {
		m = m.UTC().Truncate(time.Second)

		header.Set("Last-Modified", m.Format(http.TimeFormat))

		if ims := r.Header.Get("If-Modified-Since"); ims != "" {
			if t, err := http.ParseTime(ims); err == nil && !m.After(t) {
				w.WriteHeader(http.StatusNotModified)

				return
			}
		}
	}

	files, err := f.Readdir(-1)
	if err != nil {
		writeError(w, err)

		return
	}

	var (
		buf bytes.Buffer

		dir = dir{
			Name:    path.Join(s.rootLabel, upath) + "/",
			Crumbs:  breadcrumbs(prefix, s.rootLabel, upath),
			Entries: s.entries(files),
		}
	)

	if s.download {
		dir.Archives = archiveURLs(upath)
	}

	if err := s.template.Execute(&buf, dir); err != nil {
		writeError(w, err)

		return
	}

	header.Set("Content-Type", "text/html; charset=UTF-8")
	header.Set("Content-Length", strconv.Itoa(buf.Len()))
	header.Set("X-Content-Type-Options", "nosniff")

	if r.Method != http.MethodHead {
		buf.WriteTo(w) //nolint:errcheck
	}
}

func (s *FileServer) serveArchive(w http.ResponseWriter, r *http.Request, upath string) {
	format, ok := ArchiveFormats[strings.ToLower(r.URL.Query().Get(DownloadQuery))]
	if !ok {
		http.Error(w, "unsupported archive format", http.StatusBadRequest)

		return
	}

	var (
		label  = archiveLabel(upath, s.basePath)
		header = w.Header()
	)

	header.Set("X-Content-Type-Options", "nosniff")
	header.Set("Content-Type", format.MIME)
	header.Set("Content-Disposition", disposition(label+"."+format.Extension))

	if r.Method == http.MethodHead {
		return
	}

	a := format.Init(w)

	if err := s.walkArchive(a, upath, label); err != nil {
		_ = a.Close()

		panic(http.ErrAbortHandler)
	}

	if err := a.Close(); err != nil {
		panic(http.ErrAbortHandler)
	}
}

func (s *FileServer) walkArchive(a Archiver, upath, base string) error {
	var (
		root = strings.Trim(upath, "/")
		open = httpOpen(s.filesystem.Open)
	)

	if root == "" {
		root = "."
	}

	return fs.WalkDir(open, root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		rel := p

		if rel == "." {
			rel = ""
		} else if root != "." {
			rel = strings.TrimPrefix(strings.TrimPrefix(rel, root), "/")
		}

		info, err := d.Info()
		if err != nil {
			return err
		}

		if d.IsDir() {
			return a.Dir(info, path.Join(base, rel))
		}

		f, err := open(p)
		if err != nil {
			return err
		}
		defer f.Close() //nolint:errcheck

		return a.File(info, path.Join(base, rel), f)
	})
}

func (s *FileServer) entries(files []fs.FileInfo) []entry {
	entries := make([]entry, 0, len(files))

	for _, info := range files {
		entry := entry{
			URL:   encodePath(info.Name()),
			Name:  info.Name(),
			Time:  s.formatTime(info.ModTime()),
			IsDir: info.IsDir(),
		}

		if entry.IsDir {
			entry.Name += "/"
			entry.URL += "/"

			if s.download {
				entry.Archives = archiveURLs(entry.URL)
			}
		} else {
			entry.Size = bytesize.Bytesize(info.Size())

			if s.download {
				entry.Download = entry.URL + "?" + DownloadQuery
			}
		}

		entries = append(entries, entry)
	}

	slices.SortFunc(entries, func(a, b entry) int {
		switch {
		case a.IsDir && !b.IsDir:
			return -1
		case !a.IsDir && b.IsDir:
			return 1
		}

		if c := cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)); c != 0 {
			return c
		}

		return cmp.Compare(a.Name, b.Name)
	})

	return entries
}

func (s *FileServer) formatTime(t time.Time) string {
	if t.IsZero() {
		return "-"
	}

	return t.Local().Format(s.timeFormat)
}

func breadcrumbs(base, root, target string) []crumb {
	crumbs := []crumb{{
		URL:  base + "/",
		Name: root,
	}}

	defer func() { crumbs[len(crumbs)-1].Disable = true }()

	if target == "/" {
		return crumbs
	}

	var (
		current = "/"
		parts   = strings.Split(strings.Trim(target, "/"), "/")
	)

	for _, part := range parts {
		if part == "" {
			continue
		}

		current = path.Join(current, part) + "/"

		crumbs = append(crumbs, crumb{
			URL:  encodePath(base + current),
			Name: part,
		})
	}

	return crumbs
}

func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, fs.ErrNotExist), errors.Is(err, fs.ErrInvalid):
		http.Error(w, "404 page not found", http.StatusNotFound)
	case errors.Is(err, fs.ErrPermission):
		http.Error(w, "403 forbidden", http.StatusForbidden)
	default:
		http.Error(w, "500 internal server error", http.StatusInternalServerError)
	}
}

func encodePath(target string) string {
	return (&url.URL{Path: target}).String()
}

func disposition(name string) string {
	return mime.FormatMediaType("attachment", map[string]string{
		"filename": name,
	})
}

func forwardedPrefix(r *http.Request) string {
	p := r.Header.Get("X-Forwarded-Prefix")

	if p == "" {
		return ""
	}

	p, _, _ = strings.Cut(p, ",")

	return normalizeBasePath(p)
}

func normalizeBasePath(p string) string {
	if p = strings.Trim(strings.TrimSpace(p), "/"); p == "" {
		return ""
	}

	return "/" + p
}

func cutPrefix(target, prefix string) (string, bool) {
	switch {
	case target == prefix:
		return "", true
	case strings.HasPrefix(target, prefix+"/"):
		return target[len(prefix):], true
	default:
		return "", false
	}
}

func archiveLabel(upath, basePath string) string {
	if base := path.Base(upath); base != "/" && base != "." {
		return base
	}

	if p := strings.Trim(basePath, "/"); p != "" {
		return p
	}

	return "archive"
}

func archiveURLs(upath string) map[string]string {
	urls := make(map[string]string, len(ArchiveFormats))

	for format := range ArchiveFormats {
		urls[format] = upath + "?" + DownloadQuery + "=" + format
	}

	return urls
}
