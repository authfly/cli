package web

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/authfly/cli/server/core"
)

func writeTemp(t *testing.T, name, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func get(t *testing.T, s *Server, path string) *httptest.ResponseRecorder {
	t.Helper()
	return getQ(t, s, path, nil)
}

func getQ(t *testing.T, s *Server, path string, query map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(http.MethodGet, path, nil)
	if len(query) > 0 {
		q := r.URL.Query()
		for k, v := range query {
			q.Set(k, v)
		}
		r.URL.RawQuery = q.Encode()
	}
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, r)
	return w
}

func TestBrandDefaultsWhenUnset(t *testing.T) {
	s := testServer(t)
	page := get(t, s, "/auth/sign-in")
	if page.Code != 200 {
		t.Fatalf("sign-in %d", page.Code)
	}
	html := page.Body.String()
	if strings.Contains(html, "/assets/brand.css") {
		t.Fatal("brand.css link present by default")
	}
	if strings.Contains(html, "data-skin") {
		t.Fatal("data-skin present by default")
	}
	if strings.Contains(html, `rel="icon"`) || strings.Contains(html, "/assets/favicon") {
		t.Fatal("favicon link present by default")
	}
	if strings.Contains(html, "/assets/brand-logo") {
		t.Fatal("brand-logo present by default")
	}
	if !strings.Contains(html, "shield-check") && !strings.Contains(html, `data-lucide="shield-check"`) {
		// lucide may render as an SVG with a class or data attribute; the icon name is the fallback mark
		if !strings.Contains(html, "lucide-shield-check") {
			t.Fatalf("expected default shield-check mark, got %s", html[:min(800, len(html))])
		}
	}

	for _, path := range []string{"/assets/brand.css", "/assets/brand-logo", "/assets/favicon"} {
		w := get(t, s, path)
		if w.Code != http.StatusNotFound {
			t.Fatalf("%s: want 404, got %d", path, w.Code)
		}
	}
	fav := get(t, s, "/favicon.ico")
	if fav.Code != http.StatusNotFound {
		t.Fatalf("favicon.ico default %d", fav.Code)
	}
	if !strings.Contains(fav.Body.String(), "Page not found") {
		t.Fatalf("favicon.ico should keep the styled 404, got %s", fav.Body.String()[:min(400, len(fav.Body.String()))])
	}
}

func TestBrandCSSServedAndLinked(t *testing.T) {
	css := `html[data-skin="dawn"]{--background:white}`
	b, err := LoadBrand(BrandFiles{CSSPath: writeTemp(t, "brand.css", css)})
	if err != nil {
		t.Fatal(err)
	}
	s := testServer(t)
	s.Brand = b

	asset := get(t, s, "/assets/brand.css")
	if asset.Code != 200 {
		t.Fatalf("brand.css %d", asset.Code)
	}
	if asset.Body.String() != css {
		t.Fatalf("body %q", asset.Body.String())
	}
	if ct := asset.Header().Get("Content-Type"); ct != "text/css; charset=utf-8" {
		t.Fatalf("Content-Type %q", ct)
	}
	if asset.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("missing nosniff")
	}
	app := get(t, s, "/assets/app.css")
	if app.Code != 200 {
		t.Fatalf("app.css %d", app.Code)
	}
	if asset.Header().Get("Cache-Control") != app.Header().Get("Cache-Control") {
		t.Fatalf("cache %q vs app.css %q", asset.Header().Get("Cache-Control"), app.Header().Get("Cache-Control"))
	}
	if app.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("app.css missing nosniff")
	}

	html := get(t, s, "/auth/sign-in").Body.String()
	appIdx := strings.Index(html, `href="/assets/app.css"`)
	brandIdx := strings.Index(html, `<link rel="stylesheet" href="/assets/brand.css"/>`)
	if appIdx < 0 || brandIdx < 0 {
		t.Fatalf("missing stylesheet links: %s", html[:min(600, len(html))])
	}
	if brandIdx < appIdx {
		t.Fatal("brand.css must come after app.css")
	}
}

func TestBrandFaviconServedAndLinked(t *testing.T) {
	cases := []struct {
		name, ext, wantType, body string
	}{
		{"ico", ".ico", "image/x-icon", "ico-bytes"},
		{"svg", ".svg", "image/svg+xml", `<svg xmlns="http://www.w3.org/2000/svg"/>`},
		{"png", ".png", "image/png", "png-bytes"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b, err := LoadBrand(BrandFiles{FaviconPath: writeTemp(t, "mark"+tc.ext, tc.body)})
			if err != nil {
				t.Fatal(err)
			}
			s := testServer(t)
			s.Brand = b
			for _, path := range []string{"/assets/favicon", "/favicon.ico"} {
				w := get(t, s, path)
				if w.Code != 200 {
					t.Fatalf("%s %d", path, w.Code)
				}
				if w.Body.String() != tc.body {
					t.Fatalf("%s body %q", path, w.Body.String())
				}
				if ct := w.Header().Get("Content-Type"); ct != tc.wantType {
					t.Fatalf("%s Content-Type %q want %q", path, ct, tc.wantType)
				}
				if w.Header().Get("X-Content-Type-Options") != "nosniff" {
					t.Fatalf("%s missing nosniff", path)
				}
			}
			html := get(t, s, "/auth/sign-in").Body.String()
			if !strings.Contains(html, `<link rel="icon" href="/assets/favicon"/>`) {
				t.Fatalf("missing icon link: %s", html[:min(500, len(html))])
			}
		})
	}
}

func TestBrandLogoServedAsImgNotRawSVG(t *testing.T) {
	cases := []struct {
		name, ext, wantType, body string
	}{
		{"svg", ".svg", "image/svg+xml", `<svg xmlns="http://www.w3.org/2000/svg"><text>brand</text></svg>`},
		{"png", ".png", "image/png", "png-bytes"},
		{"webp", ".webp", "image/webp", "webp-bytes"},
		{"jpg", ".jpg", "image/jpeg", "jpg-bytes"},
		{"jpeg", ".jpeg", "image/jpeg", "jpeg-bytes"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b, err := LoadBrand(BrandFiles{LogoPath: writeTemp(t, "logo"+tc.ext, tc.body)})
			if err != nil {
				t.Fatal(err)
			}
			s := testServer(t)
			s.Brand = b
			w := get(t, s, "/assets/brand-logo")
			if w.Code != 200 {
				t.Fatalf("status %d", w.Code)
			}
			if w.Body.String() != tc.body {
				t.Fatalf("body %q", w.Body.String())
			}
			if ct := w.Header().Get("Content-Type"); ct != tc.wantType {
				t.Fatalf("Content-Type %q want %q", ct, tc.wantType)
			}
			if w.Header().Get("X-Content-Type-Options") != "nosniff" {
				t.Fatal("missing nosniff")
			}
			html := get(t, s, "/auth/sign-in").Body.String()
			if !strings.Contains(html, `<img src="/assets/brand-logo"`) {
				t.Fatalf("expected <img> for logo, got %s", html[:min(700, len(html))])
			}
			if strings.Contains(html, `<svg xmlns="http://www.w3.org/2000/svg"><text>brand</text></svg>`) {
				t.Fatal("raw SVG was inlined into HTML")
			}
			if strings.Contains(html, "shield-check") || strings.Contains(html, "lucide-shield-check") {
				t.Fatal("default shield-check still rendered")
			}

			u := &core.User{Sub: "acc1", Address: "alice@cab.yself.link", Username: "alice", Name: "Alice", Method: "password"}
			tok := s.SessionToken(u)
			r := httptest.NewRequest(http.MethodGet, "/account", nil)
			r.AddCookie(&http.Cookie{Name: cookieSession, Value: tok})
			pr := httptest.NewRecorder()
			s.Handler().ServeHTTP(pr, r)
			if pr.Code != 200 {
				t.Fatalf("account %d", pr.Code)
			}
			if !strings.Contains(pr.Body.String(), `<img src="/assets/brand-logo"`) {
				t.Fatalf("account missing logo img: %s", pr.Body.String()[:min(500, len(pr.Body.String()))])
			}
		})
	}
}

func TestBrandSkinFromDefaultAndQuery(t *testing.T) {
	b, err := LoadBrand(BrandFiles{DefaultSkin: "dawn"})
	if err != nil {
		t.Fatal(err)
	}
	s := testServer(t)
	s.Brand = b

	html := get(t, s, "/auth/sign-in").Body.String()
	if !strings.Contains(html, `data-skin="dawn"`) {
		t.Fatalf("default skin missing: %s", html[:min(300, len(html))])
	}

	over := getQ(t, s, "/auth/sign-in", map[string]string{"skin": "midnight"}).Body.String()
	if !strings.Contains(over, `data-skin="midnight"`) {
		t.Fatalf("query skin missing: %s", over[:min(300, len(over))])
	}
	if strings.Contains(over, `data-skin="dawn"`) {
		t.Fatal("default skin still present after ?skin=")
	}
}

func TestBrandSkinRejectsInvalid(t *testing.T) {
	b, err := LoadBrand(BrandFiles{DefaultSkin: "ok_skin-1"})
	if err != nil {
		t.Fatal(err)
	}
	s := testServer(t)
	s.Brand = b

	invalid := []string{
		`"><script>alert(1)</script>`,
		"<img src=x onerror=alert(1)>",
		"UPPER",
		"has space",
		"slash/skin",
		"dot.skin",
		strings.Repeat("a", 33),
		"",
	}
	for _, q := range invalid {
		html := getQ(t, s, "/auth/sign-in", map[string]string{"skin": q}).Body.String()
		if q != "" && strings.Contains(html, q) {
			t.Fatalf("reflected invalid skin %q", q)
		}
		if strings.Contains(html, "alert(1)") || strings.Contains(html, "onerror=") {
			t.Fatalf("xss payload in HTML for skin %q", q)
		}
		if !strings.Contains(html, `data-skin="ok_skin-1"`) {
			t.Fatalf("should fall back to default skin, payload %q, html %s", q, html[:min(400, len(html))])
		}
	}

	ignored, err := LoadBrand(BrandFiles{DefaultSkin: `"><script>`})
	if err != nil {
		t.Fatal(err)
	}
	if ignored.DefaultSkin != "" {
		t.Fatalf("invalid default skin stored: %q", ignored.DefaultSkin)
	}
}

func TestLoadBrandMissingUnreadableTooLarge(t *testing.T) {
	_, err := LoadBrand(BrandFiles{CSSPath: filepath.Join(t.TempDir(), "missing.css")})
	if err == nil || !strings.Contains(err.Error(), "AUTHFLY_CUSTOM_CSS_FILE") {
		t.Fatalf("missing css: %v", err)
	}

	dir := t.TempDir()
	_, err = LoadBrand(BrandFiles{LogoPath: dir})
	if err == nil || !strings.Contains(err.Error(), "AUTHFLY_LOGO_FILE") || !strings.Contains(err.Error(), "directory") {
		t.Fatalf("directory logo: %v", err)
	}

	blocked := filepath.Join(t.TempDir(), "secret.ico")
	if err := os.WriteFile(blocked, []byte("x"), 0o000); err != nil {
		t.Fatal(err)
	}
	_, err = LoadBrand(BrandFiles{FaviconPath: blocked})
	if err == nil || !strings.Contains(err.Error(), "AUTHFLY_FAVICON_FILE") {
		t.Fatalf("unreadable favicon: %v", err)
	}

	big := filepath.Join(t.TempDir(), "huge.css")
	if err := os.WriteFile(big, make([]byte, maxBrandCSSSize+1), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err = LoadBrand(BrandFiles{CSSPath: big})
	if err == nil || !strings.Contains(err.Error(), "AUTHFLY_CUSTOM_CSS_FILE") || !strings.Contains(err.Error(), "max") {
		t.Fatalf("oversize css: %v", err)
	}

	bigImg := filepath.Join(t.TempDir(), "huge.png")
	if err := os.WriteFile(bigImg, make([]byte, maxBrandImageSize+1), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err = LoadBrand(BrandFiles{LogoPath: bigImg})
	if err == nil || !strings.Contains(err.Error(), "AUTHFLY_LOGO_FILE") {
		t.Fatalf("oversize logo: %v", err)
	}

	_, err = LoadBrand(BrandFiles{FaviconPath: writeTemp(t, "x.gif", "nope")})
	if err == nil || !strings.Contains(err.Error(), "unsupported type") {
		t.Fatalf("gif favicon: %v", err)
	}
}

func TestLoadBrandFromEnv(t *testing.T) {
	t.Setenv("AUTHFLY_CUSTOM_CSS_FILE", "")
	t.Setenv("AUTHFLY_FAVICON_FILE", "")
	t.Setenv("AUTHFLY_LOGO_FILE", "")
	t.Setenv("AUTHFLY_DEFAULT_SKIN", "")
	b, err := LoadBrandFromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if len(b.CSS) != 0 || len(b.Favicon) != 0 || len(b.Logo) != 0 || b.DefaultSkin != "" {
		t.Fatalf("expected empty brand, got %+v", b)
	}

	css := writeTemp(t, "b.css", "body{color:red}")
	t.Setenv("AUTHFLY_CUSTOM_CSS_FILE", css)
	t.Setenv("AUTHFLY_DEFAULT_SKIN", "slate")
	b, err = LoadBrandFromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if string(b.CSS) != "body{color:red}" || b.DefaultSkin != "slate" {
		t.Fatalf("%+v", b)
	}

	t.Setenv("AUTHFLY_CUSTOM_CSS_FILE", filepath.Join(t.TempDir(), "gone.css"))
	if _, err := LoadBrandFromEnv(); err == nil {
		t.Fatal("expected error for missing AUTHFLY_CUSTOM_CSS_FILE")
	}
}
