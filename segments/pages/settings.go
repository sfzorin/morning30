package pages

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"morning30/assets"
	"morning30/internal/app"
	"morning30/internal/auth"
	"morning30/internal/brand"
	"morning30/internal/catalog"
	"morning30/internal/content"
	"morning30/internal/db"
	h "morning30/internal/htmlx"
	"morning30/internal/i18n"
)

// levelLabel formats the difficulty level as a percent (or the "base" word).
func levelLabel(l i18n.Lang, level int) string {
	if level == 0 {
		return i18n.T(l, "settings.level_base")
	}
	if level > 0 {
		return "+" + strconv.Itoa(level*10) + "%"
	}
	return strconv.Itoa(level*10) + "%"
}

// unitWord is the unit label shown next to an editable value.
func unitWord(l i18n.Lang, u content.Unit, perSide bool) string {
	var w string
	switch u {
	case content.Seconds:
		w = i18n.T(l, "workout.sec")
	case content.Breaths:
		w = i18n.T(l, "workout.breaths")
	default:
		w = i18n.T(l, "workout.x_reps")
	}
	if perSide {
		w += " /" + i18n.T(l, "workout.side")
	}
	return w
}

// clampDay clamps a day number to [1, n] (0 when n == 0).
func clampDay(d, n int) int {
	if n == 0 {
		return 0
	}
	if d < 1 {
		d = 1
	}
	if d > n {
		d = n
	}
	return d
}

// slotForTarget maps an editor section to the slot its items belong to.
func slotForTarget(target string) content.Slot {
	switch target {
	case "warmup", "day-warmup":
		return content.Warmup
	case "cooldown", "day-cooldown":
		return content.Cooldown
	default:
		return content.Main
	}
}

// editProgramList keeps every phase nonempty while editing its exercise sequence.
func editProgramList(p *content.Resolved, day int, target string, fn func([]content.RItem) []content.RItem) {
	switch target {
	case "warmup":
		if items := fn(p.Warmup); len(items) > 0 {
			p.Warmup = items
		}
	case "cooldown":
		if items := fn(p.Cooldown); len(items) > 0 {
			p.Cooldown = items
		}
	default:
		d := clampDay(day, len(p.Days))
		if d < 1 {
			return
		}
		switch target {
		case "day-warmup":
			base := p.WarmupFor(d - 1)
			items := fn(slices.Clone(base))
			if len(items) > 0 && !slices.Equal(items, base) {
				p.Days[d-1].Warmup = &items
			}
		case "day-cooldown":
			base := p.CooldownFor(d - 1)
			items := fn(slices.Clone(base))
			if len(items) > 0 && !slices.Equal(items, base) {
				p.Days[d-1].Cooldown = &items
			}
		default:
			if items := fn(p.Days[d-1].Items); len(items) > 0 {
				p.Days[d-1].Items = items
			}
		}
	}
}

func reminderTimes() []string {
	var out []string
	for m := 5 * 60; m <= 11*60; m += 15 {
		out = append(out, fmt.Sprintf("%02d:%02d", m/60, m%60))
	}
	return out
}

func reminderTexts(l i18n.Lang) map[string]string {
	return map[string]string{"title": i18n.T(l, "reminder.title"), "body": i18n.T(l, "reminder.body")}
}

// ---- /settings (Personal & Account settings) ----

func (s *server) handleSettingsGet(w http.ResponseWriter, r *http.Request, sess auth.Session) {
	s.renderSettingsScreen(w, r, sess, r.URL.Query().Get("err"), "")
}

func (s *server) renderSettingsScreen(w http.ResponseWriter, r *http.Request, sess auth.Session, errKey, profileErr string) {
	l := i18n.Lang(sess.Lang)
	confirm := r.URL.Query().Get("confirm")
	if confirm != "reset" && confirm != "delete" {
		confirm = ""
	}
	vm := sess.VoiceMode
	if vm == "" {
		vm = "normal"
	}

	var accountControls h.Node
	if sess.IsGuest {
		accountControls = h.A(h.Class("btn primary small"), h.Href("/register"), h.Data("swap", "push"), h.Text(i18n.T(l, "auth.register")))
	} else {
		emailLabel := sess.Email
		if emailLabel == "" {
			emailLabel = "Apple"
		}
		accountControls = h.Frag(
			h.Span(h.Class("email"), h.Text(emailLabel)),
			h.Form(
				h.Method("post"),
				h.Action("/logout"),
				h.Style("display:contents"),
				h.Button(h.Class("btn small"), h.Type("submit"), h.Text(i18n.T(l, "nav.logout"))),
			),
		)
	}

	var googleLinkNode h.Node
	if s.googleEnabled(r) {
		if sess.IsGuest {
			googleLinkNode = googleButton(l, false, true)
		} else if d := s.database(); d != nil {
			if linked, err := d.HasGoogleIdentity(r.Context(), sess.UserID); err == nil && !linked {
				googleLinkNode = googleButton(l, true, false)
			}
		}
	}

	var dangerNode h.Node
	if confirm == "" {
		dangerNode = h.Div(
			h.Class("danger-actions"),
			h.A(h.Class("btn danger small"), h.Href("/settings?confirm=reset"), h.Data("swap", "#reset-card"), h.DataFlag("noscroll", true), h.Text(i18n.T(l, "settings.reset"))),
			h.A(h.Class("btn danger small"), h.Href("/settings?confirm=delete"), h.Data("swap", "#reset-card"), h.DataFlag("noscroll", true), h.Text(i18n.T(l, "settings.delete_account"))),
		)
	} else {
		actionPath := "/settings/reset"
		swapAttr := h.Data("swap", "push")
		if confirm == "delete" {
			actionPath = "/settings/delete"
			swapAttr = h.Node{}
		}
		dangerNode = h.Div(
			h.Class("confirm-reset"),
			h.Span(h.Class("confirm-q"), h.Text(i18n.T(l, "settings."+confirm+"_confirm"))),
			h.Div(
				h.Class("confirm-actions"),
				h.Form(
					h.Method("post"),
					h.Action(actionPath),
					swapAttr,
					h.Style("display:contents"),
					h.Button(h.Class("btn danger small"), h.Type("submit"), h.Text(i18n.T(l, "settings."+confirm+"_yes"))),
				),
				h.A(h.Class("btn small"), h.Href("/settings"), h.Data("swap", "#reset-card"), h.DataFlag("noscroll", true), h.Text(i18n.T(l, "settings.cancel"))),
			),
		)
	}

	body := h.Main(
		h.Class("screen"),
		h.Section(
			h.Class("settings"),
			h.Div(
				h.Class("settings-head"),
				h.H1(h.Text(i18n.T(l, "settings.title"))),
				h.A(h.Class("quit"), h.Href("/"), h.Data("swap", "push"), h.AriaLabel(i18n.T(l, "nav.close")), icon("close", false)),
			),
			h.Section(
				h.ID("profile"),
				h.Attr("aria-labelledby", "profile-heading"),
				h.H2(h.Class("sgroup"), h.ID("profile-heading"), h.Text(i18n.T(l, "fitness.about"))),
				h.Div(
					h.Class("settings-card profile-card"),
					profileFormView(sess, profileErr),
				),
			),
			assessmentSectionView(l, sess.UserID),
			h.Form(
				h.Class("settings-card"),
				h.Method("post"),
				h.Action("/settings/update"),
				h.Data("autosave", "#settings-err"),
				h.Div(
					h.Class("srow"),
					h.Span(h.Text(i18n.T(l, "settings.voice"))),
					h.Select(
						h.Class("lang-select compact"),
						h.Name("voice"),
						h.AriaLabel(i18n.T(l, "settings.voice")),
						h.Option(h.Value("off"), h.Selected(vm == "off"), h.Text(i18n.T(l, "voice.off"))),
						h.Option(h.Value("min"), h.Selected(vm == "min"), h.Text(i18n.T(l, "voice.min"))),
						h.Option(h.Value("normal"), h.Selected(vm == "normal"), h.Text(i18n.T(l, "voice.normal"))),
						h.Option(h.Value("detailed"), h.Selected(vm == "detailed"), h.Text(i18n.T(l, "voice.detailed"))),
					),
				),
				h.Div(
					h.Class("srow hidden"),
					h.DataFlag("app-reminder", true),
					h.Span(h.Text(i18n.T(l, "settings.reminder"))),
					h.Select(
						h.Class("lang-select compact"),
						h.AriaLabel(i18n.T(l, "settings.reminder")),
						h.Option(h.Value(""), h.Text(i18n.T(l, "settings.reminder_off"))),
						h.Map(reminderTimes(), func(t string) h.Node {
							return h.Option(h.Value(t), h.Text(t))
						}),
					),
				),
			),
			h.DataScript("reminder", reminderTexts(l)),
			h.InlineScript(assets.AppBridge),
			h.H2(h.Class("sgroup"), h.Text(i18n.T(l, "settings.account"))),
			h.Div(
				h.Class("settings-card"),
				h.Div(
					h.Class("srow"),
					h.Span(h.Text(i18n.T(l, "settings.language"))),
					langSwitchView(sess, "/settings", false),
				),
				h.Form(
					h.Class("srow"),
					h.Method("post"),
					h.Action("/settings/update"),
					h.Data("autosave", "#settings-err"),
					h.Span(h.Text(i18n.T(l, "auth.name"))),
					h.Input(
						h.Class("text-input compact"),
						h.Type("text"),
						h.Name("name"),
						h.Attr("maxlength", "40"),
						h.Value(sess.Name),
						h.AriaLabel(i18n.T(l, "auth.name")),
					),
				),
				h.Div(
					h.Class("srow"),
					h.Span(h.Text(i18n.T(l, "settings.account"))),
					accountControls,
				),
				h.If(s.appleEnabled(r) && sess.IsGuest, appleButton(l, true)),
				googleLinkNode,
			),
			h.Div(
				h.Class("settings-card"),
				h.Div(h.Class("srow"), h.A(h.Class("row-link"), h.Href("/privacy?lang="+string(l)), h.Text(i18n.T(l, "app.privacy")))),
				h.Div(h.Class("srow"), h.A(h.Class("row-link"), h.Href("/support?lang="+string(l)), h.Text(i18n.T(l, "app.support")))),
				h.Div(h.Class("srow"), h.Span(h.Text(brand.Publisher)), h.A(h.Class("row-link"), h.Href("mailto:"+brand.Contact), h.Text(brand.Contact))),
			),
			h.Div(
				h.ID("reset-card"),
				h.Class("settings-card reset-card"),
				h.Div(h.Class("srow save-row"), dangerNode),
			),
			settingsErrNode(l, errKey),
		),
	)
	s.renderDoc(w, sess, i18n.T(l, "settings.title"), body)
}

func assessmentSectionView(l i18n.Lang, userID int64) h.Node {
	summary := fitnessSummary(l, userID)
	assessHref, assessLabel := "/test?from=settings", "fitness.retest"
	if summary.HasIndex || summary.Text != "" {
		assessHref, assessLabel = "/fitness?from=settings", "fitness.details"
	}

	var scoreLink h.Node
	if summary.HasIndex {
		scoreLink = h.A(
			h.Class("fit-index-scale"),
			h.Href("/fitness?from=settings"),
			h.AriaLabel(i18n.T(l, "fitness.assessment")+" · "+strconv.Itoa(summary.Index)+" "+i18n.T(l, "fitness.of100")),
			zoneScale(indexBar(summary.Index)),
		)
	} else if summary.Text != "" {
		scoreLink = h.A(
			h.Class("fit-score-link"),
			h.Href("/fitness?from=settings"),
			h.AriaLabel(i18n.T(l, "fitness.assessment")+" · "+summary.Text),
			h.Text(summary.Text),
			icon("next", false),
		)
	}

	return h.Section(
		h.ID("assessment"),
		h.Class("settings-card fit-assessment"),
		h.Attr("aria-labelledby", "assessment-heading"),
		h.Div(
			h.Class("fit-assess-head"),
			h.H2(h.ID("assessment-heading"), h.Text(i18n.T(l, "fitness.assessment"))),
			h.A(h.Class("btn primary small fit-test-start"), h.Href(assessHref), h.Text(i18n.T(l, assessLabel))),
		),
		scoreLink,
	)
}

func settingsErrNode(l i18n.Lang, errKey string) h.Node {
	if errKey == "" {
		return h.Div(h.ID("settings-err"))
	}
	return h.Div(
		h.ID("settings-err"),
		h.P(h.Class("err"), h.Role("alert"), h.Text(i18n.T(l, errKey))),
	)
}

func (s *server) handleSettingsProfile(w http.ResponseWriter, r *http.Request, sess auth.Session) {
	_ = r.ParseForm()
	errKey := saveProfileForm(sess.UserID, r.Form)
	if isSwap(r) {
		s.renderSettingsScreen(w, r, sess, "", errKey)
		return
	}
	if errKey != "" {
		redirect(w, r, "/settings?err="+errKey+"#profile")
		return
	}
	redirect(w, r, "/settings#profile")
}

// saveRestForUser persists one of the three rest durations and updates sess.Rest on success.
func saveRestForUser(sess *auth.Session, which string, v int) string {
	var p app.SettingsPatch
	switch which {
	case "warmup":
		p.RestWarmup = &v
	case "main":
		p.RestMain = &v
	default:
		p.RestCooldown = &v
	}
	st, err := app.UpdateSettings(sess.UserID, p)
	if err != nil {
		return "settings.save_failed"
	}
	sess.Rest = st.RestMain
	return ""
}

// saveSettingForUser persists voice mode or display name and updates sess on success.
func saveSettingForUser(sess *auth.Session, which, val string) string {
	var p app.SettingsPatch
	switch which {
	case "voice":
		p.VoiceMode = &val
	default:
		p.Name = &val
	}
	st, err := app.UpdateSettings(sess.UserID, p)
	if err != nil {
		return "settings.save_failed"
	}
	sess.Name = st.Name
	sess.VoiceMode = st.VoiceMode
	sess.Voice = st.VoiceMode != "off"
	return ""
}

func (s *server) handleSettingsUpdate(w http.ResponseWriter, r *http.Request, sess auth.Session) {
	_ = r.ParseForm()
	errKey := ""

	if r.Form.Has("voice") {
		if e := saveSettingForUser(&sess, "voice", r.FormValue("voice")); e != "" {
			errKey = e
		}
	}
	if r.Form.Has("name") {
		if e := saveSettingForUser(&sess, "name", r.FormValue("name")); e != "" {
			errKey = e
		}
	}
	if r.Form.Has("level") {
		if lv, err := strconv.Atoi(r.FormValue("level")); err == nil {
			if lv < -3 {
				lv = -3
			}
			if lv > 3 {
				lv = 3
			}
			if err := app.DB.SetLevel(sess.UserID, lv); err != nil {
				errKey = "settings.save_failed"
			} else {
				sess.Level = lv
			}
		}
	}
	if r.Form.Has("rounds") {
		if v, err := strconv.Atoi(r.FormValue("rounds")); err == nil {
			if _, err := app.UpdateSettings(sess.UserID, app.SettingsPatch{Rounds: &v}); err != nil {
				errKey = "settings.save_failed"
			}
		}
	}
	for _, pair := range [][2]string{{"rest_warmup", "warmup"}, {"rest_main", "main"}, {"rest_cooldown", "cooldown"}} {
		if r.Form.Has(pair[0]) {
			if v, err := strconv.Atoi(r.FormValue(pair[0])); err == nil {
				if e := saveRestForUser(&sess, pair[1], v); e != "" {
					errKey = e
				}
			}
		}
	}

	fromProgram := r.FormValue("screen") == "program"
	if isSwap(r) {
		if fromProgram {
			s.renderProgramSettingsScreen(w, sess, false, errKey)
		} else {
			s.renderSettingsScreen(w, r, sess, errKey, "")
		}
		return
	}
	dest := "/settings"
	if fromProgram {
		dest = "/program"
	}
	if errKey != "" {
		dest += "?err=" + errKey
	}
	redirect(w, r, dest)
}

func (s *server) handleSettingsReset(w http.ResponseWriter, r *http.Request, sess auth.Session) {
	_ = app.DB.ResetProgress(sess.UserID)
	redirect(w, r, "/")
}

func (s *server) handleSettingsDelete(w http.ResponseWriter, r *http.Request, sess auth.Session) {
	if err := app.DB.DeleteUser(sess.UserID); err != nil {
		redirect(w, r, "/settings?err=settings.save_failed")
		return
	}
	s.handleLogoutPost(w, r)
}

// ---- /program (Current Program Settings) ----

func (s *server) handleProgramSettingsGet(w http.ResponseWriter, r *http.Request, sess auth.Session) {
	renaming := r.URL.Query().Get("rename") == "1"
	errKey := r.URL.Query().Get("err")
	s.renderProgramSettingsScreen(w, sess, renaming, errKey)
}

func (s *server) renderProgramSettingsScreen(w http.ResponseWriter, sess auth.Session, renaming bool, errKey string) {
	l := i18n.Lang(sess.Lang)
	restW, restM, restC := app.DB.Rests(sess.UserID)
	rests := (content.Rests{Warmup: restW, Main: restM, Cooldown: restC}).Normalize()
	prog := app.UserProgram(sess.UserID)
	level := app.DB.GetLevel(sess.UserID)
	rounds := app.DB.GetRounds(sess.UserID)
	curDay := app.CurrentDay(sess.UserID)
	cycleNo := app.CurrentPosition(sess.UserID)/content.TotalDays + 1
	dayCount := len(app.UserWorkout(sess.UserID, curDay).Items)
	secTpl := strings.Replace(i18n.Tf(l, "fmt.sec", 999999), "999999", "{v}", 1)

	var nameBlock h.Node
	if renaming {
		nameBlock = h.Form(
			h.Class("prog-name"),
			h.Method("post"),
			h.Action("/program/rename"),
			h.Data("swap", "replace"),
			h.DataFlag("noscroll", true),
			h.Input(
				h.Class("text-input prog-name-input"),
				h.Type("text"),
				h.Name("name"),
				h.AttrInt("maxlength", app.ProgramNameMax),
				h.Value(app.ProgramTitle(sess.UserID, sess.Lang)),
				h.AriaLabel(i18n.T(l, "programs.rename")),
				h.Autofocus(true),
				h.Data("autosubmit", ".app-lang"),
			),
		)
	} else {
		nameBlock = h.Div(
			h.Class("prog-name"),
			h.H2(h.Class("sgroup"), h.Text(app.ProgramTitle(sess.UserID, sess.Lang))),
			h.A(
				h.Class("icon-mini"),
				h.Href("/program?rename=1"),
				h.Data("swap", "replace"),
				h.DataFlag("noscroll", true),
				h.AriaLabel(i18n.T(l, "programs.rename")),
				icon("edit", false),
			),
		)
	}

	body := h.Main(
		h.Class("screen"),
		h.Section(
			h.Class("settings"),
			h.Div(
				h.Class("settings-head"),
				h.A(h.Class("back"), h.Href("/"), h.Data("swap", "push"), h.AriaLabel(i18n.T(l, "nav.home")), icon("back", false)),
				h.H1(h.Text(i18n.T(l, "program.mine"))),
				h.A(h.Class("icon-btn mine-add"), h.Href("/programs"), h.Data("swap", "push"), h.AriaLabel(i18n.T(l, "home.add_program")), icon("plus", false)),
			),
			mineProgramsView(sess, l, curDay, cycleNo),
			nameBlock,
			h.Form(
				h.Class("settings-card"),
				h.Method("post"),
				h.Action("/settings/update"),
				h.Data("autosave", "#settings-err"),
				h.Input(h.Type("hidden"), h.Name("screen"), h.Value("program")),
				h.If(!prog.FixedDifficulty, h.Div(
					h.Class("srow col"),
					h.Div(
						h.Class("row-between"),
						h.Span(h.Text(i18n.T(l, "settings.difficulty"))),
						h.Output(h.Class("rest-out"), h.Text(levelLabel(l, level))),
					),
					h.Input(
						h.Type("range"),
						h.Name("level"),
						h.Attr("min", "-3"),
						h.Attr("max", "3"),
						h.Attr("step", "1"),
						h.AttrInt("value", level),
						h.AriaLabel(i18n.T(l, "settings.difficulty")),
						h.Data("level-base", i18n.T(l, "settings.level_base")),
					),
				)),
				h.Div(
					h.Class("srow col"),
					h.Div(
						h.Class("row-between"),
						h.Span(h.Text(i18n.T(l, "settings.rounds"))),
						h.Output(h.Class("rest-out"), h.Int(rounds)),
					),
					h.Input(
						h.Type("range"),
						h.Name("rounds"),
						h.AttrInt("min", content.RoundsMin),
						h.AttrInt("max", content.RoundsMax),
						h.Attr("step", "1"),
						h.AttrInt("value", rounds),
						h.AriaLabel(i18n.T(l, "settings.rounds")),
						h.Data("unit-tpl", "{v}"),
					),
				),
				h.Div(
					h.Class("srow col"),
					h.Div(
						h.Class("row-between"),
						h.Span(h.Text(i18n.T(l, "settings.rest_warmup"))),
						h.Output(h.Class("rest-out"), h.Text(i18n.Tf(l, "fmt.sec", rests.Warmup))),
					),
					h.Input(
						h.Type("range"),
						h.Name("rest_warmup"),
						h.Attr("min", "0"),
						h.AttrInt("max", content.RestMax),
						h.Attr("step", "5"),
						h.AttrInt("value", rests.Warmup),
						h.AriaLabel(i18n.T(l, "settings.rest_warmup")),
						h.Data("unit-tpl", secTpl),
					),
				),
				h.Div(
					h.Class("srow col"),
					h.Div(
						h.Class("row-between"),
						h.Span(h.Text(i18n.T(l, "settings.rest_main"))),
						h.Output(h.Class("rest-out"), h.Text(i18n.Tf(l, "fmt.sec", rests.Main))),
					),
					h.Input(
						h.Type("range"),
						h.Name("rest_main"),
						h.AttrInt("min", content.MainRestMin),
						h.AttrInt("max", content.RestMax),
						h.Attr("step", "5"),
						h.AttrInt("value", rests.Main),
						h.AriaLabel(i18n.T(l, "settings.rest_main")),
						h.Data("unit-tpl", secTpl),
					),
				),
				h.Div(
					h.Class("srow col"),
					h.Div(
						h.Class("row-between"),
						h.Span(h.Text(i18n.T(l, "settings.rest_cooldown"))),
						h.Output(h.Class("rest-out"), h.Text(i18n.Tf(l, "fmt.sec", rests.Cooldown))),
					),
					h.Input(
						h.Type("range"),
						h.Name("rest_cooldown"),
						h.Attr("min", "0"),
						h.AttrInt("max", content.RestMax),
						h.Attr("step", "5"),
						h.AttrInt("value", rests.Cooldown),
						h.AriaLabel(i18n.T(l, "settings.rest_cooldown")),
						h.Data("unit-tpl", secTpl),
					),
				),
			),
			h.H2(h.Class("sgroup"), h.Text(i18n.T(l, "program.exercises"))),
			h.Div(
				h.Class("settings-card"),
				h.Div(h.Class("srow"), h.A(h.Class("row-link"), h.Href("/coach"), h.Data("swap", "push"), h.Span(h.Text(i18n.T(l, "coach.title"))), h.Span(h.Class("row-value"), icon("next", false)))),
				h.Div(h.Class("srow"), h.A(h.Class("row-link"), h.Href("/today"), h.Data("swap", "push"), h.Span(h.Text(i18n.T(l, "program.day_list"))), h.Span(h.Class("row-value"), h.Text(strconv.Itoa(dayCount)+" "), icon("next", false)))),
				h.Div(h.Class("srow"), h.A(h.Class("row-link"), h.Href("/editor"), h.Span(h.Text(i18n.T(l, "program.editor"))), h.Span(h.Class("row-value"), icon("next", false)))),
				h.Div(h.Class("srow"), h.A(h.Class("row-link"), h.Href("/library"), h.Data("swap", "push"), h.Span(h.Text(i18n.T(l, "library.title"))), h.Span(h.Class("row-value"), icon("next", false)))),
				h.Div(h.Class("srow"), h.A(h.Class("row-link"), h.Href("/api/program/workout.json"), h.Attr("download", "workout.json"), h.Span(h.Text(i18n.T(l, "program.download"))))),
			),
			settingsErrNode(l, errKey),
		),
	)
	s.renderDoc(w, sess, i18n.T(l, "program.mine"), body)
}

func mineProgramsView(sess auth.Session, l i18n.Lang, curDay, cycleNo int) h.Node {
	selected := app.SelectedPrograms(sess.UserID)
	hasCurrent := false
	for _, p := range selected {
		hasCurrent = hasCurrent || p.Current
	}
	where := i18n.Tf(l, "fmt.day_cycle", curDay, cycleNo)

	rows := []h.Node{h.Class("settings-card mine")}
	if !hasCurrent {
		rows = append(rows, h.Div(
			h.Class("srow"),
			h.Div(
				h.Class("mine-row on"),
				h.Span(h.Class("mine-name"), h.Text(app.ProgramTitle(sess.UserID, sess.Lang))),
				h.Span(h.Class("row-value"), h.Text(where)),
				icon("check", false),
			),
		))
	}
	for _, p := range selected {
		if p.Current {
			rows = append(rows, h.Div(
				h.Class("srow"),
				h.Div(
					h.Class("mine-row on"),
					h.Span(h.Class("mine-name"), h.Text(p.Name)),
					h.Span(h.Class("row-value"), h.Text(where)),
					icon("check", false),
				),
			))
		} else {
			rows = append(rows, h.Div(
				h.Class("srow"),
				h.Form(
					h.Method("post"),
					h.Action("/programs/select"),
					h.Data("swap", "push"),
					h.Style("display:contents"),
					h.Input(h.Type("hidden"), h.Name("id"), h.Value(strconv.FormatInt(p.ID, 10))),
					h.Input(h.Type("hidden"), h.Name("next"), h.Value("/")),
					h.Button(
						h.Class("mine-row"),
						h.Type("submit"),
						h.Span(h.Class("mine-name"), h.Text(p.Name)),
						h.Span(h.Class("row-value"), h.Text(i18n.Tf(l, "fmt.on_day", p.Day))),
						h.Span(h.Class("mine-tick")),
					),
				),
			))
		}
	}
	return h.Div(rows...)
}

func (s *server) handleProgramRename(w http.ResponseWriter, r *http.Request, sess auth.Session) {
	_ = r.ParseForm()
	_ = app.RenameProgram(sess.UserID, r.FormValue("name"))
	redirect(w, r, "/program")
}

// importProgramRaw validates and imports a program JSON string.
func importProgramRaw(userID int64, raw string, parseErr error) (string, bool) {
	if parseErr != nil {
		return "settings.import_failed", false
	}
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || app.ImportProgram(userID, trimmed) != nil {
		return "settings.import_failed", false
	}
	return "", true
}

func (s *server) handleProgramImport(w http.ResponseWriter, r *http.Request, sess auth.Session) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	parseErr := r.ParseForm()
	raw := r.FormValue("progjson")
	if errKey, ok := importProgramRaw(sess.UserID, raw, parseErr); !ok {
		s.renderEditorWithImportError(w, sess, raw, errKey)
		return
	}
	redirect(w, r, "/editor")
}

func (s *server) handleProgramDownload(w http.ResponseWriter, _ *http.Request, sess auth.Session) {
	prog := app.UserProgram(sess.UserID)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="workout.json"`)
	_, _ = w.Write([]byte(prog.Marshal()))
}

// ---- /settings/exercises (Custom Exercises & Exercise JSON Inspector) ----

func (s *server) handleCustomExercisesGet(w http.ResponseWriter, r *http.Request, sess auth.Session) {
	l := i18n.Lang(sess.Lang)
	cat := app.UserCatalog(sess.UserID)
	entries := cat.List(l)
	selID := r.URL.Query().Get("ex")
	if selID == "" {
		selID = "W01"
		if len(entries) > 0 {
			selID = entries[0].ID
		}
	}
	poseList, _ := app.ActiveExercisePoses()
	if poseList == nil {
		poseList = []db.Pose{}
	}

	_, builtin := content.Get(selID)
	curPoses := cat.PoseIDs(selID)
	poseA, poseB := "", ""
	if len(curPoses) > 0 {
		poseA = curPoses[0]
	}
	if len(curPoses) > 1 {
		poseB = curPoses[1]
	}
	sex := app.DB.GetSex(sess.UserID)
	thumbs := app.ExerciseFrames(cat, selID, sex)

	body := h.Main(
		h.Class("screen"),
		h.Section(
			h.Class("settings"),
			h.Div(
				h.Class("settings-head"),
				h.A(h.Class("back"), h.Href("/settings"), h.Data("swap", "push"), h.AriaLabel(i18n.T(l, "nav.close")), icon("back", false)),
				h.H1(h.Text(i18n.T(l, "settings.custom_exercises"))),
			),
			h.Div(
				h.Class("settings-card"),
				h.Form(
					h.Class("srow"),
					h.Method("get"),
					h.Action("/settings/exercises"),
					h.Data("swap", ".app-lang"),
					h.Data("history", "replace"),
					h.DataFlag("noscroll", true),
					h.Span(h.Text(i18n.T(l, "settings.exercise"))),
					h.Select(
						h.Class("lang-select compact"),
						h.Name("ex"),
						h.Data("autosubmit", ".app-lang"),
						exOptionsView(entries, l, selID),
					),
				),
				exDetailView(l, cat, selID),
				h.Div(
					h.Class("pose-preview"),
					h.Map(thumbs, func(u string) h.Node {
						return h.Img(h.Class("pose-thumb"), h.Src(u), h.Attr("alt", ""))
					}),
				),
				h.If(!builtin, h.Form(
					h.Method("post"),
					h.Action("/settings/exercises/poses"),
					h.Class("ex-import-form"),
					h.Data("swap", "replace"),
					h.DataFlag("noscroll", true),
					h.Input(h.Type("hidden"), h.Name("pose_ex"), h.Value(selID)),
					h.Div(
						h.Class("srow col"),
						h.Span(h.Text(i18n.T(l, "settings.pose_a"))),
						h.Select(h.Class("lang-select compact"), h.Name("pose_a"), poseOptionsView(poseList, poseA, i18n.T(l, "settings.pose_none"))),
					),
					h.Div(
						h.Class("srow col"),
						h.Span(h.Text(i18n.T(l, "settings.pose_b"))),
						h.Select(h.Class("lang-select compact"), h.Name("pose_b"), poseOptionsView(poseList, poseB, i18n.T(l, "settings.pose_none"))),
					),
					h.Button(h.Class("btn primary small"), h.Type("submit"), h.Text(i18n.T(l, "settings.pose_save"))),
				)),
				h.Form(
					h.Method("post"),
					h.Action("/settings/exercises/create"),
					h.Class("ex-import-form"),
					h.Data("swap", "replace"),
					h.Div(
						h.Class("srow col"),
						h.Span(h.Text(i18n.T(l, "settings.new_exercise"))),
						h.Input(h.Class("text-input compact"), h.Name("ex_id"), h.Type("text"), h.Attr("maxlength", "12"), h.Placeholder("X01")),
						h.Input(h.Class("text-input compact"), h.Name("ex_name"), h.Type("text"), h.Attr("maxlength", "60"), h.Placeholder(i18n.T(l, "settings.exercise"))),
					),
					h.Div(
						h.Class("srow col"),
						h.Span(h.Text(i18n.T(l, "settings.pose_a"))),
						h.Select(h.Class("lang-select compact"), h.Name("ex_pose_a"), poseOptionsView(poseList, "", i18n.T(l, "settings.pose_none"))),
					),
					h.Div(
						h.Class("srow col"),
						h.Span(h.Text(i18n.T(l, "settings.pose_b"))),
						h.Select(h.Class("lang-select compact"), h.Name("ex_pose_b"), poseOptionsView(poseList, "", i18n.T(l, "settings.pose_none"))),
					),
					h.Div(
						h.Class("srow"),
						h.Span(h.Text(i18n.T(l, "settings.figure"))),
						h.Select(
							h.Class("lang-select compact"),
							h.Name("ex_figure"),
							h.Map(entries, func(e catalog.Entry) h.Node {
								return h.Option(h.Value(e.ID), h.Text(e.Name))
							}),
						),
					),
					h.Div(
						h.Class("srow"),
						h.Select(
							h.Class("lang-select compact"),
							h.Name("ex_slot"),
							h.Option(h.Value("warmup"), h.Text(i18n.T(l, "workout.warmup"))),
							h.Option(h.Value("main"), h.Selected(true), h.Text(i18n.T(l, "workout.main"))),
							h.Option(h.Value("cooldown"), h.Text(i18n.T(l, "workout.cooldown"))),
						),
						h.Select(
							h.Class("lang-select compact"),
							h.Name("ex_unit"),
							h.Option(h.Value("reps"), h.Text(i18n.T(l, "workout.x_reps"))),
							h.Option(h.Value("seconds"), h.Text(i18n.T(l, "workout.sec"))),
							h.Option(h.Value("breaths"), h.Text(i18n.T(l, "workout.breaths"))),
						),
						h.Label(h.Input(h.Type("checkbox"), h.Name("ex_perside"), h.Value("1")), h.Text(" "+i18n.T(l, "workout.side"))),
						h.Button(h.Class("btn primary small"), h.Type("submit"), h.Text(i18n.T(l, "settings.add_exercise"))),
					),
				),
				h.Div(
					h.Class("srow"),
					h.Span(h.Text(i18n.T(l, "settings.download"))),
					h.A(
						h.Class("btn small"),
						h.Href("/api/exercises/"+selID+"/workout.json"),
						h.Attr("download", selID+".json"),
						h.Text(selID+".json"),
					),
				),
				h.Form(
					h.Method("post"),
					h.Action("/settings/exercises/import"),
					h.Class("ex-import-form"),
					h.Data("swap", "replace"),
					h.Textarea(h.Class("ex-import"), h.Name("exjson"), h.Attr("rows", "3"), h.Placeholder(i18n.T(l, "settings.paste_json"))),
					h.Div(
						h.Class("srow ex-import-row"),
						h.Input(h.Class("ex-file"), h.Type("file"), h.Attr("accept", ".json,application/json")),
						h.Button(h.Class("btn primary small"), h.Type("submit"), h.Text(i18n.T(l, "settings.import"))),
					),
				),
				h.InlineScript(assets.ExUpload),
			),
		),
	)
	s.renderDoc(w, sess, i18n.T(l, "settings.custom_exercises"), body)
}

func exDetailView(l i18n.Lang, cat catalog.Catalog, id string) h.Node {
	d, _ := cat.Detail(l, id)
	return h.Div(
		h.Class("ex-detail"),
		h.Div(h.Class("ex-detail-name"), h.Text(cat.Name(l, id))),
		h.If(d.Desc != "", h.P(h.Class("ex-detail-desc"), h.Text(d.Desc))),
		h.If(len(d.HowTo) > 0, h.Div(
			h.Class("ex-detail-sec"),
			h.El("h4", h.Text(i18n.T(l, "info.how"))),
			h.Ol(h.Map(d.HowTo, func(x string) h.Node { return h.Li(h.Text(x)) })),
		)),
		h.If(len(d.Correct) > 0, h.Div(
			h.Class("ex-detail-sec"),
			h.El("h4", h.Text(i18n.T(l, "info.correct"))),
			h.Ul(h.Map(d.Correct, func(x string) h.Node { return h.Li(h.Text(x)) })),
		)),
		h.If(len(d.Wrong) > 0, h.Div(
			h.Class("ex-detail-sec"),
			h.El("h4", h.Text(i18n.T(l, "info.wrong"))),
			h.Ul(h.Map(d.Wrong, func(x string) h.Node { return h.Li(h.Text(x)) })),
		)),
		h.If(d.Breathing != "", h.Div(
			h.Class("ex-detail-sec"),
			h.El("h4", h.Text(i18n.T(l, "info.breathing"))),
			h.P(h.Text(d.Breathing)),
		)),
		h.If(d.Safety != "", h.Div(
			h.Class("ex-detail-sec"),
			h.El("h4", h.Text(i18n.T(l, "info.warning"))),
			h.P(h.Text(d.Safety)),
		)),
	)
}

func exOptionsView(entries []catalog.Entry, l i18n.Lang, cur string) h.Node {
	return h.Frag(
		exGroupView(entries, l, cur, "warmup", "workout.warmup"),
		exGroupView(entries, l, cur, "main", "workout.main"),
		exGroupView(entries, l, cur, "cooldown", "workout.cooldown"),
	)
}

func exGroupView(entries []catalog.Entry, l i18n.Lang, cur, slot, labelKey string) h.Node {
	var opts []h.Node
	opts = append(opts, h.Attr("label", i18n.T(l, labelKey)))
	for _, e := range entries {
		if e.Slot == slot {
			opts = append(opts, h.Option(h.Value(e.ID), h.Selected(e.ID == cur), h.Text(e.Name)))
		}
	}
	return h.El("optgroup", opts...)
}

func poseOptionsView(poses []db.Pose, cur, noneLabel string) h.Node {
	opts := make([]h.Node, 0, len(poses)+1)
	opts = append(opts, h.Option(h.Value(""), h.Text(noneLabel)))
	for _, p := range poses {
		lab := p.ID
		if p.Label != "" {
			lab = p.Label + " (" + p.ID + ")"
		}
		if p.Kind != "" {
			lab = p.Kind + " · " + lab
		}
		opts = append(opts, h.Option(h.Value(p.ID), h.Selected(p.ID == cur), h.Text(lab)))
	}
	return h.Frag(opts...)
}

func (s *server) handleExercisesPoses(w http.ResponseWriter, r *http.Request, sess auth.Session) {
	_ = r.ParseForm()
	id := strings.TrimSpace(r.FormValue("pose_ex"))
	if id != "" {
		_ = app.AssignExercisePoses(sess.UserID, id, []string{r.FormValue("pose_a"), r.FormValue("pose_b")})
	}
	redirect(w, r, "/settings/exercises?ex="+id)
}

func (s *server) handleExercisesCreate(w http.ResponseWriter, r *http.Request, sess auth.Session) {
	_ = r.ParseForm()
	id := strings.TrimSpace(r.FormValue("ex_id"))
	name := strings.TrimSpace(r.FormValue("ex_name"))
	if id == "" || name == "" {
		redirect(w, r, "/settings/exercises")
		return
	}
	fig := content.FigureKey(r.FormValue("ex_figure"), id)
	if _, ok := content.Get(fig); !ok {
		fig = "P08"
	}
	slot := r.FormValue("ex_slot")
	switch content.Slot(slot) {
	case content.Warmup, content.Main, content.Cooldown:
	default:
		slot = string(content.Main)
	}
	unit := r.FormValue("ex_unit")
	switch content.Unit(unit) {
	case content.Reps, content.Seconds, content.Breaths:
	default:
		unit = string(content.Reps)
	}
	perSide := r.FormValue("ex_perside") == "1" || r.FormValue("ex_perside") == "on"
	lang := string(i18n.Lang(sess.Lang))
	d := catalog.Doc{
		ID: id, Slot: slot, Unit: unit, PerSide: perSide,
		Difficulty: 2, SVG: fig, Poses: catalog.ClipPoses([]string{r.FormValue("ex_pose_a"), r.FormValue("ex_pose_b")}),
		Content: map[string]catalog.Loc{lang: {Name: name}, "en": {Name: name}},
	}
	if catalog.ValidDoc(d) {
		_ = app.SaveCustomExercise(sess.UserID, d)
	}
	redirect(w, r, "/settings/exercises?ex="+id)
}

func (s *server) handleExercisesImport(w http.ResponseWriter, r *http.Request, sess auth.Session) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if r.ParseForm() == nil {
		raw := strings.TrimSpace(r.FormValue("exjson"))
		var d catalog.Doc
		if raw != "" && json.Unmarshal([]byte(raw), &d) == nil {
			if app.SaveCustomExercise(sess.UserID, d) == nil && d.ID != "" {
				redirect(w, r, "/settings/exercises?ex="+d.ID)
				return
			}
		}
	}
	redirect(w, r, "/settings/exercises")
}

func (s *server) handleExerciseDownload(w http.ResponseWriter, r *http.Request, sess auth.Session) {
	id := r.PathValue("id")
	cat := app.UserCatalog(sess.UserID)
	doc, ok := cat.Doc(id)
	if !ok {
		s.handleNotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename=%q`, id+".json"))
	_, _ = w.Write(doc.Marshal())
}
