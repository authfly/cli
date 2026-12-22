package web

import (
	"html/template"
	"sort"
	"strconv"
	"strings"
	"time"

	af "github.com/authfly/authkit/packages/ui/htmltemplate/authfly"
	"github.com/authfly/cli/server/idp"
)

// SSOApp is one row of the "Apps" cabinet page.
type SSOApp struct {
	ClientID, Name, Scopes, First, Last string
	Sessions                            int // live SSO sessions in which the app is signed in (0 = signed out)
}

// SSOSession is one row of the active-sessions list.
type SSOSession struct {
	SID, Device, IP, Created, LastSeen, Apps string
	Current                                  bool
}

func when(t time.Time) string {
	if t.IsZero() {
		return "—"
	}
	return t.In(time.UTC).Format("2006-01-02 15:04 UTC")
}

func (s *Server) ssoRows(sub, current string) ([]SSOApp, []SSOSession) {
	name := func(id string) string {
		if c := s.IdP.Clients[id]; c != nil && c.Name != "" {
			return c.Name
		}
		return id
	}
	var apps []SSOApp
	live := map[string]int{}
	for _, ss := range s.IdP.Store.SessionsOf(sub) {
		if !s.Svc.Store.HasSession(ss.Account, ss.SID) {
			continue
		}
		for cid := range ss.Clients {
			live[cid]++
		}
	}
	for _, g := range s.IdP.Store.GrantsOf(sub) {
		apps = append(apps, SSOApp{ClientID: g.ClientID, Name: name(g.ClientID), Scopes: strings.Join(g.Scopes, " "), First: when(g.First), Last: when(g.Last), Sessions: live[g.ClientID]})
	}
	var sess []SSOSession
	for _, ss := range s.IdP.Store.SessionsOf(sub) {
		if !s.Svc.Store.HasSession(ss.Account, ss.SID) {
			continue
		}
		var names []string
		for cid := range ss.Clients {
			names = append(names, name(cid))
		}
		sort.Strings(names)
		sess = append(sess, SSOSession{SID: ss.SID, Device: deviceName(ss.UserAgent), IP: ss.IP, Created: when(ss.Created), LastSeen: when(ss.LastSeen),
			Apps: strings.Join(names, ", "), Current: ss.SID == current})
	}
	return apps, sess
}

func deviceName(ua string) string {
	if ua == "" {
		return "Unknown device"
	}
	if len(ua) > 96 {
		return ua[:96] + "…"
	}
	return ua
}

// action is a CSRF-protected one-button form with a muted helper line under it (8px gap). Danger actions sit behind
// a confirm disclosure (question + the real submit).
func action(path, csrf, client, testid, label, hint, variant, hintID string, question ...string) template.HTML {
	form := func(cls string) template.HTML {
		return afForm(path, "", nil,
			afHidden("csrf", csrf), afHidden("client", client),
			uiRender("button", map[string]any{"Type": "submit", "Class": cls, "Attrs": attrs("data-testid", testid), "Children": label}),
		)
	}
	var ctl template.HTML
	if variant == "danger" && len(question) > 0 {
		ctl = confirm(label, question[0], true, form(dangerSkin()))
	} else {
		ctl = form(af.ButtonSkin("outline"))
	}
	return afStack("2", "end", "", "max-w-sm", nil,
		ctl,
		uiRender("text", map[string]any{"Class": af.TextHint + " text-right", "Attrs": attrs("data-testid", hintID), "Children": hint}),
	)
}

func muted(s string) template.HTML {
	return uiRender("text", map[string]any{"Class": af.TextMuted, "Children": s})
}

func row(left, right template.HTML, testid string) template.HTML {
	return uiRender("box", map[string]any{
		"Class": "flex w-full flex-wrap items-center justify-between gap-4",
		"Attrs": attrs("data-testid", testid),
		"Children": manyHTML(
			afStack("2", "start", "", "min-w-0", nil, left),
			right,
		),
	})
}

// PortalSSO renders Apps / Приложения: signed-in apps (revoke one) and sessions (end one, others, everywhere).
func PortalSSO(title, lead, csrf, info string, labels map[string]any, apps []SSOApp, sessions []SSOSession) template.HTML {
	appRows := make([]template.HTML, 0, len(apps))
	for _, a := range apps {
		status, tone := labStr(labels, "signedOut"), "bg-muted text-muted-foreground"
		if a.Sessions == 1 {
			status, tone = labStr(labels, "signedIn"), "bg-primary text-primary-foreground"
		} else if a.Sessions > 1 {
			status, tone = strings.ReplaceAll(labStr(labels, "signedInN"), "{n}", strconv.Itoa(a.Sessions)), "bg-primary text-primary-foreground"
		}
		state := map[bool]string{true: "signed-in", false: "signed-out"}[a.Sessions > 0]
		actions := []template.HTML{}
		if a.Sessions > 0 {
			actions = append(actions, action("/account/apps/client/sign-out", csrf, a.ClientID, "sign-out-"+a.ClientID, labStr(labels, "signOut"), labStr(labels, "signOutHint"), "outline", "sign-out-hint"))
		}
		actions = append(actions, action("/account/apps/client/revoke", csrf, a.ClientID, "revoke-"+a.ClientID, labStr(labels, "revoke"), labStr(labels, "revokeHint"), "danger", "revoke-hint", labStr(labels, "revokeQ")))
		appRows = append(appRows, row(manyHTML(
			uiRender("box", map[string]any{
				"Class": "flex flex-wrap items-center gap-2",
				"Children": manyHTML(
					uiRender("text", map[string]any{"Class": "font-semibold", "Children": a.Name}),
					uiRender("text", map[string]any{"Tag": "span", "Class": "inline-flex items-center h-6 rounded-full px-2 text-xs font-medium " + tone, "Attrs": attrs("data-testid", "status-"+a.ClientID, "data-state", state), "Children": status}),
				),
			}),
			muted(labStr(labels, "scopes")+": "+a.Scopes),
			uiRender("text", map[string]any{"Class": af.TextHint, "Children": labStr(labels, "first") + " " + a.First + " · " + labStr(labels, "last") + " " + a.Last}),
		), uiRender("box", map[string]any{"Class": "flex flex-wrap items-start justify-end gap-4", "Children": manyHTML(actions...)}), "app-"+a.ClientID))
	}
	if len(apps) == 0 {
		appRows = append(appRows, empty("layout-grid", labStr(labels, "empty")))
	}
	sessRows := make([]template.HTML, 0, len(sessions))
	for _, ss := range sessions {
		head := ss.Device
		if ss.Current {
			head = labStr(labels, "current") + " · " + head
		}
		meta := labStr(labels, "ip") + " " + ss.IP + " · " + labStr(labels, "created") + " " + ss.Created + " · " + labStr(labels, "lastSeen") + " " + ss.LastSeen
		left := manyHTML(
			uiRender("text", map[string]any{"Class": "font-semibold truncate", "Children": head}),
			uiRender("text", map[string]any{"Class": af.TextHint, "Children": meta}),
		)
		if ss.Apps != "" {
			left = manyHTML(left, muted(labStr(labels, "appsIn")+": "+ss.Apps))
		}
		tid := "session"
		if ss.Current {
			tid = "session-current"
		}
		sessRows = append(sessRows, row(left, afForm("/account/sessions/revoke", "", nil,
			afHidden("csrf", csrf), afHidden("sid", ss.SID),
			outlineSubmit("end-session", labStr(labels, "end")),
		), tid))
	}
	if len(sessions) == 0 {
		sessRows = append(sessRows, empty("monitor", labStr(labels, "noSessions")))
	}
	return portalStack(
		sectionTitle("apps", title, lead),
		flash(info),
		section("sso-apps", "apps-signed-in", "layout-grid", labStr(labels, "appsTitle"), "",
			afStack("4", "start", "", "w-full", nil, appRows...),
		),
		section("sso-sessions", "apps-sessions", "monitor-smartphone", labStr(labels, "sessionsTitle"), "",
			afStack("4", "start", "", "w-full", nil, sessRows...),
			uiRender("box", map[string]any{
				"Class": "flex flex-wrap items-start gap-4",
				"Children": manyHTML(
					confirm(labStr(labels, "others"), labStr(labels, "othersQ"), false, afForm("/account/sessions/others", "", nil, afHidden("csrf", csrf), outlineSubmit("sign-out-others", labStr(labels, "others")))),
					confirm(labStr(labels, "everywhere"), labStr(labels, "everywhereQ"), true, afForm("/account/sessions/everywhere", "", nil, afHidden("csrf", csrf), dangerSubmit("sign-out-everywhere", labStr(labels, "everywhere")))),
				),
			}),
		),
	)
}

var _ = idp.PathLogin
