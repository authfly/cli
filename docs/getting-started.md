# Getting started

Authfly is a self-hosted sign-in kit in the spirit of WorkOS AuthKit, built on **Stalwart**, the mail server with a built-in directory and OpenID Connect provider. Your users' accounts are mailboxes in Stalwart; Authfly adds the flows (sign up, sign in, magic link, verification, password reset, sign out, consent) and widgets for nine runtimes.

## Run it

```sh
npx authfly init                 # or: authfly init -y --target docker --policy gdpr --domain example.test --tls off ...
npx authfly deploy               # Stalwart + Authfly + Console, hardened; prints what it did
npx authfly doctor               # security, policy and integrity checks
```

This starts:

- **stalwart**: HTTP (JMAP management) on `127.0.0.1` only, plus the mail ports. The web admin is disabled.
  init-stalwart hardens it first ([Security](security.md)).
- **authfly** on the public URL: the hosted pages, the JSON API, `/api/v1/capabilities` (the `@authfly/core`
  flags) and the OIDC handoff.
- **console** on `127.0.0.1`: the private Authfly Console (built from authfly/stalwart).

See [Deploy](deploy.md) for the targets and the security model. The Stalwart dev stack (docker compose with fixed
dev secrets) lives in authfly/stalwart.

## Run the end-to-end test

The tests drive every flow over HTTP against a deployment and read the emails from the Stalwart mailbox over JMAP:

```sh
bun install && bash tools/deps.sh
bash tools/e2e-deploy.sh /path/to/deploy-dir     # flow, security, gdpr
```

Steps: stack up, sign up (account created in Stalwart), refused before verification, verification email and link, magic link, sign out, username + password, email + password, wrong password, password reset, OIDC SSO into the React demo with consent, deny, JSON API.

Suites: flow (15 steps), security (lock-down, 11), gdpr (11). The Console suite lives in authfly/stalwart.

## What is where

- `server/core`: Go core (Stalwart JMAP management, OIDC client with PKCE, SMTP mailer, signed tokens).
- `server/web`: hosted pages (html/template) and the JSON API; `cmd/authfly`: the server binary.
- `server/deploy`, `cmd/authfly`: the `authfly` CLI (deploy, policy packs, upgrade, rollback, backup, doctor).
- `apps/demo-react`: the React demo (widgets from authfly/authkit, `@authfly/node` from authfly/authfly via `.deps/`).
- Widgets, the contract, the SDKs and the Stalwart dev stack / Console live in the sibling repos (README.md).

## Runtime branding

Authfly's hosted pages ship a generic chrome. A deployment customizes the visual theme, favicon, and logo
from files on disk — no fork, no rebuild. Unset variables keep the built-in look.

| Variable | Default | Role |
|---|---|---|
| `AUTHFLY_CUSTOM_CSS_FILE` | unset | Path to a CSS file served at `/assets/brand.css` (`text/css; charset=utf-8`). Linked **after** `/assets/app.css` so token overrides win. Max 512 KiB. |
| `AUTHFLY_FAVICON_FILE` | unset | Path to a favicon (`.ico`, `.svg`, `.png`) served at `/favicon.ico` and `/assets/favicon`. Max 1 MiB. |
| `AUTHFLY_LOGO_FILE` | unset | Path to a logo (`.svg`, `.png`, `.webp`, `.jpg`/`.jpeg`) served at `/assets/brand-logo` and shown as an `<img>` in place of the default shield icon. SVG is never inlined. Max 1 MiB. |
| `AUTHFLY_DEFAULT_SKIN` | unset | Optional skin slug (`^[a-z0-9_-]{1,32}$`) set as `data-skin` on `<html>`. Invalid values are ignored. |

A valid `?skin=<slug>` on any hosted page overrides `AUTHFLY_DEFAULT_SKIN`. Invalid or empty query values are
ignored (never reflected). Brand CSS can then switch palettes with `html[data-skin="…"] { … }`.

Configured paths are opened at start-up. A missing, unreadable, oversized, or wrong-type file exits with a
named error (`AUTHFLY_LOGO_FILE: …`). Example:

```sh
AUTHFLY_CUSTOM_CSS_FILE=/etc/authfly/brand.css
AUTHFLY_FAVICON_FILE=/etc/authfly/favicon.svg
AUTHFLY_LOGO_FILE=/etc/authfly/logo.svg
AUTHFLY_DEFAULT_SKIN=dawn
```

```css
/* /etc/authfly/brand.css — override UI8Kit / shadcn tokens */
:root { --primary: 222 47% 11%; }
html[data-skin="dawn"] { --primary: 32 95% 44%; }
```
