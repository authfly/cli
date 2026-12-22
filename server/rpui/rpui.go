// Package rpui is the shared html/template chrome (document, header, language and theme switch) and static assets of
// the Authfly relying-party apps.
package rpui

import (
	"embed"
	"html"
	"html/template"
	"maps"
	"net/http"
	"strings"

	af "github.com/authfly/authkit/packages/ui/htmltemplate/authfly"
)

//go:embed assets
var assets embed.FS

//go:embed layout.html
var templates embed.FS

// Version busts asset caches; bump with the CSS.
var Version = "1"

// Meta is the document head: title, language, description and Open Graph tags.
type Meta struct {
	Title, Lang, Description, URL, Image, Robots string
	// HTMLClass forces a theme class on <html> (public profiles); NoThemeScript skips theme.js.
	HTMLClass     string
	BodyClass     string // default bg-background text-foreground
	NoThemeScript bool
}

var parsed *template.Template

func init() {
	t := template.New("rpui").Funcs(Funcs())
	t = template.Must(af.Parse(t))
	parsed = template.Must(Parse(t))
}

// Parse parses the shared rpui templates into t.
func Parse(t *template.Template) (*template.Template, error) {
	return t.ParseFS(templates, "layout.html")
}

// Funcs returns af.Funcs() extended with rpui template helpers.
func Funcs() template.FuncMap {
	m := template.FuncMap{}
	maps.Copy(m, af.Funcs())
	m["rpui_upper"] = upper
	m["rpui_class_attr"] = classAttr
	m["rpui_body_class_attr"] = bodyClassAttr
	m["rpui_version"] = func() string { return Version }
	m["rpui_langs"] = func() []string { return []string{"en", "ru"} }
	m["rpui_render"] = Render
	return m
}

// Render executes one named rpui template and returns trusted HTML.
func Render(name string, data any) (template.HTML, error) {
	var b strings.Builder
	if err := parsed.ExecuteTemplate(&b, name, data); err != nil {
		return "", err
	}
	return template.HTML(b.String()), nil
}

// Document renders the full HTML document wrapping body.
func Document(m Meta, body template.HTML) (template.HTML, error) {
	return Render("rpui_document", map[string]any{"Meta": m, "Body": body})
}

// Header renders the shared RP app bar.
func Header(brandHref, brandIcon, brand, locale, path, themeLabel string, actions template.HTML) (template.HTML, error) {
	return Render("rpui_header", map[string]any{
		"BrandHref":  brandHref,
		"BrandIcon":  brandIcon,
		"Brand":      brand,
		"Locale":     locale,
		"Path":       path,
		"ThemeLabel": themeLabel,
		"Actions":    actions,
	})
}

func upper(s string) string { return strings.ToUpper(s) }

// Assets serves /assets/* (embedded app.css, theme.js) with a long cache (URLs carry ?v=).
func Assets() http.Handler {
	fs := http.FileServerFS(assets)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=86400")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		fs.ServeHTTP(w, r)
	})
}

// Secure sets the common security headers. csp is the page's Content-Security-Policy.
func Secure(w http.ResponseWriter, csp string) {
	h := w.Header()
	h.Set("Content-Security-Policy", csp)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
}

func classAttr(c string) template.HTMLAttr {
	if c == "" {
		return ""
	}
	return template.HTMLAttr(` class="` + html.EscapeString(c) + `"`)
}

func bodyClassAttr(c string) template.HTMLAttr {
	if c == "" {
		c = "bg-background text-foreground"
	}
	return template.HTMLAttr(` class="` + html.EscapeString(c) + `"`)
}
