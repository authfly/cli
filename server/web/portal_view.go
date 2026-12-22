package web

import (
	"html/template"
	"time"

	af "github.com/authfly/authkit/packages/ui/htmltemplate/authfly"
	"github.com/authfly/cli/server/core"
)

func labStr(m map[string]any, k string) string {
	if m == nil {
		return ""
	}
	s, _ := m[k].(string)
	return s
}

func sectionTitle(id, title, lead string) template.HTML {
	return afStack("2", "start", "", "", nil,
		afTitle(1, id+"-title", "", title),
		uiRender("text", map[string]any{"Class": af.TextMuted, "Children": lead}),
	)
}

func flash(msg string) template.HTML {
	if msg == "" {
		return ""
	}
	return afAlert("success", "circle-check", "", "authfly-info", msg)
}

func formErr(msg string) template.HTML {
	if msg == "" {
		return ""
	}
	return afAlert("destructive", "circle-alert", "authfly-error", "authfly-error", msg)
}

func submitBtn(testid, label string) template.HTML {
	return uiRender("button", map[string]any{"Type": "submit", "Class": af.ButtonSkin("default"), "Attrs": attrs("data-testid", testid), "Children": label})
}

func outlineSubmit(testid, label string) template.HTML {
	return uiRender("button", map[string]any{"Type": "submit", "Class": af.ButtonSkin("outline"), "Attrs": attrs("data-testid", testid), "Children": label})
}

func textField(id, name, typ, autocomplete, value string, required bool, lbl string) template.HTML {
	return renderField(lbl, id, "", "", func(describe, invalid string) template.HTML {
		p := map[string]any{
			"Type": typ, "Name": name, "ID": id, "Required": required, "Class": af.InputSkin(),
			"AriaDescribedBy": describe, "AriaInvalid": invalid,
			"Attrs": attrs("autocomplete", autocomplete, "data-testid", "field"),
		}
		if value != "" {
			p["Value"] = value
		}
		return uiRender("input", p)
	})
}

func usernameField(id, domain, lbl string) template.HTML {
	return renderField(lbl, id+"-username", "", "", func(describe, invalid string) template.HTML {
		row := []template.HTML{
			uiRender("input", map[string]any{
				"Type": "text", "Name": "username", "ID": id + "-username", "Required": true, "Class": af.InputSkin(),
				"AriaDescribedBy": describe, "AriaInvalid": invalid,
				"Attrs": attrs("autocomplete", "username", "data-testid", "field"),
			}),
		}
		if domain != "" {
			row = append(row, uiRender("text", map[string]any{"Tag": "span", "Class": af.TextMuted, "Attrs": attrs("id", id+"-domain", "data-testid", "domain"), "Children": domain}))
		}
		return afGroup("2", "", "", "", nil, row...)
	})
}

// InviteGate asks for the invite code before the sign-up form.
func InviteGate(title, lead, action, csrf, errMsg string, labels map[string]any) template.HTML {
	return afCard(af.WidgetCardSkin(), attrs("data-testid", "authfly-invite"),
		afWidgetHead("invite", title, lead, "", ""),
		formErr(errMsg),
		afForm(action, "", attrs("data-testid", "authfly-form"),
			afHidden("csrf", csrf),
			textField("invite-token", "invite", "text", "off", "", true, labStr(labels, "token")),
			submitBtn("submit", labStr(labels, "submit")),
		),
		uiRender("text", map[string]any{
			"Class": af.TextMuted,
			"Children": manyHTML(
				escText(labStr(labels, "signinText")+" "),
				uiRender("link", map[string]any{"Href": labStr(labels, "signinHref"), "Class": af.LinkSkin(), "Attrs": attrs("data-testid", "signin-link"), "Children": labStr(labels, "signinLink")}),
			),
		}),
	)
}

// SignUpWithInvite is AuthflySignUp plus the invite field (authkit widget has no extra slot).
func SignUpWithInvite(title, lead, action, csrf, errMsg, invite, domain string, labels map[string]any) template.HTML {
	terms := afGroup("2", "", "", "w-fit", nil,
		uiRender("checkbox", map[string]any{"Name": "terms", "Required": true, "ID": "authfly-terms", "Class": af.CheckboxSkin()}),
		uiRender("label", map[string]any{"For": "authfly-terms", "Class": af.LabelSkin("font-normal"), "Children": labStr(labels, "terms")}),
	)
	inviteField := textField("authfly-invite", "invite", "text", "off", invite, true, labStr(labels, "invite"))
	if invite != "" {
		inviteField = afHidden("invite", invite)
	}
	return afCard(af.WidgetCardSkin(), attrs("data-testid", "authfly-sign-up"),
		afWidgetHead("authfly", title, lead, "", ""),
		formErr(errMsg),
		afForm(action, "", attrs("data-testid", "authfly-form"),
			afHidden("csrf", csrf),
			inviteField,
			textField("authfly-name", "name", "text", "name", "", false, labStr(labels, "name")),
			usernameField("authfly", domain, labStr(labels, "username")),
			renderField(labStr(labels, "password"), "authfly-password", labStr(labels, "hint"), "", func(describe, invalid string) template.HTML {
				return uiRender("input", map[string]any{
					"Type": "password", "Name": "password", "ID": "authfly-password", "Required": true, "Class": af.InputSkin(),
					"AriaDescribedBy": describe, "AriaInvalid": invalid,
					"Attrs": attrs("autocomplete", "new-password", "data-testid", "field"),
				})
			}),
			terms,
			submitBtn("submit", labStr(labels, "submit")),
		),
		uiRender("text", map[string]any{
			"Class": af.TextMuted,
			"Children": manyHTML(
				escText(labStr(labels, "signinText")+" "),
				uiRender("link", map[string]any{"Href": labStr(labels, "signinHref"), "Class": af.LinkSkin(), "Attrs": attrs("data-testid", "signin-link"), "Children": labStr(labels, "signinLink")}),
			),
		}),
	)
}

func portalStack(children ...template.HTML) template.HTML {
	return afStack("8", "start", "", "w-full max-w-3xl", attrs("data-testid", "portal"), children...)
}

// HomeTile is one dashboard card on the cabinet home.
type HomeTile struct{ Href, Icon, Title, Lead string }

func PortalHome(title, lead, name, email string, tiles []HomeTile) template.HTML {
	items := make([]template.HTML, 0, len(tiles))
	for _, t := range tiles {
		items = append(items, tile(t.Href, t.Icon, t.Title, t.Lead))
	}
	return portalStack(
		sectionTitle("home", title+", "+name, lead),
		afGroup("2", "center", "", "text-sm text-muted-foreground", attrs("data-testid", "home-email"), afIcon("mail", "sm"), escText(email)),
		grid(items...),
	)
}

func PortalPersonal(title, lead, csrf, name, email, username, kind, info, errMsg string, labels map[string]any) template.HTML {
	return portalStack(
		sectionTitle("personal", title, lead),
		flash(info),
		formErr(errMsg),
		section("personal-name-card", "personal-profile", "circle-user", labStr(labels, "name"), "",
			afForm("/account/personal", "", attrs("data-testid", "personal-form"),
				afHidden("csrf", csrf),
				textField("personal-name", "name", "text", "name", name, false, labStr(labels, "name")),
				uiRender("box", map[string]any{"Class": "flex", "Children": submitBtn("save", labStr(labels, "save"))}),
			),
		),
		section("personal-account", "personal-ids", "id-card", labStr(labels, "email"), "",
			uiRender("box", map[string]any{
				"Tag":   "dl",
				"Class": "m-0 grid gap-4 sm:grid-cols-3",
				"Children": manyHTML(
					kv(labStr(labels, "email"), email),
					kv(labStr(labels, "username"), username),
					kv(labStr(labels, "kind"), kind),
				),
			}),
		),
	)
}

func kv(k, v string) template.HTML {
	return uiRender("box", map[string]any{
		"Class": "grid min-w-0 gap-2",
		"Children": manyHTML(
			uiRender("box", map[string]any{"Tag": "dt", "Class": af.TextMuted, "Children": k}),
			uiRender("box", map[string]any{"Tag": "dd", "Class": "m-0 font-semibold text-foreground", "Children": v}),
		),
	})
}

func PortalSecurity(title, lead, csrf, info, errMsg, otpauth string, totpOn bool, apps []core.AppPassword, sessions []core.SessionRec, thisSID string, labels map[string]any) template.HTML {
	totpState, totpTone := labStr(labels, "totpOff"), "secondary"
	if totpOn {
		totpState, totpTone = labStr(labels, "totpOn"), "default"
	}
	var otp template.HTML
	if otpauth != "" {
		otp = renderField(labStr(labels, "totpSecret"), "sec-otpauth", "", "", func(describe, invalid string) template.HTML {
			return uiRender("input", map[string]any{
				"Type": "text", "ID": "sec-otpauth", "Value": otpauth, "Class": af.InputSkin(),
				"AriaDescribedBy": describe, "Attrs": attrs("readonly", "readonly", "data-testid", "otpauth"),
			})
		})
	}
	totpForm := afForm("/account/security/totp", "max-w-sm", nil,
		afHidden("csrf", csrf),
		textField("sec-pw-totp", "password", "password", "current-password", "", true, labStr(labels, "current")),
		textField("sec-code", "code", "text", "one-time-code", "", totpOn, labStr(labels, "code")),
		afHidden("op", map[bool]string{true: "disable", false: "enable"}[totpOn]),
		uiRender("box", map[string]any{"Class": "flex", "Children": submitBtn("totp", map[bool]string{true: labStr(labels, "totpDisable"), false: labStr(labels, "totpEnable")}[totpOn])}),
	)
	appRows := make([]template.HTML, 0, len(apps)+1)
	for _, a := range apps {
		id := a.ID
		appRows = append(appRows, afGroup("4", "center", "between", "w-full flex-wrap", attrs("data-testid", "app-password"),
			afGroup("2", "center", "", "", nil, afIcon("key-round", "sm"), uiRender("text", map[string]any{"Class": "text-sm font-semibold", "Children": nonEmpty(a.Description, id)})),
			confirm(labStr(labels, "revoke"), labStr(labels, "revokeQ"), true, afForm("/account/security/apps/revoke", "", nil,
				afHidden("csrf", csrf), afHidden("id", id),
				dangerSubmit("revoke-app", labStr(labels, "revoke")),
			)),
		))
	}
	if len(apps) == 0 {
		appRows = append(appRows, empty("key-round", labStr(labels, "appsEmpty")))
	}
	sessRows := make([]template.HTML, 0, len(sessions))
	for _, rec := range sessions {
		tag := rec.UserAgent
		if rec.ID == thisSID {
			tag = labStr(labels, "thisDevice")
		}
		when := time.Unix(rec.Created, 0).UTC().Format("2006-01-02 15:04 UTC")
		sessRows = append(sessRows, afGroup("2", "center", "", "text-sm text-muted-foreground", nil, afIcon("monitor", "sm"), escText(when+" · "+tag)))
	}
	return portalStack(
		sectionTitle("security", title, lead),
		flash(info),
		formErr(errMsg),
		section("password", "sec-password", "lock-keyhole", labStr(labels, "password"), "",
			afForm("/account/security/password", "max-w-sm", nil,
				afHidden("csrf", csrf),
				textField("sec-current", "current", "password", "current-password", "", true, labStr(labels, "current")),
				textField("sec-next", "next", "password", "new-password", "", true, labStr(labels, "next")),
				textField("sec-confirm", "confirm", "password", "new-password", "", true, labStr(labels, "confirm")),
				uiRender("box", map[string]any{"Class": "flex", "Children": submitBtn("change-password", labStr(labels, "change"))}),
			),
		),
		section("totp", "sec-totp", "shield-check", labStr(labels, "totp"), labStr(labels, "totpHint"),
			afGroup("2", "center", "", "", nil, uiRender("text", map[string]any{"Tag": "span", "Class": af.TextMuted, "Children": labStr(labels, "status")}), afBadge(totpTone, "totp-state", totpState)),
			otp,
			totpForm,
		),
		section("app-passwords", "sec-apps", "key-round", labStr(labels, "apps"), labStr(labels, "appsHint"),
			afStack("4", "", "", "w-full", nil, appRows...),
			afForm("/account/security/apps", "max-w-sm", nil,
				afHidden("csrf", csrf),
				textField("app-name", "label", "text", "off", "", true, labStr(labels, "appName")),
				uiRender("box", map[string]any{"Class": "flex", "Children": outlineSubmit("create-app", labStr(labels, "appCreate"))}),
			),
		),
		section("sessions", "sec-sessions", "monitor-smartphone", labStr(labels, "sessions"), "",
			afStack("2", "", "", "", nil, sessRows...),
			confirm(labStr(labels, "everywhere"), labStr(labels, "everywhereQ"), true, afForm("/account/security/everywhere", "", nil,
				afHidden("csrf", csrf),
				dangerSubmit("everywhere", labStr(labels, "everywhere")),
			)),
		),
	)
}

func PortalApps(title, lead, csrf, info, emptyMsg string, grants []core.OAuthGrant, revokeLabel string) template.HTML {
	rows := make([]template.HTML, 0, len(grants))
	for _, g := range grants {
		name := nonEmpty(g.ClientName, g.ClientID)
		scopes := ""
		for k := range g.Scopes {
			if scopes != "" {
				scopes += ", "
			}
			scopes += k
		}
		rows = append(rows, uiRender("box", map[string]any{
			"Class": "flex flex-wrap items-center justify-between gap-4",
			"Children": manyHTML(
				afStack("2", "start", "", "min-w-0", nil,
					uiRender("text", map[string]any{"Class": "font-semibold", "Children": name}),
					uiRender("text", map[string]any{"Class": af.TextMuted, "Children": scopes}),
					uiRender("text", map[string]any{"Class": af.TextHint, "Children": g.LastUsedAt}),
				),
				afForm("/account/apps/revoke", "", nil,
					afHidden("csrf", csrf), afHidden("id", g.ID),
					outlineSubmit("revoke-grant", revokeLabel),
				),
			),
		}))
	}
	body := manyHTML(rows...)
	if len(grants) == 0 {
		body = uiRender("text", map[string]any{"Class": af.TextMuted, "Children": emptyMsg})
	}
	return portalStack(sectionTitle("apps", title, lead), flash(info), body)
}

func PortalPrivacy(title, lead, csrf, info, errMsg string, events []core.AuditEvent, labels map[string]any) template.HTML {
	ev := make([]template.HTML, 0, len(events))
	for _, e := range events {
		line := e.Time + " · " + e.Action + " · " + e.Outcome
		ev = append(ev, afGroup("2", "center", "", "text-sm text-muted-foreground", nil, afIcon("activity", "sm"), escText(line)))
	}
	if len(events) == 0 {
		ev = append(ev, empty("activity", labStr(labels, "auditEmpty")))
	}
	return portalStack(
		sectionTitle("privacy", title, lead),
		flash(info),
		formErr(errMsg),
		section("export", "privacy-export", "download", labStr(labels, "export"), labStr(labels, "exportHint"),
			uiRender("box", map[string]any{
				"Class": "flex",
				"Children": uiRender("button", map[string]any{
					"Href":     "/account/privacy/export",
					"Class":    af.ButtonSkin("outline"),
					"Attrs":    attrs("data-testid", "export"),
					"Children": manyHTML(afIcon("download", "sm"), escText(labStr(labels, "export"))),
				}),
			}),
		),
		section("audit-log", "audit", "activity", labStr(labels, "audit"), "",
			afStack("2", "", "", "", nil, ev...),
		),
		dangerSection("danger", "delete", labStr(labels, "delete"), labStr(labels, "deleteHint"),
			confirm(labStr(labels, "confirm"), labStr(labels, "deleteQ"), true, afForm("/account/privacy/erase", "", attrs("data-testid", "erase-form"),
				afHidden("csrf", csrf),
				textField("erase-pw", "password", "password", "current-password", "", true, labStr(labels, "password")),
				dangerSubmit("erase", labStr(labels, "confirm")),
			)),
		),
	)
}
