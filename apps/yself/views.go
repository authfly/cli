package main

import (
	"embed"
	"html/template"
	"maps"
	"strings"

	af "github.com/authfly/authkit/packages/ui/htmltemplate/authfly"
	"github.com/authfly/authkit/packages/ui/htmltemplate/ui"
	"github.com/authfly/cli/server/rpui"
)

//go:embed views.html
var yselfViewFS embed.FS

var yselfTmpl *template.Template

func init() {
	m := template.FuncMap{}
	maps.Copy(m, rpui.Funcs())
	m["yself_render"] = yselfRender
	m["yself_non_empty"] = nonEmpty
	m["yself_avatar_cls"] = avatarCls
	m["yself_initials"] = initials
	m["yself_link_btn_cls"] = linkBtnCls
	m["yself_preview_theme"] = previewTheme
	m["yself_surface_cls"] = surfaceCls
	m["yself_icon_options"] = iconOptions
	m["yself_err_for"] = errFor
	m["yself_themes"] = func() []string { return themes }
	m["yself_button_styles"] = func() []string { return buttonStyles }
	m["yself_shapes"] = func() []string { return shapes }
	m["yself_sub"] = func(a, b int) int { return a - b }

	t := template.New("yself").Funcs(m)
	t = template.Must(af.Parse(t))
	t = template.Must(rpui.Parse(t))
	yselfTmpl = template.Must(t.ParseFS(yselfViewFS, "views.html"))
}

func yselfRender(name string, data any) (template.HTML, error) {
	var b strings.Builder
	if err := yselfTmpl.ExecuteTemplate(&b, name, data); err != nil {
		return "", err
	}
	return template.HTML(b.String()), nil
}

func errFor(vm *EditorVM, field string) string {
	if vm.ErrField == field {
		return vm.Err
	}
	return ""
}

func iconOptions(t T) []ui.SelectOptionItem {
	out := make([]ui.SelectOptionItem, 0, len(icons))
	for _, i := range icons {
		lbl := i
		if i == "" {
			lbl = t["icon.none"]
		}
		out = append(out, ui.SelectOptionItem{Value: i, Label: lbl})
	}
	return out
}

func Landing(c Chrome, t T, p *Profile, accounts string) (template.HTML, error) {
	return yselfRender("yself_landing", map[string]any{"C": c, "T": t, "P": p, "Accounts": accounts})
}

func LoginFailed(c Chrome, t T, msg string) (template.HTML, error) {
	return yselfRender("yself_login_failed", map[string]any{"C": c, "T": t, "Msg": msg})
}

func NotFound(c Chrome, t T) (template.HTML, error) {
	return yselfRender("yself_not_found", map[string]any{"C": c, "T": t})
}

func PublicPage(m rpui.Meta, t T, p *Profile, links []Link) (template.HTML, error) {
	return yselfRender("yself_public_page", map[string]any{"Meta": m, "T": t, "P": p, "Links": links})
}

func Editor(vm *EditorVM) (template.HTML, error) {
	return yselfRender("yself_editor", vm)
}
