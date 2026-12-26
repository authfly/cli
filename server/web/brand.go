package web

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Runtime branding is loaded once at start-up from optional operator-supplied files.
// Unset variables leave the built-in chrome unchanged (no extra stylesheet, favicon,
// or logo; no data-skin on <html>).
const (
	maxBrandCSSSize   = 512 << 10 // 512 KiB
	maxBrandImageSize = 1 << 20   // 1 MiB
	// assetCacheControl is shared by /assets/app.css and the runtime brand files.
	assetCacheControl = "public, max-age=86400"
)

var skinName = regexp.MustCompile(`^[a-z0-9_-]{1,32}$`)

var (
	cssTypes = map[string]string{
		".css": "text/css; charset=utf-8",
	}
	faviconTypes = map[string]string{
		".ico": "image/x-icon",
		".svg": "image/svg+xml",
		".png": "image/png",
	}
	logoTypes = map[string]string{
		".svg":  "image/svg+xml",
		".png":  "image/png",
		".webp": "image/webp",
		".jpg":  "image/jpeg",
		".jpeg": "image/jpeg",
	}
)

// BrandFiles are paths (and the optional default skin) from the process environment.
type BrandFiles struct {
	CSSPath     string // AUTHFLY_CUSTOM_CSS_FILE
	FaviconPath string // AUTHFLY_FAVICON_FILE
	LogoPath    string // AUTHFLY_LOGO_FILE
	DefaultSkin string // AUTHFLY_DEFAULT_SKIN
}

// Brand is the validated in-memory copy of operator branding. Zero value = defaults.
type Brand struct {
	CSS         []byte
	Favicon     []byte
	FaviconType string
	Logo        []byte
	LogoType    string
	DefaultSkin string
}

// LoadBrandFromEnv reads AUTHFLY_CUSTOM_CSS_FILE, AUTHFLY_FAVICON_FILE,
// AUTHFLY_LOGO_FILE and AUTHFLY_DEFAULT_SKIN. Missing variables are fine;
// a configured path that cannot be used fails fast.
func LoadBrandFromEnv() (Brand, error) {
	return LoadBrand(BrandFiles{
		CSSPath:     strings.TrimSpace(os.Getenv("AUTHFLY_CUSTOM_CSS_FILE")),
		FaviconPath: strings.TrimSpace(os.Getenv("AUTHFLY_FAVICON_FILE")),
		LogoPath:    strings.TrimSpace(os.Getenv("AUTHFLY_LOGO_FILE")),
		DefaultSkin: strings.TrimSpace(os.Getenv("AUTHFLY_DEFAULT_SKIN")),
	})
}

// LoadBrand reads and validates the configured files. Empty paths are skipped.
func LoadBrand(files BrandFiles) (Brand, error) {
	var b Brand
	css, _, err := readBrandFile("AUTHFLY_CUSTOM_CSS_FILE", files.CSSPath, maxBrandCSSSize, cssTypes)
	if err != nil {
		return Brand{}, err
	}
	b.CSS = css
	fav, ft, err := readBrandFile("AUTHFLY_FAVICON_FILE", files.FaviconPath, maxBrandImageSize, faviconTypes)
	if err != nil {
		return Brand{}, err
	}
	b.Favicon, b.FaviconType = fav, ft
	logo, lt, err := readBrandFile("AUTHFLY_LOGO_FILE", files.LogoPath, maxBrandImageSize, logoTypes)
	if err != nil {
		return Brand{}, err
	}
	b.Logo, b.LogoType = logo, lt
	if ValidSkin(files.DefaultSkin) {
		b.DefaultSkin = files.DefaultSkin
	}
	return b, nil
}

// ValidSkin reports whether s is a safe skin slug (never used as a raw HTML sink).
func ValidSkin(s string) bool {
	return skinName.MatchString(s)
}

func readBrandFile(envName, path string, max int64, types map[string]string) ([]byte, string, error) {
	if path == "" {
		return nil, "", nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, "", fmt.Errorf("%s: %w", envName, err)
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return nil, "", fmt.Errorf("%s: %w", envName, err)
	}
	if st.IsDir() {
		return nil, "", fmt.Errorf("%s: %s is a directory", envName, path)
	}
	ext := strings.ToLower(filepath.Ext(path))
	ctype, ok := types[ext]
	if !ok {
		return nil, "", fmt.Errorf("%s: unsupported type %q (%s)", envName, ext, path)
	}
	if st.Size() > max {
		return nil, "", fmt.Errorf("%s: %s is %d bytes (max %d)", envName, path, st.Size(), max)
	}
	body, err := io.ReadAll(io.LimitReader(f, max+1))
	if err != nil {
		return nil, "", fmt.Errorf("%s: %w", envName, err)
	}
	if int64(len(body)) > max {
		return nil, "", fmt.Errorf("%s: %s is %d bytes (max %d)", envName, path, len(body), max)
	}
	return body, ctype, nil
}

// skin returns the active skin slug: a valid ?skin= overrides AUTHFLY_DEFAULT_SKIN.
// Invalid values are ignored (never reflected).
func (s *Server) skin(r *http.Request) string {
	if r != nil && r.URL != nil {
		if q := strings.TrimSpace(r.URL.Query().Get("skin")); ValidSkin(q) {
			return q
		}
	}
	if ValidSkin(s.Brand.DefaultSkin) {
		return s.Brand.DefaultSkin
	}
	return ""
}

func (s *Server) pageChrome(r *http.Request) pageChrome {
	c := pageChrome{Skin: s.skin(r)}
	if len(s.Brand.CSS) > 0 {
		c.BrandCSS = "/assets/brand.css"
	}
	if len(s.Brand.Favicon) > 0 {
		c.Favicon = "/assets/favicon"
	}
	if len(s.Brand.Logo) > 0 {
		c.Logo = "/assets/brand-logo"
	}
	return c
}

func (s *Server) brandCSS(w http.ResponseWriter, r *http.Request) {
	if len(s.Brand.CSS) == 0 {
		http.NotFound(w, r)
		return
	}
	writeAsset(w, "text/css; charset=utf-8", s.Brand.CSS)
}

func (s *Server) brandLogo(w http.ResponseWriter, r *http.Request) {
	if len(s.Brand.Logo) == 0 {
		http.NotFound(w, r)
		return
	}
	writeAsset(w, s.Brand.LogoType, s.Brand.Logo)
}

func (s *Server) brandFavicon(w http.ResponseWriter, r *http.Request) {
	if len(s.Brand.Favicon) == 0 {
		http.NotFound(w, r)
		return
	}
	writeAsset(w, s.Brand.FaviconType, s.Brand.Favicon)
}

func writeAsset(w http.ResponseWriter, contentType string, body []byte) {
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", assetCacheControl)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}

func withAssetHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", assetCacheControl)
		next.ServeHTTP(w, r)
	})
}
