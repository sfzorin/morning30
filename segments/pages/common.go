package pages

import (
	"morning30/internal/auth"
	h "morning30/internal/htmlx"
	"morning30/internal/i18n"
)

// langSwitch renders a compact language selector that posts to /auth/lang
// and swaps the entire .app-lang root in place.
func langSwitchView(sess auth.Session, returnTo string, compact bool) h.Node {
	cur := i18n.Lang(sess.Lang)
	if returnTo == "" {
		returnTo = "/"
	}
	return h.Form(
		h.Method("post"),
		h.Action("/auth/lang"),
		h.Data("swap", ".app-lang"),
		h.Data("history", "none"),
		h.DataFlag("noscroll", true),
		h.Style("display:contents"),
		h.Input(h.Type("hidden"), h.Name("next"), h.Value(returnTo)),
		h.Select(
			h.Class("lang-select", classIf(compact, "compact")),
			h.Name("lang"),
			h.Data("autosubmit", ".app-lang"),
			h.Map(i18n.Languages, func(m i18n.Meta) h.Node {
				return h.Option(
					h.Value(string(m.Code)),
					h.Selected(m.Code == cur),
					h.Text(m.Name),
				)
			}),
		),
	)
}

func classIf(cond bool, cls string) string {
	if cond {
		return cls
	}
	return ""
}

// topHeader is the top bar for in-app pages: settings button on the right and a
// left-side title (or brand link when title is empty).
func topHeader(sess auth.Session, title string) h.Node {
	l := i18n.Lang(sess.Lang)
	return h.Header(
		h.Class("top"),
		h.IfElse(title != "",
			h.Span(h.Class("greet"), h.Text(title)),
			h.A(h.Class("brand"), h.Href("/"), h.Data("swap", "push"), h.Text(i18n.T(l, "app.name"))),
		),
		h.Div(
			h.Class("top-right"),
			h.A(
				h.Class("icon-btn"),
				h.Href("/settings"),
				h.Data("swap", "push"),
				h.AriaLabel(i18n.T(l, "nav.settings")),
				icon("settings", false),
			),
		),
	)
}

// minutes renders a seconds count as a rounded minute number (min 1).
func minutes(sec int) int {
	m := (sec + 59) / 60
	if m < 1 {
		m = 1
	}
	return m
}
