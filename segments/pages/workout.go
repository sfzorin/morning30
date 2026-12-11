package pages

import (
	"fmt"
	"net/http"
	"strconv"

	"morning30/assets"
	"morning30/internal/app"
	"morning30/internal/auth"
	"morning30/internal/catalog"
	"morning30/internal/content"
	h "morning30/internal/htmlx"
	"morning30/internal/i18n"
)

// playerRepl is the minimal data for a manual exercise replacement.
type playerRepl struct {
	ID        string             `json:"id"`
	Name      string             `json:"name"`
	Unit      string             `json:"unit"`
	Value     int                `json:"value"`
	Scale     bool               `json:"scale"`
	PerSide   bool               `json:"perSide"`
	SVG       string             `json:"svg"`
	Frames    []string           `json:"frames,omitempty"`
	Animation *app.ExerciseDemo  `json:"animation,omitempty"`
	Reaction  *catalog.Reaction  `json:"reaction,omitempty"`
	Hint      string             `json:"hint"`
	Warning   string             `json:"warning"`
}

type playerItem struct {
	ID        string            `json:"id"`
	Unit      string            `json:"unit"`
	Value     int               `json:"value"` // base (level-0) value; the client scales when Scale is true
	Scale     bool              `json:"scale"` // main exercises scale with the difficulty level
	Slot      string            `json:"slot"`
	PerSide   bool              `json:"perSide"`
	Round     int               `json:"round"`
	Rest      int               `json:"rest"`
	Name      string            `json:"name"`
	Hint      string            `json:"hint"`    // short on-screen cue (localized)
	Warning   string            `json:"warning"` // inline safety warning (localized)
	SVG       string            `json:"svg"`
	Frames    []string          `json:"frames,omitempty"`
	Animation *app.ExerciseDemo `json:"animation,omitempty"`
	Reaction  *catalog.Reaction `json:"reaction,omitempty"`
	// Detail card (canonical content).
	Desc      string   `json:"desc"`
	HowTo     []string `json:"howTo"`
	Correct   []string `json:"correct"`
	Wrong     []string `json:"wrong"`
	Breathing string   `json:"breathing"`
	Safety    string   `json:"safety"`
	// Non-blocking voice cues.
	VStart  string   `json:"vStart"`
	VMid    []string `json:"vMid"`
	VLast   string   `json:"vLast"`
	VFinish string   `json:"vFinish"`
	// Manual replacement (nil if none).
	Repl *playerRepl `json:"repl,omitempty"`
}

type playerPayload struct {
	UserID            int64             `json:"userId"`
	Position          int               `json:"position"`
	ProgramKey        string            `json:"programKey"`
	ProgramTitle      string            `json:"programTitle"` // for Apple Health / Health Connect
	ProgramKind       string            `json:"programKind"`  // strength | stretch
	EstSec            int               `json:"estSec"`
	ResumeKey         string            `json:"resumeKey"`
	RestartAt         string            `json:"restartAt,omitempty"`
	Day               int               `json:"day"`
	Lang              string            `json:"lang"`
	BCP47             string            `json:"bcp47"`
	Voice             bool              `json:"voice"`
	VoiceMode         string            `json:"voiceMode"`
	Name              string            `json:"name"`
	FixedDifficulty   bool              `json:"fixedDifficulty,omitempty"`
	SelfManagedSides  bool              `json:"selfManagedSides,omitempty"`
	SideChangeSeconds int               `json:"sideChangeSeconds"`
	Level             int               `json:"level"` // current difficulty level (−3..+3); the client scales main exercises
	Items             []playerItem      `json:"items"`
	Labels            map[string]string `json:"labels"`
	Cues              map[string]string `json:"cues"`
	Enc               []string          `json:"enc"`
}

func firstFrame(frames []string) string {
	if len(frames) == 0 {
		return ""
	}
	return frames[0]
}

// workoutPage renders the client-driven player for one day.
type workoutPage struct {
	sess auth.Session
	day  int
}

func (w workoutPage) clampDay() int {
	d := w.day
	if d < 1 {
		d = app.CurrentPosition(w.sess.UserID)%content.TotalDays + 1
	}
	if d > content.TotalDays {
		d = content.TotalDays
	}
	return d
}

// voiceFor returns the cues for an exercise. Exercises/languages with per-exercise
// content use those phrases; others fall back to the generic localized cues.
func (w workoutPage) voiceFor(l i18n.Lang, hasVoice bool, d content.Detail) (start string, mid []string, last, finish string) {
	if hasVoice {
		start, mid, last, finish = d.Voice.Start, d.Voice.Mid, d.Voice.Last, d.Voice.Finish
	}
	if start == "" {
		start = i18n.Cue(l, "go")
	}
	if finish == "" {
		finish = i18n.Cue(l, "well_done")
	}
	if last == "" {
		last = i18n.Cue(l, "five")
	}
	return
}

// replFor returns the manual-replacement item for an exercise (nil if none).
func (w workoutPage) replFor(l i18n.Lang, cat catalog.Catalog, sex, id string, value int) *playerRepl {
	ex, ok := cat.Def(id)
	if !ok || ex.Replacement == "" {
		return nil
	}
	rid := ex.Replacement
	r, ok := cat.Def(rid)
	if !ok {
		return nil
	}
	frames := app.ExerciseFrames(cat, rid, sex)
	return &playerRepl{
		ID:        rid,
		Name:      cat.Name(l, rid),
		Unit:      string(r.Unit),
		Value:     content.ConvertValue(ex.Unit, r.Unit, value),
		PerSide:   r.PerSide,
		SVG:       firstFrame(frames),
		Frames:    frames,
		Animation: app.ExerciseAnimation(cat, rid, sex),
		Reaction:  cat.Reaction(rid),
		Hint:      cat.Hint(l, rid),
		Warning:   cat.Warning(l, rid),
	}
}

// playerData is everything the client player needs.
func (w workoutPage) playerData() playerPayload {
	l := i18n.Lang(w.sess.Lang)
	day := w.clampDay()
	wk, level := app.UserWorkoutBase(w.sess.UserID, day) // base values; client scales by level
	cat := app.UserCatalog(w.sess.UserID)
	sex := app.DB.GetSex(w.sess.UserID)

	items := make([]playerItem, 0, len(wk.Items))
	for _, it := range wk.Items {
		id := it.ExerciseID
		scale := it.Slot == content.Main && !wk.FixedDifficulty
		d, _ := cat.Detail(l, id)
		vs, vm, vl, vf := w.voiceFor(l, cat.HasVoiceLang(l, id), d)
		repl := w.replFor(l, cat, sex, id, it.Value)
		if repl != nil {
			repl.Scale = scale
		}
		frames := app.ExerciseFrames(cat, id, sex)
		items = append(items, playerItem{
			ID:        id,
			Unit:      string(it.Unit),
			Value:     it.Value,
			Scale:     scale,
			Slot:      string(it.Slot),
			PerSide:   it.PerSide,
			Round:     it.Round,
			Rest:      it.Rest,
			Name:      cat.Name(l, id),
			Hint:      cat.Hint(l, id),
			Warning:   cat.Warning(l, id),
			SVG:       firstFrame(frames),
			Frames:    frames,
			Animation: app.ExerciseAnimation(cat, id, sex),
			Reaction:  cat.Reaction(id),
			Desc:      d.Desc,
			HowTo:     d.HowTo,
			Correct:   d.Correct,
			Wrong:     d.Wrong,
			Breathing: d.Breathing,
			Safety:    d.Safety,
			VStart:    vs,
			VMid:      vm,
			VLast:     vl,
			VFinish:   vf,
			Repl:      repl,
		})
	}

	labels := map[string]string{
		"warmup":           i18n.T(l, "workout.warmup"),
		"main":             i18n.T(l, "workout.main"),
		"cooldown":         i18n.T(l, "workout.cooldown"),
		"round":            i18n.T(l, "workout.round"),
		"rest":             i18n.T(l, "workout.rest"),
		"ready":            i18n.T(l, "workout.get_ready"),
		"next":             i18n.T(l, "workout.next"),
		"skip":             i18n.T(l, "workout.skip"),
		"prev":             i18n.T(l, "workout.prev"),
		"done":             i18n.T(l, "workout.done"),
		"sec":              i18n.T(l, "workout.sec"),
		"reps":             i18n.T(l, "workout.x_reps"),
		"breaths":          i18n.T(l, "workout.breaths"),
		"side":             i18n.T(l, "workout.side"),
		"per_side":         i18n.T(l, "workout.per_side"),
		"done_title":       i18n.T(l, "done.title"),
		"bravo":            i18n.T(l, "done.bravo"),
		"day_done":         i18n.T(l, "done.day_done"),
		"streak":           i18n.T(l, "done.streak"),
		"back_home":        i18n.T(l, "done.back_home"),
		"difficulty":       i18n.T(l, "settings.difficulty"),
		"harder":           i18n.T(l, "workout.harder"),
		"easier":           i18n.T(l, "workout.easier"),
		"resume_title":     i18n.T(l, "workout.resume_title"),
		"voice_allow":      i18n.T(l, "workout.voice_allow"),
		"voice_engine":     i18n.T(l, "workout.voice_engine"),
		"voice_failed":     i18n.T(l, "workout.voice_failed"),
		"resume":           i18n.T(l, "workout.resume"),
		"restart":          i18n.T(l, "workout.restart"),
		"saving":           i18n.T(l, "done.saving"),
		"save_pending":     i18n.T(l, "done.save_pending"),
		"save_retry":       i18n.T(l, "done.save_retry"),
		"save_unavailable": i18n.T(l, "done.save_unavailable"),
		"saved":            i18n.T(l, "done.saved"),
	}
	cues := map[string]string{
		"ready":          i18n.Cue(l, "ready"),
		"go":             i18n.Cue(l, "go"),
		"rest":           i18n.Cue(l, "rest"),
		"next":           i18n.Cue(l, "next"),
		"halfway":        i18n.Cue(l, "halfway"),
		"last":           i18n.Cue(l, "last"),
		"well_done":      i18n.Cue(l, "well_done"),
		"workout_end":    i18n.Cue(l, "workout_end"),
		"switch_side":    i18n.Cue(l, "switch_side"),
		"reaction_left":  i18n.Cue(l, "reaction_left"),
		"reaction_right": i18n.Cue(l, "reaction_right"),
		"next_ex":        i18n.Cue(l, "next_ex"),
		"reps":           i18n.Cue(l, "reps"),
		"seconds":        i18n.Cue(l, "seconds"),
		"avoid":          i18n.Cue(l, "avoid"),
	}
	enc := make([]string, 0, 20)
	for n := 0; n < 20; n++ {
		enc = append(enc, i18n.T(l, "enc."+strconv.Itoa(n)))
	}

	mode := w.sess.VoiceMode
	if mode == "" {
		mode = "normal"
	}
	position := app.CurrentPosition(w.sess.UserID)
	programKey := app.WorkoutProgramKey(w.sess.UserID)
	return playerPayload{
		UserID:            w.sess.UserID,
		Position:          position,
		ProgramKey:        programKey,
		ProgramTitle:      app.ProgramTitle(w.sess.UserID, w.sess.Lang),
		ProgramKind:       app.WorkoutKind(w.sess.UserID),
		EstSec:            wk.EstSec,
		ResumeKey:         fmt.Sprintf("%s:%d:%d", programKey, position, day),
		RestartAt:         app.CycleRestartAt(w.sess.UserID),
		Day:               day,
		Lang:              w.sess.Lang,
		BCP47:             i18n.BCP47(l),
		Voice:             w.sess.Voice,
		VoiceMode:         mode,
		Name:              w.sess.Name,
		Level:             level,
		FixedDifficulty:   wk.FixedDifficulty,
		SelfManagedSides:  wk.SelfManagedSides,
		SideChangeSeconds: content.SideChangeSeconds,
		Items:             items,
		Labels:            labels,
		Cues:              cues,
		Enc:               enc,
	}
}

func (w workoutPage) view() (string, h.Node) {
	l := i18n.Lang(w.sess.Lang)
	payload := w.playerData()
	day := w.clampDay()
	courseEnd := day == content.TotalDays
	startIndex, hadTest := app.LatestFitnessIndex(w.sess.UserID)
	homeClass := "btn primary back-home"
	if courseEnd {
		homeClass = "btn back-home"
	}

	node := h.Div(
		h.Class("player workout"),
		h.Div(
			h.Class("player-top"),
			h.A(h.Class("quit"), h.Href("/"), h.AriaLabel(i18n.T(l, "workout.quit")), icon("close", false)),
			h.Div(
				h.Class("player-heading"),
				h.B(h.Text(i18n.Tf(l, "fmt.day", day))),
				h.Div(h.Class("phase")),
				h.Output(h.Class("ex-index"), h.DirAttr("ltr"), h.Attr("aria-live", "off"), h.AriaLabel(i18n.T(l, "program.exercises"))),
			),
			h.Div(h.Class("pbar")),
		),
		h.Div(
			h.Class("stage"),
			h.Button(h.Class("ex-visual"), h.Type("button"), h.AriaLabel(i18n.T(l, "info.how")), h.Img(h.Class("ex-svg"), h.Attr("alt", ""))),
			h.Button(h.Class("ex-name"), h.Type("button")),
			h.Div(h.Class("ex-dose"), h.AriaHidden("true")),
			h.Div(
				h.Class("ex-readout"),
				h.Div(h.Class("side-change-cue hidden"), h.Role("status")),
				h.Div(
					h.Class("ex-dial"),
					h.Svg(
						h.Class("ex-ring hidden"),
						h.Attr("viewBox", "0 0 104 104"),
						h.AriaHidden("true"),
						h.Attr("focusable", "false"),
						h.Raw(`<circle class="ring-track" cx="52" cy="52" r="49"></circle>`+
							`<circle class="ring-arc" cx="52" cy="52" r="49" pathLength="100"></circle>`+
							`<g class="ring-head"><circle class="ring-glow" cx="101" cy="52" r="5.6"></circle><circle class="ring-dot" cx="101" cy="52" r="4.1"></circle></g>`),
					),
					h.Div(h.Class("ex-value")),
				),
				h.Div(h.Class("ex-each")),
			),
		),
		h.Div(
			h.Class("done-row"),
			h.Button(h.Class("ctl-done btn primary"), h.Type("button")),
		),
		h.Div(
			h.Class("controls"),
			h.Button(h.Class("ctl-prev btn"), h.Type("button")),
			h.Button(h.Class("ctl-skip btn"), h.Type("button")),
		),
		h.Div(
			h.Class("rest-overlay hidden"),
			h.Button(h.Class("rest-visual"), h.Type("button"), h.AriaLabel(i18n.T(l, "info.how")), h.Img(h.Class("rest-img"), h.Attr("alt", ""))),
			h.Button(h.Class("rest-name"), h.Type("button")),
			h.Div(h.Class("rest-next")),
			h.Div(
				h.Class("rest-mid"),
				h.Div(
					h.Class("rest-box"),
					h.Div(h.Class("rest-title")),
					h.Div(h.Class("rest-count")),
				),
			),
			h.Div(
				h.Class("lvl-row"),
				h.Button(h.Class("lvl-btn lvl-down"), h.Type("button"), h.AriaLabel(i18n.T(l, "workout.easier")), icon("minus", false)),
				h.Span(h.Class("lvl-label")),
				h.Button(h.Class("lvl-btn lvl-up"), h.Type("button"), h.AriaLabel(i18n.T(l, "workout.harder")), icon("plus", false)),
			),
			h.Div(
				h.Class("rest-actions"),
				h.Button(h.Class("rest-back btn"), h.Type("button")),
				h.Button(h.Class("rest-skip btn"), h.Type("button")),
			),
		),
		h.Div(
			h.Class("info-overlay hidden"),
			h.Role("dialog"),
			h.Attr("aria-modal", "true"),
			h.Attr("aria-labelledby", "exercise-info-title"),
			h.Div(
				h.Class("info-card"),
				h.Div(
					h.Class("info-head"),
					h.Button(h.Class("lib-back info-close"), h.Type("button"), h.AriaLabel(i18n.T(l, "info.close")), icon("back", false)),
					h.H2(h.Class("info-name"), h.ID("exercise-info-title")),
				),
				h.Div(h.Class("info-visual"), h.Img(h.Class("info-media"), h.Attr("alt", ""))),
				h.P(h.Class("info-desc")),
				h.Div(h.Class("info-sec info-how-sec"), h.H3(h.Text(i18n.T(l, "info.how"))), h.Ol(h.Class("info-how"))),
				h.Div(h.Class("info-sec info-correct-sec"), h.H3(h.Text(i18n.T(l, "info.correct"))), h.Ul(h.Class("info-correct"))),
				h.Div(h.Class("info-sec info-wrong-sec"), h.H3(h.Text(i18n.T(l, "info.wrong"))), h.Ul(h.Class("info-wrong"))),
				h.Div(h.Class("info-sec info-breathing-sec"), h.H3(h.Text(i18n.T(l, "info.breathing"))), h.P(h.Class("info-breathing"))),
				h.Div(h.Class("info-sec info-warn-sec"), h.H3(h.Text(i18n.T(l, "info.warning"))), h.P(h.Class("info-warn"))),
				h.Button(h.Class("info-replace btn"), h.Type("button"), h.Text(i18n.T(l, "info.replace"))),
			),
		),
		h.Div(
			h.Class("done-overlay hidden"),
			h.Div(
				h.Class("done-content"),
				h.Div(h.Class("applause"), trophyMark()),
				h.Div(h.Class("done-title")),
				h.Div(h.Class("done-enc")),
				h.Div(h.Class("done-streak")),
				h.If(courseEnd && hadTest, h.Div(h.Class("done-start"), h.Text(i18n.Tf(l, "fitness.start_index", startIndex)))),
				h.If(courseEnd, h.A(h.Class("btn primary retest"), h.Href("/test"), h.Text(i18n.T(l, "fitness.retest")))),
				h.A(h.Class(homeClass), h.Href("/"), h.Text(i18n.T(l, "done.back_home"))),
				h.A(h.Class("btn hidden"), h.DataFlag("health-export", true), h.Text(i18n.T(l, "done.health_connect"))),
			),
		),
		h.DataScript("payload", payload),
		h.InlineScript(assets.PersistentPlayer()),
	)
	return i18n.T(l, "app.name"), node
}

func (s *server) handleStartGet(w http.ResponseWriter, _ *http.Request, sess auth.Session) {
	title, body := (workoutPage{sess: sess, day: 0}).view()
	s.renderDoc(w, sess, title, body)
}

func (s *server) handleDayGet(w http.ResponseWriter, r *http.Request, sess auth.Session) {
	day, err := strconv.Atoi(r.PathValue("day"))
	if err != nil {
		s.handleNotFound(w, r)
		return
	}
	title, body := (workoutPage{sess: sess, day: day}).view()
	s.renderDoc(w, sess, title, body)
}
