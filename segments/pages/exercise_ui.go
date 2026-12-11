package pages

import (
	"net/http"
	"net/url"
	"strconv"

	"morning30/internal/app"
	"morning30/internal/content"
	h "morning30/internal/htmlx"
	"morning30/internal/i18n"
)

var figureLabels = map[string]string{
	"m": "sex.male", "f": "sex.female", "b": "sex.boy", "g": "sex.girl",
}

func figureTile(l i18n.Lang, figure string) h.Node {
	return h.Frag(
		h.Span(
			h.Class("figure-art"),
			h.Img(h.Src("/static/characters/"+figure+"-front.webp"), h.Attr("alt", ""), h.Attr("width", "120"), h.Attr("height", "320")),
		),
		h.Span(h.Class("figure-name"), h.Text(i18n.T(l, figureLabels[figure]))),
		h.Span(h.Class("figure-check"), h.AriaHidden("true")),
	)
}

func figureCardsView(l i18n.Lang, selected string, hrefFor func(string) string) h.Node {
	return h.Div(
		h.Class("figure-grid"),
		h.Role("group"),
		h.AriaLabel(i18n.T(l, "settings.sex")),
		h.Map(app.Figures, func(figure string) h.Node {
			return h.A(
				h.Class("figure-choice"),
				h.Href(hrefFor(figure)),
				h.Data("swap", "replace"),
				h.DataFlag("noscroll", true),
				h.Attr("aria-pressed", strconv.FormatBool(selected == figure)),
				figureTile(l, figure),
			)
		}),
	)
}

// doseLabel formats a dose: "× 12", "45 сек", "5 дыханий", plus per side.
func doseLabel(l i18n.Lang, unit string, value int, perSide bool) string {
	var s string
	switch content.Unit(unit) {
	case content.Seconds:
		s = i18n.Tf(l, "fmt.sec", value)
	case content.Breaths:
		s = i18n.Tn(l, "fmt.breaths", value)
	default:
		s = "× " + strconv.Itoa(value)
	}
	if perSide {
		s += " " + i18n.T(l, "today.per_side")
	}
	return s
}

// whereState is a day selection: "today", "all", or "pick" with a day mask.
type whereState struct {
	Mode string // today | all | pick
	Mask uint32 // bit d-1 set = day d, for "pick"
}

func parseWhereQuery(q url.Values) whereState {
	mode := q.Get("wmode")
	if mode != "all" && mode != "pick" {
		mode = "today"
	}
	var mask uint32
	if raw := q.Get("wmask"); raw != "" {
		if n, err := strconv.ParseUint(raw, 10, 32); err == nil {
			mask = uint32(n)
		}
	}
	return whereState{Mode: mode, Mask: mask}
}

func parseWhereForm(r *http.Request) whereState {
	mode := r.FormValue("wmode")
	if mode != "all" && mode != "pick" {
		mode = "today"
	}
	var mask uint32
	if raw := r.FormValue("wmask"); raw != "" {
		if n, err := strconv.ParseUint(raw, 10, 32); err == nil {
			mask = uint32(n)
		}
	}
	return whereState{Mode: mode, Mask: mask}
}

func (w whereState) encodeQuery(v url.Values) {
	if w.Mode != "" && w.Mode != "today" {
		v.Set("wmode", w.Mode)
	}
	if w.Mask != 0 {
		v.Set("wmask", strconv.FormatUint(uint64(w.Mask), 10))
	}
}

func (w whereState) hiddenInputs() h.Node {
	mode := w.Mode
	if mode == "" {
		mode = "today"
	}
	return h.Frag(
		h.Input(h.Type("hidden"), h.Name("wmode"), h.Value(mode)),
		h.Input(h.Type("hidden"), h.Name("wmask"), h.Value(strconv.FormatUint(uint64(w.Mask), 10))),
	)
}

func (w whereState) days(today int) content.Days {
	switch w.Mode {
	case "today":
		return content.OneDay(today)
	case "pick":
		var list []int
		for d := 1; d <= content.TotalDays; d++ {
			if w.Mask&(1<<uint(d-1)) != 0 {
				list = append(list, d)
			}
		}
		return content.Days{List: list}
	}
	return content.AllDays()
}

func wherePickerView(l i18n.Lang, w whereState, hrefFor func(whereState) string) h.Node {
	mode := w.Mode
	if mode == "" {
		mode = "today"
	}
	opts := []struct{ Mode, Key string }{{"today", "days.today"}, {"all", "days.all"}, {"pick", "days.pick"}}
	segButtons := make([]h.Node, 0, len(opts)+1)
	segButtons = append(segButtons, h.Class("seg3"))
	for _, opt := range opts {
		on := mode == opt.Mode
		segButtons = append(segButtons, h.A(
			h.Href(hrefFor(whereState{Mode: opt.Mode, Mask: w.Mask})),
			h.Data("swap", "replace"),
			h.DataFlag("noscroll", true),
			h.Attr("aria-pressed", strconv.FormatBool(on)),
			h.Class(segClass(on)),
			h.Text(i18n.T(l, opt.Key)),
		))
	}

	var pickGrid h.Node
	if mode == "pick" {
		days := make([]h.Node, 0, content.TotalDays+1)
		days = append(days, h.Class("day-pick"))
		for d := 1; d <= content.TotalDays; d++ {
			bit := uint32(1) << uint(d-1)
			on := w.Mask&bit != 0
			days = append(days, h.A(
				h.Href(hrefFor(whereState{Mode: "pick", Mask: w.Mask ^ bit})),
				h.Data("swap", "replace"),
				h.DataFlag("noscroll", true),
				h.Attr("aria-pressed", strconv.FormatBool(on)),
				h.Class(segClass(on)),
				h.Int(d),
			))
		}
		pickGrid = h.Div(days...)
	}

	return h.Frag(
		h.Div(segButtons...),
		pickGrid,
	)
}

func nestedBackLink(label, href string) h.Node {
	return h.A(
		h.ID("nested-back"),
		h.Class("lib-back"),
		h.Href(href),
		h.Data("swap", "replace"),
		h.AriaLabel(label),
		icon("back", false),
	)
}

func segClass(on bool) string {
	if on {
		return "seg on"
	}
	return "seg"
}

func exerciseCardView(userID int64, lang, id, fig, backHref string, figHref func(string) string) h.Node {
	return exerciseCardWithAddView(userID, lang, id, fig, backHref, "", figHref)
}

func exerciseCardWithAddView(userID int64, lang, id, fig, backHref, addHref string, figHref func(string) string) h.Node {
	l := i18n.Lang(lang)
	cat := app.UserCatalog(userID)
	d, _ := cat.Detail(l, id)
	if fig == "" {
		fig = app.DB.GetSex(userID)
	}

	src := firstFrame(app.ExerciseFrames(cat, id, fig))
	return h.Frag(
		h.Div(
			h.Class("lib-head"),
			nestedBackLink(i18n.T(l, "nav.close"), backHref),
			h.H1(h.Text(cat.Name(l, id))),
		),
		h.If(src != "", h.Img(h.Class("card-img"), h.Src(src), h.Attr("alt", cat.Name(l, id)))),
		figureCardsView(l, fig, figHref),
		h.If(d.Desc != "", h.P(h.Class("lib-desc"), h.Text(d.Desc))),
		h.If(len(d.HowTo) > 0, h.Div(
			h.Class("lib-sec"),
			h.H2(h.Text(i18n.T(l, "library.howto"))),
			h.Ol(h.Map(d.HowTo, func(line string) h.Node { return h.Li(h.Text(line)) })),
		)),
		h.If(len(d.Correct) > 0, h.Div(
			h.Class("lib-sec lib-correct"),
			h.H2(h.Text(i18n.T(l, "library.correct"))),
			h.Ul(h.Map(d.Correct, func(line string) h.Node { return h.Li(h.Text(line)) })),
		)),
		h.If(len(d.Wrong) > 0, h.Div(
			h.Class("lib-sec lib-mistakes"),
			h.H2(h.Text(i18n.T(l, "library.mistakes"))),
			h.Ul(h.Map(d.Wrong, func(line string) h.Node { return h.Li(h.Text(line)) })),
		)),
		h.If(addHref != "", h.A(
			h.Class("btn primary wide"),
			h.Href(addHref),
			h.Data("swap", "replace"),
			icon("plus", false),
			h.Text(" "+i18n.T(l, "library.add_to_program")),
		)),
	)
}
