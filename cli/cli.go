package cli

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/urfave/cli/v3"
)

const HelpTemplate = `
 {{ .Name }} - {{ .Usage }}

 Usage: {{ index .Metadata "name" }} [options] {{ if index .Metadata "exec" }}-- <command> [arguments]{{ end }}

 Options:
 {{- range .VisibleFlags }}
 {{ .String | nindent 2 }}
 {{- end }}
 {{ if index .Metadata "notes" }}
 Notes:
 {{- range index .Metadata "notes" }}
 {{ . | nindent 2 }}
 {{- end }}
 {{ end }}
 Version: {{ .Version }}

`

func FlagStringer(f cli.Flag) string {
	d, ok := f.(cli.DocGenerationFlag)
	if !ok {
		return ""
	}

	var b strings.Builder

	for i, n := range f.Names() {
		if i > 0 {
			fmt.Fprint(&b, ", ")
		}

		fmt.Fprint(&b, strings.Repeat("-", min(max(len(n), 1), 2)), n)
	}

	if envs := d.GetEnvVars(); len(envs) > 0 {
		fmt.Fprintf(&b, ", $%s", strings.Join(envs, ", $"))
	}

	if sl, ok := f.(cli.DocGenerationMultiValueFlag); ok && sl.IsMultiValueFlag() {
		fmt.Fprintf(&b, " [%s, ...]", d.TypeName())
	}

	if d.IsDefaultVisible() {
		if s := d.GetValue(); d.TakesValue() && s != "" {
			fmt.Fprintf(&b, " (default: %s)", s)
		}
	}

	if s := d.GetUsage(); s != "" {
		fmt.Fprintf(&b, "\n\n  %s", strings.ReplaceAll(s, "\n", "\n  "))
	}

	return b.String()
}

func ContextReader(ctx context.Context, r io.Reader) io.Reader {
	var (
		pr, pw = io.Pipe()
		done   = make(chan struct{})
	)

	go func() {
		select {
		case <-done:
		case <-ctx.Done():
			pw.CloseWithError(ctx.Err())
		}
	}()

	go func() {
		defer close(done)

		if c, ok := r.(io.Closer); ok {
			defer c.Close() //nolint:errcheck
		}

		_, err := io.Copy(pw, r)

		pw.CloseWithError(err)
	}()

	return pr
}
