package web

import (
	"html/template"

	af "github.com/authfly/authkit/packages/ui/htmltemplate/authfly"
)

// Cabinet building blocks (UI8Kit 3 primitives + the Authfly layer): a full-width section card, a danger card, a
// "are you sure" disclosure in front of destructive submits (no JS: native details/summary), an empty state, the
// dashboard tile.

func dangerSkin() string { return outlineDangerSkin() }

func outlineDangerSkin() string {
	return af.ButtonSkin("outline", "text-destructive inset-ring-destructive hover:bg-destructive/10 hover:text-destructive")
}

// section is a full-width card: h2 title, an optional hint and the body.
func section(testid, id, icon, title, hint string, body ...template.HTML) template.HTML {
	head := []template.HTML{afGroup("2", "center", "", "", nil, afIcon(icon, "md"), afTitle(2, id, "", title))}
	if hint != "" {
		head = append(head, uiRender("text", map[string]any{"Class": af.TextMuted, "Children": hint}))
	}
	return afCard("", attrs("data-testid", testid, "aria-labelledby", id),
		afStack("2", "", "", "", nil, head...),
		manyHTML(body...),
	)
}

// dangerSection is the red-ringed "danger zone" card.
func dangerSection(testid, id, title, hint string, body ...template.HTML) template.HTML {
	return afCard("inset-ring-destructive", attrs("data-testid", testid, "aria-labelledby", id),
		afStack("2", "", "", "", nil,
			afGroup("2", "center", "", "text-destructive", nil, afIcon("shield-alert", "md"), afTitle(2, id, "", title)),
			uiRender("text", map[string]any{"Class": af.TextMuted, "Children": hint}),
		),
		manyHTML(body...),
	)
}

// confirm hides a destructive submit behind a summary button: the first click opens the question, the second does it.
func confirm(summary, question string, danger bool, form template.HTML) template.HTML {
	cls := af.ButtonSkin("outline", "list-none cursor-pointer")
	if danger {
		cls = outlineDangerSkin() + " list-none cursor-pointer"
	}
	return uiRender("disclosure", map[string]any{
		"Class": "w-fit",
		"Children": manyHTML(
			uiRender("summary", map[string]any{"Class": cls, "Children": summary}),
			afStack("2", "start", "", "mt-4 max-w-sm rounded bg-muted p-4", attrs("role", "group"),
				uiRender("text", map[string]any{"Class": "text-sm text-foreground", "Children": question}),
				form,
			),
		),
	})
}

func dangerSubmit(testid, label string) template.HTML {
	return uiRender("button", map[string]any{"Type": "submit", "Class": dangerSkin(), "Attrs": attrs("data-testid", testid), "Children": label})
}

// empty is the empty-state line: a muted icon and a sentence.
func empty(icon, msg string) template.HTML {
	return afGroup("2", "center", "", "rounded bg-muted p-4 text-sm text-muted-foreground", attrs("data-testid", "empty"), afIcon(icon, "sm"), escText(msg))
}

// tile is a dashboard card linking to a cabinet section.
func tile(href, icon, title, lead string) template.HTML {
	return uiRender("link", map[string]any{
		"Href":  href,
		"Class": "flex items-start gap-4 rounded border border-border bg-card p-6 hover:bg-accent",
		"Attrs": attrs("data-testid", "tile"),
		"Children": manyHTML(
			afIconBadge(icon, ""),
			afStack("2", "start", "", "min-w-0", nil,
				uiRender("text", map[string]any{"Tag": "span", "Class": "font-semibold text-foreground", "Children": title}),
				uiRender("text", map[string]any{"Tag": "span", "Class": af.TextMuted, "Children": lead}),
			),
		),
	})
}

func grid(children ...template.HTML) template.HTML {
	return uiRender("box", map[string]any{"Class": "grid w-full gap-4 sm:grid-cols-2", "Children": manyHTML(children...)})
}
