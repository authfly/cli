# Changelog

## Unreleased

- **Runtime branding hooks**: optional `AUTHFLY_CUSTOM_CSS_FILE` (`/assets/brand.css` after `app.css`),
  `AUTHFLY_FAVICON_FILE` (`/favicon.ico` and `/assets/favicon`), `AUTHFLY_LOGO_FILE` (`/assets/brand-logo` as a
  safe `<img>`, never inlined SVG), and `AUTHFLY_DEFAULT_SKIN` plus `?skin=` (`data-skin` on `<html>`, slug
  `^[a-z0-9_-]{1,32}$`). Files are validated at start-up (exist, readable, type, size caps). Unset = unchanged
  chrome. See [Getting started — Runtime branding](getting-started.md#runtime-branding).

## 0.5.0 — 2026-12-23 (cli release)

- **Breaking: templ removed, Go `html/template` instead.** `server/web` (accounts), `server/rpui`, `examples/rp` and
  `apps/yself` render with `html/template` on `github.com/authfly/authkit/packages/ui/htmltemplate` (stdlib only,
  embedded templates); `a-h/templ` is gone from the CLI. In authkit the `templ` target and `packages/ui/templ` are
  removed (consumers of `packages/ui/templ` move to `packages/ui/htmltemplate`), and the brand registry at
  registry.buildy.tw/authfly/ serves `htmltemplate` instead of `templ` (cli `89ef4ea`; authkit `9959d11`, `78d4730`).
- **Console on Laravel Go**: authfly/stalwart's Console moves from templ to `go.laravel.com v0.2.0` +
  `html/template` (controllers, framework sessions and CSRF, templates parsed at start-up); built into the release
  as before (stalwart `b5de170`).
- **UI8Kit primitives `@ui8kit/registry@3.7.1`** (`ui8kit@3.7.3`) in all 9 targets: React, Vue 3, Svelte 5, Solid,
  Web Components, htmltemplate, Twig, Latte, Jinja2 (authkit `7f0fdd3`, codegen `7939185`).
- **Default locale**: `AUTHFLY_DEFAULT_LOCALE` / `RP_DEFAULT_LOCALE` (see 2026-11-11 below, cli `4b75be2`).
- Go 1.27.3 (toolchain go1.27.5). Pins: authkit `7f0fdd3`, authfly `a20cff6`, stalwart `cefb229` (cli `2eff116`).

## 2026-11-11 — default locale option

- **`AUTHFLY_DEFAULT_LOCALE=ru|en`** (accounts) and **`RP_DEFAULT_LOCALE=ru|en`** (yself and any app on `server/rp`,
  via `rp.DefaultLang`): a fixed language for visitors who have not chosen one. Order: `?lang=` (RP) → language
  cookie → the default → `Accept-Language` (only when no default is set) → `en`. With a default set, the RP's
  `ui_locales=en` also seeds the accounts cookie, so an explicit English choice in an RP carries to sign-in.
  Unset (default) keeps the previous behaviour. Used by the RU deployment (yself.ru.net) with `ru`.

## 0.4.2 — 2026-11-02 (cli release)

- **UI8Kit middle layer on authfly/codegen**: every authkit widget (sign-in, sign-up, request, notice, consent,
  account) and the shared parts (Card / `widgetCardSkin()`, Alert with tone `warning`, Badge, Title, LucideIcon,
  layout, Field, Hidden, form-error context) are generated for React, Vue, Svelte, Solid, Web Components, templ,
  Twig, Latte and Jinja2. Pins: authkit 4b531fd (codegen f08a693), authfly a20cff6, stalwart 783fbf1; brand
  registry republished to ui8kit/site 3add9ae.
- **Release tooling**: `--publish` tags `v<version>` on the commit `--prepare` built and creates the release with
  `gh release create --verify-tag`; `tools/npm-pack.sh` packs the release binaries (dist/release/<v>, SHA256SUMS
  checked) instead of rebuilding, so npm and the GitHub release ship identical files.

## 2026-10-30 — UI8Kit 3 everywhere, cabinet UX, YSELF pages

- **accounts.yself.link cabinet**: sidebar navigation with icons and the signed-in user (wrapped row on phones),
  skip link, every section in its own card with an icon title, dashboard tiles on Home, empty states (app passwords,
  activity, apps, sessions), destructive actions behind a native `details` confirmation (revoke app / app password,
  sign out others / everywhere, delete account in a red "danger zone"), TOTP status badge, otpauth URL in a read-only
  field, consistent outline-danger buttons. PRG + CSRF unchanged; e2e unchanged and all-pass. `ui8px lint` 0 (was 13).
- **server/rp**: the OIDC relying party extracted from examples/rp into a library (PKCE S256, state, nonce, RFC 9207
  iss, back-channel logout by sid or sub, session-bound CSRF token, `SafeNext` against open redirects).
- **server/rpui**: shared templ document/header/theme/language chrome and assets for the relying-party apps.
- **examples/rp** (test.yself.link): plain `html/template` page replaced by templ + UI8Kit 3.
- **apps/yself** (yself.link): new — welcome page, public link pages `yself.link/<handle>`, editor `/me`
  (see apps/yself/README.md). Replaces the `rp` service on web/site :8080 (`yself.service`).

## 2026-10-30 (2) — auth pages, yself hardening

- accounts auth pages: skip link, `main` landmark, responsive spacing, styled 404 for unknown paths, server-side
  messages (errors, flashes, notices) localized to ru.
- yself: EXIF orientation applied before crop/resize; RP sessions persisted in SQLite (key = SHA-256 of the cookie
  value) and survive deploys; preview scoped with `data-theme="light|dark"`; WebKit details marker hidden on
  button-styled summaries; `e2e/yself_e2e.py` (15 checks) runs as `/root/e2e_yself.py` on fra-ypanel.
- e2e note: a run that dies mid-way can leave test-yself-link revoked or a stale SSO session, and repeated logins
  from the host hit the sign-in rate limit; rerun the browser e2e (it reconnects) before judging.
