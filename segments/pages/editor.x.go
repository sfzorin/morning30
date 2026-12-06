// Managed by GoX v0.1.36

//line editor.gox:1
// The editor holds one draft for the entire program. Moving between days only
// changes the view; saving is an explicit, revision-checked operation.
package pages

import (
	"context"
	"strconv"

	"morning30/assets"
	"morning30/internal/app"
	"morning30/internal/catalog"
	"morning30/internal/content"
	"morning30/internal/i18n"

	"github.com/doors-dev/doors"
	"github.com/doors-dev/gox"
)

//line editor.gox:19
func (s settingsPage) editor(l i18n.Lang, cat catalog.Catalog, entries []catalog.Entry, importStatus doors.Source[string]) gox.Elem {
	return gox.Elem(func(__c gox.Cursor) (__e error) {
		ctx := __c.Context(); _ = ctx
//line editor.gox:21
		app.EnsureSelected(s.sess.UserID)
		rev, err := app.DB.ActiveRevision(s.sess.UserID)
		prog := app.UserProgram(s.sess.UserID)
		if rev.Program != "" {
			if stored, parseErr := content.ParseResolved(rev.Program); parseErr == nil { prog = stored }
		}
		raw := prog.Marshal()
		start := editState{Day: clampDay(rev.Position % content.TotalDays + 1, len(prog.Days)), JSON: raw, Original: raw, Revision: rev}
		if err != nil { start.Status = "settings.save_failed" }
		edit := doors.NewSource(start)
		rounds := content.ClampRounds(app.DB.GetRounds(s.sess.UserID))

		__e = __c.Init("div"); if __e != nil { return }
		{
//line editor.gox:33
			__e = __c.Set("class", "settings-head"); if __e != nil { return }
			__e = __c.Submit(); if __e != nil { return }
			__e = __c.Init("a"); if __e != nil { return }
			{
//line editor.gox:34
				__e = __c.Set("class", "back"); if __e != nil { return }
//line editor.gox:34
				__e = __c.Set("href", "/program"); if __e != nil { return }
				__e = __c.Set("data-editor-exit", true); if __e != nil { return }
//line editor.gox:34
				__e = __c.Set("aria-label", i18n.T(l, "nav.close")); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
//line editor.gox:34
				__e = __c.Any(icon("back", false)); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
			__e = __c.Init("h1"); if __e != nil { return }
			{
				__e = __c.Submit(); if __e != nil { return }
//line editor.gox:35
				__e = __c.Any(i18n.T(l, "program.editor")); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
		}
		__e = __c.Close(); if __e != nil { return }
		__e = __c.Init("div"); if __e != nil { return }
		{
//line editor.gox:37
			__e = __c.Set("class", "program-editor"); if __e != nil { return }
			__e = __c.Submit(); if __e != nil { return }
			__e = __c.Init("p"); if __e != nil { return }
			{
//line editor.gox:38
				__e = __c.Set("class", "editing"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
//line editor.gox:38
				__e = __c.Any(app.ProgramTitle(s.sess.UserID, s.sess.Lang)); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
			__e = __c.Init("select"); if __e != nil { return }
			{
//line editor.gox:39
				__e = __c.Set("class", "lang-select preview-day-select"); if __e != nil { return }
				__e = __c.Set("data-editor-choice", true); if __e != nil { return }
//line editor.gox:39
				__e = __c.Set("aria-label", i18n.T(l, "home.day")); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
//line editor.gox:40
				for d := 1; d <= len(prog.Days); d++ {
					__e = __c.Init("option"); if __e != nil { return }
					{
//line editor.gox:41
						__e = __c.Set("value", d); if __e != nil { return }
//line editor.gox:41
						__e = __c.Set("selected", d == start.Day); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
//line editor.gox:41
						__e = __c.Any(i18n.Tf(l, "fmt.day", d)); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
				}
				__e = __c.Init("option"); if __e != nil { return }
				{
//line editor.gox:43
					__e = __c.Set("value", "warmup"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
//line editor.gox:43
					__e = __c.Any(i18n.T(l, "settings.warmup_series")); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
				__e = __c.Init("option"); if __e != nil { return }
				{
//line editor.gox:44
					__e = __c.Set("value", "cooldown"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
//line editor.gox:44
					__e = __c.Any(i18n.T(l, "settings.cooldown_series")); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
			__e = __c.Init("output"); if __e != nil { return }
			{
//line editor.gox:46
				__e = __c.Set("class", "editor-view-status"); if __e != nil { return }
//line editor.gox:46
				__e = __c.Set("role", "status"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
//line editor.gox:47
			__e = (doors.AHook[editorViewChoice]{Name: "choose", On: func(ctx context.Context, r doors.RequestHook[editorViewChoice]) (any, bool) {
			choice := r.Data()
			edit.Mutate(ctx, func(st editState) editState { return choice.apply(st, len(prog.Days)) })
			return nil, false
		}}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
				ctx := __c.Context(); _ = ctx
				__e = __c.Init("script"); if __e != nil { return }
				{
					__e = __c.Submit(); if __e != nil { return }
					__e = __c.Raw("const editor = document.querySelector(\".program-editor\")\n\t\t\teditor.dispatchEvent(new CustomEvent(\"m30:editor-ready\", { bubbles: true, detail: choice => $hook(\"choose\", choice) }))"); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
			return })); if __e != nil { return }
//line editor.gox:55
			__e = __c.Any(edit.Bind(func(st editState) gox.Elem {
			return gox.Elem(func(__c gox.Cursor) (__e error) {
				ctx := __c.Context(); _ = ctx
//line editor.gox:57
				p, _ := content.ParseResolved(st.JSON)
				dirty := st.JSON != st.Original
				index := st.Day - 1
				view := st.Scope
				if view == "" { view = strconv.Itoa(st.Day) }

				__e = __c.Init("div"); if __e != nil { return }
				{
//line editor.gox:63
					__e = __c.Set("class", "editor-draft"); if __e != nil { return }
//line editor.gox:63
					__e = __c.Set("data-view", view); if __e != nil { return }
//line editor.gox:63
					__e = __c.Set("data-view-sequence", st.ViewSequence); if __e != nil { return }
//line editor.gox:63
					__e = __c.Set("data-dirty", strconv.FormatBool(dirty)); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
//line editor.gox:64
					if st.Scope != "" {
						__e = __c.Init("p"); if __e != nil { return }
						{
//line editor.gox:65
							__e = __c.Set("class", "m"); if __e != nil { return }
							__e = __c.Submit(); if __e != nil { return }
//line editor.gox:65
							__e = __c.Any(i18n.T(l, "editor.shared")); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
//line editor.gox:66
						if st.Scope == "warmup" {
//line editor.gox:67
							__e = __c.Any(s.editorPhase(edit, cat, entries, l, p.WarmupFor(-1), "warmup", st.Open, rev.Level, rounds, p.FixedDifficulty)); if __e != nil { return }
						} else  {
//line editor.gox:69
							__e = __c.Any(s.editorPhase(edit, cat, entries, l, p.CooldownFor(-1), "cooldown", st.Open, rev.Level, rounds, p.FixedDifficulty)); if __e != nil { return }
						}
//line editor.gox:71
					} else if index >= 0 && index < len(p.Days) {
//line editor.gox:72
						__e = __c.Any(s.editorPhase(edit, cat, entries, l, p.WarmupFor(index), "day-warmup", st.Open, rev.Level, rounds, p.FixedDifficulty)); if __e != nil { return }
//line editor.gox:73
						__e = __c.Any(s.editorPhase(edit, cat, entries, l, p.Days[index].Items, "day", st.Open, rev.Level, rounds, p.FixedDifficulty)); if __e != nil { return }
//line editor.gox:74
						__e = __c.Any(s.editorPhase(edit, cat, entries, l, p.CooldownFor(index), "day-cooldown", st.Open, rev.Level, rounds, p.FixedDifficulty)); if __e != nil { return }
					}
					__e = __c.Init("div"); if __e != nil { return }
					{
//line editor.gox:76
						__e = __c.Set("class", "editor-files"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
						__e = __c.Init("a"); if __e != nil { return }
						{
//line editor.gox:77
							__e = __c.Set("class", "btn small"); if __e != nil { return }
//line editor.gox:77
							__e = __c.Modify(doors.ResourceBytes([]byte(st.JSON))); if __e != nil { return }
//line editor.gox:77
							__e = __c.Set("name", "workout.json"); if __e != nil { return }
//line editor.gox:77
							__e = __c.Set("download", "workout.json"); if __e != nil { return }
							__e = __c.Submit(); if __e != nil { return }
//line editor.gox:77
							__e = __c.Any(i18n.T(l, "settings.download")); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
//line editor.gox:78
						if !dirty {
							__e = __c.Init("details"); if __e != nil { return }
							{
								__e = __c.Submit(); if __e != nil { return }
								__e = __c.Init("summary"); if __e != nil { return }
								{
									__e = __c.Submit(); if __e != nil { return }
//line editor.gox:80
									__e = __c.Any(i18n.T(l, "settings.import")); if __e != nil { return }
								}
								__e = __c.Close(); if __e != nil { return }
//line editor.gox:81
								__e = (doors.ARawSubmit{On: s.importProgram(importStatus)}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
									ctx := __c.Context(); _ = ctx
									__e = __c.Init("form"); if __e != nil { return }
									{
//line editor.gox:81
										__e = __c.Set("class", "ex-import-form"); if __e != nil { return }
//line editor.gox:81
										__e = __c.Set("method", "post"); if __e != nil { return }
										__e = __c.Submit(); if __e != nil { return }
										__e = __c.Init("textarea"); if __e != nil { return }
										{
//line editor.gox:82
											__e = __c.Set("class", "ex-import"); if __e != nil { return }
//line editor.gox:82
											__e = __c.Set("name", "progjson"); if __e != nil { return }
//line editor.gox:82
											__e = __c.Set("rows", "3"); if __e != nil { return }
//line editor.gox:82
											__e = __c.Set("aria-label", i18n.T(l, "settings.paste_program")); if __e != nil { return }
//line editor.gox:82
											__e = __c.Set("placeholder", i18n.T(l, "settings.paste_program")); if __e != nil { return }
											__e = __c.Submit(); if __e != nil { return }
										}
										__e = __c.Close(); if __e != nil { return }
										__e = __c.Init("div"); if __e != nil { return }
										{
//line editor.gox:83
											__e = __c.Set("class", "srow ex-import-row"); if __e != nil { return }
											__e = __c.Submit(); if __e != nil { return }
											__e = __c.InitVoid("input"); if __e != nil { return }
											{
//line editor.gox:84
												__e = __c.Set("class", "ex-file"); if __e != nil { return }
//line editor.gox:84
												__e = __c.Set("type", "file"); if __e != nil { return }
//line editor.gox:84
												__e = __c.Set("accept", ".json,application/json"); if __e != nil { return }
//line editor.gox:84
												__e = __c.Set("aria-label", i18n.T(l, "settings.import")); if __e != nil { return }
											}
											__e = __c.Submit(); if __e != nil { return }
											__e = __c.Init("button"); if __e != nil { return }
											{
//line editor.gox:85
												__e = __c.Set("class", "btn primary small"); if __e != nil { return }
//line editor.gox:85
												__e = __c.Set("type", "submit"); if __e != nil { return }
												__e = __c.Submit(); if __e != nil { return }
//line editor.gox:85
												__e = __c.Any(i18n.T(l, "settings.import")); if __e != nil { return }
											}
											__e = __c.Close(); if __e != nil { return }
										}
										__e = __c.Close(); if __e != nil { return }
//line editor.gox:87
										__e = __c.Any(importStatus.Bind(func(key string) gox.Elem {
									return gox.Elem(func(__c gox.Cursor) (__e error) {
										ctx := __c.Context(); _ = ctx
//line editor.gox:88
										if key != "" {
											__e = __c.Init("p"); if __e != nil { return }
											{
//line editor.gox:88
												__e = __c.Set("class", "err"); if __e != nil { return }
//line editor.gox:88
												__e = __c.Set("role", "alert"); if __e != nil { return }
												__e = __c.Submit(); if __e != nil { return }
//line editor.gox:88
												__e = __c.Any(i18n.T(l, key)); if __e != nil { return }
											}
											__e = __c.Close(); if __e != nil { return }
										}
									return })
//line editor.gox:89
								})); if __e != nil { return }
									}
									__e = __c.Close(); if __e != nil { return }
								return })); if __e != nil { return }
								__e = __c.Init("script"); if __e != nil { return }
								{
//line editor.gox:91
									__e = __c.Set("src", assets.ExUpload); if __e != nil { return }
									__e = __c.Set("inline", true); if __e != nil { return }
									__e = __c.Submit(); if __e != nil { return }
									__e = __c.Raw(""); if __e != nil { return }
								}
								__e = __c.Close(); if __e != nil { return }
							}
							__e = __c.Close(); if __e != nil { return }
						}
					}
					__e = __c.Close(); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
			return })
//line editor.gox:96
		})); if __e != nil { return }
//line editor.gox:97
			__e = (doors.ASubmit[draftDoseForm]{On: s.saveDraft(edit)}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
				ctx := __c.Context(); _ = ctx
				__e = __c.Init("form"); if __e != nil { return }
				{
//line editor.gox:97
					__e = __c.Set("id", "program-editor-save"); if __e != nil { return }
//line editor.gox:97
					__e = __c.Set("method", "post"); if __e != nil { return }
//line editor.gox:97
					__e = __c.Set("class", "editor-save"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
					__e = __c.Init("button"); if __e != nil { return }
					{
//line editor.gox:98
						__e = __c.Set("type", "submit"); if __e != nil { return }
//line editor.gox:98
						__e = __c.Set("class", "btn primary"); if __e != nil { return }
//line editor.gox:98
						__e = __c.Set("disabled", err != nil); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
//line editor.gox:98
						__e = __c.Any(i18n.T(l, "settings.save_version")); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
//line editor.gox:99
					__e = __c.Any(edit.Bind(func(st editState) gox.Elem {
				return gox.Elem(func(__c gox.Cursor) (__e error) {
					ctx := __c.Context(); _ = ctx
//line editor.gox:100
					if st.JSON != st.Original {
						__e = __c.Init("a"); if __e != nil { return }
						{
//line editor.gox:100
							__e = __c.Set("class", "btn"); if __e != nil { return }
							__e = __c.Set("data-editor-exit", true); if __e != nil { return }
//line editor.gox:100
							__e = __c.Set("href", "/program"); if __e != nil { return }
							__e = __c.Submit(); if __e != nil { return }
//line editor.gox:100
							__e = __c.Any(i18n.T(l, "settings.cancel")); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
					}
//line editor.gox:101
					if st.Status != "" {
						__e = __c.Init("span"); if __e != nil { return }
						{
//line editor.gox:101
							__e = __c.Set("role", "status"); if __e != nil { return }
//line editor.gox:101
							__e = __c.Set("class", "editor-status"); if __e != nil { return }
							__e = __c.Submit(); if __e != nil { return }
//line editor.gox:101
							__e = __c.Any(i18n.T(l, st.Status)); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
					}
				return })
//line editor.gox:102
			})); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
			return })); if __e != nil { return }
			__e = __c.Init("dialog"); if __e != nil { return }
			{
//line editor.gox:104
				__e = __c.Set("class", "editor-discard"); if __e != nil { return }
//line editor.gox:104
				__e = __c.Set("aria-labelledby", "editor-discard-title"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.Init("p"); if __e != nil { return }
				{
//line editor.gox:105
					__e = __c.Set("id", "editor-discard-title"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
//line editor.gox:105
					__e = __c.Any(i18n.T(l, "editor.discard")); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
				__e = __c.Init("form"); if __e != nil { return }
				{
//line editor.gox:106
					__e = __c.Set("method", "dialog"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
					__e = __c.Init("button"); if __e != nil { return }
					{
//line editor.gox:107
						__e = __c.Set("type", "submit"); if __e != nil { return }
//line editor.gox:107
						__e = __c.Set("value", "stay"); if __e != nil { return }
//line editor.gox:107
						__e = __c.Set("class", "btn primary"); if __e != nil { return }
						__e = __c.Set("autofocus", true); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
//line editor.gox:107
						__e = __c.Any(i18n.T(l, "settings.cancel")); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
					__e = __c.Init("button"); if __e != nil { return }
					{
//line editor.gox:108
						__e = __c.Set("type", "submit"); if __e != nil { return }
//line editor.gox:108
						__e = __c.Set("value", "leave"); if __e != nil { return }
//line editor.gox:108
						__e = __c.Set("class", "btn"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
//line editor.gox:108
						__e = __c.Any(i18n.T(l, "workout.quit")); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
			__e = __c.Init("script"); if __e != nil { return }
			{
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.Raw("const life = new AbortController()\n\t\t\tconst opts = {capture: true, signal: life.signal}\n\t\t\tconst dialog = document.querySelector(\".editor-discard\")\n\t\t\tconst dirty = () => {\n\t\t\t\tconst amount = document.querySelector(\".editor-tools input[name=amount]\")\n\t\t\t\treturn document.querySelector(\".program-editor [data-dirty=true]\") || (amount && amount.value !== amount.defaultValue)\n\t\t\t}\n\t\t\tlet destination = \"\"\n\t\t\tlet leaving = false\n\t\t\twindow.addEventListener(\"beforeunload\", event => {\n\t\t\t\tif (!leaving && dirty()) { event.preventDefault(); event.returnValue = \"\" }\n\t\t\t}, opts)\n\t\t\twindow.addEventListener(\"click\", event => {\n\t\t\t\tconst link = event.target.closest && event.target.closest(\"a[data-editor-exit]\")\n\t\t\t\tif (!link || !dirty() || event.button !== 0 || event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) return\n\t\t\t\tevent.preventDefault()\n\t\t\t\tdestination = link.href\n\t\t\t\tif (!dialog.open) {\n\t\t\t\t\tdialog.returnValue = \"stay\"\n\t\t\t\t\tdialog.showModal()\n\t\t\t\t}\n\t\t\t}, opts)\n\t\t\tdialog.addEventListener(\"close\", () => {\n\t\t\t\tif (dialog.returnValue === \"leave\" && destination) {\n\t\t\t\t\tleaving = true\n\t\t\t\t\tlocation.assign(destination)\n\t\t\t\t}\n\t\t\t\tdestination = \"\"\n\t\t\t}, opts)\n\t\t\twindow.addEventListener(\"pageshow\", () => { leaving = false }, opts)\n\t\t\t$sys.clean(() => life.abort())"); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
		}
		__e = __c.Close(); if __e != nil { return }
	return })
//line editor.gox:145
}

// A row touched while another day is loading identifies only a phase and
// position in the requested view. It may expand a row; it cannot change a dose.
type editorViewChoice struct {
	View string `json:"view"`
	Sequence int `json:"sequence"`
	Phase string `json:"phase"`
	Index int `json:"index"`
}

func (choice editorViewChoice) apply(st editState, days int) editState {
	if choice.Sequence <= st.ViewSequence { return st }
	switch choice.View {
	case "warmup", "cooldown": st.Scope = choice.View
	default:
		day, err := strconv.Atoi(choice.View)
		if err != nil || day < 1 || day > days { return st }
		st.Day, st.Scope = day, ""
	}
	st.ViewSequence, st.Open = choice.Sequence, ""
	if choice.Index < 0 || choice.Phase == "" || (st.Scope != "" && choice.Phase != st.Scope) { return st }
	p, err := content.ParseResolved(st.JSON)
	if err != nil { return st }
	day := st.Day-1
	if st.Scope != "" { day = -1 }
	target, count := "", 0
	switch choice.Phase {
	case "warmup": target, count = "day-warmup", len(p.WarmupFor(day))
	case "cooldown": target, count = "day-cooldown", len(p.CooldownFor(day))
	case "main":
		if day < 0 || day >= len(p.Days) { return st }
		target, count = "day", len(p.Days[day].Items)
	}
	if st.Scope != "" { target = st.Scope }
	if choice.Index < count { st.Open = target + ":" + strconv.Itoa(choice.Index) }
	return st
}

// The value still being typed is submitted with Save, including when the
// mobile keyboard is open and the independent change event has not arrived.
type draftDoseForm struct {
	Target string `form:"target"`
	Day int `form:"day"`
	Index int `form:"index"`
	ID string `form:"exercise"`
	Amount string `form:"amount"`
}

func (f draftDoseForm) apply(st editState, p *content.Resolved) {
	value, err := strconv.Atoi(f.Amount)
	if err != nil || value < 1 || value > 600 || f.Day != st.Day { return }
	if st.Scope != "" && f.Target != st.Scope { return }
	if st.Scope == "" && f.Target != "day" && f.Target != "day-warmup" && f.Target != "day-cooldown" { return }
	if st.Open != f.Target + ":" + strconv.Itoa(f.Index) { return }
	editProgramList(p, st.Day, f.Target, func(items []content.RItem) []content.RItem {
		if f.Index >= 0 && f.Index < len(items) && items[f.Index].ID == f.ID { items[f.Index].Value = value }
		return items
	})
}

func (s settingsPage) saveDraft(edit doors.Source[editState]) func(context.Context, doors.RequestForm[draftDoseForm]) bool {
	return func(ctx context.Context, req doors.RequestForm[draftDoseForm]) bool {
		st := edit.Get()
		p, err := content.ParseResolved(st.JSON)
		if err != nil || len(p.Days) == 0 { return false }
		req.Data().apply(st, &p)
		next := p.Marshal()
		base, status := st.Revision, "settings.saved"
		if next != st.Original {
			source := base.Source
			if base.ID == 0 {
				source = base.ActiveKey
				if _, ok := content.StandardByKey(source); !ok { source = content.DefaultStandardKey() }
			}
			revision, ok, err := app.DB.SaveEditorDraft(s.sess.UserID, base, source, p.Name, next)
			switch {
			case err != nil: status = "settings.save_failed"
			case !ok: status = "editor.changed"
			default: base = revision
			}
		}
		edit.Mutate(ctx, func(current editState) editState {
			if current.Revision != st.Revision { return current }
			if current.JSON == st.JSON { current.JSON = next }
			if status == "settings.saved" { current.Revision, current.Original = base, next }
			current.Status = status
			return current
		})
		return false
	}
}

//line editor.gox:238
func (s settingsPage) editorPhase(edit doors.Source[editState], cat catalog.Catalog, entries []catalog.Entry, l i18n.Lang, items []content.RItem, target, open string, level, rounds int, fixed bool) gox.Elem {
	return gox.Elem(func(__c gox.Cursor) (__e error) {
		ctx := __c.Context(); _ = ctx
//line editor.gox:239
		phase := slotForTarget(target)
		__e = __c.Init("section"); if __e != nil { return }
		{
//line editor.gox:240
			__e = __c.Set("class", "preview-phase"); if __e != nil { return }
//line editor.gox:240
			__e = __c.Set("data-phase", string(phase)); if __e != nil { return }
			__e = __c.Submit(); if __e != nil { return }
			__e = __c.Init("h3"); if __e != nil { return }
			{
				__e = __c.Submit(); if __e != nil { return }
//line editor.gox:241
				__e = __c.Any(i18n.T(l, "workout." + string(phase))); if __e != nil { return }
//line editor.gox:241
				if phase == content.Main {
//line editor.gox:241
					__e = __c.Many(" · ", i18n.Tn(l, "fmt.rounds", rounds)); if __e != nil { return }
				}
			}
			__e = __c.Close(); if __e != nil { return }
			__e = __c.Init("ol"); if __e != nil { return }
			{
//line editor.gox:242
				__e = __c.Set("class", "preview-exercises"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
//line editor.gox:243
				for i, it := range items {
//line editor.gox:245
					key := target + ":" + strconv.Itoa(i)
					expanded := open == key
					shown := it.WorkoutItem(phase, 1, level, fixed)
					amountLabel := "library.amount"
					if shown.Value != it.Value { amountLabel = "editor.base_dose" }

					__e = __c.Init("li"); if __e != nil { return }
					{
//line editor.gox:251
						__e = __c.Set("class", "editor-item"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
//line editor.gox:252
						__e = (doors.AClick{On: s.editPeek(edit, target, i)}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
							ctx := __c.Context(); _ = ctx
							__e = __c.Init("button"); if __e != nil { return }
							{
//line editor.gox:252
								__e = __c.Set("type", "button"); if __e != nil { return }
								__e = __c.Set("data-early-action", true); if __e != nil { return }
//line editor.gox:252
								__e = __c.Set("data-editor-index", i); if __e != nil { return }
//line editor.gox:252
								__e = __c.Set("class", "preview-exercise editor-row"); if __e != nil { return }
//line editor.gox:252
								__e = __c.Set("aria-expanded", strconv.FormatBool(expanded)); if __e != nil { return }
								__e = __c.Submit(); if __e != nil { return }
								__e = __c.Init("span"); if __e != nil { return }
								{
//line editor.gox:253
									__e = __c.Set("class", "preview-exercise-name"); if __e != nil { return }
									__e = __c.Submit(); if __e != nil { return }
//line editor.gox:253
									__e = __c.Any(cat.Name(l, it.ID)); if __e != nil { return }
								}
								__e = __c.Close(); if __e != nil { return }
								__e = __c.Init("span"); if __e != nil { return }
								{
//line editor.gox:254
									__e = __c.Set("class", "preview-exercise-dose"); if __e != nil { return }
									__e = __c.Submit(); if __e != nil { return }
//line editor.gox:254
									__e = __c.Any(doseLabel(l, string(shown.Unit), shown.Value, shown.PerSide)); if __e != nil { return }
								}
								__e = __c.Close(); if __e != nil { return }
//line editor.gox:255
								__e = __c.Any(icon("edit", false)); if __e != nil { return }
							}
							__e = __c.Close(); if __e != nil { return }
						return })); if __e != nil { return }
//line editor.gox:257
						if expanded {
							__e = __c.Init("div"); if __e != nil { return }
							{
//line editor.gox:258
								__e = __c.Set("class", "editor-tools"); if __e != nil { return }
								__e = __c.Submit(); if __e != nil { return }
								__e = __c.Init("label"); if __e != nil { return }
								{
									__e = __c.Submit(); if __e != nil { return }
//line editor.gox:259
									__e = __c.Any(i18n.T(l, "today.replace")); if __e != nil { return }
									__e = __c.Init("select"); if __e != nil { return }
									{
//line editor.gox:260
										__e = __c.Set("class", "lang-select"); if __e != nil { return }
//line editor.gox:260
										__e = __c.Modify(doors.AChange{On: s.editReplace(edit, cat, target, i)}); if __e != nil { return }
										__e = __c.Submit(); if __e != nil { return }
//line editor.gox:260
										__e = __c.Any(s.exOptions(entries, l, it.ID)); if __e != nil { return }
									}
									__e = __c.Close(); if __e != nil { return }
								}
								__e = __c.Close(); if __e != nil { return }
								__e = __c.Init("label"); if __e != nil { return }
								{
									__e = __c.Submit(); if __e != nil { return }
//line editor.gox:262
									__e = __c.Many(i18n.T(l, amountLabel), " · ", unitWord(l, shown.Unit, shown.PerSide)); if __e != nil { return }
									__e = __c.InitVoid("input"); if __e != nil { return }
									{
//line editor.gox:263
										__e = __c.Set("type", "hidden"); if __e != nil { return }
//line editor.gox:263
										__e = __c.Set("form", "program-editor-save"); if __e != nil { return }
//line editor.gox:263
										__e = __c.Set("name", "target"); if __e != nil { return }
//line editor.gox:263
										__e = __c.Set("value", target); if __e != nil { return }
									}
									__e = __c.Submit(); if __e != nil { return }
									__e = __c.InitVoid("input"); if __e != nil { return }
									{
//line editor.gox:264
										__e = __c.Set("type", "hidden"); if __e != nil { return }
//line editor.gox:264
										__e = __c.Set("form", "program-editor-save"); if __e != nil { return }
//line editor.gox:264
										__e = __c.Set("name", "day"); if __e != nil { return }
//line editor.gox:264
										__e = __c.Set("value", edit.Get().Day); if __e != nil { return }
									}
									__e = __c.Submit(); if __e != nil { return }
									__e = __c.InitVoid("input"); if __e != nil { return }
									{
//line editor.gox:265
										__e = __c.Set("type", "hidden"); if __e != nil { return }
//line editor.gox:265
										__e = __c.Set("form", "program-editor-save"); if __e != nil { return }
//line editor.gox:265
										__e = __c.Set("name", "index"); if __e != nil { return }
//line editor.gox:265
										__e = __c.Set("value", i); if __e != nil { return }
									}
									__e = __c.Submit(); if __e != nil { return }
									__e = __c.InitVoid("input"); if __e != nil { return }
									{
//line editor.gox:266
										__e = __c.Set("type", "hidden"); if __e != nil { return }
//line editor.gox:266
										__e = __c.Set("form", "program-editor-save"); if __e != nil { return }
//line editor.gox:266
										__e = __c.Set("name", "exercise"); if __e != nil { return }
//line editor.gox:266
										__e = __c.Set("value", it.ID); if __e != nil { return }
									}
									__e = __c.Submit(); if __e != nil { return }
									__e = __c.InitVoid("input"); if __e != nil { return }
									{
//line editor.gox:267
										__e = __c.Set("class", "text-input"); if __e != nil { return }
//line editor.gox:267
										__e = __c.Set("type", "number"); if __e != nil { return }
//line editor.gox:267
										__e = __c.Set("inputmode", "numeric"); if __e != nil { return }
//line editor.gox:267
										__e = __c.Set("form", "program-editor-save"); if __e != nil { return }
//line editor.gox:267
										__e = __c.Set("name", "amount"); if __e != nil { return }
										__e = __c.Set("required", true); if __e != nil { return }
//line editor.gox:267
										__e = __c.Set("min", "1"); if __e != nil { return }
//line editor.gox:267
										__e = __c.Set("max", "600"); if __e != nil { return }
//line editor.gox:267
										__e = __c.Set("value", it.Value); if __e != nil { return }
//line editor.gox:267
										__e = __c.Modify(doors.AChange{On: s.editSetValue(edit, target, i)}); if __e != nil { return }
									}
									__e = __c.Submit(); if __e != nil { return }
								}
								__e = __c.Close(); if __e != nil { return }
								__e = __c.Init("div"); if __e != nil { return }
								{
//line editor.gox:269
									__e = __c.Set("class", "editor-ops"); if __e != nil { return }
									__e = __c.Submit(); if __e != nil { return }
//line editor.gox:270
									__e = (doors.AClick{On: editorOrder(edit, target, i, -1)}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
										ctx := __c.Context(); _ = ctx
										__e = __c.Init("button"); if __e != nil { return }
										{
//line editor.gox:270
											__e = __c.Set("type", "button"); if __e != nil { return }
//line editor.gox:270
											__e = __c.Set("class", "btn small"); if __e != nil { return }
//line editor.gox:270
											__e = __c.Set("disabled", i == 0); if __e != nil { return }
											__e = __c.Submit(); if __e != nil { return }
//line editor.gox:270
											__e = __c.Any(icon("up", false)); if __e != nil { return }
//line editor.gox:270
											__e = __c.Any(i18n.T(l, "settings.move_up")); if __e != nil { return }
										}
										__e = __c.Close(); if __e != nil { return }
									return })); if __e != nil { return }
//line editor.gox:271
									__e = (doors.AClick{On: editorOrder(edit, target, i, 1)}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
										ctx := __c.Context(); _ = ctx
										__e = __c.Init("button"); if __e != nil { return }
										{
//line editor.gox:271
											__e = __c.Set("type", "button"); if __e != nil { return }
//line editor.gox:271
											__e = __c.Set("class", "btn small"); if __e != nil { return }
//line editor.gox:271
											__e = __c.Set("disabled", i + 1 == len(items)); if __e != nil { return }
											__e = __c.Submit(); if __e != nil { return }
//line editor.gox:271
											__e = __c.Any(icon("down", false)); if __e != nil { return }
//line editor.gox:271
											__e = __c.Any(i18n.T(l, "settings.move_down")); if __e != nil { return }
										}
										__e = __c.Close(); if __e != nil { return }
									return })); if __e != nil { return }
//line editor.gox:272
									__e = (doors.AClick{On: editorOrder(edit, target, i, 0)}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
										ctx := __c.Context(); _ = ctx
										__e = __c.Init("button"); if __e != nil { return }
										{
//line editor.gox:272
											__e = __c.Set("type", "button"); if __e != nil { return }
//line editor.gox:272
											__e = __c.Set("class", "btn small editor-remove"); if __e != nil { return }
//line editor.gox:272
											__e = __c.Set("disabled", len(items) < 2); if __e != nil { return }
											__e = __c.Submit(); if __e != nil { return }
//line editor.gox:272
											__e = __c.Any(i18n.T(l, "settings.remove")); if __e != nil { return }
										}
										__e = __c.Close(); if __e != nil { return }
									return })); if __e != nil { return }
								}
								__e = __c.Close(); if __e != nil { return }
								__e = __c.Init("details"); if __e != nil { return }
								{
									__e = __c.Submit(); if __e != nil { return }
									__e = __c.Init("summary"); if __e != nil { return }
									{
										__e = __c.Submit(); if __e != nil { return }
//line editor.gox:274
										__e = __c.Any(i18n.T(l, "settings.view")); if __e != nil { return }
									}
									__e = __c.Close(); if __e != nil { return }
//line editor.gox:274
									__e = __c.Any(s.exDetail(l, cat, it.ID)); if __e != nil { return }
								}
								__e = __c.Close(); if __e != nil { return }
							}
							__e = __c.Close(); if __e != nil { return }
						}
					}
					__e = __c.Close(); if __e != nil { return }
				}
			}
			__e = __c.Close(); if __e != nil { return }
			__e = __c.Init("select"); if __e != nil { return }
			{
//line editor.gox:280
				__e = __c.Set("class", "lang-select editor-add"); if __e != nil { return }
//line editor.gox:280
				__e = __c.Set("aria-label", i18n.T(l, "settings.add_exercise")); if __e != nil { return }
//line editor.gox:280
				__e = __c.Modify(doors.AChange{On: editorAdd(edit, cat, target)}); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.Init("option"); if __e != nil { return }
				{
//line editor.gox:281
					__e = __c.Set("value", ""); if __e != nil { return }
					__e = __c.Set("selected", true); if __e != nil { return }
					__e = __c.Set("disabled", true); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
					__e = __c.Text("＋ "); if __e != nil { return }
//line editor.gox:281
					__e = __c.Any(i18n.T(l, "settings.add_exercise")); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
//line editor.gox:282
				__e = __c.Any(s.exOptions(entries, l, "")); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
		}
		__e = __c.Close(); if __e != nil { return }
	return })
//line editor.gox:285
}

func editorOrder(edit doors.Source[editState], target string, i, delta int) func(context.Context, doors.RequestPointer) bool {
	update := editorListMutation(edit, target)
	return func(ctx context.Context, _ doors.RequestPointer) bool {
		update(ctx, func(st *editState, items []content.RItem) []content.RItem {
			j := i + delta
			if i < 0 || i >= len(items) || j < 0 || j >= len(items) { return items }
			if delta == 0 {
				if len(items) < 2 { return items }
				st.Open = ""
				return append(items[:i], items[i+1:]...)
			}
			items[i], items[j] = items[j], items[i]
			st.Open = target + ":" + strconv.Itoa(j)
			return items
		})
		return false
	}
}

func editorAdd(edit doors.Source[editState], cat catalog.Catalog, target string) func(context.Context, doors.RequestEvent[doors.ChangeEvent]) bool {
	update := editorListMutation(edit, target)
	return func(ctx context.Context, req doors.RequestEvent[doors.ChangeEvent]) bool {
		id := req.Event().Value
		def, ok := cat.Def(id)
		if !ok { return false }
		update(ctx, func(st *editState, items []content.RItem) []content.RItem {
			st.Open = target + ":" + strconv.Itoa(len(items))
			return append(items, content.RItem{ID: id, Unit: def.Unit, Value: content.DefaultValue(def.Unit),
				PerSide: def.PerSide, Slot: slotForTarget(target), Round: 1})
		})
		return false
	}
}
