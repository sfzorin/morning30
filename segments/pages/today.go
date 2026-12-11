package pages

import (
	"errors"
	"net/http"
	"net/url"
	"strconv"

	"morning30/internal/app"
	"morning30/internal/auth"
	"morning30/internal/content"
	h "morning30/internal/htmlx"
	"morning30/internal/i18n"
)

type todayState struct {
	Open    string
	Card    string
	Figure  string
	Replace string
	Remove  string
	Where   whereState
	Err     string
}

func parseTodayState(r *http.Request, defaultFig string) todayState {
	q := r.URL.Query()
	fig := q.Get("fig")
	if fig == "" {
		fig = defaultFig
	}
	return todayState{
		Open:    q.Get("open"),
		Card:    q.Get("card"),
		Figure:  fig,
		Replace: q.Get("replace"),
		Remove:  q.Get("remove"),
		Where:   parseWhereQuery(q),
		Err:     q.Get("err"),
	}
}

func todayURL(st todayState) string {
	v := url.Values{}
	if st.Open != "" {
		v.Set("open", st.Open)
	}
	if st.Card != "" {
		v.Set("card", st.Card)
	}
	if st.Figure != "" && st.Card != "" {
		v.Set("fig", st.Figure)
	}
	if st.Replace != "" {
		v.Set("replace", st.Replace)
	}
	if st.Remove != "" {
		v.Set("remove", st.Remove)
	}
	if st.Err != "" {
		v.Set("err", st.Err)
	}
	st.Where.encodeQuery(v)
	qs := v.Encode()
	if qs == "" {
		return "/today"
	}
	return "/today?" + qs
}

func (s *server) handleTodayGet(w http.ResponseWriter, r *http.Request, sess auth.Session) {
	l := i18n.Lang(sess.Lang)
	defaultFig := app.DB.GetSex(sess.UserID)
	st := parseTodayState(r, defaultFig)

	var inner h.Node
	if st.Card != "" {
		inner = exerciseCardView(sess.UserID, sess.Lang, st.Card, st.Figure,
			todayURL(todayState{Where: st.Where}),
			func(fig string) string {
				next := st
				next.Figure = fig
				return todayURL(next)
			},
		)
	} else if st.Replace != "" {
		inner = todayReplaceView(sess, l, st)
	} else {
		inner = todayListView(sess, l, st)
	}

	title := i18n.Tf(l, "fmt.day", app.CurrentDay(sess.UserID))
	body := h.Main(
		h.Class("screen"),
		h.Section(
			h.Class("library today"),
			inner,
		),
	)
	s.renderDoc(w, sess, title, body)
}

func todayListView(sess auth.Session, l i18n.Lang, st todayState) h.Node {
	plan := app.Day(sess.UserID, sess.Lang, 0)
	cat := app.UserCatalog(sess.UserID)
	fig := app.DB.GetSex(sess.UserID)
	parts := []struct{ Slot, Key string }{
		{"warmup", "workout.warmup"}, {"main", "workout.main"}, {"cooldown", "workout.cooldown"},
	}

	sections := make([]h.Node, 0, len(parts))
	for _, part := range parts {
		var rows []h.Node
		rows = append(rows, h.Class("lib-list"))
		for i, it := range plan.Items {
			if it.Part != part.Slot {
				continue
			}
			key := part.Slot + ":" + strconv.Itoa(i)
			open := st.Open == key
			toggleState := todayState{Where: st.Where}
			if !open {
				toggleState.Open = key
			}

			var thumb h.Node
			if src := firstFrame(app.ExerciseFrames(cat, it.ID, fig)); src != "" {
				thumb = h.Img(h.Class("lib-thumb"), h.Attr("width", "48"), h.Attr("height", "48"), h.Attr("loading", "lazy"), h.Attr("decoding", "async"), h.Src(src), h.Attr("alt", ""))
			} else {
				thumb = h.Span(h.Class("lib-thumb"))
			}

			rows = append(rows, h.A(
				h.Class(itemClass(open)),
				h.Href(todayURL(toggleState)),
				h.Data("swap", "replace"),
				h.DataFlag("noscroll", true),
				h.Attr("aria-expanded", strconv.FormatBool(open)),
				h.Style("text-decoration:none;color:inherit"),
				thumb,
				h.Span(
					h.Class("preview-exercise-text"),
					h.Span(h.Class("lib-item-name preview-exercise-name"), h.Text(it.Name)),
					h.Span(h.Class("lib-item-dose preview-exercise-dose"), h.Text(doseLabel(l, it.Unit, it.Value, it.PerSide))),
				),
			))

			if open {
				cardURL := todayURL(todayState{Card: it.ID, Where: st.Where})
				replaceURL := todayURL(todayState{Replace: it.ID, Where: whereState{Mode: "today"}})
				askRemoveURL := todayURL(todayState{Open: key, Remove: part.Slot + ":" + it.ID, Where: st.Where})

				var removeNode h.Node
				if st.Remove == part.Slot+":"+it.ID {
					removeNode = h.Form(
						h.Class("remove-ask"),
						h.Method("post"),
						h.Action("/today/remove"),
						h.Data("swap", "replace"),
						h.DataFlag("noscroll", true),
						h.Input(h.Type("hidden"), h.Name("id"), h.Value(it.ID)),
						h.Input(h.Type("hidden"), h.Name("part"), h.Value(part.Slot)),
						h.Span(h.Text(i18n.T(l, "today.remove_where"))),
						h.Button(h.Class("danger"), h.Type("submit"), h.Name("scope"), h.Value("today"), h.Text(i18n.T(l, "days.today"))),
						h.Button(h.Class("danger"), h.Type("submit"), h.Name("scope"), h.Value("all"), h.Text(i18n.T(l, "days.all"))),
					)
				} else {
					removeNode = h.A(
						h.Class("danger"),
						h.Href(askRemoveURL),
						h.Data("swap", "replace"),
						h.DataFlag("noscroll", true),
						icon("close", false),
						h.Text(" "+i18n.T(l, "today.remove")),
					)
				}

				rows = append(rows, h.Div(
					h.Class("item-menu"),
					h.A(h.Href(cardURL), h.Data("swap", "replace"), icon("info", false), h.Text(" "+i18n.T(l, "today.card"))),
					h.A(h.Href(replaceURL), h.Data("swap", "replace"), icon("replace", false), h.Text(" "+i18n.T(l, "today.replace"))),
					removeNode,
				))
			}
		}

		heading := i18n.T(l, part.Key)
		if part.Slot == "main" {
			heading += " · " + i18n.Tn(l, "fmt.rounds", plan.MainRounds)
		}
		sections = append(sections, h.Section(
			h.Class("preview-phase"),
			h.Data("phase", part.Slot),
			h.H3(h.Text(heading)),
			h.Div(rows...),
		))
	}

	return h.Frag(
		h.Div(
			h.Class("lib-head"),
			h.A(h.Class("lib-back"), h.Href("/"), h.Data("swap", "push"), h.Data("back-paths", "/ /program"), h.AriaLabel(i18n.T(l, "workout.prev")), icon("back", false)),
			h.H1(h.Text(i18n.Tf(l, "fmt.day", plan.Day)+" · "+plan.Program)),
		),
		h.P(h.Class("lib-intro"), h.Text(i18n.Tn(l, "fmt.exercises", plan.Exercises)+" · ≈ "+i18n.Tf(l, "fmt.min", plan.EstMinutes))),
		h.If(st.Err != "", h.P(h.Class("err"), h.Role("alert"), h.Text(i18n.T(l, st.Err)))),
		h.Frag(sections...),
		h.A(h.Class("add-link"), h.Href("/library"), h.Data("swap", "push"), icon("plus", false), h.Text(" "+i18n.T(l, "today.add"))),
		h.A(h.Class("btn primary big"), h.Href("/start"), h.Text(i18n.T(l, "home.start"))),
	)
}

func itemClass(open bool) string {
	if open {
		return "lib-item preview-exercise open"
	}
	return "lib-item preview-exercise"
}

func todayReplaceView(sess auth.Session, l i18n.Lang, st todayState) h.Node {
	cat := app.UserCatalog(sess.UserID)
	sim, _ := app.SimilarExercises(sess.UserID, sess.Lang, st.Replace)
	fig := app.DB.GetSex(sess.UserID)
	groups := []struct {
		Key  string
		List []app.ExerciseInfo
	}{{"replace.easier", sim.Easier}, {"replace.same", sim.Same}, {"replace.harder", sim.Harder}}

	backURL := todayURL(todayState{Where: st.Where})
	whereURL := func(w whereState) string {
		next := st
		next.Where = w
		next.Err = ""
		return todayURL(next)
	}

	var groupNodes []h.Node
	for _, g := range groups {
		if len(g.List) == 0 {
			continue
		}
		items := make([]h.Node, 0, len(g.List)+1)
		items = append(items, h.Class("lib-list"))
		for _, e := range g.List {
			var thumb h.Node
			if src := firstFrame(app.ExerciseFrames(cat, e.ID, fig)); src != "" {
				thumb = h.Img(h.Class("lib-thumb"), h.Attr("width", "44"), h.Attr("height", "44"), h.Attr("loading", "lazy"), h.Attr("decoding", "async"), h.Src(src), h.Attr("alt", ""))
			} else {
				thumb = h.Span(h.Class("lib-thumb"))
			}
			items = append(items, h.Div(
				h.Class("lib-item"),
				thumb,
				h.Span(h.Class("lib-item-name"), h.Text(e.Name)),
				h.Form(
					h.Method("post"),
					h.Action("/today/replace"),
					h.Data("swap", "replace"),
					h.Style("display:contents"),
					h.Input(h.Type("hidden"), h.Name("old"), h.Value(st.Replace)),
					h.Input(h.Type("hidden"), h.Name("new"), h.Value(e.ID)),
					st.Where.hiddenInputs(),
					h.Button(h.Class("btn small"), h.Type("submit"), h.Text(i18n.T(l, "replace.pick"))),
				),
			))
		}
		groupNodes = append(groupNodes,
			h.H2(h.Class("lib-grp"), h.Text(i18n.T(l, g.Key))),
			h.Div(items...),
		)
	}

	return h.Frag(
		h.Div(
			h.Class("lib-head"),
			nestedBackLink(i18n.T(l, "nav.close"), backURL),
			h.H1(h.Text(i18n.T(l, "today.replace")+": "+cat.Name(l, st.Replace))),
		),
		h.H2(h.Class("lib-grp"), h.Text(i18n.T(l, "replace.where"))),
		wherePickerView(l, st.Where, whereURL),
		h.If(st.Err != "", h.P(h.Class("err"), h.Role("alert"), h.Text(i18n.T(l, st.Err)))),
		h.Frag(groupNodes...),
	)
}

func (s *server) handleTodayRemove(w http.ResponseWriter, r *http.Request, sess auth.Session) {
	_ = r.ParseForm()
	id := r.FormValue("id")
	part := r.FormValue("part")
	scope := r.FormValue("scope")
	days := content.OneDay(app.CurrentDay(sess.UserID))
	if scope == "all" {
		days = content.AllDays()
	}
	if _, err := app.RemoveFromCurrent(sess.UserID, id, content.Slot(part), days); err != nil {
		key := "today.edit_failed"
		if errors.Is(err, content.ErrEmptyPhase) {
			key = "today.part_empty"
		}
		redirect(w, r, todayURL(todayState{Err: key, Where: whereState{Mode: "today"}}))
		return
	}
	redirect(w, r, "/today")
}

func (s *server) handleTodayReplace(w http.ResponseWriter, r *http.Request, sess auth.Session) {
	_ = r.ParseForm()
	oldID := r.FormValue("old")
	newID := r.FormValue("new")
	ws := parseWhereForm(r)
	today := app.CurrentDay(sess.UserID)
	if _, err := app.ReplaceInCurrent(sess.UserID, oldID, newID, ws.days(today)); err != nil {
		redirect(w, r, todayURL(todayState{Replace: oldID, Where: ws, Err: "today.edit_failed"}))
		return
	}
	redirect(w, r, "/today")
}
