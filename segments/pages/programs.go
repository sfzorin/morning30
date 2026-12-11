package pages

import (
	"net/http"
	"net/url"
	"slices"
	"strconv"

	"morning30/internal/app"
	"morning30/internal/auth"
	"morning30/internal/catalog"
	"morning30/internal/content"
	h "morning30/internal/htmlx"
	"morning30/internal/i18n"
)

type progState struct {
	Cat        string
	CatSet     bool
	NoJumps    bool
	NoEquip    bool
	Preview    string
	Day        int
	From       string
	Rename     bool
	ConfirmID  int64
	ConfirmKey string
}

func parseProgState(r *http.Request, userID int64) progState {
	q := r.URL.Query()
	cat := content.CatStart
	if src, ok := content.ReadyByKey(app.CurrentSource(userID)); ok {
		cat = src.Category
	}
	if q.Get("from") == content.CatKids {
		cat = content.CatKids
	}
	if q.Has("cat") {
		cat = q.Get("cat")
	}
	st := progState{
		Cat:        cat,
		CatSet:     true,
		NoJumps:    q.Get("nojumps") == "1",
		NoEquip:    q.Get("noequip") == "1",
		From:       q.Get("from"),
		Rename:     q.Get("rename") == "1",
		ConfirmKey: q.Get("confirm_key"),
	}
	if cid, err := strconv.ParseInt(q.Get("confirm_id"), 10, 64); err == nil && cid > 0 {
		st.ConfirmID = cid
	}
	if key := q.Get("course"); key != "" {
		if course, ok := content.ReadyByKey(key); ok {
			if !q.Has("cat") {
				st.Cat = course.Category
			}
			st.Preview = course.Key
		}
	}
	if d, err := strconv.Atoi(q.Get("day")); err == nil && d >= 1 && d <= content.TotalDays {
		st.Day = d
	}
	return st
}

func programsURL(st progState) string {
	v := url.Values{}
	if st.CatSet {
		v.Set("cat", st.Cat)
	}
	if st.NoJumps {
		v.Set("nojumps", "1")
	}
	if st.NoEquip {
		v.Set("noequip", "1")
	}
	if st.Preview != "" {
		v.Set("course", st.Preview)
	}
	if st.Day > 0 {
		v.Set("day", strconv.Itoa(st.Day))
	}
	if st.From != "" {
		v.Set("from", st.From)
	}
	if st.Rename {
		v.Set("rename", "1")
	}
	if st.ConfirmID > 0 {
		v.Set("confirm_id", strconv.FormatInt(st.ConfirmID, 10))
	}
	if st.ConfirmKey != "" {
		v.Set("confirm_key", st.ConfirmKey)
	}
	qs := v.Encode()
	if qs == "" {
		return "/programs"
	}
	return "/programs?" + qs
}

func (st progState) baseFilter() progState {
	return progState{
		Cat:     st.Cat,
		CatSet:  true,
		NoJumps: st.NoJumps,
		NoEquip: st.NoEquip,
	}
}

func (s *server) handleProgramsGet(w http.ResponseWriter, r *http.Request, sess auth.Session) {
	l := i18n.Lang(sess.Lang)
	st := parseProgState(r, sess.UserID)

	var inner h.Node
	if st.Preview != "" {
		inner = programsPreviewView(sess, l, st)
	} else {
		inner = programsCatalogView(sess, l, st)
	}

	body := h.Main(
		h.Class("screen"),
		h.Section(
			h.Class("library programs"),
			inner,
		),
	)
	s.renderDoc(w, sess, i18n.T(l, "programs.title"), body)
}

func programsCatalogView(sess auth.Session, l i18n.Lang, st progState) h.Node {
	selected := app.SelectedPrograms(sess.UserID)
	starred := map[string]app.SelectedView{}
	for _, sp := range selected {
		if sp.Source != "" {
			starred[sp.Source] = sp
		}
	}
	ready := content.Catalog()
	baseURL := programsURL(st.baseFilter())

	var selectedSection h.Node
	if len(selected) > 0 {
		rows := make([]h.Node, 0, len(selected)+1)
		rows = append(rows, h.Class("sel-list"))
		for _, sp := range selected {
			if st.ConfirmID == sp.ID {
				rows = append(rows, h.Div(
					h.Class("sel-row confirm"),
					h.Span(h.Text(i18n.Tf(l, "programs.remove_confirm", sp.Name))),
					h.Div(
						h.Class("confirm-actions"),
						h.Form(
							h.Method("post"),
							h.Action("/programs/unselect"),
							h.Data("swap", "replace"),
							h.DataFlag("noscroll", true),
							h.Style("display:contents"),
							h.Input(h.Type("hidden"), h.Name("id"), h.Value(strconv.FormatInt(sp.ID, 10))),
							h.Input(h.Type("hidden"), h.Name("discard"), h.Value("1")),
							h.Input(h.Type("hidden"), h.Name("next"), h.Value(baseURL)),
							h.Button(h.Class("btn danger small"), h.Type("submit"), h.Text(i18n.T(l, "programs.remove"))),
						),
						h.A(h.Class("btn small"), h.Href(baseURL), h.Data("swap", "replace"), h.DataFlag("noscroll", true), h.Text(i18n.T(l, "settings.cancel"))),
					),
				))
			} else if sp.Current && st.Rename {
				rows = append(rows, h.Form(
					h.Class("sel-row on"),
					h.Method("post"),
					h.Action("/programs/rename"),
					h.Data("swap", "replace"),
					h.DataFlag("noscroll", true),
					h.Input(h.Type("hidden"), h.Name("next"), h.Value(baseURL)),
					h.Input(
						h.Class("text-input"),
						h.Type("text"),
						h.Name("name"),
						h.AttrInt("maxlength", app.ProgramNameMax),
						h.Value(sp.Name),
						h.AriaLabel(i18n.T(l, "programs.rename")),
						h.Autofocus(true),
						h.Data("autosubmit", ".app-lang"),
					),
				))
			} else {
				renameState := st.baseFilter()
				renameState.Rename = true
				confirmState := st.baseFilter()
				confirmState.ConfirmID = sp.ID

				var unstarNode h.Node
				if sp.Edited {
					unstarNode = h.A(
						h.Class("star on"),
						h.Href(programsURL(confirmState)),
						h.Data("swap", "replace"),
						h.DataFlag("noscroll", true),
						h.AriaLabel(i18n.T(l, "programs.unstar")),
						icon("star", true),
					)
				} else {
					unstarNode = h.Form(
						h.Method("post"),
						h.Action("/programs/unselect"),
						h.Data("swap", "replace"),
						h.DataFlag("noscroll", true),
						h.Style("display:contents"),
						h.Input(h.Type("hidden"), h.Name("id"), h.Value(strconv.FormatInt(sp.ID, 10))),
						h.Input(h.Type("hidden"), h.Name("next"), h.Value(baseURL)),
						h.Button(h.Class("star on"), h.Type("submit"), h.AriaLabel(i18n.T(l, "programs.unstar")), icon("star", true)),
					)
				}

				rows = append(rows, h.Div(
					h.Class(selRowClass(sp.Current)),
					h.Form(
						h.Method("post"),
						h.Action("/programs/select"),
						h.Data("swap", "replace"),
						h.DataFlag("noscroll", true),
						h.Style("display:contents"),
						h.Input(h.Type("hidden"), h.Name("id"), h.Value(strconv.FormatInt(sp.ID, 10))),
						h.Input(h.Type("hidden"), h.Name("next"), h.Value(baseURL)),
						h.Button(h.Class("sel-main"), h.Type("submit"), h.Span(h.Class("sel-name"), h.Text(sp.Name))),
					),
					h.If(sp.Current, h.A(
						h.Class("icon-mini"),
						h.Href(programsURL(renameState)),
						h.Data("swap", "replace"),
						h.DataFlag("noscroll", true),
						h.AriaLabel(i18n.T(l, "programs.rename")),
						icon("edit", false),
					)),
					h.Span(h.Class("sel-day"), h.Text(i18n.Tf(l, "fmt.on_day", sp.Day))),
					unstarNode,
				))
			}
		}
		selectedSection = h.Frag(
			h.H2(h.Class("lib-grp"), h.Text(i18n.T(l, "programs.selected"))),
			h.Div(rows...),
		)
	}

	allCat := st.baseFilter()
	allCat.Cat = ""
	chips := []h.Node{
		h.Class("chips"),
		h.A(h.Href(programsURL(allCat)), h.Data("swap", "replace"), h.DataFlag("noscroll", true), h.Class(chipClass(st.Cat == "")), h.Text(i18n.T(l, "programs.all"))),
	}
	for _, c := range content.Categories() {
		if slices.ContainsFunc(ready, func(rp content.ReadyProgram) bool { return rp.InCategory(c) }) {
			cs := st.baseFilter()
			cs.Cat = c
			chips = append(chips, h.A(
				h.Href(programsURL(cs)),
				h.Data("swap", "replace"),
				h.DataFlag("noscroll", true),
				h.Class(chipClass(st.Cat == c)),
				h.Text(i18n.T(l, "cat."+c)),
			))
		}
	}

	njState := st.baseFilter()
	njState.NoJumps = !st.NoJumps
	neState := st.baseFilter()
	neState.NoEquip = !st.NoEquip

	progRows := []h.Node{h.Class("prog-list")}
	for _, rp := range ready {
		r := rp.Build()
		tags := content.ProgramTags(r)
		first, peak := content.MinutesSpan(r)
		show := rp.InCategory(st.Cat) && !(st.NoJumps && tags.Jumps) && !(st.NoEquip && tags.Equipment)
		if !show {
			continue
		}
		mine, isStarred := starred[rp.Key]
		if st.ConfirmKey == rp.Key && isStarred {
			progRows = append(progRows, h.Div(
				h.Class("sel-row confirm"),
				h.Span(h.Text(i18n.Tf(l, "programs.remove_confirm", mine.Name))),
				h.Div(
					h.Class("confirm-actions"),
					h.Form(
						h.Method("post"),
						h.Action("/programs/unselect"),
						h.Data("swap", "replace"),
						h.DataFlag("noscroll", true),
						h.Style("display:contents"),
						h.Input(h.Type("hidden"), h.Name("id"), h.Value(strconv.FormatInt(mine.ID, 10))),
						h.Input(h.Type("hidden"), h.Name("discard"), h.Value("1")),
						h.Input(h.Type("hidden"), h.Name("next"), h.Value(baseURL)),
						h.Button(h.Class("btn danger small"), h.Type("submit"), h.Text(i18n.T(l, "programs.remove"))),
					),
					h.A(h.Class("btn small"), h.Href(baseURL), h.Data("swap", "replace"), h.DataFlag("noscroll", true), h.Text(i18n.T(l, "settings.cancel"))),
				),
			))
			continue
		}

		previewState := st.baseFilter()
		previewState.Preview = rp.Key

		var starAction h.Node
		if isStarred && mine.Edited {
			ck := st.baseFilter()
			ck.ConfirmKey = rp.Key
			starAction = h.A(
				h.Class(starClass(true)),
				h.Href(programsURL(ck)),
				h.Data("swap", "replace"),
				h.DataFlag("noscroll", true),
				h.AriaLabel(starLabel(l, true)),
				icon("star", true),
			)
		} else if isStarred {
			starAction = h.Form(
				h.Method("post"),
				h.Action("/programs/unselect"),
				h.Data("swap", "replace"),
				h.DataFlag("noscroll", true),
				h.Style("display:contents"),
				h.Input(h.Type("hidden"), h.Name("id"), h.Value(strconv.FormatInt(mine.ID, 10))),
				h.Input(h.Type("hidden"), h.Name("next"), h.Value(baseURL)),
				h.Button(h.Class(starClass(true)), h.Type("submit"), h.AriaLabel(starLabel(l, true)), icon("star", true)),
			)
		} else {
			starAction = h.Form(
				h.Method("post"),
				h.Action("/programs/star"),
				h.Data("swap", "replace"),
				h.DataFlag("noscroll", true),
				h.Style("display:contents"),
				h.Input(h.Type("hidden"), h.Name("key"), h.Value(rp.Key)),
				h.Input(h.Type("hidden"), h.Name("next"), h.Value(baseURL)),
				h.Button(h.Class(starClass(false)), h.Type("submit"), h.AriaLabel(starLabel(l, false)), icon("star", false)),
			)
		}

		progRows = append(progRows, h.Div(
			h.Class("prog-row"),
			h.A(
				h.Class("prog-main"),
				h.Href(programsURL(previewState)),
				h.Data("swap", "replace"),
				h.Span(
					h.Class("prog-top"),
					h.B(h.Text(rp.TitleIn(sess.Lang))),
					h.Span(h.Class("m"), h.Text(i18n.Tf(l, "fmt.min_range", first, peak))),
				),
				h.Span(h.Class("prog-about"), h.Text(rp.AboutIn(sess.Lang))),
				h.If(tags.Jumps || tags.Equipment, h.Span(
					h.Class("prog-tags"),
					h.If(tags.Jumps, h.Span(h.Class("tag"), h.Text(i18n.T(l, "tag.jumps")))),
					h.If(tags.Equipment, h.Span(h.Class("tag"), h.Text(i18n.T(l, "tag.equipment")))),
				)),
			),
			starAction,
		))
	}

	return h.Frag(
		h.Div(
			h.Class("lib-head"),
			h.A(h.Class("lib-back"), h.Href("/"), h.Data("swap", "push"), h.Data("back-paths", "/ /program /coach"), h.AriaLabel(i18n.T(l, "workout.prev")), icon("back", false)),
			h.H1(h.Text(i18n.T(l, "programs.title"))),
		),
		selectedSection,
		h.Div(chips...),
		h.Div(
			h.Class("toggles"),
			h.A(
				h.Href(programsURL(njState)),
				h.Data("swap", "replace"),
				h.DataFlag("noscroll", true),
				h.Class(toggleClass(st.NoJumps)),
				h.Attr("aria-pressed", strconv.FormatBool(st.NoJumps)),
				h.Span(h.Class("sw")),
				h.Text(i18n.T(l, "filter.nojumps")),
			),
			h.A(
				h.Href(programsURL(neState)),
				h.Data("swap", "replace"),
				h.DataFlag("noscroll", true),
				h.Class(toggleClass(st.NoEquip)),
				h.Attr("aria-pressed", strconv.FormatBool(st.NoEquip)),
				h.Span(h.Class("sw")),
				h.Text(i18n.T(l, "filter.noequipment")),
			),
		),
		h.Div(progRows...),
	)
}

func programsPreviewView(sess auth.Session, l i18n.Lang, st progState) h.Node {
	rp, _ := content.ReadyByKey(st.Preview)
	preview := app.PreviewCourse(sess.UserID, rp)
	tags := content.ProgramTags(preview.Program)
	first := (preview.Workout(1).EstSec + 59) / 60
	peak := (preview.Workout(content.TotalDays-1).EstSec + 59) / 60
	cat := app.UserCatalog(sess.UserID)

	chosenDay := preview.Day
	if st.Day >= 1 && st.Day <= content.TotalDays {
		chosenDay = st.Day
	}

	var backNode h.Node
	if st.From == "home" {
		backNode = h.A(h.Class("lib-back"), h.Data("back-paths", "/"), h.Href("/"), h.Data("swap", "push"), h.AriaLabel(i18n.T(l, "nav.home")), icon("back", false))
	} else {
		backNode = nestedBackLink(i18n.T(l, "programs.title"), programsURL(st.baseFilter()))
	}

	var starNode h.Node
	if !preview.Saved {
		starNode = h.Form(
			h.Method("post"),
			h.Action("/programs/star"),
			h.Data("swap", "replace"),
			h.DataFlag("noscroll", true),
			h.Style("display:contents"),
			h.Input(h.Type("hidden"), h.Name("key"), h.Value(rp.Key)),
			h.Input(h.Type("hidden"), h.Name("next"), h.Value(programsURL(st))),
			h.Button(h.Class("btn star-btn"), h.Type("submit"), icon("star", false), h.Text(" "+i18n.T(l, "programs.star"))),
		)
	} else {
		starNode = h.Span(h.Class("pill on"), icon("star", true), h.Text(" "+i18n.T(l, "programs.in_selected")))
	}

	dayOpts := make([]h.Node, 0, content.TotalDays)
	for d := 1; d <= content.TotalDays; d++ {
		label := i18n.Tf(l, "fmt.day", d)
		if content.IsRecoveryDay(d) {
			label += " · " + i18n.T(l, "landing.light")
		}
		dayOpts = append(dayOpts, h.Option(
			h.Value(strconv.Itoa(d)),
			h.Selected(d == chosenDay),
			h.Text(label),
		))
	}

	jumpsLabel := i18n.T(l, "tag.nojumps")
	if tags.Jumps {
		jumpsLabel = i18n.T(l, "tag.jumps")
	}
	equipLabel := i18n.T(l, "tag.noequipment")
	if tags.Equipment {
		equipLabel = i18n.T(l, "tag.equipment")
	}

	return h.Frag(
		h.Div(
			h.Class("lib-head"),
			backNode,
			h.H1(h.Text(rp.TitleIn(sess.Lang))),
		),
		h.P(h.Class("lib-desc"), h.Text(rp.AboutIn(sess.Lang))),
		h.P(
			h.Class("facts"),
			h.Text(i18n.Tf(l, "fmt.min_range", first, peak)+" "+i18n.T(l, "landing.a_day")),
			h.Span(h.Class("dot"), h.Text(" · ")),
			h.Text(jumpsLabel),
			h.Span(h.Class("dot"), h.Text(" · ")),
			h.Text(equipLabel),
		),
		h.Div(
			h.Class("preview-actions"),
			h.Form(
				h.Method("post"),
				h.Action("/programs/select"),
				h.Data("swap", "push"),
				h.Style("display:contents"),
				h.Input(h.Type("hidden"), h.Name("key"), h.Value(rp.Key)),
				h.Input(h.Type("hidden"), h.Name("next"), h.Value("/")),
				h.Button(h.Class("btn primary"), h.Type("submit"), h.Text(i18n.T(l, "programs.start"))),
			),
			starNode,
		),
		h.H2(h.Class("lib-grp"), h.Text(i18n.T(l, "landing.plan"))),
		h.Form(
			h.Method("get"),
			h.Action("/programs"),
			h.Data("swap", ".preview-day"),
			h.Data("history", "replace"),
			h.DataFlag("noscroll", true),
			h.Style("display:contents"),
			h.Input(h.Type("hidden"), h.Name("course"), h.Value(rp.Key)),
			h.Input(h.Type("hidden"), h.Name("cat"), h.Value(st.Cat)),
			h.If(st.NoJumps, h.Input(h.Type("hidden"), h.Name("nojumps"), h.Value("1"))),
			h.If(st.NoEquip, h.Input(h.Type("hidden"), h.Name("noequip"), h.Value("1"))),
			h.If(st.From != "", h.Input(h.Type("hidden"), h.Name("from"), h.Value(st.From))),
			h.Select(
				append([]h.Node{
					h.Class("lang-select preview-day-select"),
					h.Name("day"),
					h.AriaLabel(i18n.T(l, "home.day")),
					h.Data("autosubmit", ".preview-day"),
				}, dayOpts...)...,
			),
		),
		courseDayPreviewView(l, preview.Workout(chosenDay), cat),
	)
}

func courseDayPreviewView(l i18n.Lang, w content.Workout, cat catalog.Catalog) h.Node {
	rounds := 0
	for _, it := range w.Items {
		if it.Slot == content.Main {
			rounds = max(rounds, it.Round)
		}
	}
	phases := make([]h.Node, 0, 3)
	for _, phase := range []content.Slot{content.Warmup, content.Main, content.Cooldown} {
		var items []h.Node
		items = append(items, h.Class("preview-exercises"))
		for _, it := range w.Items {
			if it.Slot == phase && (phase != content.Main || it.Round == 1) {
				items = append(items, h.Li(
					h.Class("preview-exercise"),
					h.Span(h.Class("preview-exercise-name"), h.Text(cat.Name(l, it.ExerciseID))),
					h.Span(h.Class("preview-exercise-dose"), h.Text(doseLabel(l, string(it.Unit), it.Value, it.PerSide))),
				))
			}
		}
		heading := i18n.T(l, "workout."+string(phase))
		if phase == content.Main {
			heading += " · " + i18n.Tn(l, "fmt.rounds", rounds)
		}
		phases = append(phases, h.Section(
			h.Class("preview-phase"),
			h.Data("phase", string(phase)),
			h.H3(h.Text(heading)),
			h.Ol(items...),
		))
	}

	return h.Div(
		append([]h.Node{
			h.Class("preview-day"),
			h.Data("day", strconv.Itoa(w.Day)),
			h.P(h.Class("m"), h.Role("status"), h.Text(i18n.Tf(l, "fmt.day", w.Day)+" · ≈ "+i18n.Tf(l, "fmt.min", (w.EstSec+59)/60))),
		}, phases...)...,
	)
}

func selRowClass(current bool) string {
	if current {
		return "sel-row on"
	}
	return "sel-row"
}

func chipClass(on bool) string {
	if on {
		return "chip on"
	}
	return "chip"
}

func toggleClass(on bool) string {
	if on {
		return "toggle on"
	}
	return "toggle"
}

func starClass(on bool) string {
	if on {
		return "star on"
	}
	return "star"
}

func starLabel(l i18n.Lang, on bool) string {
	if on {
		return i18n.T(l, "programs.unstar")
	}
	return i18n.T(l, "programs.star")
}

func (s *server) handleProgramsSelect(w http.ResponseWriter, r *http.Request, sess auth.Session) {
	_ = r.ParseForm()
	if key := r.FormValue("key"); key != "" {
		_ = app.SelectReady(sess.UserID, key, sess.Lang)
	} else if id, err := strconv.ParseInt(r.FormValue("id"), 10, 64); err == nil && id > 0 {
		_ = app.SelectByID(sess.UserID, id)
	}
	nextDest := r.FormValue("next")
	if nextDest == "" {
		nextDest = "/programs"
	}
	redirect(w, r, nextDest)
}

func (s *server) handleProgramsStar(w http.ResponseWriter, r *http.Request, sess auth.Session) {
	_ = r.ParseForm()
	if key := r.FormValue("key"); key != "" {
		_, _ = app.StarReady(sess.UserID, key, sess.Lang)
	}
	nextDest := r.FormValue("next")
	if nextDest == "" {
		nextDest = "/programs"
	}
	redirect(w, r, nextDest)
}

func (s *server) handleProgramsUnselect(w http.ResponseWriter, r *http.Request, sess auth.Session) {
	_ = r.ParseForm()
	id, err := strconv.ParseInt(r.FormValue("id"), 10, 64)
	discard := r.FormValue("discard") == "1"
	if err == nil && id > 0 {
		_ = app.Unselect(sess.UserID, id, discard)
	}
	nextDest := r.FormValue("next")
	if nextDest == "" {
		nextDest = "/programs"
	}
	redirect(w, r, nextDest)
}

func (s *server) handleProgramsRename(w http.ResponseWriter, r *http.Request, sess auth.Session) {
	_ = r.ParseForm()
	_ = app.RenameProgram(sess.UserID, r.FormValue("name"))
	nextDest := r.FormValue("next")
	if nextDest == "" {
		nextDest = "/programs"
	}
	redirect(w, r, nextDest)
}
