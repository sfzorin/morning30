// Managed by GoX v0.1.36

//line fitness.gox:1
package pages

import (
	"context"
	"fmt"
	"log"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"morning30/assets"
	"morning30/internal/app"
	"morning30/internal/auth"
	"morning30/internal/fitness"
	"morning30/internal/i18n"
	"morning30/path"

	"github.com/doors-dev/doors"
	"github.com/doors-dev/gox"
)

// The fitness profile: "About you" inside settings, the voice-guided self-test
// and its result with the recommended program.

// fitScore is what settings show of the last test: the index on its scale
// for a complete assessment, or the number of measurements.
type fitScore struct {
	Text     string // the measurements, without an index; empty before a test
	Index    int
	HasIndex bool
}

func fitnessSummary(l i18n.Lang, userID int64) fitScore {
	latest, _, ok, _ := app.LatestFitness(userID)
	switch {
	case !ok:
		return fitScore{}
	case !latest.HasIndex:
		return fitScore{Text: i18n.Tf(l, "fitness.completed", latest.Results.Count())}
	}
	return fitScore{Index: latest.Index, HasIndex: true}
}

// The levels of the index on its scale: low under 35, fair, good from 55,
// great from 75 (fitness.Level).
var indexBorders = []int{35, 55, 75}

// indexBar is the index among its levels, coloured as the zones of a result.
func indexBar(index int) zoneBar {
	z := zoneBar{Shares: []int{35, 20, 20, 25}, Colors: resultColor, Value: strconv.Itoa(index)}
	lo, hi := 0, 100
	for i, b := range indexBorders {
		if index >= b {
			z.Zone, lo = i+1, b
		} else if hi == 100 {
			hi = b
		}
		z.Borders = append(z.Borders, strconv.Itoa(b))
	}
	z.Within = float64(index-lo) / float64(hi-lo)
	return z
}

func numberValue(v int) string {
	if v <= 0 {
		return ""
	}
	return strconv.Itoa(v)
}

func atoi(s string) int {
	n, _ := strconv.Atoi(strings.TrimSpace(s))
	return n
}

var profileConcerns = []struct{ Key, Label string }{
	{fitness.Back, "fitness.c_back"}, {fitness.Knees, "fitness.c_knees"},
	{fitness.Pressure, "fitness.c_pressure"}, {fitness.Feet, "fitness.c_feet"},
}

// profileForm is "About you" inside settings: the year and month of birth,
// height and weight, the figure (choosing a boy or a girl makes it a child's
// profile) and health concerns. Each control is stored as soon as it changes.
//line fitness.gox:86
func profileForm(sess auth.Session, saved func(context.Context)) gox.Elem {
	return gox.Elem(func(__c gox.Cursor) (__e error) {
		ctx := __c.Context(); _ = ctx
//line fitness.gox:88
		l := i18n.Lang(sess.Lang)
		p, _ := app.FitnessProfile(sess.UserID)
		status := doors.NewSource("")
		year := time.Now().Year()

		__e = __c.Init("div"); if __e != nil { return }
		{
//line fitness.gox:93
			__e = __c.Set("class", "fit-form"); if __e != nil { return }
//line fitness.gox:93
			__e = __c.Modify(doors.AChange{On: saveProfile(sess.UserID, status, saved)}); if __e != nil { return }
			__e = __c.Submit(); if __e != nil { return }
			__e = __c.Init("div"); if __e != nil { return }
			{
//line fitness.gox:94
				__e = __c.Set("class", "fit-nums"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.Init("fieldset"); if __e != nil { return }
				{
//line fitness.gox:95
					__e = __c.Set("class", "fit-born"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
					__e = __c.Init("legend"); if __e != nil { return }
					{
//line fitness.gox:96
						__e = __c.Set("class", "fit-label"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:96
						__e = __c.Any(i18n.T(l, "fitness.birth")); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
					__e = __c.Init("div"); if __e != nil { return }
					{
						__e = __c.Submit(); if __e != nil { return }
						__e = __c.InitVoid("input"); if __e != nil { return }
						{
//line fitness.gox:98
							__e = __c.Set("class", "text-input"); if __e != nil { return }
//line fitness.gox:98
							__e = __c.Set("name", "birth_year"); if __e != nil { return }
//line fitness.gox:98
							__e = __c.Set("type", "number"); if __e != nil { return }
//line fitness.gox:98
							__e = __c.Set("inputmode", "numeric"); if __e != nil { return }
//line fitness.gox:98
							__e = __c.Set("autocomplete", "bday-year"); if __e != nil { return }
//line fitness.gox:98
							__e = __c.Set("min", year - fitness.MaxAge); if __e != nil { return }
//line fitness.gox:98
							__e = __c.Set("max", year - fitness.MinAge); if __e != nil { return }
//line fitness.gox:98
							__e = __c.Set("value", numberValue(p.BirthYear)); if __e != nil { return }
//line fitness.gox:98
							__e = __c.Set("aria-label", i18n.T(l, "fitness.birth_year")); if __e != nil { return }
						}
						__e = __c.Submit(); if __e != nil { return }
						__e = __c.InitVoid("input"); if __e != nil { return }
						{
//line fitness.gox:99
							__e = __c.Set("class", "text-input"); if __e != nil { return }
//line fitness.gox:99
							__e = __c.Set("name", "birth_month"); if __e != nil { return }
//line fitness.gox:99
							__e = __c.Set("type", "number"); if __e != nil { return }
//line fitness.gox:99
							__e = __c.Set("inputmode", "numeric"); if __e != nil { return }
//line fitness.gox:99
							__e = __c.Set("autocomplete", "bday-month"); if __e != nil { return }
//line fitness.gox:99
							__e = __c.Set("min", "1"); if __e != nil { return }
//line fitness.gox:99
							__e = __c.Set("max", "12"); if __e != nil { return }
//line fitness.gox:99
							__e = __c.Set("value", numberValue(p.BirthMonth)); if __e != nil { return }
//line fitness.gox:99
							__e = __c.Set("aria-label", i18n.T(l, "fitness.birth_month")); if __e != nil { return }
						}
						__e = __c.Submit(); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
				__e = __c.Init("label"); if __e != nil { return }
				{
					__e = __c.Submit(); if __e != nil { return }
					__e = __c.Init("span"); if __e != nil { return }
					{
//line fitness.gox:102
						__e = __c.Set("class", "fit-label"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:102
						__e = __c.Any(i18n.T(l, "fitness.height")); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
					__e = __c.InitVoid("input"); if __e != nil { return }
					{
//line fitness.gox:102
						__e = __c.Set("class", "text-input"); if __e != nil { return }
//line fitness.gox:102
						__e = __c.Set("name", "height"); if __e != nil { return }
//line fitness.gox:102
						__e = __c.Set("type", "number"); if __e != nil { return }
//line fitness.gox:102
						__e = __c.Set("inputmode", "numeric"); if __e != nil { return }
//line fitness.gox:102
						__e = __c.Set("min", "80"); if __e != nil { return }
//line fitness.gox:102
						__e = __c.Set("max", "250"); if __e != nil { return }
//line fitness.gox:102
						__e = __c.Set("value", numberValue(p.Height)); if __e != nil { return }
					}
					__e = __c.Submit(); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
				__e = __c.Init("label"); if __e != nil { return }
				{
					__e = __c.Submit(); if __e != nil { return }
					__e = __c.Init("span"); if __e != nil { return }
					{
//line fitness.gox:103
						__e = __c.Set("class", "fit-label"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:103
						__e = __c.Any(i18n.T(l, "fitness.weight")); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
					__e = __c.InitVoid("input"); if __e != nil { return }
					{
//line fitness.gox:103
						__e = __c.Set("class", "text-input"); if __e != nil { return }
//line fitness.gox:103
						__e = __c.Set("name", "weight"); if __e != nil { return }
//line fitness.gox:103
						__e = __c.Set("type", "number"); if __e != nil { return }
//line fitness.gox:103
						__e = __c.Set("inputmode", "numeric"); if __e != nil { return }
//line fitness.gox:103
						__e = __c.Set("min", "15"); if __e != nil { return }
//line fitness.gox:103
						__e = __c.Set("max", "300"); if __e != nil { return }
//line fitness.gox:103
						__e = __c.Set("value", numberValue(p.Weight)); if __e != nil { return }
					}
					__e = __c.Submit(); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
			__e = __c.Init("div"); if __e != nil { return }
			{
//line fitness.gox:105
				__e = __c.Set("class", "figure-grid"); if __e != nil { return }
//line fitness.gox:105
				__e = __c.Set("role", "radiogroup"); if __e != nil { return }
//line fitness.gox:105
				__e = __c.Set("aria-label", i18n.T(l, "settings.sex")); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:106
				for _, figure := range app.Figures {
					__e = __c.Init("label"); if __e != nil { return }
					{
//line fitness.gox:107
						__e = __c.Set("class", "figure-option"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
						__e = __c.InitVoid("input"); if __e != nil { return }
						{
//line fitness.gox:108
							__e = __c.Set("class", "figure-radio"); if __e != nil { return }
//line fitness.gox:108
							__e = __c.Set("type", "radio"); if __e != nil { return }
//line fitness.gox:108
							__e = __c.Set("name", "figure"); if __e != nil { return }
//line fitness.gox:108
							__e = __c.Set("value", figure); if __e != nil { return }
//line fitness.gox:108
							__e = __c.Set("checked", p.Sex == figure); if __e != nil { return }
						}
						__e = __c.Submit(); if __e != nil { return }
						__e = __c.Init("span"); if __e != nil { return }
						{
//line fitness.gox:109
							__e = __c.Set("class", "figure-choice"); if __e != nil { return }
							__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:109
							__e = __c.Any(figureTile(l, figure)); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
				}
			}
			__e = __c.Close(); if __e != nil { return }
			__e = __c.Init("fieldset"); if __e != nil { return }
			{
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.Init("legend"); if __e != nil { return }
				{
//line fitness.gox:114
					__e = __c.Set("class", "fit-label"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:114
					__e = __c.Any(i18n.T(l, "fitness.concerns")); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
				__e = __c.Init("div"); if __e != nil { return }
				{
//line fitness.gox:115
					__e = __c.Set("class", "chips"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:116
					for _, c := range profileConcerns {
						__e = __c.Init("label"); if __e != nil { return }
						{
//line fitness.gox:117
							__e = __c.Set("class", "fit-chip"); if __e != nil { return }
							__e = __c.Submit(); if __e != nil { return }
							__e = __c.InitVoid("input"); if __e != nil { return }
							{
//line fitness.gox:117
								__e = __c.Set("type", "checkbox"); if __e != nil { return }
//line fitness.gox:117
								__e = __c.Set("name", "c_" + c.Key); if __e != nil { return }
//line fitness.gox:117
								__e = __c.Set("value", "1"); if __e != nil { return }
//line fitness.gox:117
								__e = __c.Set("checked", p.Has(c.Key)); if __e != nil { return }
							}
							__e = __c.Submit(); if __e != nil { return }
							__e = __c.Init("span"); if __e != nil { return }
							{
								__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:117
								__e = __c.Any(i18n.T(l, c.Label)); if __e != nil { return }
							}
							__e = __c.Close(); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
					}
				}
				__e = __c.Close(); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
//line fitness.gox:121
			__e = __c.Any(status.Bind(func(key string) gox.Elem {
			return gox.Elem(func(__c gox.Cursor) (__e error) {
				ctx := __c.Context(); _ = ctx
//line fitness.gox:121
				if key != "" {
					__e = __c.Init("p"); if __e != nil { return }
					{
//line fitness.gox:121
						__e = __c.Set("class", "err"); if __e != nil { return }
//line fitness.gox:121
						__e = __c.Set("role", "alert"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:121
						__e = __c.Any(i18n.T(l, key)); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
				}
			return })
//line fitness.gox:121
		})); if __e != nil { return }
		}
		__e = __c.Close(); if __e != nil { return }
	return })
//line fitness.gox:123
}

// saveProfile applies one changed control of the profile form to the stored
// profile. A value outside its range is reported and leaves the profile as it was.
func saveProfile(userID int64, status doors.Source[string], saved func(context.Context)) func(context.Context, doors.RequestEvent[doors.ChangeEvent]) bool {
	number := func(raw string, lo, hi int) (int, bool) {
		if strings.TrimSpace(raw) == "" {
			return 0, true
		}
		v, err := strconv.Atoi(strings.TrimSpace(raw))
		return v, err == nil && v >= lo && v <= hi
	}
	return func(ctx context.Context, r doors.RequestEvent[doors.ChangeEvent]) bool {
		ev := r.Event()
		p, _ := app.FitnessProfile(userID)
		ok, problem := true, "settings.save_failed"
		switch ev.Name {
		case "birth_year":
			year := time.Now().Year()
			p.BirthYear, ok = number(ev.Value, year-fitness.MaxAge, year-fitness.MinAge)
			problem = "fitness.birth_invalid"
		case "birth_month":
			p.BirthMonth, ok = number(ev.Value, 1, 12)
			problem = "fitness.birth_invalid"
		case "height":
			p.Height, ok = number(ev.Value, 80, 250)
		case "weight":
			p.Weight, ok = number(ev.Value, 15, 300)
		case "figure":
			if ok = slices.Contains(app.Figures, ev.Value); ok {
				p.Sex = ev.Value
			}
		default:
			key := strings.TrimPrefix(ev.Name, "c_")
			if ok = key != ev.Name && slices.Contains(fitness.Concerns, key); ok {
				p.Concerns = slices.DeleteFunc(p.Concerns, func(c string) bool { return c == key })
				if ev.Checked {
					p.Concerns = append(p.Concerns, key)
				}
			}
		}
		// The figure on screen is the only audience setting: a boy or a girl
		// makes the profile a child's.
		p.Child = p.Sex == "b" || p.Sex == "g"
		if ok {
			if err := app.SaveFitnessProfile(userID, p); err != nil {
				log.Printf("profile save %d: %v", userID, err)
				ok = false
			}
		}
		if !ok {
			status.Update(ctx, problem)
			return false
		}
		status.Update(ctx, "")
		saved(ctx)
		return false
	}
}

// testStep is one exercise of the self-test as the page script sees it.
type testStep struct {
	ID      string   `json:"id"`   // push | squat (chair stands) | plank | pull
	Kind    string   `json:"kind"` // count | timed | hold
	Max     int      `json:"max"`
	Seconds int      `json:"seconds,omitempty"` // how long a timed step counts
	Name   string   `json:"name"`
	Hint   string   `json:"hint"`
	Frames []string `json:"frames"`
}

type testPayload struct {
	BCP47  string            `json:"bcp47"`
	Voice  bool              `json:"voice"`
	FromSettings bool        `json:"fromSettings"`
	Steps  []testStep        `json:"steps"`
	Labels map[string]string `json:"labels"`
}

type testPage struct {
	sess auth.Session
	fromSettings bool
}

func (t testPage) payload() testPayload {
	l := i18n.Lang(t.sess.Lang)
	cat := app.UserCatalog(t.sess.UserID)
	sex := app.DB.GetSex(t.sess.UserID)
	step := func(id, kind, exercise, hint string, max int) testStep {
		return testStep{ID: id, Kind: kind, Max: max, Name: cat.Name(l, exercise), Hint: i18n.T(l, hint), Frames: app.ExerciseFrames(cat, exercise, sex)}
	}
	// Chair stands are not a catalog exercise: they take their own name and
	// the squat's pictures.
	chair := step("squat", "timed", "L10", "fitness.squat_hint", fitness.MaxSquats)
	chair.Name, chair.Seconds = i18n.T(l, "fitness.r_squat"), fitness.ChairSeconds
	return testPayload{
		BCP47: i18n.BCP47(l),
		Voice: t.sess.VoiceMode != "off",
		FromSettings: t.fromSettings,
		Steps: []testStep{
			step("push", "count", "P01", "fitness.push_hint", fitness.MaxPushUps),
			chair,
			step("plank", "hold", "C01", "fitness.plank_hint", fitness.MaxPlankSec),
			step("pull", "count", "PU06", "fitness.pull_hint", fitness.MaxPullUps),
		},
		Labels: map[string]string{
			"start": i18n.T(l, "fitness.start_timer"),
			"stop":  i18n.T(l, "fitness.stop"),
			"reps":  i18n.Cue(l, "reps"),
			"seconds": i18n.Cue(l, "seconds"),
			"go":    i18n.Cue(l, "go"),
			"error": i18n.T(l, "fitness.save_failed"),
		},
	}
}

//line fitness.gox:239
func (t testPage) Main() gox.Elem {
	return gox.Elem(func(__c gox.Cursor) (__e error) {
		ctx := __c.Context(); _ = ctx
//line fitness.gox:241
		l := i18n.Lang(t.sess.Lang)
		back, backLabel := "/", "nav.home"
		if t.fromSettings {
			back, backLabel = path.AssessmentSettingsURL, "nav.settings"
		}

		__e = __c.Init("title"); if __e != nil { return }
		{
			__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:247
			__e = __c.Any(i18n.T(l, "fitness.test")); if __e != nil { return }
		}
		__e = __c.Close(); if __e != nil { return }
		__e = __c.Init("div"); if __e != nil { return }
		{
//line fitness.gox:248
			__e = __c.Set("class", "player fit-test"); if __e != nil { return }
			__e = __c.Submit(); if __e != nil { return }
			__e = __c.Init("div"); if __e != nil { return }
			{
//line fitness.gox:249
				__e = __c.Set("class", "player-top"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.Init("a"); if __e != nil { return }
				{
//line fitness.gox:250
					__e = __c.Set("href", back); if __e != nil { return }
//line fitness.gox:250
					__e = __c.Set("class", "quit"); if __e != nil { return }
//line fitness.gox:250
					__e = __c.Set("aria-label", i18n.T(l, backLabel)); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:250
					__e = __c.Any(icon("back", false)); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
				__e = __c.Init("div"); if __e != nil { return }
				{
//line fitness.gox:251
					__e = __c.Set("class", "phase"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:251
					__e = __c.Any(i18n.T(l, "fitness.test")); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
				__e = __c.Init("div"); if __e != nil { return }
				{
//line fitness.gox:252
					__e = __c.Set("class", "pbar fit-bar"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
			__e = __c.Init("div"); if __e != nil { return }
			{
//line fitness.gox:254
				__e = __c.Set("class", "stage"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.Init("div"); if __e != nil { return }
				{
//line fitness.gox:255
					__e = __c.Set("class", "ex-visual"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
					__e = __c.InitVoid("img"); if __e != nil { return }
					{
//line fitness.gox:255
						__e = __c.Set("class", "ex-svg"); if __e != nil { return }
//line fitness.gox:255
						__e = __c.Set("alt", ""); if __e != nil { return }
					}
					__e = __c.Submit(); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
				__e = __c.Init("div"); if __e != nil { return }
				{
//line fitness.gox:256
					__e = __c.Set("class", "ex-name"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
				__e = __c.Init("p"); if __e != nil { return }
				{
//line fitness.gox:257
					__e = __c.Set("class", "fit-hint"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
				__e = __c.Init("div"); if __e != nil { return }
				{
//line fitness.gox:258
					__e = __c.Set("class", "fit-count"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
					__e = __c.Init("button"); if __e != nil { return }
					{
//line fitness.gox:259
						__e = __c.Set("class", "lvl-btn fit-minus"); if __e != nil { return }
//line fitness.gox:259
						__e = __c.Set("type", "button"); if __e != nil { return }
//line fitness.gox:259
						__e = __c.Set("aria-label", "−"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:259
						__e = __c.Any(icon("minus", false)); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
					__e = __c.Init("label"); if __e != nil { return }
					{
//line fitness.gox:260
						__e = __c.Set("class", "fit-entry"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
						__e = __c.InitVoid("input"); if __e != nil { return }
						{
//line fitness.gox:261
							__e = __c.Set("class", "fit-value"); if __e != nil { return }
//line fitness.gox:261
							__e = __c.Set("type", "number"); if __e != nil { return }
//line fitness.gox:261
							__e = __c.Set("inputmode", "numeric"); if __e != nil { return }
//line fitness.gox:261
							__e = __c.Set("enterkeyhint", "done"); if __e != nil { return }
//line fitness.gox:261
							__e = __c.Set("min", "0"); if __e != nil { return }
//line fitness.gox:261
							__e = __c.Set("step", "1"); if __e != nil { return }
							__e = __c.Set("required", true); if __e != nil { return }
//line fitness.gox:261
							__e = __c.Set("placeholder", "—"); if __e != nil { return }
						}
						__e = __c.Submit(); if __e != nil { return }
						__e = __c.Init("span"); if __e != nil { return }
						{
//line fitness.gox:262
							__e = __c.Set("class", "fit-unit"); if __e != nil { return }
							__e = __c.Submit(); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
					__e = __c.Init("button"); if __e != nil { return }
					{
//line fitness.gox:264
						__e = __c.Set("class", "lvl-btn fit-plus"); if __e != nil { return }
//line fitness.gox:264
						__e = __c.Set("type", "button"); if __e != nil { return }
//line fitness.gox:264
						__e = __c.Set("aria-label", "+"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:264
						__e = __c.Any(icon("plus", false)); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
				__e = __c.Init("div"); if __e != nil { return }
				{
//line fitness.gox:266
					__e = __c.Set("class", "fit-clock hidden"); if __e != nil { return }
//line fitness.gox:266
					__e = __c.Set("role", "timer"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
				__e = __c.Init("p"); if __e != nil { return }
				{
//line fitness.gox:267
					__e = __c.Set("class", "err fit-err hidden"); if __e != nil { return }
//line fitness.gox:267
					__e = __c.Set("role", "alert"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
			__e = __c.Init("div"); if __e != nil { return }
			{
//line fitness.gox:269
				__e = __c.Set("class", "done-row"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.Init("button"); if __e != nil { return }
				{
//line fitness.gox:270
					__e = __c.Set("class", "btn fit-timer hidden"); if __e != nil { return }
//line fitness.gox:270
					__e = __c.Set("type", "button"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
				__e = __c.Init("button"); if __e != nil { return }
				{
//line fitness.gox:271
					__e = __c.Set("class", "btn primary fit-main"); if __e != nil { return }
//line fitness.gox:271
					__e = __c.Set("type", "button"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:271
					__e = __c.Any(i18n.T(l, "workout.done")); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
			__e = __c.Init("div"); if __e != nil { return }
			{
//line fitness.gox:273
				__e = __c.Set("class", "controls"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.Init("button"); if __e != nil { return }
				{
//line fitness.gox:274
					__e = __c.Set("class", "btn fit-back"); if __e != nil { return }
//line fitness.gox:274
					__e = __c.Set("type", "button"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:274
					__e = __c.Any(i18n.T(l, "workout.prev")); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
				__e = __c.Init("button"); if __e != nil { return }
				{
//line fitness.gox:275
					__e = __c.Set("class", "btn fit-skip-step"); if __e != nil { return }
//line fitness.gox:275
					__e = __c.Set("type", "button"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:275
					__e = __c.Any(i18n.T(l, "workout.skip")); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
			__e = __c.Init("script"); if __e != nil { return }
			{
//line fitness.gox:277
				__e = __c.Set("src", assets.FitnessTest); if __e != nil { return }
				__e = __c.Set("inline", true); if __e != nil { return }
//line fitness.gox:277
				__e = __c.Set("data:payload", t.payload()); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.Raw(""); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
		}
		__e = __c.Close(); if __e != nil { return }
	return })
//line fitness.gox:279
}

type fitnessPage struct {
	sess auth.Session
	path doors.Source[path.Path]
	fromSettings bool
}

// clock writes seconds as m:ss.
func clock(sec int) string {
	return fmt.Sprintf("%d:%02d", sec/60, sec%60)
}

// How much of the weight scale each zone takes, lightest first: the green
// one is the widest, the red ones show only how far a weight has gone.
var zoneShare = []int{12, 14, 34, 20, 20}

var zoneColor = []string{"red", "yellow", "green", "yellow", "red"}

// The zones of an exercise result, from under half the typical result to
// above it.
var (
	resultShare = []int{18, 20, 34, 28}
	resultColor = []string{"red", "yellow", "green", "high"}
)


// zoneBar is one scale: its zones, the one the person is in and how far
// through it, the value written above the mark and the borders under it.
type zoneBar struct {
	Shares  []int
	Colors  []string
	Zone    int
	Within  float64
	Value   string
	Borders []string
}

// at is where a zone and the part of it fall on the scale, in percent. The
// mark keeps off the very edge of its zone, so the zone stays in sight.
func (z zoneBar) at(zone int, within float64) float64 {
	start := 0
	for _, share := range z.Shares[:zone] {
		start += share
	}
	return float64(start) + math.Max(0.06, math.Min(0.94, within))*float64(z.Shares[zone])
}

func percent(v float64) string {
	return strconv.FormatFloat(v, 'f', 1, 64) + "%"
}

// zoneScale draws a zoneBar. A border equal to the next one is left out: a
// zone no whole result falls in.
//line fitness.gox:333
func zoneScale(z zoneBar) gox.Elem {
	return gox.Elem(func(__c gox.Cursor) (__e error) {
		ctx := __c.Context(); _ = ctx
//line fitness.gox:335
		at := z.at(z.Zone, z.Within)
		pos := "--at:" + percent(at)
		border := 0

		__e = __c.Init("div"); if __e != nil { return }
		{
//line fitness.gox:339
			__e = __c.Set("class", "fit-scale"); if __e != nil { return }
			__e = __c.Submit(); if __e != nil { return }
			__e = __c.Init("div"); if __e != nil { return }
			{
//line fitness.gox:340
				__e = __c.Set("class", "fit-val"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.Init("b"); if __e != nil { return }
				{
//line fitness.gox:340
					__e = __c.Set("class", "c-" + z.Colors[z.Zone]); if __e != nil { return }
//line fitness.gox:340
					__e = __c.Set("style", pos); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:340
					__e = __c.Any(z.Value); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
			__e = __c.Init("div"); if __e != nil { return }
			{
//line fitness.gox:341
				__e = __c.Set("class", "fit-zones"); if __e != nil { return }
//line fitness.gox:341
				__e = __c.Set("style", pos); if __e != nil { return }
//line fitness.gox:341
				__e = __c.Set("aria-hidden", "true"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:342
				for i, share := range z.Shares {
//line fitness.gox:344
					class := "fit-zone " + z.Colors[i]
					if i == z.Zone {
						class += " on"
					}

					__e = __c.Init("i"); if __e != nil { return }
					{
//line fitness.gox:349
						__e = __c.Set("class", class); if __e != nil { return }
//line fitness.gox:349
						__e = __c.Set("style", "flex:" + strconv.Itoa(share)); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
				}
				__e = __c.Init("b"); if __e != nil { return }
				{
//line fitness.gox:351
					__e = __c.Set("class", "fit-zone-mark"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
			__e = __c.Init("div"); if __e != nil { return }
			{
//line fitness.gox:353
				__e = __c.Set("class", "fit-zone-kg"); if __e != nil { return }
//line fitness.gox:353
				__e = __c.Set("aria-hidden", "true"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:354
				for i, text := range z.Borders {
//line fitness.gox:356
					border += z.Shares[i]

//line fitness.gox:358
					if i == len(z.Borders)-1 || text != z.Borders[i+1] {
						__e = __c.Init("span"); if __e != nil { return }
						{
//line fitness.gox:359
							__e = __c.Set("style", "--at:" + strconv.Itoa(border) + "%"); if __e != nil { return }
							__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:359
							__e = __c.Any(text); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
					}
				}
			}
			__e = __c.Close(); if __e != nil { return }
		}
		__e = __c.Close(); if __e != nil { return }
	return })
//line fitness.gox:364
}

// weightBar is the weight among the five WHO zones.
func weightBar(l i18n.Lang, w fitness.Weight) zoneBar {
	z := zoneBar{Shares: zoneShare, Colors: zoneColor, Zone: w.Zone - fitness.ZoneRedLow, Within: w.Within,
		Value: i18n.Tf(l, "fmt.kg", w.Kg)}
	for i, kg := range w.Bounds {
		text := strconv.Itoa(kg)
		if i == len(w.Bounds)-1 {
			text = i18n.Tf(l, "fmt.kg", kg)
		}
		z.Borders = append(z.Borders, text)
	}
	return z
}

// resultBar is one exercise result among its zones.
func resultBar(sc fitness.Scale, seconds bool) zoneBar {
	z := zoneBar{Shares: resultShare, Colors: resultColor, Zone: sc.Zone, Within: sc.Within,
		Value: resultValue(sc.Value, seconds)}
	for _, b := range sc.Bounds {
		z.Borders = append(z.Borders, resultValue(b, seconds))
	}
	return z
}

func resultValue(v int, seconds bool) string {
	if v < 0 {
		return "—"
	}
	if seconds {
		return clock(v)
	}
	return strconv.Itoa(v)
}

//line fitness.gox:400
func (f fitnessPage) Main() gox.Elem {
	return gox.Elem(func(__c gox.Cursor) (__e error) {
		ctx := __c.Context(); _ = ctx
//line fitness.gox:402
		l := i18n.Lang(f.sess.Lang)
		back, backLabel := "/", "nav.home"
		test := path.Path{Page: path.Test}
		if f.fromSettings {
			back, backLabel, test.From = path.AssessmentSettingsURL, "nav.settings", "settings"
		}
		latest, previous, has, hasPrev := app.LatestFitness(f.sess.UserID)
		profile, _ := app.FitnessProfile(f.sess.UserID)
		weight, hasWeight := profile.WeightScale()
		scales, measured := profile.Scales(latest.Results)
		rows := []struct {
			Key     string
			Value   int
			Seconds bool
		}{
			{"fitness.r_push", latest.Results.PushUps, false}, {"fitness.r_squat", latest.Results.Squats, false},
			{"fitness.r_plank", latest.Results.PlankSec, true}, {"fitness.r_pull", latest.Results.PullUps, false},
		}
		// Each scale opens into its history when there is more than one
		// point: every test, and every weight entered.
		history := app.History(f.sess.UserID)
		indexChart := historyChart(l, history.Index, indexBands, strconv.Itoa)
		var charts [4]chart
		for i, r := range rows {
			if measured[i] {
				charts[i] = historyChart(l, history.Results[i], resultBands(scales[i].Bounds), func(v int) string { return resultValue(v, r.Seconds) })
			}
		}
		var weightChart chart
		if hasWeight {
			weightChart = historyChart(l, history.Weight, weightBands(weight.Bounds), func(v int) string { return i18n.Tf(l, "fmt.kg", v) })
		}

		__e = __c.Init("title"); if __e != nil { return }
		{
			__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:435
			__e = __c.Any(i18n.T(l, "fitness.title")); if __e != nil { return }
		}
		__e = __c.Close(); if __e != nil { return }
		__e = __c.Init("main"); if __e != nil { return }
		{
//line fitness.gox:436
			__e = __c.Set("class", "screen"); if __e != nil { return }
			__e = __c.Submit(); if __e != nil { return }
			__e = __c.Init("section"); if __e != nil { return }
			{
//line fitness.gox:437
				__e = __c.Set("class", "fit result"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.Init("div"); if __e != nil { return }
				{
//line fitness.gox:438
					__e = __c.Set("class", "lib-head"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
					__e = __c.Init("a"); if __e != nil { return }
					{
//line fitness.gox:439
						__e = __c.Set("href", back); if __e != nil { return }
//line fitness.gox:439
						__e = __c.Set("class", "lib-back"); if __e != nil { return }
//line fitness.gox:439
						__e = __c.Set("aria-label", i18n.T(l, backLabel)); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:439
						__e = __c.Any(icon("back", false)); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
					__e = __c.Init("h1"); if __e != nil { return }
					{
						__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:440
						__e = __c.Any(i18n.T(l, "fitness.title")); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
//line fitness.gox:442
				if has {
//line fitness.gox:443
					if latest.HasIndex {
//line fitness.gox:446
						if indexChart.ok() {
							__e = __c.Init("details"); if __e != nil { return }
							{
//line fitness.gox:447
								__e = __c.Set("class", "settings-card fit-total fit-hist"); if __e != nil { return }
								__e = __c.Submit(); if __e != nil { return }
								__e = __c.Init("summary"); if __e != nil { return }
								{
//line fitness.gox:448
									__e = __c.Set("aria-label", i18n.T(l, "fitness.index_name") + " · " + strconv.Itoa(latest.Index) + " " + i18n.T(l, "fitness.of100")); if __e != nil { return }
									__e = __c.Submit(); if __e != nil { return }
									__e = __c.Init("div"); if __e != nil { return }
									{
//line fitness.gox:449
										__e = __c.Set("class", "fit-total-head"); if __e != nil { return }
										__e = __c.Submit(); if __e != nil { return }
										__e = __c.Init("h2"); if __e != nil { return }
										{
											__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:449
											__e = __c.Any(i18n.T(l, "fitness.index_name")); if __e != nil { return }
										}
										__e = __c.Close(); if __e != nil { return }
//line fitness.gox:449
										__e = __c.Any(icon("expand", false)); if __e != nil { return }
									}
									__e = __c.Close(); if __e != nil { return }
//line fitness.gox:450
									__e = __c.Any(zoneScale(indexBar(latest.Index))); if __e != nil { return }
								}
								__e = __c.Close(); if __e != nil { return }
//line fitness.gox:452
								__e = __c.Any(chartSVG(indexChart)); if __e != nil { return }
							}
							__e = __c.Close(); if __e != nil { return }
						} else  {
							__e = __c.Init("div"); if __e != nil { return }
							{
//line fitness.gox:455
								__e = __c.Set("class", "settings-card fit-total"); if __e != nil { return }
//line fitness.gox:455
								__e = __c.Set("aria-label", i18n.T(l, "fitness.index_name") + " · " + strconv.Itoa(latest.Index) + " " + i18n.T(l, "fitness.of100")); if __e != nil { return }
								__e = __c.Submit(); if __e != nil { return }
								__e = __c.Init("h2"); if __e != nil { return }
								{
									__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:456
									__e = __c.Any(i18n.T(l, "fitness.index_name")); if __e != nil { return }
								}
								__e = __c.Close(); if __e != nil { return }
//line fitness.gox:457
								__e = __c.Any(zoneScale(indexBar(latest.Index))); if __e != nil { return }
							}
							__e = __c.Close(); if __e != nil { return }
						}
					} else  {
						__e = __c.Init("p"); if __e != nil { return }
						{
//line fitness.gox:461
							__e = __c.Set("class", "fit-level"); if __e != nil { return }
							__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:461
							__e = __c.Any(i18n.Tf(l, "fitness.completed", latest.Results.Count())); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
						__e = __c.Init("p"); if __e != nil { return }
						{
							__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:462
							__e = __c.Any(i18n.T(l, "fitness.index_requirements")); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
//line fitness.gox:463
						if hasPrev {
							__e = __c.Init("p"); if __e != nil { return }
							{
								__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:464
								__e = __c.Any(i18n.Tf(l, "fitness.last_index", previous.Index)); if __e != nil { return }
							}
							__e = __c.Close(); if __e != nil { return }
						}
//line fitness.gox:466
						if latest.Results.Count() == 4 {
							__e = __c.Init("a"); if __e != nil { return }
							{
//line fitness.gox:467
								__e = __c.Set("class", "btn"); if __e != nil { return }
//line fitness.gox:467
								__e = __c.Set("href", path.ProfileSettingsURL); if __e != nil { return }
								__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:467
								__e = __c.Any(i18n.T(l, "fitness.set_age")); if __e != nil { return }
							}
							__e = __c.Close(); if __e != nil { return }
						}
					}
					__e = __c.Init("div"); if __e != nil { return }
					{
//line fitness.gox:473
						__e = __c.Set("class", "settings-card"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:474
						for i, r := range rows {
//line fitness.gox:475
							if measured[i] {
//line fitness.gox:476
								__e = __c.Any(histRow(i18n.T(l, r.Key), resultBar(scales[i], r.Seconds), charts[i])); if __e != nil { return }
							} else  {
								__e = __c.Init("div"); if __e != nil { return }
								{
//line fitness.gox:478
									__e = __c.Set("class", "srow"); if __e != nil { return }
									__e = __c.Submit(); if __e != nil { return }
									__e = __c.Init("span"); if __e != nil { return }
									{
										__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:478
										__e = __c.Any(i18n.T(l, r.Key)); if __e != nil { return }
									}
									__e = __c.Close(); if __e != nil { return }
									__e = __c.Init("span"); if __e != nil { return }
									{
//line fitness.gox:478
										__e = __c.Set("class", "fit-res"); if __e != nil { return }
										__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:478
										__e = __c.Any(resultValue(r.Value, r.Seconds)); if __e != nil { return }
									}
									__e = __c.Close(); if __e != nil { return }
								}
								__e = __c.Close(); if __e != nil { return }
							}
						}
//line fitness.gox:483
						if hasWeight {
//line fitness.gox:484
							__e = __c.Any(histRow(i18n.T(l, "fitness.weight_row"), weightBar(l, weight), weightChart)); if __e != nil { return }
//line fitness.gox:485
						} else if latest.HasIndex {
							__e = __c.Init("div"); if __e != nil { return }
							{
//line fitness.gox:486
								__e = __c.Set("class", "srow"); if __e != nil { return }
								__e = __c.Submit(); if __e != nil { return }
								__e = __c.Init("span"); if __e != nil { return }
								{
									__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:486
									__e = __c.Any(i18n.T(l, "fitness.weight_row")); if __e != nil { return }
								}
								__e = __c.Close(); if __e != nil { return }
								__e = __c.Init("a"); if __e != nil { return }
								{
//line fitness.gox:486
									__e = __c.Set("class", "fit-score-link"); if __e != nil { return }
//line fitness.gox:486
									__e = __c.Set("href", path.ProfileSettingsURL); if __e != nil { return }
									__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:486
									__e = __c.Any(i18n.T(l, "fitness.set_body")); if __e != nil { return }
//line fitness.gox:486
									__e = __c.Any(icon("next", false)); if __e != nil { return }
								}
								__e = __c.Close(); if __e != nil { return }
							}
							__e = __c.Close(); if __e != nil { return }
						}
					}
					__e = __c.Close(); if __e != nil { return }
				}
//line fitness.gox:490
				__e = (doors.ALink{Model: test}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
					ctx := __c.Context(); _ = ctx
					__e = __c.Init("a"); if __e != nil { return }
					{
//line fitness.gox:490
						__e = __c.Set("class", "btn fit-go"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:490
						__e = __c.Any(i18n.T(l, "fitness.retest")); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
				return })); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
		}
		__e = __c.Close(); if __e != nil { return }
	return })
//line fitness.gox:493
}

// histRow is a result on its scale. With a history it opens, by the arrow,
// into the chart of every measurement.
//line fitness.gox:497
func histRow(label string, bar zoneBar, c chart) gox.Elem {
	return gox.Elem(func(__c gox.Cursor) (__e error) {
		ctx := __c.Context(); _ = ctx
//line fitness.gox:498
		if c.ok() {
			__e = __c.Init("details"); if __e != nil { return }
			{
//line fitness.gox:499
				__e = __c.Set("class", "fit-hist"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.Init("summary"); if __e != nil { return }
				{
//line fitness.gox:500
					__e = __c.Set("class", "srow fit-line"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
					__e = __c.Init("span"); if __e != nil { return }
					{
						__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:500
						__e = __c.Any(label); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
//line fitness.gox:500
					__e = __c.Any(zoneScale(bar)); if __e != nil { return }
//line fitness.gox:500
					__e = __c.Any(icon("expand", false)); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
//line fitness.gox:501
				__e = __c.Any(chartSVG(c)); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
		} else  {
			__e = __c.Init("div"); if __e != nil { return }
			{
//line fitness.gox:504
				__e = __c.Set("class", "srow fit-line"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.Init("span"); if __e != nil { return }
				{
					__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:504
					__e = __c.Any(label); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
//line fitness.gox:504
				__e = __c.Any(zoneScale(bar)); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
		}
	return })
//line fitness.gox:506
}

// chartSVG draws a history chart: the zones as bands, the line, a point for
// each measurement, the newest one filled.
//line fitness.gox:510
func chartSVG(c chart) gox.Elem {
	return gox.Elem(func(__c gox.Cursor) (__e error) {
		ctx := __c.Context(); _ = ctx
		__e = __c.Init("svg"); if __e != nil { return }
		{
//line fitness.gox:511
			__e = __c.Set("class", "fit-chart"); if __e != nil { return }
//line fitness.gox:511
			__e = __c.Set("viewBox", "0 0 " + num(chartW) + " " + num(chartH)); if __e != nil { return }
//line fitness.gox:511
			__e = __c.Set("aria-hidden", "true"); if __e != nil { return }
			__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:512
			for _, b := range c.Bands {
				__e = __c.Init("rect"); if __e != nil { return }
				{
//line fitness.gox:513
					__e = __c.Set("class", "band " + b.Color); if __e != nil { return }
//line fitness.gox:513
					__e = __c.Set("x", "0"); if __e != nil { return }
//line fitness.gox:513
					__e = __c.Set("y", b.Y); if __e != nil { return }
//line fitness.gox:513
					__e = __c.Set("width", num(chartW)); if __e != nil { return }
//line fitness.gox:513
					__e = __c.Set("height", b.H); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
			}
			__e = __c.Init("polyline"); if __e != nil { return }
			{
//line fitness.gox:515
				__e = __c.Set("class", "fit-chart-line"); if __e != nil { return }
//line fitness.gox:515
				__e = __c.Set("points", c.Line); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
//line fitness.gox:516
			for _, p := range c.Points {
//line fitness.gox:518
				class := "pt"
				if p.Last {
					class += " last"
				}

				__e = __c.Init("circle"); if __e != nil { return }
				{
//line fitness.gox:523
					__e = __c.Set("class", class); if __e != nil { return }
//line fitness.gox:523
					__e = __c.Set("cx", p.X); if __e != nil { return }
//line fitness.gox:523
					__e = __c.Set("cy", p.Y); if __e != nil { return }
//line fitness.gox:523
					__e = __c.Set("r", map[bool]string{true: "6", false: "4"}[p.Last]); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
//line fitness.gox:524
				if p.ShowValue {
					__e = __c.Init("text"); if __e != nil { return }
					{
//line fitness.gox:525
						__e = __c.Set("class", "val c-" + p.Color); if __e != nil { return }
//line fitness.gox:525
						__e = __c.Set("x", p.X); if __e != nil { return }
//line fitness.gox:525
						__e = __c.Set("y", p.Y); if __e != nil { return }
//line fitness.gox:525
						__e = __c.Set("dy", p.ValueDy); if __e != nil { return }
//line fitness.gox:525
						__e = __c.Set("text-anchor", p.Anchor); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:525
						__e = __c.Any(p.Value); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
				}
//line fitness.gox:527
				if p.ShowDate {
					__e = __c.Init("text"); if __e != nil { return }
					{
//line fitness.gox:528
						__e = __c.Set("class", "date"); if __e != nil { return }
//line fitness.gox:528
						__e = __c.Set("x", p.X); if __e != nil { return }
//line fitness.gox:528
						__e = __c.Set("y", num(chartH - 6)); if __e != nil { return }
//line fitness.gox:528
						__e = __c.Set("text-anchor", p.Anchor); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:528
						__e = __c.Any(p.Date); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
				}
			}
		}
		__e = __c.Close(); if __e != nil { return }
	return })
//line fitness.gox:532
}
