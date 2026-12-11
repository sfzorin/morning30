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

type libState struct {
	Query   string
	Group   string
	NoJumps bool
	Card    string
	Figure  string
	Add     string
	Part    string
	Where   whereState
	Value   int
	Err     string
	Done    string
}

func (s libState) list() libState {
	return libState{Query: s.Query, Group: s.Group, NoJumps: s.NoJumps}
}

func parseLibState(r *http.Request, userID int64) libState {
	q := r.URL.Query()
	st := libState{
		Query:   q.Get("q"),
		Group:   q.Get("group"),
		NoJumps: q.Get("nojumps") == "1",
		Card:    q.Get("card"),
		Figure:  q.Get("fig"),
		Add:     q.Get("add"),
		Part:    q.Get("part"),
		Where:   parseWhereQuery(q),
		Err:     q.Get("err"),
		Done:    q.Get("done"),
	}
	if st.Figure == "" {
		st.Figure = app.DB.GetSex(userID)
	}
	if st.Add != "" {
		defPart := string(content.Main)
		defVal := 10
		if def, ok := app.UserCatalog(userID).Def(st.Add); ok {
			if def.Slot != "" {
				defPart = string(def.Slot)
			}
			defVal = content.DefaultValue(def.Unit)
		}
		if st.Part == "" {
			st.Part = defPart
		}
		if v, err := strconv.Atoi(q.Get("val")); err == nil && v >= 1 {
			st.Value = v
		} else {
			st.Value = defVal
		}
	}
	return st
}

func startLibAdd(userID int64, s libState, id string) libState {
	next := s.list()
	next.Card = s.Card
	next.Add = id
	next.Part = string(content.Main)
	next.Where = whereState{Mode: "today"}
	next.Value = 10
	if def, ok := app.UserCatalog(userID).Def(id); ok {
		if def.Slot != "" {
			next.Part = string(def.Slot)
		}
		next.Value = content.DefaultValue(def.Unit)
	}
	return next
}

func libraryURL(st libState) string {
	v := url.Values{}
	if st.Query != "" {
		v.Set("q", st.Query)
	}
	if st.Group != "" {
		v.Set("group", st.Group)
	}
	if st.NoJumps {
		v.Set("nojumps", "1")
	}
	if st.Card != "" {
		v.Set("card", st.Card)
	}
	if st.Figure != "" && st.Card != "" && st.Add == "" {
		v.Set("fig", st.Figure)
	}
	if st.Add != "" {
		v.Set("add", st.Add)
		if st.Part != "" {
			v.Set("part", st.Part)
		}
		if st.Value > 0 {
			v.Set("val", strconv.Itoa(st.Value))
		}
		st.Where.encodeQuery(v)
	}
	if st.Err != "" {
		v.Set("err", st.Err)
	}
	if st.Done != "" {
		v.Set("done", st.Done)
	}
	qs := v.Encode()
	if qs == "" {
		return "/library"
	}
	return "/library?" + qs
}

func (s *server) handleLibraryGet(w http.ResponseWriter, r *http.Request, sess auth.Session) {
	l := i18n.Lang(sess.Lang)
	st := parseLibState(r, sess.UserID)

	var inner h.Node
	if st.Add != "" {
		inner = libraryAddSheetView(sess, l, st)
	} else if st.Card != "" {
		backURL := libraryURL(st.list())
		addURL := libraryURL(startLibAdd(sess.UserID, st, st.Card))
		inner = exerciseCardWithAddView(sess.UserID, sess.Lang, st.Card, st.Figure, backURL, addURL, func(fig string) string {
			next := st
			next.Figure = fig
			return libraryURL(next)
		})
	} else {
		inner = libraryListView(sess, l, st)
	}

	body := h.Main(
		h.Class("screen"),
		h.Section(
			h.Class("library"),
			inner,
		),
	)
	s.renderDoc(w, sess, i18n.T(l, "library.title"), body)
}

func libraryListView(sess auth.Session, l i18n.Lang, st libState) h.Node {
	items := app.Library(sess.UserID, sess.Lang, st.Group, st.Query, st.NoJumps)
	all := app.Library(sess.UserID, sess.Lang, "", "", false)
	used := map[string]bool{}
	for _, e := range all {
		used[e.Group] = true
	}
	fig := app.DB.GetSex(sess.UserID)
	cat := app.UserCatalog(sess.UserID)

	allGrp := st.list()
	allGrp.Group = ""
	chips := []h.Node{
		h.Class("chips"),
		h.A(h.Href(libraryURL(allGrp)), h.Data("swap", "#library-results"), h.DataFlag("noscroll", true), h.Class(chipClass(st.Group == "")), h.Text(i18n.T(l, "programs.all"))),
	}
	for _, g := range app.LibraryGroups() {
		if used[g] {
			gs := st.list()
			gs.Group = g
			chips = append(chips, h.A(
				h.Href(libraryURL(gs)),
				h.Data("swap", "#library-results"),
				h.DataFlag("noscroll", true),
				h.Class(chipClass(st.Group == g)),
				h.Text(i18n.T(l, "grp."+g)),
			))
		}
	}

	nj := st.list()
	nj.NoJumps = !st.NoJumps

	var listNodes []h.Node
	listNodes = append(listNodes, h.Class("lib-list"))
	group := ""
	for _, e := range items {
		if st.Group == "" && e.Group != group {
			group = e.Group
			listNodes = append(listNodes, h.H2(h.Class("lib-grp"), h.Text(i18n.T(l, "grp."+e.Group))))
		}
		cardState := st.list()
		cardState.Card = e.ID
		addState := startLibAdd(sess.UserID, st, e.ID)

		var thumb h.Node
		if src := firstFrame(app.ExerciseFrames(cat, e.ID, fig)); src != "" {
			thumb = h.Img(h.Class("lib-thumb"), h.Attr("width", "44"), h.Attr("height", "44"), h.Attr("loading", "lazy"), h.Attr("decoding", "async"), h.Src(src), h.Attr("alt", ""))
		} else {
			thumb = h.Span(h.Class("lib-thumb"))
		}

		listNodes = append(listNodes, h.Div(
			h.Class("lib-item"),
			h.A(
				h.Class("lib-open"),
				h.Href(libraryURL(cardState)),
				h.Data("swap", "replace"),
				thumb,
				h.Span(h.Class("lib-item-name"), h.Text(e.Name)),
			),
			h.A(
				h.Class("add-btn"),
				h.Href(libraryURL(addState)),
				h.Data("swap", "replace"),
				h.AriaLabel(i18n.T(l, "library.add_to_program")),
				icon("plus", false),
			),
		))
	}

	return h.Frag(
		h.Div(
			h.Class("lib-head"),
			h.A(h.Class("lib-back"), h.Href("/program"), h.Data("swap", "push"), h.Data("back-paths", "/program /today"), h.AriaLabel(i18n.T(l, "workout.prev")), icon("back", false)),
			h.H1(h.Text(i18n.T(l, "library.title"))),
		),
		h.If(st.Done != "", h.P(h.Class("ok-msg"), h.Role("status"), h.Text(i18n.Tf(l, "library.added", st.Done, app.ProgramTitle(sess.UserID, sess.Lang))))),
		h.Form(
			h.Method("get"),
			h.Action("/library"),
			h.Data("swap", "#library-results"),
			h.Data("history", "replace"),
			h.DataFlag("noscroll", true),
			h.If(st.Group != "", h.Input(h.Type("hidden"), h.Name("group"), h.Value(st.Group))),
			h.If(st.NoJumps, h.Input(h.Type("hidden"), h.Name("nojumps"), h.Value("1"))),
			h.Input(
				h.Class("text-input search"),
				h.Type("search"),
				h.Name("q"),
				h.Value(st.Query),
				h.Placeholder(i18n.T(l, "library.search")),
				h.AriaLabel(i18n.T(l, "library.search")),
				h.DataFlag("live-search", true),
			),
		),
		h.Div(
			h.ID("library-results"),
			h.Div(chips...),
			h.Div(
				h.Class("toggles"),
				h.A(
					h.Href(libraryURL(nj)),
					h.Data("swap", "#library-results"),
					h.DataFlag("noscroll", true),
					h.Class(toggleClass(st.NoJumps)),
					h.Span(h.Class("sw")),
					h.Text(i18n.T(l, "filter.nojumps")),
				),
			),
			h.If(len(items) == 0, h.P(h.Class("lib-intro"), h.Text(i18n.T(l, "library.nothing")))),
			h.Div(listNodes...),
		),
	)
}

func libraryAddSheetView(sess auth.Session, l i18n.Lang, st libState) h.Node {
	cat := app.UserCatalog(sess.UserID)
	def, _ := cat.Def(st.Add)
	step := 1
	if def.Unit == content.Seconds {
		step = 5
	}
	with := func(change func(*libState)) string {
		next := st
		next.Err = ""
		change(&next)
		return libraryURL(next)
	}
	backState := st.list()
	backState.Card = st.Card
	backURL := libraryURL(backState)

	parts := []struct{ Slot, Key string }{{"warmup", "workout.warmup"}, {"main", "workout.main"}, {"cooldown", "workout.cooldown"}}
	partBtns := make([]h.Node, 0, len(parts)+1)
	partBtns = append(partBtns, h.Class("seg3"))
	for _, p := range parts {
		slot := p.Slot
		partBtns = append(partBtns, h.A(
			h.Href(with(func(n *libState) { n.Part = slot })),
			h.Data("swap", "replace"),
			h.DataFlag("noscroll", true),
			h.Class(segClass(st.Part == slot)),
			h.Text(i18n.T(l, p.Key)),
		))
	}

	minusVal := st.Value
	if minusVal-step >= 1 {
		minusVal -= step
	}
	plusVal := st.Value + step

	return h.Div(
		h.Class("sheet"),
		h.Div(
			h.Class("lib-head"),
			nestedBackLink(i18n.T(l, "workout.prev"), backURL),
			h.H1(h.Text(cat.Name(l, st.Add))),
		),
		h.P(h.Class("lib-intro"), h.Text(i18n.Tf(l, "library.into", app.ProgramTitle(sess.UserID, sess.Lang)))),
		h.H2(h.Class("lib-grp"), h.Text(i18n.T(l, "library.part"))),
		h.Div(partBtns...),
		h.H2(h.Class("lib-grp"), h.Text(i18n.T(l, "library.days"))),
		wherePickerView(l, st.Where, func(w whereState) string {
			return with(func(n *libState) { n.Where = w })
		}),
		h.H2(h.Class("lib-grp"), h.Text(i18n.T(l, "library.amount"))),
		h.Div(
			h.Class("stepper"),
			h.A(
				h.Href(with(func(n *libState) { n.Value = minusVal })),
				h.Data("swap", "replace"),
				h.DataFlag("noscroll", true),
				h.AriaLabel("−"),
				icon("minus", false),
			),
			h.B(h.Text(doseLabel(l, string(def.Unit), st.Value, def.PerSide))),
			h.A(
				h.Href(with(func(n *libState) { n.Value = plusVal })),
				h.Data("swap", "replace"),
				h.DataFlag("noscroll", true),
				h.AriaLabel("+"),
				icon("plus", false),
			),
		),
		h.If(st.Err != "", h.P(h.Class("err"), h.Role("alert"), h.Text(i18n.T(l, st.Err)))),
		h.Div(
			h.Class("preview-actions"),
			h.Form(
				h.Method("post"),
				h.Action("/library/add"),
				h.Data("swap", "replace"),
				h.Style("display:contents"),
				h.Input(h.Type("hidden"), h.Name("add"), h.Value(st.Add)),
				h.Input(h.Type("hidden"), h.Name("part"), h.Value(st.Part)),
				h.Input(h.Type("hidden"), h.Name("val"), h.Value(strconv.Itoa(st.Value))),
				h.Input(h.Type("hidden"), h.Name("q"), h.Value(st.Query)),
				h.Input(h.Type("hidden"), h.Name("group"), h.Value(st.Group)),
				h.If(st.NoJumps, h.Input(h.Type("hidden"), h.Name("nojumps"), h.Value("1"))),
				h.If(st.Card != "", h.Input(h.Type("hidden"), h.Name("card"), h.Value(st.Card))),
				st.Where.hiddenInputs(),
				h.Button(h.Class("btn primary"), h.Type("submit"), h.Text(i18n.T(l, "library.add"))),
			),
			h.A(h.Class("btn"), h.Href(backURL), h.Data("swap", "replace"), h.Text(i18n.T(l, "settings.cancel"))),
		),
	)
}

func (s *server) handleLibraryAdd(w http.ResponseWriter, r *http.Request, sess auth.Session) {
	_ = r.ParseForm()
	addID := r.FormValue("add")
	part := r.FormValue("part")
	val, _ := strconv.Atoi(r.FormValue("val"))
	if val < 1 {
		val = 1
	}
	ws := parseWhereForm(r)
	base := libState{
		Query:   r.FormValue("q"),
		Group:   r.FormValue("group"),
		NoJumps: r.FormValue("nojumps") == "1",
	}

	today := app.CurrentDay(sess.UserID)
	if err := app.AddToCurrent(sess.UserID, addID, content.Slot(part), ws.days(today), val); err != nil {
		key := "today.edit_failed"
		if errors.Is(err, content.ErrNoDays) {
			key = "library.no_days"
		}
		errState := base
		errState.Card = r.FormValue("card")
		errState.Add = addID
		errState.Part = part
		errState.Where = ws
		errState.Value = val
		errState.Err = key
		redirect(w, r, libraryURL(errState))
		return
	}

	cat := app.UserCatalog(sess.UserID)
	doneState := base
	doneState.Done = cat.Name(i18n.Lang(sess.Lang), addID)
	redirect(w, r, libraryURL(doneState))
}
