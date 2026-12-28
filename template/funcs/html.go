package funcs

import (
	"html"
	"html/template"

	"github.com/JFAexe/pkg/convert"
)

var _ NamespaceInit[HTML] = HTMLInit

// HTMLNamespace returns a function map exposing the [HTML] namespace
// as "html".
func HTMLNamespace() template.FuncMap {
	return template.FuncMap{
		"html": NamespaceVariadic(HTMLInit),
	}
}

// HTMLFunctions returns a function map binding every [HTML] method under
// the "html" prefix.
func HTMLFunctions() template.FuncMap {
	var ns HTML

	return NamespaceFunctions("html", ns)
}

// HTMLInit implements the "html" namespace dispatch: it escapes the
// first argument for HTML, see [HTML.Escape].
func HTMLInit(ns HTML, args []any) (any, error) {
	return ns.Escape(convert.ToStringSlice(args)[0]), nil
}

// HTML provides functions for escaping and marking HTML content.
//
// Calling the namespace itself escapes the piped value for HTML,
// the same as [HTML.Escape].
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	HTML "<b>sample</b>" -> &lt;b&gt;sample&lt;/b&gt;
//	"<b>sample</b>" | HTML -> &lt;b&gt;sample&lt;/b&gt;
type HTML struct{}

// Escape escapes the piped value for safe inclusion in HTML text.
//
// It converts special characters to their HTML entities:
// < becomes &lt;, > becomes &gt;, & becomes &amp;, etc.
// The value is converted to a string first using the same rules as [Convert.String].
//
// This is equivalent to [html.EscapeString] from the standard library.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	HTML.Escape "<p>sample text</p>" -> &lt;p&gt;sample text&lt;/p&gt;
//	HTML.Escape "5 & 10" -> 5 &amp; 10
//	42 | HTML.Escape -> 42
func (HTML) Escape(value any) string {
	return html.EscapeString(convert.ToString(value))
}

// Unescape unescapes HTML entities in the piped value back to their
// original characters.
//
// It converts HTML entities to their literal characters:
// &lt; becomes <, &gt; becomes >, &amp; becomes &, etc.
// The value is converted to a string first using the same rules as [Convert.String].
//
// This is equivalent to [html.UnescapeString] from the standard library.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	HTML.Unescape "&lt;p&gt;sample text&lt;/p&gt;" -> <p>sample text</p>
//	HTML.Unescape "5 &amp; 10" -> 5 & 10
//	HTML.Unescape "&copy; 2024" -> © 2024
func (HTML) Unescape(value any) string {
	return html.UnescapeString(convert.ToString(value))
}

// Safe marks the piped value as a safe HTML fragment and returns it
// unchanged.
//
// [html/template] embeds it into the output verbatim: markup is
// rendered instead of being shown as text. Only use with trusted
// content.
//
// Signatures:
//
//	( value any ) -> template.HTML
//
// Examples:
//
//	HTML.Safe "<b>bold</b>" -> <b>bold</b>
//	"<b>bold</b>" | HTML.Safe -> <b>bold</b>
func (HTML) Safe(value any) template.HTML {
	return template.HTML(convert.ToString(value))
}

// Attribute marks the piped value as a safe HTML attribute value and
// returns it unchanged.
//
// [html/template] embeds it into attribute context verbatim, e.g.
// "dir=rtl" becomes an attribute of the enclosing tag. Only use with
// trusted content.
//
// Signatures:
//
//	( value any ) -> template.HTMLAttr
//
// Examples:
//
//	HTML.Attribute "dir=rtl" -> dir=rtl
func (HTML) Attribute(value any) template.HTMLAttr {
	return template.HTMLAttr(convert.ToString(value))
}

// CSS marks the piped value as safe CSS and returns it unchanged.
//
// [html/template] embeds it into style attributes and <style> blocks
// verbatim, without escaping or sanitization. Only use with trusted
// content.
//
// Signatures:
//
//	( value any ) -> template.CSS
//
// Examples:
//
//	HTML.CSS "color: red; margin: 0" -> color: red; margin: 0
func (HTML) CSS(value any) template.CSS {
	return template.CSS(convert.ToString(value))
}

// JS marks the piped value as a safe JavaScript expression and
// returns it unchanged.
//
// [html/template] embeds it into <script> blocks and event handler
// attributes verbatim. Only use with trusted content.
//
// Signatures:
//
//	( value any ) -> template.JS
//
// Examples:
//
//	HTML.JS "[1, 2, 3]" -> [1, 2, 3]
func (HTML) JS(value any) template.JS {
	return template.JS(convert.ToString(value))
}

// JSString marks the piped value as the body of a JavaScript string
// literal and returns it unchanged.
//
// Unlike [HTML.JS], which covers whole expressions, the value is
// meant to be embedded between string quotation marks: escaping of
// quotes, backslashes and line breaks is up to the caller. Only use
// with trusted content.
//
// Signatures:
//
//	( value any ) -> template.JSStr
//
// Examples:
//
//	HTML.JSString "line1\nline2" -> "line1\nline2"
func (HTML) JSString(value any) template.JSStr {
	return template.JSStr(convert.ToString(value))
}

// URL marks the piped value as a safe URL and returns it unchanged.
//
// [html/template] embeds it into URL attributes (href, src, action)
// without scheme filtering, so dangerous schemes like "javascript:"
// are not replaced with "#ZgotmplZ". Only use with trusted content.
//
// Signatures:
//
//	( value any ) -> template.URL
//
// Examples:
//
//	HTML.URL "https://example.com/?a=1&b=2" -> https://example.com/?a=1&b=2
func (HTML) URL(value any) template.URL {
	return template.URL(convert.ToString(value))
}

// SourceSet marks the piped value as a safe srcset attribute value and
// returns it unchanged.
//
// A srcset value is a comma-separated list of image candidate URLs
// with optional width or pixel density descriptors. Only use with
// trusted content.
//
// Signatures:
//
//	( value any ) -> template.Srcset
//
// Examples:
//
//	HTML.SourceSet "img.png 1x, img@2x.png 2x" -> img.png 1x, img@2x.png 2x
func (HTML) SourceSet(value any) template.Srcset {
	return template.Srcset(convert.ToString(value))
}
