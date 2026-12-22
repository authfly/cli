package main

import (
	"embed"
	"html/template"
	"maps"
	"strings"

	af "github.com/authfly/authkit/packages/ui/htmltemplate/authfly"
	"github.com/authfly/cli/server/rp"
	"github.com/authfly/cli/server/rpui"
)

//go:embed views.html
var viewFS embed.FS

var rpTmpl *template.Template

func init() {
	m := template.FuncMap{}
	maps.Copy(m, rpui.Funcs())
	m["rp_render"] = rpRender
	t := template.New("rp").Funcs(m)
	t = template.Must(af.Parse(t))
	t = template.Must(rpui.Parse(t))
	rpTmpl = template.Must(t.ParseFS(viewFS, "views.html"))
}

func rpRender(name string, data any) (template.HTML, error) {
	var b strings.Builder
	if err := rpTmpl.ExecuteTemplate(&b, name, data); err != nil {
		return "", err
	}
	return template.HTML(b.String()), nil
}

func Page(m rpui.Meta, title, locale, path string, t map[string]string, body template.HTML) (template.HTML, error) {
	return rpRender("rp_page", map[string]any{"Meta": m, "Title": title, "Locale": locale, "Path": path, "T": t, "Body": body})
}

func SignedOut(t map[string]string, title string) (template.HTML, error) {
	return rpRender("rp_signed_out", map[string]any{"T": t, "Title": title})
}

func Failed(t map[string]string, msg string) (template.HTML, error) {
	return rpRender("rp_failed", map[string]any{"T": t, "Msg": msg})
}

func SignedIn(t map[string]string, s *rp.Session) (template.HTML, error) {
	return rpRender("rp_signed_in", map[string]any{"T": t, "S": s})
}
