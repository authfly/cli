package web

import (
	"embed"
	"html/template"
	"log"
	"maps"
	"strings"

	af "github.com/authfly/authkit/packages/ui/htmltemplate/authfly"
	"github.com/authfly/authkit/packages/ui/htmltemplate/ui"
)

//go:embed layout.html
var webLayoutFS embed.FS

var webTmpl *template.Template

func init() {
	m := template.FuncMap{}
	maps.Copy(m, af.Funcs())
	m["web_render"] = webRender
	t := template.New("web").Funcs(m)
	t = template.Must(af.Parse(t))
	webTmpl = template.Must(t.ParseFS(webLayoutFS, "layout.html"))
}

func webRender(name string, data any) (template.HTML, error) {
	var b strings.Builder
	if err := webTmpl.ExecuteTemplate(&b, name, data); err != nil {
		return "", err
	}
	return template.HTML(b.String()), nil
}

// pageChrome is optional operator branding threaded into layout.html.
type pageChrome struct {
	BrandCSS string // "/assets/brand.css" when AUTHFLY_CUSTOM_CSS_FILE is set
	Favicon  string // "/assets/favicon" when AUTHFLY_FAVICON_FILE is set
	Logo     string // "/assets/brand-logo" when AUTHFLY_LOGO_FILE is set
	Skin     string // validated slug for html[data-skin]
}

func chromeFields(c pageChrome) map[string]any {
	return map[string]any{
		"BrandCSS": c.BrandCSS,
		"Favicon":  c.Favicon,
		"Logo":     c.Logo,
		"Skin":     c.Skin,
	}
}

// Page renders the Authfly page chrome around body.
func Page(product, title, locale, path string, body template.HTML, chrome pageChrome) (template.HTML, error) {
	data := map[string]any{
		"Product": product,
		"Title":   title,
		"Locale":  locale,
		"Path":    path,
		"Body":    body,
	}
	maps.Copy(data, chromeFields(chrome))
	return webRender("web_page", data)
}

// PortalShell renders the signed-in account chrome around body.
func PortalShell(product, title, locale, path, nav, home, personal, security, apps, privacy, signout, userName, userEmail, navLabel string, body template.HTML, chrome pageChrome) (template.HTML, error) {
	data := map[string]any{
		"Product":   product,
		"Title":     title,
		"Locale":    locale,
		"Path":      path,
		"Nav":       nav,
		"Home":      home,
		"Personal":  personal,
		"Security":  security,
		"Apps":      apps,
		"Privacy":   privacy,
		"Signout":   signout,
		"UserName":  userName,
		"UserEmail": userEmail,
		"NavLabel":  navLabel,
		"Body":      body,
	}
	maps.Copy(data, chromeFields(chrome))
	return webRender("web_portal_shell", data)
}

func mustHTML(h template.HTML, err error) template.HTML {
	if err != nil {
		log.Printf("web render: %v", err)
		return ""
	}
	return h
}

func afRender(name string, data any) template.HTML {
	return mustHTML(af.Render(name, data))
}

func uiRender(name string, props map[string]any) template.HTML {
	return mustHTML(ui.Render(name, props))
}

func manyHTML(parts ...template.HTML) template.HTML {
	var b strings.Builder
	for _, p := range parts {
		b.WriteString(string(p))
	}
	return template.HTML(b.String())
}

func escText(s string) template.HTML {
	return template.HTML(template.HTMLEscapeString(s))
}

func attrs(kv ...any) map[string]any {
	out := map[string]any{}
	for i := 0; i+1 < len(kv); i += 2 {
		k := af.Str(kv[i])
		v := kv[i+1]
		if k == "" || v == nil {
			continue
		}
		if s, ok := v.(string); ok && s == "" {
			continue
		}
		out[k] = v
	}
	return out
}

func afStack(gap, align, justify, class string, a map[string]any, children ...template.HTML) template.HTML {
	return afRender("authfly_stack", map[string]any{
		"Gap": gap, "Align": align, "Justify": justify, "Class": class, "Attrs": a, "Children": manyHTML(children...),
	})
}

func afGroup(gap, align, justify, class string, a map[string]any, children ...template.HTML) template.HTML {
	return afRender("authfly_group", map[string]any{
		"Gap": gap, "Align": align, "Justify": justify, "Class": class, "Attrs": a, "Children": manyHTML(children...),
	})
}

func afCard(class string, a map[string]any, children ...template.HTML) template.HTML {
	return afRender("authfly_card", map[string]any{
		"Class": class, "Attrs": a, "Children": manyHTML(children...),
	})
}

func afForm(action, class string, a map[string]any, children ...template.HTML) template.HTML {
	return afRender("authfly_form", map[string]any{
		"Action": action, "Class": class, "Attrs": a, "Children": manyHTML(children...),
	})
}

func afHidden(name, value string) template.HTML {
	return afRender("authfly_hidden", map[string]any{"Name": name, "Value": value})
}

func afIcon(name, size string) template.HTML {
	return afRender("authfly_icon", map[string]any{"Name": name, "Size": size})
}

func afIconBadge(icon, tone string) template.HTML {
	return afRender("authfly_icon_badge", map[string]any{"Icon": icon, "Tone": tone})
}

func afTitle(level int, id, role, title string) template.HTML {
	return afRender("authfly_title", map[string]any{"Level": level, "Id": id, "Role": role, "Title": title})
}

func afWidgetHead(id, title, lead, align, role string) template.HTML {
	return afRender("authfly_head", map[string]any{"Id": id, "Title": title, "Lead": lead, "Align": align, "Role": role})
}

func afAlert(tone, icon, id, testid, message string) template.HTML {
	return afRender("authfly_alert", map[string]any{"Tone": tone, "Icon": icon, "Id": id, "TestId": testid, "Message": message})
}

func afBadge(variant, testid, label string) template.HTML {
	return afRender("authfly_badge", map[string]any{"Variant": variant, "TestId": testid, "Label": label})
}

func renderField(lbl, htmlFor, hint, errMsg string, ctlFn func(describe, invalid string) template.HTML) template.HTML {
	var hintID, errID string
	var descParts []string
	if hint != "" {
		hintID = htmlFor + "-hint"
		descParts = append(descParts, hintID)
	}
	if errMsg != "" {
		errID = htmlFor + "-error"
		descParts = append(descParts, errID)
	}
	desc := strings.Join(descParts, " ")
	inv := ""
	if errMsg != "" {
		inv = "true"
	}
	parts := []template.HTML{
		uiRender("label", map[string]any{"For": htmlFor, "Class": af.LabelSkin(), "Children": lbl}),
		ctlFn(desc, inv),
	}
	if hintID != "" {
		parts = append(parts, afRender("authfly_text", map[string]any{"Class": af.TextHint, "Attrs": attrs("id", hintID), "Children": hint}))
	}
	if errID != "" {
		parts = append(parts, afRender("authfly_text", map[string]any{"Class": "text-xs font-semibold text-destructive", "Attrs": attrs("id", errID), "Children": errMsg}))
	}
	return afRender("authfly_box", map[string]any{"Class": "flex min-w-0 flex-col gap-2", "Children": manyHTML(parts...)})
}

func ptr(s string) *string { return &s }
