// Managed by GoX v0.1.36

//line workout.gox:1
package pages

import (
	"fmt"
	"strconv"

	"morning30/assets"
	"morning30/internal/app"
	"morning30/internal/auth"
	"morning30/internal/catalog"
	"morning30/internal/content"
	"morning30/internal/i18n"
	"morning30/path"

	"github.com/doors-dev/doors"
	"github.com/doors-dev/gox"
)

// playerRepl is the minimal data for a manual exercise replacement.
type playerRepl struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Unit    string `json:"unit"`
	Value   int    `json:"value"`
	Scale   bool   `json:"scale"`
	PerSide bool     `json:"perSide"`
	SVG     string   `json:"svg"`
	Frames  []string `json:"frames,omitempty"`
	Animation *app.ExerciseDemo `json:"animation,omitempty"`
	Reaction *catalog.Reaction `json:"reaction,omitempty"`
	Hint    string   `json:"hint"`
	Warning string `json:"warning"`
}

type playerItem struct {
	ID      string `json:"id"`
	Unit    string `json:"unit"`
	Value   int    `json:"value"` // base (level-0) value; the client scales when Scale is true
	Scale   bool   `json:"scale"` // main exercises scale with the difficulty level
	Slot    string `json:"slot"`
	PerSide bool   `json:"perSide"`
	Round   int    `json:"round"`
	Rest    int    `json:"rest"`
	Name    string `json:"name"`
	Hint    string `json:"hint"`    // short on-screen cue (localized)
	Warning string   `json:"warning"` // inline safety warning (localized)
	SVG     string   `json:"svg"`
	Frames  []string `json:"frames,omitempty"`
	Animation *app.ExerciseDemo `json:"animation,omitempty"`
	Reaction *catalog.Reaction `json:"reaction,omitempty"`
	// Detail card (Russian canonical content).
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
	UserID    int64             `json:"userId"`
	Position  int               `json:"position"`
	ProgramKey string           `json:"programKey"`
	ProgramTitle string         `json:"programTitle"` // for Apple Health / Health Connect
	ProgramKind  string         `json:"programKind"`  // strength | stretch
	EstSec       int            `json:"estSec"`
	ResumeKey string            `json:"resumeKey"`
	RestartAt string            `json:"restartAt,omitempty"`
	Day       int               `json:"day"`
	Lang      string            `json:"lang"`
	BCP47     string            `json:"bcp47"`
	Voice     bool              `json:"voice"`
	VoiceMode string            `json:"voiceMode"`
	Name      string            `json:"name"`
	FixedDifficulty bool        `json:"fixedDifficulty,omitempty"`
	SelfManagedSides bool       `json:"selfManagedSides,omitempty"`
	SideChangeSeconds int       `json:"sideChangeSeconds"`
	Level     int               `json:"level"` // current difficulty level (−3..+3); the client scales main exercises
	Items     []playerItem      `json:"items"`
	Labels    map[string]string `json:"labels"`
	Cues      map[string]string `json:"cues"`
	Enc       []string          `json:"enc"`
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
	path doors.Source[path.Path]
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
		ID:      rid,
		Name:    cat.Name(l, rid),
		Unit:    string(r.Unit),
		Value:   content.ConvertValue(ex.Unit, r.Unit, value),
		PerSide: r.PerSide,
		SVG:     firstFrame(frames),
		Frames:  frames,
		Animation: app.ExerciseAnimation(cat, rid, sex),
		Reaction: cat.Reaction(rid),
		Hint:    cat.Hint(l, rid),
		Warning: cat.Warning(l, rid),
	}
}

// playerData is everything the client player needs. Doors JSON-encodes this
// into $data("payload") as an object (not a double-encoded string).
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
			Reaction: cat.Reaction(id),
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
		"warmup":     i18n.T(l, "workout.warmup"),
		"main":       i18n.T(l, "workout.main"),
		"cooldown":   i18n.T(l, "workout.cooldown"),
		"round":      i18n.T(l, "workout.round"),
		"rest":       i18n.T(l, "workout.rest"),
		"ready":      i18n.T(l, "workout.get_ready"),
		"next":       i18n.T(l, "workout.next"),
		"skip":       i18n.T(l, "workout.skip"),
		"prev":       i18n.T(l, "workout.prev"),
		"done":       i18n.T(l, "workout.done"),
		"sec":        i18n.T(l, "workout.sec"),
		"reps":       i18n.T(l, "workout.x_reps"),
		"breaths":    i18n.T(l, "workout.breaths"),
		"side":       i18n.T(l, "workout.side"),
		"per_side":   i18n.T(l, "workout.per_side"),
		"done_title": i18n.T(l, "done.title"),
		"bravo":      i18n.T(l, "done.bravo"),
		"day_done":   i18n.T(l, "done.day_done"),
		"streak":     i18n.T(l, "done.streak"),
		"back_home":  i18n.T(l, "done.back_home"),
		"difficulty": i18n.T(l, "settings.difficulty"),
		"harder":     i18n.T(l, "workout.harder"),
		"easier":     i18n.T(l, "workout.easier"),
		"resume_title": i18n.T(l, "workout.resume_title"),
		"voice_allow": i18n.T(l, "workout.voice_allow"),
		"voice_engine": i18n.T(l, "workout.voice_engine"),
		"voice_failed": i18n.T(l, "workout.voice_failed"),
		"resume": i18n.T(l, "workout.resume"),
		"restart": i18n.T(l, "workout.restart"),
		"saving": i18n.T(l, "done.saving"),
		"save_pending": i18n.T(l, "done.save_pending"),
		"save_retry": i18n.T(l, "done.save_retry"),
		"save_unavailable": i18n.T(l, "done.save_unavailable"),
		"saved": i18n.T(l, "done.saved"),
	}
	cues := map[string]string{
		"ready":       i18n.Cue(l, "ready"),
		"go":          i18n.Cue(l, "go"),
		"rest":        i18n.Cue(l, "rest"),
		"next":        i18n.Cue(l, "next"),
		"halfway":     i18n.Cue(l, "halfway"),
		"last":        i18n.Cue(l, "last"),
		"well_done":   i18n.Cue(l, "well_done"),
		"workout_end": i18n.Cue(l, "workout_end"),
		"switch_side": i18n.Cue(l, "switch_side"),
		"reaction_left": i18n.Cue(l, "reaction_left"),
		"reaction_right": i18n.Cue(l, "reaction_right"),
		"next_ex":     i18n.Cue(l, "next_ex"),
		"reps":        i18n.Cue(l, "reps"),
		"seconds":     i18n.Cue(l, "seconds"),
		"avoid":       i18n.Cue(l, "avoid"),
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
	p := playerPayload{
		UserID: w.sess.UserID,
		Position: position,
		ProgramKey: programKey,
		ProgramTitle: app.ProgramTitle(w.sess.UserID, w.sess.Lang),
		ProgramKind:  app.WorkoutKind(w.sess.UserID),
		EstSec:       wk.EstSec,
		ResumeKey: fmt.Sprintf("%s:%d:%d", programKey, position, day),
		RestartAt: app.CycleRestartAt(w.sess.UserID),
		Day:       day,
		Lang:      w.sess.Lang,
		BCP47:     i18n.BCP47(l),
		Voice:     w.sess.Voice,
		VoiceMode: mode,
		Name:      w.sess.Name,
		Level:     level,
		FixedDifficulty: wk.FixedDifficulty,
		SelfManagedSides: wk.SelfManagedSides,
		SideChangeSeconds: content.SideChangeSeconds,
		Items:     items,
		Labels: labels,
		Cues:   cues,
		Enc:    enc,
	}
	return p
}

//line workout.gox:303
func (w workoutPage) Main() gox.Elem {
	return gox.Elem(func(__c gox.Cursor) (__e error) {
		ctx := __c.Context(); _ = ctx
//line workout.gox:305
		l := i18n.Lang(w.sess.Lang)
		payload := w.playerData()
		// The last day of the 30-day course offers the fitness test again.
		courseEnd := w.clampDay() == content.TotalDays
		startIndex, hadTest := app.LatestFitnessIndex(w.sess.UserID)
		homeClass := "btn primary back-home"
		if courseEnd {
			homeClass = "btn back-home"
		}

		__e = __c.Init("title"); if __e != nil { return }
		{
			__e = __c.Submit(); if __e != nil { return }
//line workout.gox:315
			__e = __c.Any(i18n.T(l, "app.name")); if __e != nil { return }
		}
		__e = __c.Close(); if __e != nil { return }
		__e = __c.Init("div"); if __e != nil { return }
		{
//line workout.gox:316
			__e = __c.Set("class", "player workout"); if __e != nil { return }
			__e = __c.Submit(); if __e != nil { return }
			__e = __c.Init("div"); if __e != nil { return }
			{
//line workout.gox:317
				__e = __c.Set("class", "player-top"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.Init("a"); if __e != nil { return }
				{
//line workout.gox:318
					__e = __c.Set("class", "quit"); if __e != nil { return }
//line workout.gox:318
					__e = __c.Set("href", "/"); if __e != nil { return }
//line workout.gox:318
					__e = __c.Set("aria-label", i18n.T(l, "workout.quit")); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
//line workout.gox:318
					__e = __c.Any(icon("close", false)); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
				__e = __c.Init("div"); if __e != nil { return }
				{
//line workout.gox:319
					__e = __c.Set("class", "player-heading"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
					__e = __c.Init("b"); if __e != nil { return }
					{
						__e = __c.Submit(); if __e != nil { return }
//line workout.gox:320
						__e = __c.Any(i18n.Tf(l, "fmt.day", w.clampDay())); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
					__e = __c.Init("div"); if __e != nil { return }
					{
//line workout.gox:321
						__e = __c.Set("class", "phase"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
					__e = __c.Init("output"); if __e != nil { return }
					{
//line workout.gox:322
						__e = __c.Set("class", "ex-index"); if __e != nil { return }
//line workout.gox:322
						__e = __c.Set("dir", "ltr"); if __e != nil { return }
//line workout.gox:322
						__e = __c.Set("aria-live", "off"); if __e != nil { return }
//line workout.gox:322
						__e = __c.Set("aria-label", i18n.T(l, "program.exercises")); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
				__e = __c.Init("div"); if __e != nil { return }
				{
//line workout.gox:324
					__e = __c.Set("class", "pbar"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
			__e = __c.Init("div"); if __e != nil { return }
			{
//line workout.gox:327
				__e = __c.Set("class", "stage"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.Init("button"); if __e != nil { return }
				{
//line workout.gox:328
					__e = __c.Set("class", "ex-visual"); if __e != nil { return }
//line workout.gox:328
					__e = __c.Set("type", "button"); if __e != nil { return }
//line workout.gox:328
					__e = __c.Set("aria-label", i18n.T(l, "info.how")); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
					__e = __c.InitVoid("img"); if __e != nil { return }
					{
//line workout.gox:328
						__e = __c.Set("class", "ex-svg"); if __e != nil { return }
//line workout.gox:328
						__e = __c.Set("alt", ""); if __e != nil { return }
					}
					__e = __c.Submit(); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
				__e = __c.Init("button"); if __e != nil { return }
				{
//line workout.gox:329
					__e = __c.Set("class", "ex-name"); if __e != nil { return }
//line workout.gox:329
					__e = __c.Set("type", "button"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
				__e = __c.Init("div"); if __e != nil { return }
				{
//line workout.gox:332
					__e = __c.Set("class", "ex-dose"); if __e != nil { return }
//line workout.gox:332
					__e = __c.Set("aria-hidden", "true"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
				__e = __c.Init("div"); if __e != nil { return }
				{
//line workout.gox:333
					__e = __c.Set("class", "ex-readout"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
					__e = __c.Init("div"); if __e != nil { return }
					{
//line workout.gox:334
						__e = __c.Set("class", "side-change-cue hidden"); if __e != nil { return }
//line workout.gox:334
						__e = __c.Set("role", "status"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
					__e = __c.Init("div"); if __e != nil { return }
					{
//line workout.gox:337
						__e = __c.Set("class", "ex-dial"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
						__e = __c.Init("svg"); if __e != nil { return }
						{
//line workout.gox:338
							__e = __c.Set("class", "ex-ring hidden"); if __e != nil { return }
//line workout.gox:338
							__e = __c.Set("viewBox", "0 0 104 104"); if __e != nil { return }
//line workout.gox:338
							__e = __c.Set("aria-hidden", "true"); if __e != nil { return }
//line workout.gox:338
							__e = __c.Set("focusable", "false"); if __e != nil { return }
							__e = __c.Submit(); if __e != nil { return }
							__e = __c.Init("circle"); if __e != nil { return }
							{
//line workout.gox:339
								__e = __c.Set("class", "ring-track"); if __e != nil { return }
//line workout.gox:339
								__e = __c.Set("cx", "52"); if __e != nil { return }
//line workout.gox:339
								__e = __c.Set("cy", "52"); if __e != nil { return }
//line workout.gox:339
								__e = __c.Set("r", "49"); if __e != nil { return }
								__e = __c.Submit(); if __e != nil { return }
							}
							__e = __c.Close(); if __e != nil { return }
							__e = __c.Init("circle"); if __e != nil { return }
							{
//line workout.gox:340
								__e = __c.Set("class", "ring-arc"); if __e != nil { return }
//line workout.gox:340
								__e = __c.Set("cx", "52"); if __e != nil { return }
//line workout.gox:340
								__e = __c.Set("cy", "52"); if __e != nil { return }
//line workout.gox:340
								__e = __c.Set("r", "49"); if __e != nil { return }
//line workout.gox:340
								__e = __c.Set("pathLength", "100"); if __e != nil { return }
								__e = __c.Submit(); if __e != nil { return }
							}
							__e = __c.Close(); if __e != nil { return }
							__e = __c.Init("g"); if __e != nil { return }
							{
//line workout.gox:341
								__e = __c.Set("class", "ring-head"); if __e != nil { return }
								__e = __c.Submit(); if __e != nil { return }
								__e = __c.Init("circle"); if __e != nil { return }
								{
//line workout.gox:342
									__e = __c.Set("class", "ring-glow"); if __e != nil { return }
//line workout.gox:342
									__e = __c.Set("cx", "101"); if __e != nil { return }
//line workout.gox:342
									__e = __c.Set("cy", "52"); if __e != nil { return }
//line workout.gox:342
									__e = __c.Set("r", "5.6"); if __e != nil { return }
									__e = __c.Submit(); if __e != nil { return }
								}
								__e = __c.Close(); if __e != nil { return }
								__e = __c.Init("circle"); if __e != nil { return }
								{
//line workout.gox:343
									__e = __c.Set("class", "ring-dot"); if __e != nil { return }
//line workout.gox:343
									__e = __c.Set("cx", "101"); if __e != nil { return }
//line workout.gox:343
									__e = __c.Set("cy", "52"); if __e != nil { return }
//line workout.gox:343
									__e = __c.Set("r", "4.1"); if __e != nil { return }
									__e = __c.Submit(); if __e != nil { return }
								}
								__e = __c.Close(); if __e != nil { return }
							}
							__e = __c.Close(); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
						__e = __c.Init("div"); if __e != nil { return }
						{
//line workout.gox:346
							__e = __c.Set("class", "ex-value"); if __e != nil { return }
							__e = __c.Submit(); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
					__e = __c.Init("div"); if __e != nil { return }
					{
//line workout.gox:348
						__e = __c.Set("class", "ex-each"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
			__e = __c.Init("div"); if __e != nil { return }
			{
//line workout.gox:352
				__e = __c.Set("class", "done-row"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.Init("button"); if __e != nil { return }
				{
//line workout.gox:353
					__e = __c.Set("class", "ctl-done btn primary"); if __e != nil { return }
//line workout.gox:353
					__e = __c.Set("type", "button"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
			__e = __c.Init("div"); if __e != nil { return }
			{
//line workout.gox:355
				__e = __c.Set("class", "controls"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.Init("button"); if __e != nil { return }
				{
//line workout.gox:356
					__e = __c.Set("class", "ctl-prev btn"); if __e != nil { return }
//line workout.gox:356
					__e = __c.Set("type", "button"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
				__e = __c.Init("button"); if __e != nil { return }
				{
//line workout.gox:357
					__e = __c.Set("class", "ctl-skip btn"); if __e != nil { return }
//line workout.gox:357
					__e = __c.Set("type", "button"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
			__e = __c.Init("div"); if __e != nil { return }
			{
//line workout.gox:360
				__e = __c.Set("class", "rest-overlay hidden"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.Init("div"); if __e != nil { return }
				{
//line workout.gox:364
					__e = __c.Set("class", "rest-visual"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
					__e = __c.InitVoid("img"); if __e != nil { return }
					{
//line workout.gox:364
						__e = __c.Set("class", "rest-img"); if __e != nil { return }
//line workout.gox:364
						__e = __c.Set("alt", ""); if __e != nil { return }
					}
					__e = __c.Submit(); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
				__e = __c.Init("div"); if __e != nil { return }
				{
//line workout.gox:365
					__e = __c.Set("class", "rest-name"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
				__e = __c.Init("div"); if __e != nil { return }
				{
//line workout.gox:366
					__e = __c.Set("class", "rest-next"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
				__e = __c.Init("div"); if __e != nil { return }
				{
//line workout.gox:367
					__e = __c.Set("class", "rest-mid"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
					__e = __c.Init("div"); if __e != nil { return }
					{
//line workout.gox:368
						__e = __c.Set("class", "rest-box"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
						__e = __c.Init("div"); if __e != nil { return }
						{
//line workout.gox:369
							__e = __c.Set("class", "rest-title"); if __e != nil { return }
							__e = __c.Submit(); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
						__e = __c.Init("div"); if __e != nil { return }
						{
//line workout.gox:370
							__e = __c.Set("class", "rest-count"); if __e != nil { return }
							__e = __c.Submit(); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
				__e = __c.Init("div"); if __e != nil { return }
				{
//line workout.gox:375
					__e = __c.Set("class", "lvl-row"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
					__e = __c.Init("button"); if __e != nil { return }
					{
//line workout.gox:376
						__e = __c.Set("class", "lvl-btn lvl-down"); if __e != nil { return }
//line workout.gox:376
						__e = __c.Set("type", "button"); if __e != nil { return }
//line workout.gox:376
						__e = __c.Set("aria-label", i18n.T(l, "workout.easier")); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
//line workout.gox:376
						__e = __c.Any(icon("minus", false)); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
					__e = __c.Init("span"); if __e != nil { return }
					{
//line workout.gox:377
						__e = __c.Set("class", "lvl-label"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
					__e = __c.Init("button"); if __e != nil { return }
					{
//line workout.gox:378
						__e = __c.Set("class", "lvl-btn lvl-up"); if __e != nil { return }
//line workout.gox:378
						__e = __c.Set("type", "button"); if __e != nil { return }
//line workout.gox:378
						__e = __c.Set("aria-label", i18n.T(l, "workout.harder")); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
//line workout.gox:378
						__e = __c.Any(icon("plus", false)); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
				__e = __c.Init("div"); if __e != nil { return }
				{
//line workout.gox:382
					__e = __c.Set("class", "rest-actions"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
					__e = __c.Init("button"); if __e != nil { return }
					{
//line workout.gox:383
						__e = __c.Set("class", "rest-back btn"); if __e != nil { return }
//line workout.gox:383
						__e = __c.Set("type", "button"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
					__e = __c.Init("button"); if __e != nil { return }
					{
//line workout.gox:384
						__e = __c.Set("class", "rest-skip btn"); if __e != nil { return }
//line workout.gox:384
						__e = __c.Set("type", "button"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
			__e = __c.Init("div"); if __e != nil { return }
			{
//line workout.gox:389
				__e = __c.Set("class", "info-overlay hidden"); if __e != nil { return }
//line workout.gox:389
				__e = __c.Set("role", "dialog"); if __e != nil { return }
//line workout.gox:389
				__e = __c.Set("aria-modal", "true"); if __e != nil { return }
//line workout.gox:389
				__e = __c.Set("aria-labelledby", "exercise-info-title"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.Init("div"); if __e != nil { return }
				{
//line workout.gox:390
					__e = __c.Set("class", "info-card"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
					__e = __c.Init("div"); if __e != nil { return }
					{
//line workout.gox:391
						__e = __c.Set("class", "info-head"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
						__e = __c.Init("button"); if __e != nil { return }
						{
//line workout.gox:392
							__e = __c.Set("class", "lib-back info-close"); if __e != nil { return }
//line workout.gox:392
							__e = __c.Set("type", "button"); if __e != nil { return }
//line workout.gox:392
							__e = __c.Set("aria-label", i18n.T(l, "info.close")); if __e != nil { return }
							__e = __c.Submit(); if __e != nil { return }
//line workout.gox:392
							__e = __c.Any(icon("back", false)); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
						__e = __c.Init("h2"); if __e != nil { return }
						{
//line workout.gox:393
							__e = __c.Set("class", "info-name"); if __e != nil { return }
//line workout.gox:393
							__e = __c.Set("id", "exercise-info-title"); if __e != nil { return }
							__e = __c.Submit(); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
					__e = __c.Init("div"); if __e != nil { return }
					{
//line workout.gox:395
						__e = __c.Set("class", "info-visual"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
						__e = __c.InitVoid("img"); if __e != nil { return }
						{
//line workout.gox:395
							__e = __c.Set("class", "info-media"); if __e != nil { return }
//line workout.gox:395
							__e = __c.Set("alt", ""); if __e != nil { return }
						}
						__e = __c.Submit(); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
					__e = __c.Init("p"); if __e != nil { return }
					{
//line workout.gox:396
						__e = __c.Set("class", "info-desc"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
					__e = __c.Init("div"); if __e != nil { return }
					{
//line workout.gox:397
						__e = __c.Set("class", "info-sec info-how-sec"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
						__e = __c.Init("h3"); if __e != nil { return }
						{
							__e = __c.Submit(); if __e != nil { return }
//line workout.gox:398
							__e = __c.Any(i18n.T(l, "info.how")); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
						__e = __c.Init("ol"); if __e != nil { return }
						{
//line workout.gox:399
							__e = __c.Set("class", "info-how"); if __e != nil { return }
							__e = __c.Submit(); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
					__e = __c.Init("div"); if __e != nil { return }
					{
//line workout.gox:401
						__e = __c.Set("class", "info-sec info-correct-sec"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
						__e = __c.Init("h3"); if __e != nil { return }
						{
							__e = __c.Submit(); if __e != nil { return }
//line workout.gox:402
							__e = __c.Any(i18n.T(l, "info.correct")); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
						__e = __c.Init("ul"); if __e != nil { return }
						{
//line workout.gox:403
							__e = __c.Set("class", "info-correct"); if __e != nil { return }
							__e = __c.Submit(); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
					__e = __c.Init("div"); if __e != nil { return }
					{
//line workout.gox:405
						__e = __c.Set("class", "info-sec info-wrong-sec"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
						__e = __c.Init("h3"); if __e != nil { return }
						{
							__e = __c.Submit(); if __e != nil { return }
//line workout.gox:406
							__e = __c.Any(i18n.T(l, "info.wrong")); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
						__e = __c.Init("ul"); if __e != nil { return }
						{
//line workout.gox:407
							__e = __c.Set("class", "info-wrong"); if __e != nil { return }
							__e = __c.Submit(); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
					__e = __c.Init("div"); if __e != nil { return }
					{
//line workout.gox:409
						__e = __c.Set("class", "info-sec info-breathing-sec"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
						__e = __c.Init("h3"); if __e != nil { return }
						{
							__e = __c.Submit(); if __e != nil { return }
//line workout.gox:410
							__e = __c.Any(i18n.T(l, "info.breathing")); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
						__e = __c.Init("p"); if __e != nil { return }
						{
//line workout.gox:411
							__e = __c.Set("class", "info-breathing"); if __e != nil { return }
							__e = __c.Submit(); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
					__e = __c.Init("div"); if __e != nil { return }
					{
//line workout.gox:413
						__e = __c.Set("class", "info-sec info-warn-sec"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
						__e = __c.Init("h3"); if __e != nil { return }
						{
							__e = __c.Submit(); if __e != nil { return }
//line workout.gox:414
							__e = __c.Any(i18n.T(l, "info.warning")); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
						__e = __c.Init("p"); if __e != nil { return }
						{
//line workout.gox:415
							__e = __c.Set("class", "info-warn"); if __e != nil { return }
							__e = __c.Submit(); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
					__e = __c.Init("button"); if __e != nil { return }
					{
//line workout.gox:417
						__e = __c.Set("class", "info-replace btn"); if __e != nil { return }
//line workout.gox:417
						__e = __c.Set("type", "button"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
//line workout.gox:417
						__e = __c.Any(i18n.T(l, "info.replace")); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
			__e = __c.Init("div"); if __e != nil { return }
			{
//line workout.gox:421
				__e = __c.Set("class", "done-overlay hidden"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.Init("div"); if __e != nil { return }
				{
//line workout.gox:422
					__e = __c.Set("class", "done-content"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
					__e = __c.Init("div"); if __e != nil { return }
					{
//line workout.gox:423
						__e = __c.Set("class", "applause"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
//line workout.gox:423
						__e = __c.Any(trophyMark()); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
					__e = __c.Init("div"); if __e != nil { return }
					{
//line workout.gox:424
						__e = __c.Set("class", "done-title"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
					__e = __c.Init("div"); if __e != nil { return }
					{
//line workout.gox:425
						__e = __c.Set("class", "done-enc"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
					__e = __c.Init("div"); if __e != nil { return }
					{
//line workout.gox:426
						__e = __c.Set("class", "done-streak"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
//line workout.gox:427
					if courseEnd && hadTest {
						__e = __c.Init("div"); if __e != nil { return }
						{
//line workout.gox:428
							__e = __c.Set("class", "done-start"); if __e != nil { return }
							__e = __c.Submit(); if __e != nil { return }
//line workout.gox:428
							__e = __c.Any(i18n.Tf(l, "fitness.start_index", startIndex)); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
					}
//line workout.gox:430
					if courseEnd {
						__e = __c.Init("a"); if __e != nil { return }
						{
//line workout.gox:431
							__e = __c.Set("class", "btn primary retest"); if __e != nil { return }
//line workout.gox:431
							__e = __c.Set("href", "/test"); if __e != nil { return }
							__e = __c.Submit(); if __e != nil { return }
//line workout.gox:431
							__e = __c.Any(i18n.T(l, "fitness.retest")); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
					}
					__e = __c.Init("a"); if __e != nil { return }
					{
//line workout.gox:433
						__e = __c.Set("class", homeClass); if __e != nil { return }
//line workout.gox:433
						__e = __c.Set("href", "/"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
//line workout.gox:433
						__e = __c.Any(i18n.T(l, "done.back_home")); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
					__e = __c.Init("a"); if __e != nil { return }
					{
//line workout.gox:434
						__e = __c.Set("class", "btn hidden"); if __e != nil { return }
						__e = __c.Set("data-health-export", true); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
//line workout.gox:434
						__e = __c.Any(i18n.T(l, "done.health_connect")); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
			__e = __c.Init("script"); if __e != nil { return }
			{
//line workout.gox:439
				__e = __c.Set("src", assets.PersistentPlayer()); if __e != nil { return }
				__e = __c.Set("inline", true); if __e != nil { return }
//line workout.gox:441
				__e = __c.Set("data:payload", payload); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.Raw(""); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
		}
		__e = __c.Close(); if __e != nil { return }
	return })
//line workout.gox:444
}
