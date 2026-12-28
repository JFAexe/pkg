package funcs

import (
	"fmt"
	"net"
	"net/url"
	"slices"
	"strings"

	"github.com/JFAexe/pkg/convert"
	"github.com/JFAexe/pkg/template"
)

// SecureURLSchemes lists URL schemes considered secure by [URL.IsSecure].
var SecureURLSchemes = []string{
	"https",
	"tls",
	"wss",
	"ftps",
	"ssh",
	"sftp",
	"scp",
	"ldaps",
	"imaps",
	"pop3s",
	"smtps",
	"smbs",
	"mqtts",
	"rtmps",
	"sips",
	"stuns",
	"turns",
}

// HostPort stores a host and a port pair.
type HostPort struct {
	// Host is the host name or IP address.
	Host string `json:"host" yaml:"host" toml:"host"`
	// Port is the port number.
	Port string `json:"port" yaml:"port" toml:"port"`
}

// String joins the host and port.
func (h HostPort) String() string {
	if h.Port == "" {
		return h.Host
	}

	return net.JoinHostPort(h.Host, h.Port)
}

// URLNamespace returns a function map exposing the [URL] namespace
// as "url".
func URLNamespace() template.FuncMap {
	return template.FuncMap{
		"url": Namespace[URL](),
	}
}

// URLFunctions returns a function map binding every [URL] method under
// the "url" prefix.
func URLFunctions() template.FuncMap {
	return NamespaceFunctions[URL]("url")
}

// URL provides functions for parsing, inspecting and building URLs, and for
// working with host:port pairs.
//
// URL methods accept strings and *[url.URL] values where applicable; host
// helpers also accept *HostPort.
type URL struct{}

// QueryEscape escapes the piped value for use in a URL query component.
//
// Spaces become "+", and other reserved characters are percent-encoded.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	URL.QueryEscape "a b&c" -> a+b%26c
func (URL) QueryEscape(value any) string {
	return url.QueryEscape(convert.ToString(value))
}

// QueryUnescape reverses [URL.QueryEscape].
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	URL.QueryUnescape "a+b%26c" -> a b&c
func (URL) QueryUnescape(value any) (string, error) {
	raw := convert.ToString(value)

	out, err := url.QueryUnescape(raw)
	if err != nil {
		return "", fmt.Errorf("failed to unescape %q: %w", raw, err)
	}

	return out, nil
}

// PathEscape escapes the piped value for use as a URL path segment.
//
// Slashes are escaped, so the result is safe inside a single path segment.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	URL.PathEscape "a/b c" -> a%2Fb%20c
func (URL) PathEscape(value any) string {
	return url.PathEscape(convert.ToString(value))
}

// PathUnescape reverses [URL.PathEscape].
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	URL.PathUnescape "a%2Fb%20c" -> a/b c
func (URL) PathUnescape(value any) (string, error) {
	raw := convert.ToString(value)

	out, err := url.PathUnescape(raw)
	if err != nil {
		return "", fmt.Errorf("failed to unescape %q: %w", raw, err)
	}

	return out, nil
}

// EncodePath percent-encodes the piped value as a URL path
// preserving slashes.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	URL.EncodePath "/a b/c" -> /a%20b/c
func (URL) EncodePath(value any) string {
	return (&url.URL{Path: convert.ToString(value)}).String()
}

// JoinHostPort joins a host and port into a host:port string.
//
// With one argument it accepts a *HostPort, a *[url.URL], a URL string, a
// complete host:port string, or a bare port. With two arguments the first is
// the host and the second is the port.
//
// Signatures:
//
//	( value any ) -> string
//	( host any, port any ) -> string
//
// Examples:
//
//	URL.JoinHostPort "example.com" "443" -> example.com:443
//	URL.JoinHostPort "::1" "8080" -> [::1]:8080
//	URL.JoinHostPort "example.com:443" -> example.com:443
//	URL.JoinHostPort "https://example.com:443/a" -> example.com:443
//	URL.JoinHostPort "443" -> :443
func (URL) JoinHostPort(args ...any) (string, error) {
	var (
		host string
		port string
	)

	switch len(args) {
	case 0:
		return "", fmt.Errorf("%w: expected host+port, or port, or host, port", ErrValueRequired)
	case 1:
		if h, err := urlHostPortFromValue(args[0]); err == nil {
			host, port = h.Host, h.Port
		} else {
			s := convert.ToString(args[0])

			if s == "" {
				return "", fmt.Errorf("%w: empty host-port", ErrValueRequired)
			}

			if strings.Contains(s, "://") {
				h, err := urlHostPortFromValue(s)
				if err != nil {
					return "", err
				}

				host, port = h.Host, h.Port
			} else if h, p, err := net.SplitHostPort(s); err == nil {
				host, port = h, p
			} else {
				port = s
			}
		}
	case 2:
		host = convert.ToString(args[0])
		port = convert.ToString(args[1])
	default:
		return "", fmt.Errorf("%w: expected host+port, or port, or host, port", ErrTooManyArguments)
	}

	if port == "" && host != "" {
		return host, nil
	}

	return net.JoinHostPort(host, port), nil
}

// SplitHostPort splits a host:port string, URL string, *HostPort or *[url.URL]
// into its host and port parts.
//
// Signatures:
//
//	( value any ) -> *HostPort
//
// Examples:
//
//	URL.SplitHostPort "example.com:443" | Index "host" -> example.com
//	URL.SplitHostPort "https://example.com:443/a" | Index "port" -> 443
func (URL) SplitHostPort(value any) (*HostPort, error) {
	return urlHostPortFromValue(value)
}

// Parse parses the piped value as a URL.
//
// A *[url.URL] or [url.URL] is returned unchanged. Other values are converted to
// a string and parsed with [net/url].
//
// Signatures:
//
//	( value any ) -> *url.URL
//
// Examples:
//
//	URL.Parse "https://example.com/a?b=1" -> https://example.com/a?b=1
func (URL) Parse(value any) (*url.URL, error) {
	if v, ok := value.(*url.URL); ok {
		if v == nil {
			return &url.URL{}, nil
		}

		return v, nil
	}

	raw := convert.ToString(value)

	u, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("failed to parse url %q: %w", raw, err)
	}

	return u, nil
}

// Encode returns the canonical serialized form of the piped URL.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	URL.Encode "https://example.com/a b" -> https://example.com/a%20b
func (ns URL) Encode(value any) (string, error) {
	u, err := ns.Parse(value)
	if err != nil {
		return "", err
	}

	return u.String(), nil
}

// Redacted returns the serialized URL with any password replaced by
// "xxxxx".
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	URL.Redacted "https://user:secret@example.com/" -> https://user:xxxxx@example.com/
func (ns URL) Redacted(value any) (string, error) {
	u, err := ns.Parse(value)
	if err != nil {
		return "", err
	}

	return u.Redacted(), nil
}

// RequestURI returns the path and query of the piped URL.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	URL.RequestURI "https://example.com/a?b=1#c" -> /a?b=1
func (ns URL) RequestURI(value any) (string, error) {
	u, err := ns.Parse(value)
	if err != nil {
		return "", err
	}

	return u.RequestURI(), nil
}

// Opaque returns the opaque part of the piped URL.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	URL.Opaque "mailto:user@example.com" -> user@example.com
func (ns URL) Opaque(value any) (string, error) {
	u, err := ns.Parse(value)
	if err != nil {
		return "", err
	}

	return u.Opaque, nil
}

// Scheme returns the scheme of the piped URL, such as "https".
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	URL.Scheme "https://example.com/" -> https
func (ns URL) Scheme(value any) (string, error) {
	u, err := ns.Parse(value)
	if err != nil {
		return "", err
	}

	return u.Scheme, nil
}

// Host returns the host and optional port of the piped URL.
//
// Use [URL.Hostname] for the host without the port.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	URL.Host "https://example.com:8443/a" -> example.com:8443
func (ns URL) Host(value any) (string, error) {
	u, err := ns.Parse(value)
	if err != nil {
		return "", err
	}

	return u.Host, nil
}

// Hostname returns the host name of a URL, URL string, *HostPort or
// host:port value, without the port.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	URL.Hostname "https://example.com:8443/a" -> example.com
//	URL.Hostname "example.com:8443" -> example.com
func (ns URL) Hostname(value any) (string, error) {
	host, err := urlHostPortFromValue(value)
	if err != nil {
		return "", err
	}

	return host.Host, nil
}

// Port returns the port of a URL, URL string, *HostPort or host:port value,
// or an empty string when there is no explicit port.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	URL.Port "https://example.com:8443/a" -> 8443
//	URL.Port "example.com:8443" -> 8443
//	URL.Port "https://example.com/a" -> ""
func (ns URL) Port(value any) (string, error) {
	host, err := urlHostPortFromValue(value)
	if err != nil {
		return "", err
	}

	return host.Port, nil
}

// Path returns the decoded path of the piped URL.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	URL.Path "https://example.com/a%20b" -> /a b
func (ns URL) Path(value any) (string, error) {
	u, err := ns.Parse(value)
	if err != nil {
		return "", err
	}

	return u.Path, nil
}

// EscapedPath returns the escaped path of the piped URL.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	URL.EscapedPath "https://example.com/a b" -> /a%20b
func (ns URL) EscapedPath(value any) (string, error) {
	u, err := ns.Parse(value)
	if err != nil {
		return "", err
	}

	return u.EscapedPath(), nil
}

// RawQuery returns the raw query string of the piped URL, without the
// leading "?".
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	URL.RawQuery "https://example.com/a?b=1&c=2" -> b=1&c=2
func (ns URL) RawQuery(value any) (string, error) {
	u, err := ns.Parse(value)
	if err != nil {
		return "", err
	}

	return u.RawQuery, nil
}

// Fragment returns the decoded fragment of the piped URL, without the
// leading "#".
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	URL.Fragment "https://example.com/a#section" -> section
func (ns URL) Fragment(value any) (string, error) {
	u, err := ns.Parse(value)
	if err != nil {
		return "", err
	}

	return u.Fragment, nil
}

// RawFragment returns the escaped fragment of the piped URL.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	URL.RawFragment "https://example.com/a#a b" -> a%20b
func (ns URL) RawFragment(value any) (string, error) {
	u, err := ns.Parse(value)
	if err != nil {
		return "", err
	}

	return u.EscapedFragment(), nil
}

// Username returns the user name from the userinfo part of the piped URL.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	URL.Username "https://user:secret@example.com/" -> user
func (ns URL) Username(value any) (string, error) {
	u, err := ns.Parse(value)
	if err != nil {
		return "", err
	}

	if u.User == nil {
		return "", nil
	}

	return u.User.Username(), nil
}

// Password returns the password from the userinfo part of the piped URL.
//
// An absent password and an empty password both return "". Use
// [URL.HasPassword] to distinguish them.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	URL.Password "https://user:secret@example.com/" -> secret
func (ns URL) Password(value any) (string, error) {
	u, err := ns.Parse(value)
	if err != nil {
		return "", err
	}

	if u.User == nil {
		return "", nil
	}

	password, _ := u.User.Password()

	return password, nil
}

// HasPassword reports whether the piped URL contains a password in its
// userinfo part.
//
// Signatures:
//
//	( value any ) -> bool
//
// Examples:
//
//	URL.HasPassword "https://user:secret@example.com/" -> true
//	URL.HasPassword "https://user@example.com/" -> false
func (ns URL) HasPassword(value any) bool {
	u, err := ns.Parse(value)
	if err != nil || u.User == nil {
		return false
	}

	_, ok := u.User.Password()

	return ok
}

// IsAbs reports whether the piped URL is absolute.
//
// An absolute URL has a scheme.
//
// Signatures:
//
//	( value any ) -> bool
//
// Examples:
//
//	URL.IsAbs "https://example.com/a" -> true
//	URL.IsAbs "/a/b" -> false
func (ns URL) IsAbs(value any) bool {
	u, err := ns.Parse(value)
	if err != nil {
		return false
	}

	return u.IsAbs()
}

// IsRelative reports whether the piped URL is relative.
//
// Signatures:
//
//	( value any ) -> bool
//
// Examples:
//
//	URL.IsRelative "/a/b" -> true
//	URL.IsRelative "https://example.com/a" -> false
func (ns URL) IsRelative(value any) bool {
	u, err := ns.Parse(value)
	if err != nil {
		return false
	}

	return !u.IsAbs()
}

// IsSecure reports whether the piped URL uses a secure scheme.
//
// Signatures:
//
//	( value any ) -> bool
//
// Examples:
//
//	URL.IsSecure "https://example.com/" -> true
//	URL.IsSecure "http://example.com/" -> false
func (ns URL) IsSecure(value any) bool {
	u, err := ns.Parse(value)
	if err != nil {
		return false
	}

	return slices.Contains(SecureURLSchemes, strings.ToLower(u.Scheme))
}

// HasQuery reports whether the piped URL has a non-empty query string.
//
// Signatures:
//
//	( value any ) -> bool
//
// Examples:
//
//	URL.HasQuery "https://example.com/a?b=1" -> true
//	URL.HasQuery "https://example.com/a?" -> false
func (ns URL) HasQuery(value any) bool {
	u, err := ns.Parse(value)
	if err != nil {
		return false
	}

	return u.RawQuery != ""
}

// HasFragment reports whether the piped URL has a non-empty fragment.
//
// Signatures:
//
//	( value any ) -> bool
//
// Examples:
//
//	URL.HasFragment "https://example.com/a#top" -> true
//	URL.HasFragment "https://example.com/a#" -> false
func (ns URL) HasFragment(value any) bool {
	u, err := ns.Parse(value)
	if err != nil {
		return false
	}

	return u.Fragment != ""
}

// Query returns the parsed query parameters of the piped URL.
//
// The result is a [url.Values] map, so repeated keys have multiple values.
//
// Signatures:
//
//	( value any ) -> url.Values
//
// Examples:
//
//	URL.Query "https://example.com/a?b=1&b=2" -> map[b:[1 2]]
func (ns URL) Query(value any) (url.Values, error) {
	u, err := ns.Parse(value)
	if err != nil {
		return nil, err
	}

	return u.Query(), nil
}

// ParseQuery parses the piped raw query string into parameters.
//
// Signatures:
//
//	( value any ) -> url.Values
//
// Examples:
//
//	URL.ParseQuery "b=1&b=2" -> map[b:[1 2]]
func (URL) ParseQuery(value any) (url.Values, error) {
	raw := convert.ToString(value)

	values, err := url.ParseQuery(raw)
	if err != nil {
		return nil, fmt.Errorf("failed to parse query %q: %w", raw, err)
	}

	return values, nil
}

// Param returns the first value of the named query parameter.
//
// It returns an empty string when the parameter is missing.
//
// Signatures:
//
//	( key any, value any ) -> string
//
// Examples:
//
//	URL.Param "b" "https://example.com/a?b=1&b=2" -> 1
//	URL.Param "x" "https://example.com/a?b=1" -> ""
func (ns URL) Param(key, value any) (string, error) {
	values, err := ns.Query(value)
	if err != nil {
		return "", err
	}

	return values.Get(convert.ToString(key)), nil
}

// HasParam reports whether the piped URL contains the named query parameter.
//
// A parameter with an empty value is still present.
//
// Signatures:
//
//	( key any, value any ) -> bool
//
// Examples:
//
//	URL.HasParam "b" "https://example.com/a?b=" -> true
//	URL.HasParam "x" "https://example.com/a?b=1" -> false
func (ns URL) HasParam(key, value any) bool {
	values, err := ns.Query(value)
	if err != nil {
		return false
	}

	return values.Has(convert.ToString(key))
}

// SetParam sets a query parameter in the piped URL and returns the serialized
// URL.
//
// Any existing values for the key are replaced.
//
// Signatures:
//
//	( key any, value any, raw any ) -> string
//
// Examples:
//
//	URL.SetParam "page" "2" "https://example.com/a?q=1" -> https://example.com/a?page=2&q=1
func (ns URL) SetParam(key, value, raw any) (string, error) {
	u, err := ns.Parse(raw)
	if err != nil {
		return "", err
	}

	u = urlClone(u)

	values := u.Query()
	values.Set(convert.ToString(key), convert.ToString(value))

	u.RawQuery = values.Encode()

	return u.String(), nil
}

// AddParam appends a query parameter to the piped URL and returns the
// serialized URL.
//
// Unlike [URL.SetParam], existing values for the key are preserved.
//
// Signatures:
//
//	( key any, value any, raw any ) -> string
//
// Examples:
//
//	URL.AddParam "b" "2" "https://example.com/a?b=1" -> https://example.com/a?b=1&b=2
func (ns URL) AddParam(key, value, raw any) (string, error) {
	u, err := ns.Parse(raw)
	if err != nil {
		return "", err
	}

	u = urlClone(u)

	values := u.Query()
	values.Add(convert.ToString(key), convert.ToString(value))

	u.RawQuery = values.Encode()

	return u.String(), nil
}

// RemoveParam removes a query parameter from the piped URL and returns the
// serialized URL.
//
// Missing keys are a no-op.
//
// Signatures:
//
//	( key any, raw any ) -> string
//
// Examples:
//
//	URL.RemoveParam "q" "https://example.com/a?q=1&b=2" -> https://example.com/a?b=2
func (ns URL) RemoveParam(key, raw any) (string, error) {
	u, err := ns.Parse(raw)
	if err != nil {
		return "", err
	}

	u = urlClone(u)

	values := u.Query()
	values.Del(convert.ToString(key))

	u.RawQuery = values.Encode()

	return u.String(), nil
}

// JoinPath appends path elements to the piped URL and returns the serialized
// URL.
//
// The last argument is the URL; all preceding arguments are path elements.
//
// Signatures:
//
//	( elements ...any, raw any ) -> string
//
// Examples:
//
//	URL.JoinPath "b" "c" "https://example.com/a" -> https://example.com/a/b/c
//	"https://example.com/a" | URL.JoinPath "b" -> https://example.com/a/b
func (ns URL) JoinPath(elements ...any) (string, error) {
	if len(elements) == 0 {
		return "", fmt.Errorf("%w: expected ...elements, url", ErrValueRequired)
	}

	u, err := ns.Parse(elements[len(elements)-1])
	if err != nil {
		return "", err
	}

	return u.JoinPath(convert.ToStringSlice(elements[:len(elements)-1])...).String(), nil
}

// Resolve resolves a reference against the piped base URL and returns the
// serialized result.
//
// The first argument is the reference; the piped value is the base URL.
//
// Signatures:
//
//	( ref any, base any ) -> string
//
// Examples:
//
//	URL.Resolve "/b" "https://example.com/a" -> https://example.com/b
//	"https://example.com/a" | URL.Resolve "b" -> https://example.com/b
func (ns URL) Resolve(ref, base any) (string, error) {
	b, err := ns.Parse(base)
	if err != nil {
		return "", err
	}

	r, err := ns.Parse(ref)
	if err != nil {
		return "", err
	}

	return b.ResolveReference(r).String(), nil
}

// SetScheme replaces the scheme of the piped URL and returns the serialized
// URL.
//
// Signatures:
//
//	( scheme any, raw any ) -> string
//
// Examples:
//
//	URL.SetScheme "https" "http://example.com/a" -> https://example.com/a
func (ns URL) SetScheme(scheme, raw any) (string, error) {
	u, err := ns.Parse(raw)
	if err != nil {
		return "", err
	}

	u = urlClone(u)
	u.Scheme = convert.ToString(scheme)

	return u.String(), nil
}

// SetHost replaces the host and port of the piped URL and returns the
// serialized URL.
//
// Signatures:
//
//	( host any, raw any ) -> string
//
// Examples:
//
//	URL.SetHost "example.org:8443" "https://example.com/a" -> https://example.org:8443/a
func (ns URL) SetHost(host, raw any) (string, error) {
	u, err := ns.Parse(raw)
	if err != nil {
		return "", err
	}

	u = urlClone(u)
	u.Host = convert.ToString(host)

	return u.String(), nil
}

// SetPath replaces the decoded path of the piped URL and returns the
// serialized URL.
//
// Signatures:
//
//	( path any, raw any ) -> string
//
// Examples:
//
//	URL.SetPath "/b c" "https://example.com/a" -> https://example.com/b%20c
func (ns URL) SetPath(path, raw any) (string, error) {
	u, err := ns.Parse(raw)
	if err != nil {
		return "", err
	}

	u = urlClone(u)
	u.Path = convert.ToString(path)

	return u.String(), nil
}

// SetFragment replaces the fragment of the piped URL and returns the
// serialized URL.
//
// Signatures:
//
//	( fragment any, raw any ) -> string
//
// Examples:
//
//	URL.SetFragment "top" "https://example.com/a" -> https://example.com/a#top
func (ns URL) SetFragment(fragment, raw any) (string, error) {
	u, err := ns.Parse(raw)
	if err != nil {
		return "", err
	}

	u = urlClone(u)
	u.Fragment = convert.ToString(fragment)

	return u.String(), nil
}

// SetRawQuery replaces the raw query string of the piped URL and returns the
// serialized URL.
//
// Signatures:
//
//	( query any, raw any ) -> string
//
// Examples:
//
//	URL.SetRawQuery "b=1&c=2" "https://example.com/a" -> https://example.com/a?b=1&c=2
func (ns URL) SetRawQuery(query, raw any) (string, error) {
	u, err := ns.Parse(raw)
	if err != nil {
		return "", err
	}

	u = urlClone(u)
	u.RawQuery = convert.ToString(query)

	return u.String(), nil
}

// Is exposes URL predicates as a map, so they can be passed where a predicate
// is expected, for example to [List.Filter].
//
// The map contains Abs, Secure, Relative, HasQuery and HasFragment.
//
// Examples:
//
//	List "https://example.com" "/a" | List.Filter URL.Is.Secure -> [https://example.com]
func (ns URL) Is() template.FuncMap {
	return template.FuncMap{
		"Abs":         ns.IsAbs,
		"Secure":      ns.IsSecure,
		"Relative":    ns.IsRelative,
		"HasQuery":    ns.HasQuery,
		"HasFragment": ns.HasFragment,
	}
}

func urlClone(u *url.URL) *url.URL {
	if u == nil {
		return new(url.URL)
	}

	clone := *u

	if u.User != nil {
		user := *u.User
		clone.User = &user
	}

	return &clone
}

func urlHostPortFromValue(value any) (*HostPort, error) {
	switch v := value.(type) {
	case *HostPort:
		if v == nil {
			return nil, fmt.Errorf("%w: nil *HostPort", ErrValueRequired)
		}

		return &HostPort{
			Host: v.Host,
			Port: v.Port,
		}, nil
	case *url.URL:
		if v == nil {
			return nil, fmt.Errorf("%w: nil *url.URL", ErrValueRequired)
		}

		return &HostPort{
			Host: v.Hostname(),
			Port: v.Port(),
		}, nil
	}

	raw := convert.ToString(value)

	if strings.Contains(raw, "://") {
		u, err := (URL{}).Parse(raw)
		if err != nil {
			return nil, err
		}

		return &HostPort{
			Host: u.Hostname(),
			Port: u.Port(),
		}, nil
	}

	host, port, err := net.SplitHostPort(raw)
	if err != nil {
		return nil, fmt.Errorf("failed to split host-port %q: %w", raw, err)
	}

	return &HostPort{
		Host: host,
		Port: port,
	}, nil
}
