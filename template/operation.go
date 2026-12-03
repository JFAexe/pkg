package template

import (
	"fmt"
	html "html/template"
	"io"
	text "text/template"
)

type operations[R Renderer] struct {
	New             func(name string) R
	Sub             func(t R, name string) R
	Clone           func(t R) (R, error)
	Name            func(t R) string
	Delims          func(t R, left, right string) R
	Option          func(t R, options ...string) R
	Funcs           func(t R, funcs FuncMap) R
	Templates       func(t R) []R
	Lookup          func(t R, name string) R
	Execute         func(t R, w io.Writer, data any) error
	ExecuteTemplate func(t R, w io.Writer, name string, data any) error
	Parse           func(t R, src string) (R, error)
}

var textOperations = &operations[TextRenderer]{
	New:             text.New,
	Sub:             (*text.Template).New,
	Clone:           (*text.Template).Clone,
	Name:            (*text.Template).Name,
	Delims:          (*text.Template).Delims,
	Option:          (*text.Template).Option,
	Funcs:           (*text.Template).Funcs,
	Templates:       (*text.Template).Templates,
	Lookup:          (*text.Template).Lookup,
	Execute:         (*text.Template).Execute,
	ExecuteTemplate: (*text.Template).ExecuteTemplate,
	Parse:           (*text.Template).Parse,
}

var htmlOperations = &operations[HTMLRenderer]{
	New:             html.New,
	Sub:             (*html.Template).New,
	Clone:           (*html.Template).Clone,
	Name:            (*html.Template).Name,
	Delims:          (*html.Template).Delims,
	Option:          (*html.Template).Option,
	Funcs:           (*html.Template).Funcs,
	Templates:       (*html.Template).Templates,
	Lookup:          (*html.Template).Lookup,
	Execute:         (*html.Template).Execute,
	ExecuteTemplate: (*html.Template).ExecuteTemplate,
	Parse:           (*html.Template).Parse,
}

func operationsFor[R Renderer]() *operations[R] {
	var t R

	switch any(t).(type) {
	case TextRenderer:
		return any(textOperations).(*operations[R])
	case HTMLRenderer:
		return any(htmlOperations).(*operations[R])
	default:
		panic(fmt.Sprintf("template: unsupported engine %T", t))
	}
}
