package pages

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"morning30/assets"
	"morning30/internal/app"
	"morning30/internal/auth"
	"morning30/internal/catalog"
	"morning30/internal/content"
	"morning30/internal/db"
	h "morning30/internal/htmlx"
	"morning30/internal/i18n"
)

// editState is the editor's working copy: the selected day/scope plus the
// program draft as JSON and the revision it was opened from.
type editState struct {
	Day            int
	JSON, Original string
	Scope, Open    string
	Status         string
	ViewSequence   int
	Revision       db.ActiveProgramRevision
}

type editorViewChoice struct {
	View     string `json:"view"`
	Sequence int    `json:"sequence"`
	Phase    string `json:"phase"`
	Index    int    `json:"index"`
}

func (choice editorViewChoice) apply(st editState, days int) editState {
	if choice.Sequence <= st.ViewSequence {
		return st
	}
	switch choice.View {
	case "warmup", "cooldown":
		st.Scope = choice.View
	default:
		day, err := strconv.Atoi(choice.View)
		if err != nil || day < 1 || day > days {
			return st
		}
		st.Day, st.Scope = day, ""
	}
	st.ViewSequence, st.Open = choice.Sequence, ""
	if choice.Index < 0 || choice.Phase == "" || (st.Scope != "" && choice.Phase != st.Scope) {
		return st
	}
	p, err := content.ParseResolved(st.JSON)
	if err != nil {
		return st
	}
	day := st.Day - 1
	if st.Scope != "" {
		day = -1
	}
	target, count := "", 0
	switch choice.Phase {
	case "warmup":
		target, count = "day-warmup", len(p.WarmupFor(day))
	case "cooldown":
		target, count = "day-cooldown", len(p.CooldownFor(day))
	case "main":
		if day < 0 || day >= len(p.Days) {
			return st
		}
		target, count = "day", len(p.Days[day].Items)
	}
	if st.Scope != "" {
		target = st.Scope
	}
	if choice.Index < count {
		st.Open = target + ":" + strconv.Itoa(choice.Index)
	}
	return st
}

type draftDoseForm struct {
	Target string
	Day    int
	Index  int
	ID     string
	Amount string
}

func (f draftDoseForm) apply(st editState, p *content.Resolved) {
	value, err := strconv.Atoi(f.Amount)
	if err != nil || value < 1 || value > 600 || f.Day != st.Day {
		return
	}
	if st.Scope != "" && f.Target != st.Scope {
		return
	}
	if st.Scope == "" && f.Target != "day" && f.Target != "day-warmup" && f.Target != "day-cooldown" {
		return
	}
	if st.Open != f.Target+":"+strconv.Itoa(f.Index) {
		return
	}
	editProgramList(p, st.Day, f.Target, func(items []content.RItem) []content.RItem {
		if f.Index >= 0 && f.Index < len(items) && items[f.Index].ID == f.ID {
			items[f.Index].Value = value
		}
		return items
	})
}

func initialEditState(userID int64) (editState, error) {
	app.EnsureSelected(userID)
	rev, err := app.DB.ActiveRevision(userID)
	prog := app.UserProgram(userID)
	if rev.Program != "" {
		if stored, parseErr := content.ParseResolved(rev.Program); parseErr == nil {
			prog = stored
		}
	}
	raw := prog.Marshal()
	st := editState{
		Day:      clampDay(rev.Position%content.TotalDays+1, len(prog.Days)),
		JSON:     raw,
		Original: raw,
		Revision: rev,
	}
	if err != nil {
		st.Status = "settings.save_failed"
	}
	return st, err
}

func parseEditStateFromForm(r *http.Request, userID int64) editState {
	raw := r.FormValue("draft_json")
	orig := r.FormValue("orig_json")
	if raw == "" {
		st, _ := initialEditState(userID)
		return st
	}
	day, _ := strconv.Atoi(r.FormValue("day"))
	if day < 1 {
		day = 1
	}
	seq, _ := strconv.Atoi(r.FormValue("seq"))
	var rev db.ActiveProgramRevision
	if revRaw := r.FormValue("rev_json"); revRaw != "" {
		_ = json.Unmarshal([]byte(revRaw), &rev)
	}
	st := editState{
		Day:          day,
		JSON:         raw,
		Original:     orig,
		Scope:        r.FormValue("scope"),
		Open:         r.FormValue("open"),
		ViewSequence: seq,
		Revision:     rev,
	}

	// Preserve any pending dose edit from an open row before applying the next mutation.
	if p, err := content.ParseResolved(st.JSON); err == nil {
		idx, _ := strconv.Atoi(r.FormValue("dose_index"))
		doseDay, _ := strconv.Atoi(r.FormValue("dose_day"))
		(draftDoseForm{
			Target: r.FormValue("dose_target"),
			Day:    doseDay,
			Index:  idx,
			ID:     r.FormValue("dose_exercise"),
			Amount: r.FormValue("amount"),
		}).apply(st, &p)
		if next := p.Marshal(); next != st.JSON {
			st.JSON = next
		}
	}
	return st
}

func (s *server) handleEditorGet(w http.ResponseWriter, _ *http.Request, sess auth.Session) {
	st, err := initialEditState(sess.UserID)
	s.renderEditorPage(w, sess, st, err != nil, "", "")
}

func (s *server) renderEditorWithImportError(w http.ResponseWriter, sess auth.Session, rawImport, errKey string) {
	st, err := initialEditState(sess.UserID)
	s.renderEditorPage(w, sess, st, err != nil, rawImport, errKey)
}

func (s *server) handleEditorMutate(w http.ResponseWriter, r *http.Request, sess auth.Session) {
	r.Body = http.MaxBytesReader(w, r.Body, 2<<20)
	_ = r.ParseForm()
	st := parseEditStateFromForm(r, sess.UserID)
	p, err := content.ParseResolved(st.JSON)
	if err != nil {
		s.renderEditorPage(w, sess, st, false, "", "")
		return
	}
	cat := app.UserCatalog(sess.UserID)
	op := r.FormValue("op")

	// View dropdown switch?
	curView := st.Scope
	if curView == "" {
		curView = strconv.Itoa(st.Day)
	}
	if chosenView := r.FormValue("view"); chosenView != "" && chosenView != curView {
		st = (editorViewChoice{
			View:     chosenView,
			Sequence: st.ViewSequence + 1,
			Index:    -1,
		}).apply(st, len(p.Days))
		st.Status = ""
		s.renderEditorPage(w, sess, st, false, "", "")
		return
	}

	if op != "" {
		parts := strings.Split(op, ":")
		switch parts[0] {
		case "peek":
			if len(parts) == 3 {
				key := parts[1] + ":" + parts[2]
				if st.Open == key {
					st.Open = ""
				} else {
					st.Open = key
				}
			}
		case "move":
			if len(parts) == 4 {
				target := parts[1]
				i, err1 := strconv.Atoi(parts[2])
				delta, err2 := strconv.Atoi(parts[3])
				if err1 == nil && err2 == nil {
					editProgramList(&p, st.Day, target, func(items []content.RItem) []content.RItem {
						j := i + delta
						if i < 0 || i >= len(items) || j < 0 || j >= len(items) {
							return items
						}
						if delta == 0 {
							if len(items) < 2 {
								return items
							}
							st.Open = ""
							return append(items[:i], items[i+1:]...)
						}
						items[i], items[j] = items[j], items[i]
						st.Open = target + ":" + strconv.Itoa(j)
						return items
					})
					if next := p.Marshal(); next != st.JSON {
						st.JSON, st.Status = next, ""
					}
				}
			}
		}
		s.renderEditorPage(w, sess, st, false, "", "")
		return
	}

	// Exercise replacement in open row?
	if newID := r.FormValue("repl_id"); newID != "" && st.Open != "" {
		if target, idxStr, ok := strings.Cut(st.Open, ":"); ok {
			if ii, err := strconv.Atoi(idxStr); err == nil {
				if def, ok := cat.Def(newID); ok {
					editProgramList(&p, st.Day, target, func(items []content.RItem) []content.RItem {
						if ii < 0 || ii >= len(items) || items[ii].ID == newID {
							return items
						}
						old := items[ii]
						items[ii] = content.RItem{
							ID:      newID,
							Unit:    def.Unit,
							PerSide: def.PerSide,
							Slot:    slotForTarget(target),
							Value:   content.ConvertValue(old.WorkoutItem(slotForTarget(target), 1, 0, true).Unit, def.Unit, old.Value),
							Round:   old.Round,
						}
						return items
					})
					if next := p.Marshal(); next != st.JSON {
						st.JSON, st.Status = next, ""
					}
				}
			}
		}
	}

	// "+ Add exercise" dropdown in any displayed phase?
	for _, target := range []string{"warmup", "cooldown", "day-warmup", "day", "day-cooldown"} {
		if addID := r.FormValue("add_" + target); addID != "" {
			if def, ok := cat.Def(addID); ok {
				editProgramList(&p, st.Day, target, func(items []content.RItem) []content.RItem {
					st.Open = target + ":" + strconv.Itoa(len(items))
					return append(items, content.RItem{
						ID:      addID,
						Unit:    def.Unit,
						Value:   content.DefaultValue(def.Unit),
						PerSide: def.PerSide,
						Slot:    slotForTarget(target),
						Round:   1,
					})
				})
				if next := p.Marshal(); next != st.JSON {
					st.JSON, st.Status = next, ""
				}
			}
		}
	}

	s.renderEditorPage(w, sess, st, false, "", "")
}

func (s *server) handleEditorSave(w http.ResponseWriter, r *http.Request, sess auth.Session) {
	r.Body = http.MaxBytesReader(w, r.Body, 2<<20)
	_ = r.ParseForm()
	st := parseEditStateFromForm(r, sess.UserID)
	p, err := content.ParseResolved(st.JSON)
	if err != nil || len(p.Days) == 0 {
		st.Status = "settings.save_failed"
		s.renderEditorPage(w, sess, st, false, "", "")
		return
	}
	next := p.Marshal()
	base, status := st.Revision, "settings.saved"
	if next != st.Original {
		source := base.Source
		if base.ID == 0 {
			source = base.ActiveKey
			if _, ok := content.StandardByKey(source); !ok {
				source = content.DefaultStandardKey()
			}
		}
		revision, ok, err := app.DB.SaveEditorDraft(sess.UserID, base, source, p.Name, next)
		switch {
		case err != nil:
			status = "settings.save_failed"
		case !ok:
			status = "editor.changed"
		default:
			base = revision
		}
	}
	st.JSON = next
	if status == "settings.saved" {
		st.Revision, st.Original = base, next
	}
	st.Status = status
	s.renderEditorPage(w, sess, st, false, "", "")
}

func (s *server) renderEditorPage(w http.ResponseWriter, sess auth.Session, st editState, saveDisabled bool, importText, importErr string) {
	l := i18n.Lang(sess.Lang)
	cat := app.UserCatalog(sess.UserID)
	entries := cat.List(l)
	rounds := content.ClampRounds(app.DB.GetRounds(sess.UserID))
	p, _ := content.ParseResolved(st.JSON)
	dirty := st.JSON != st.Original
	index := st.Day - 1
	view := st.Scope
	if view == "" {
		view = strconv.Itoa(st.Day)
	}
	revBytes, _ := json.Marshal(st.Revision)

	dayOptions := make([]h.Node, 0, len(p.Days)+2)
	for d := 1; d <= len(p.Days); d++ {
		dayOptions = append(dayOptions, h.Option(
			h.Value(strconv.Itoa(d)),
			h.Selected(st.Scope == "" && d == st.Day),
			h.Text(i18n.Tf(l, "fmt.day", d)),
		))
	}
	dayOptions = append(dayOptions,
		h.Option(h.Value("warmup"), h.Selected(st.Scope == "warmup"), h.Text(i18n.T(l, "settings.warmup_series"))),
		h.Option(h.Value("cooldown"), h.Selected(st.Scope == "cooldown"), h.Text(i18n.T(l, "settings.cooldown_series"))),
	)

	var phaseNodes h.Node
	if st.Scope != "" {
		if st.Scope == "warmup" {
			phaseNodes = h.Frag(
				h.P(h.Class("m"), h.Text(i18n.T(l, "editor.shared"))),
				editorPhaseView(cat, entries, l, p.WarmupFor(-1), "warmup", st.Open, st.Day, st.Revision.Level, rounds, p.FixedDifficulty),
			)
		} else {
			phaseNodes = h.Frag(
				h.P(h.Class("m"), h.Text(i18n.T(l, "editor.shared"))),
				editorPhaseView(cat, entries, l, p.CooldownFor(-1), "cooldown", st.Open, st.Day, st.Revision.Level, rounds, p.FixedDifficulty),
			)
		}
	} else if index >= 0 && index < len(p.Days) {
		phaseNodes = h.Frag(
			editorPhaseView(cat, entries, l, p.WarmupFor(index), "day-warmup", st.Open, st.Day, st.Revision.Level, rounds, p.FixedDifficulty),
			editorPhaseView(cat, entries, l, p.Days[index].Items, "day", st.Open, st.Day, st.Revision.Level, rounds, p.FixedDifficulty),
			editorPhaseView(cat, entries, l, p.CooldownFor(index), "day-cooldown", st.Open, st.Day, st.Revision.Level, rounds, p.FixedDifficulty),
		)
	}

	dirtyAttr := h.Node{}
	if dirty {
		dirtyAttr = h.Data("editor-dirty", "1")
	}

	body := h.Main(
		h.Class("screen"),
		h.Section(
			h.Class("settings"),
			h.Div(
				h.Class("settings-head"),
				h.A(h.Class("back"), h.Href("/program"), h.DataFlag("editor-back", true), h.AriaLabel(i18n.T(l, "nav.close")), icon("back", false)),
				h.H1(h.Text(i18n.T(l, "program.editor"))),
			),
			h.Div(
				h.ID("editor-root"),
				h.Class("program-editor"),
				dirtyAttr,
				h.P(h.Class("editing"), h.Text(app.ProgramTitle(sess.UserID, sess.Lang))),
				h.Form(
					h.ID("editor-form"),
					h.Method("post"),
					h.Action("/editor/mutate"),
					h.Data("swap", "#editor-root"),
					h.Data("history", "none"),
					h.DataFlag("noscroll", true),
					h.Input(h.Type("hidden"), h.ID("editor-draft-json"), h.Name("draft_json"), h.Value(st.JSON)),
					h.Input(h.Type("hidden"), h.Name("orig_json"), h.Value(st.Original)),
					h.Input(h.Type("hidden"), h.Name("rev_json"), h.Value(string(revBytes))),
					h.Input(h.Type("hidden"), h.Name("day"), h.Value(strconv.Itoa(st.Day))),
					h.Input(h.Type("hidden"), h.Name("scope"), h.Value(st.Scope)),
					h.Input(h.Type("hidden"), h.Name("open"), h.Value(st.Open)),
					h.Input(h.Type("hidden"), h.Name("seq"), h.Value(strconv.Itoa(st.ViewSequence))),

					h.Select(
						append([]h.Node{
							h.Class("lang-select preview-day-select"),
							h.Name("view"),
							h.DataFlag("editor-choice", true),
							h.Data("autosubmit", "#editor-root"),
							h.AriaLabel(i18n.T(l, "home.day")),
						}, dayOptions...)...,
					),
					h.Output(h.Class("editor-view-status"), h.Role("status")),
					h.Div(
						h.Class("editor-draft"),
						h.Data("view", view),
						h.Data("view-sequence", strconv.Itoa(st.ViewSequence)),
						h.Data("dirty", strconv.FormatBool(dirty)),
						phaseNodes,
						h.Div(
							h.Class("editor-files"),
							h.A(
								h.Class("btn small"),
								h.Href("/api/program/workout.json"),
								h.Attr("download", "workout.json"),
								h.Data("download-draft", "workout.json"),
								h.Text(i18n.T(l, "settings.download")),
							),
						),
					),
					h.Div(
						h.Class("editor-save"),
						h.Button(
							h.Type("submit"),
							h.Attr("formaction", "/editor/save"),
							h.Class("btn primary"),
							h.Disabled(saveDisabled),
							h.Text(i18n.T(l, "settings.save_version")),
						),
						h.If(dirty, h.A(
							h.Class("btn"),
							h.DataFlag("editor-back", true),
							h.Href("/program"),
							h.Text(i18n.T(l, "settings.cancel")),
						)),
						h.If(st.Status != "", h.Span(h.Role("status"), h.Class("editor-status"), h.Text(i18n.T(l, st.Status)))),
					),
				),
				h.If(!dirty, h.Details(
					h.Open(importErr != ""),
					h.Summary(h.Text(i18n.T(l, "settings.import"))),
					h.Form(
						h.Class("ex-import-form"),
						h.Method("post"),
						h.Action("/program/import"),
						h.Data("swap", ".app-lang"),
						h.Textarea(
							h.Class("ex-import"),
							h.Name("progjson"),
							h.Attr("rows", "3"),
							h.AriaLabel(i18n.T(l, "settings.paste_program")),
							h.Placeholder(i18n.T(l, "settings.paste_program")),
							h.Text(importText),
						),
						h.Div(
							h.Class("srow ex-import-row"),
							h.Input(h.Class("ex-file"), h.Type("file"), h.Attr("accept", ".json,application/json"), h.AriaLabel(i18n.T(l, "settings.import"))),
							h.Button(h.Class("btn primary small"), h.Type("submit"), h.Text(i18n.T(l, "settings.import"))),
						),
						h.If(importErr != "", h.P(h.Class("err"), h.Role("alert"), h.Text(i18n.T(l, importErr)))),
					),
					h.InlineScript(assets.ExUpload),
				)),
				h.Dialog(
					h.Class("editor-discard"),
					h.Attr("aria-labelledby", "editor-discard-title"),
					h.P(h.ID("editor-discard-title"), h.Text(i18n.T(l, "editor.discard"))),
					h.Div(
						h.Style("display:flex;gap:8px"),
						h.Button(h.Type("button"), h.DataFlag("dialog-close", true), h.Class("btn primary"), h.Autofocus(true), h.Text(i18n.T(l, "settings.cancel"))),
						h.A(h.Href("/program"), h.DataFlag("editor-leave", true), h.Class("btn"), h.Text(i18n.T(l, "workout.quit"))),
					),
				),
			),
		),
	)
	s.renderDoc(w, sess, i18n.T(l, "program.editor"), body)
}

func editorPhaseView(cat catalog.Catalog, entries []catalog.Entry, l i18n.Lang, items []content.RItem, target, open string, day, level, rounds int, fixed bool) h.Node {
	phase := slotForTarget(target)
	heading := i18n.T(l, "workout."+string(phase))
	if phase == content.Main {
		heading += " · " + i18n.Tn(l, "fmt.rounds", rounds)
	}

	rows := make([]h.Node, 0, len(items)+1)
	rows = append(rows, h.Class("preview-exercises"))
	for i, it := range items {
		key := target + ":" + strconv.Itoa(i)
		expanded := open == key
		shown := it.WorkoutItem(phase, 1, level, fixed)
		amountLabel := "library.amount"
		if shown.Value != it.Value {
			amountLabel = "editor.base_dose"
		}

		var tools h.Node
		if expanded {
			tools = h.Div(
				h.Class("editor-tools"),
				h.Label(
					h.Text(i18n.T(l, "today.replace")),
					h.Select(
						h.Class("lang-select"),
						h.Name("repl_id"),
						h.Data("autosubmit", "#editor-root"),
						exOptionsView(entries, l, it.ID),
					),
				),
				h.Label(
					h.Text(i18n.T(l, amountLabel)+" · "+unitWord(l, shown.Unit, shown.PerSide)),
					h.Input(h.Type("hidden"), h.Name("dose_target"), h.Value(target)),
					h.Input(h.Type("hidden"), h.Name("dose_day"), h.Value(strconv.Itoa(day))),
					h.Input(h.Type("hidden"), h.Name("dose_index"), h.Value(strconv.Itoa(i))),
					h.Input(h.Type("hidden"), h.Name("dose_exercise"), h.Value(it.ID)),
					h.Input(
						h.Class("text-input"),
						h.Type("number"),
						h.Attr("inputmode", "numeric"),
						h.Name("amount"),
						h.Required(true),
						h.Attr("min", "1"),
						h.Attr("max", "600"),
						h.AttrInt("value", it.Value),
						h.Data("autosubmit", "#editor-root"),
					),
				),
				h.Div(
					h.Class("editor-ops"),
					h.Button(
						h.Type("submit"),
						h.Name("op"),
						h.Value("move:"+target+":"+strconv.Itoa(i)+":-1"),
						h.Class("btn small"),
						h.Disabled(i == 0),
						icon("up", false),
						h.Text(" "+i18n.T(l, "settings.move_up")),
					),
					h.Button(
						h.Type("submit"),
						h.Name("op"),
						h.Value("move:"+target+":"+strconv.Itoa(i)+":1"),
						h.Class("btn small"),
						h.Disabled(i+1 == len(items)),
						icon("down", false),
						h.Text(" "+i18n.T(l, "settings.move_down")),
					),
					h.Button(
						h.Type("submit"),
						h.Name("op"),
						h.Value("move:"+target+":"+strconv.Itoa(i)+":0"),
						h.Class("btn small editor-remove"),
						h.Disabled(len(items) < 2),
						h.Text(i18n.T(l, "settings.remove")),
					),
				),
				h.Details(
					h.Summary(h.Text(i18n.T(l, "settings.view"))),
					exDetailView(l, cat, it.ID),
				),
			)
		}

		rows = append(rows, h.Li(
			h.Class("editor-item"),
			h.Button(
				h.Type("submit"),
				h.Name("op"),
				h.Value("peek:"+target+":"+strconv.Itoa(i)),
				h.Data("editor-index", strconv.Itoa(i)),
				h.Class("preview-exercise editor-row"),
				h.Attr("aria-expanded", strconv.FormatBool(expanded)),
				h.Span(h.Class("preview-exercise-name"), h.Text(cat.Name(l, it.ID))),
				h.Span(h.Class("preview-exercise-dose"), h.Text(doseLabel(l, string(shown.Unit), shown.Value, shown.PerSide))),
				icon("edit", false),
			),
			tools,
		))
	}

	return h.Section(
		h.Class("preview-phase"),
		h.Data("phase", string(phase)),
		h.H3(h.Text(heading)),
		h.Ol(rows...),
		h.Select(
			h.Class("lang-select editor-add"),
			h.Name("add_"+target),
			h.Data("autosubmit", "#editor-root"),
			h.AriaLabel(i18n.T(l, "settings.add_exercise")),
			h.Option(h.Value(""), h.Selected(true), h.Disabled(true), h.Text("＋ "+i18n.T(l, "settings.add_exercise"))),
			exOptionsView(entries, l, ""),
		),
	)
}
