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
	"morning30/internal/content"
	"morning30/internal/fitness"
	"morning30/internal/i18n"
	"morning30/path"

	"github.com/doors-dev/doors"
	"github.com/doors-dev/gox"
)

// The fitness profile: "About you" inside settings, the voice-guided self-test
// and its result with the recommended program.

// Settings shows the score for a complete assessment or the number of measurements.
func fitnessSummary(l i18n.Lang, userID int64) string {
	latest, _, ok, _ := app.LatestFitness(userID)
	if !ok {
		return ""
	}
	if !latest.HasIndex {
		return i18n.Tf(l, "fitness.completed", latest.Results.Count())
	}
	return strconv.Itoa(latest.Index) + " · " + i18n.T(l, "fitness.level_"+latest.Level)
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
//line fitness.gox:60
func profileForm(sess auth.Session, saved func(context.Context)) gox.Elem {
	return gox.Elem(func(__c gox.Cursor) (__e error) {
		ctx := __c.Context(); _ = ctx
//line fitness.gox:62
		l := i18n.Lang(sess.Lang)
		p, _ := app.FitnessProfile(sess.UserID)
		status := doors.NewSource("")
		year := time.Now().Year()

		__e = __c.Init("div"); if __e != nil { return }
		{
//line fitness.gox:67
			__e = __c.Set("class", "fit-form"); if __e != nil { return }
//line fitness.gox:67
			__e = __c.Modify(doors.AChange{On: saveProfile(sess.UserID, status, saved)}); if __e != nil { return }
			__e = __c.Submit(); if __e != nil { return }
			__e = __c.Init("div"); if __e != nil { return }
			{
//line fitness.gox:68
				__e = __c.Set("class", "fit-nums"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.Init("fieldset"); if __e != nil { return }
				{
//line fitness.gox:69
					__e = __c.Set("class", "fit-born"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
					__e = __c.Init("legend"); if __e != nil { return }
					{
//line fitness.gox:70
						__e = __c.Set("class", "fit-label"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:70
						__e = __c.Any(i18n.T(l, "fitness.birth")); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
					__e = __c.Init("div"); if __e != nil { return }
					{
						__e = __c.Submit(); if __e != nil { return }
						__e = __c.InitVoid("input"); if __e != nil { return }
						{
//line fitness.gox:72
							__e = __c.Set("class", "text-input"); if __e != nil { return }
//line fitness.gox:72
							__e = __c.Set("name", "birth_year"); if __e != nil { return }
//line fitness.gox:72
							__e = __c.Set("type", "number"); if __e != nil { return }
//line fitness.gox:72
							__e = __c.Set("inputmode", "numeric"); if __e != nil { return }
//line fitness.gox:72
							__e = __c.Set("autocomplete", "bday-year"); if __e != nil { return }
//line fitness.gox:72
							__e = __c.Set("min", year - fitness.MaxAge); if __e != nil { return }
//line fitness.gox:72
							__e = __c.Set("max", year - fitness.MinAge); if __e != nil { return }
//line fitness.gox:72
							__e = __c.Set("value", numberValue(p.BirthYear)); if __e != nil { return }
//line fitness.gox:72
							__e = __c.Set("aria-label", i18n.T(l, "fitness.birth_year")); if __e != nil { return }
						}
						__e = __c.Submit(); if __e != nil { return }
						__e = __c.InitVoid("input"); if __e != nil { return }
						{
//line fitness.gox:73
							__e = __c.Set("class", "text-input"); if __e != nil { return }
//line fitness.gox:73
							__e = __c.Set("name", "birth_month"); if __e != nil { return }
//line fitness.gox:73
							__e = __c.Set("type", "number"); if __e != nil { return }
//line fitness.gox:73
							__e = __c.Set("inputmode", "numeric"); if __e != nil { return }
//line fitness.gox:73
							__e = __c.Set("autocomplete", "bday-month"); if __e != nil { return }
//line fitness.gox:73
							__e = __c.Set("min", "1"); if __e != nil { return }
//line fitness.gox:73
							__e = __c.Set("max", "12"); if __e != nil { return }
//line fitness.gox:73
							__e = __c.Set("value", numberValue(p.BirthMonth)); if __e != nil { return }
//line fitness.gox:73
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
//line fitness.gox:76
						__e = __c.Set("class", "fit-label"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:76
						__e = __c.Any(i18n.T(l, "fitness.height")); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
					__e = __c.InitVoid("input"); if __e != nil { return }
					{
//line fitness.gox:76
						__e = __c.Set("class", "text-input"); if __e != nil { return }
//line fitness.gox:76
						__e = __c.Set("name", "height"); if __e != nil { return }
//line fitness.gox:76
						__e = __c.Set("type", "number"); if __e != nil { return }
//line fitness.gox:76
						__e = __c.Set("inputmode", "numeric"); if __e != nil { return }
//line fitness.gox:76
						__e = __c.Set("min", "80"); if __e != nil { return }
//line fitness.gox:76
						__e = __c.Set("max", "250"); if __e != nil { return }
//line fitness.gox:76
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
//line fitness.gox:77
						__e = __c.Set("class", "fit-label"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:77
						__e = __c.Any(i18n.T(l, "fitness.weight")); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
					__e = __c.InitVoid("input"); if __e != nil { return }
					{
//line fitness.gox:77
						__e = __c.Set("class", "text-input"); if __e != nil { return }
//line fitness.gox:77
						__e = __c.Set("name", "weight"); if __e != nil { return }
//line fitness.gox:77
						__e = __c.Set("type", "number"); if __e != nil { return }
//line fitness.gox:77
						__e = __c.Set("inputmode", "numeric"); if __e != nil { return }
//line fitness.gox:77
						__e = __c.Set("min", "15"); if __e != nil { return }
//line fitness.gox:77
						__e = __c.Set("max", "300"); if __e != nil { return }
//line fitness.gox:77
						__e = __c.Set("value", numberValue(p.Weight)); if __e != nil { return }
					}
					__e = __c.Submit(); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
			__e = __c.Init("div"); if __e != nil { return }
			{
//line fitness.gox:79
				__e = __c.Set("class", "figure-grid"); if __e != nil { return }
//line fitness.gox:79
				__e = __c.Set("role", "radiogroup"); if __e != nil { return }
//line fitness.gox:79
				__e = __c.Set("aria-label", i18n.T(l, "settings.sex")); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:80
				for _, figure := range app.Figures {
					__e = __c.Init("label"); if __e != nil { return }
					{
//line fitness.gox:81
						__e = __c.Set("class", "figure-option"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
						__e = __c.InitVoid("input"); if __e != nil { return }
						{
//line fitness.gox:82
							__e = __c.Set("class", "figure-radio"); if __e != nil { return }
//line fitness.gox:82
							__e = __c.Set("type", "radio"); if __e != nil { return }
//line fitness.gox:82
							__e = __c.Set("name", "figure"); if __e != nil { return }
//line fitness.gox:82
							__e = __c.Set("value", figure); if __e != nil { return }
//line fitness.gox:82
							__e = __c.Set("checked", p.Sex == figure); if __e != nil { return }
						}
						__e = __c.Submit(); if __e != nil { return }
						__e = __c.Init("span"); if __e != nil { return }
						{
//line fitness.gox:83
							__e = __c.Set("class", "figure-choice"); if __e != nil { return }
							__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:83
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
//line fitness.gox:88
					__e = __c.Set("class", "fit-label"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:88
					__e = __c.Any(i18n.T(l, "fitness.concerns")); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
				__e = __c.Init("div"); if __e != nil { return }
				{
//line fitness.gox:89
					__e = __c.Set("class", "chips"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:90
					for _, c := range profileConcerns {
						__e = __c.Init("label"); if __e != nil { return }
						{
//line fitness.gox:91
							__e = __c.Set("class", "fit-chip"); if __e != nil { return }
							__e = __c.Submit(); if __e != nil { return }
							__e = __c.InitVoid("input"); if __e != nil { return }
							{
//line fitness.gox:91
								__e = __c.Set("type", "checkbox"); if __e != nil { return }
//line fitness.gox:91
								__e = __c.Set("name", "c_" + c.Key); if __e != nil { return }
//line fitness.gox:91
								__e = __c.Set("value", "1"); if __e != nil { return }
//line fitness.gox:91
								__e = __c.Set("checked", p.Has(c.Key)); if __e != nil { return }
							}
							__e = __c.Submit(); if __e != nil { return }
							__e = __c.Init("span"); if __e != nil { return }
							{
								__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:91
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
//line fitness.gox:95
			__e = __c.Any(status.Bind(func(key string) gox.Elem {
			return gox.Elem(func(__c gox.Cursor) (__e error) {
				ctx := __c.Context(); _ = ctx
//line fitness.gox:95
				if key != "" {
					__e = __c.Init("p"); if __e != nil { return }
					{
//line fitness.gox:95
						__e = __c.Set("class", "err"); if __e != nil { return }
//line fitness.gox:95
						__e = __c.Set("role", "alert"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:95
						__e = __c.Any(i18n.T(l, key)); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
				}
			return })
//line fitness.gox:95
		})); if __e != nil { return }
		}
		__e = __c.Close(); if __e != nil { return }
	return })
//line fitness.gox:97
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
	ID     string   `json:"id"`   // push | squat | plank | pull
	Kind   string   `json:"kind"` // count | minute | hold
	Max    int      `json:"max"`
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
	return testPayload{
		BCP47: i18n.BCP47(l),
		Voice: t.sess.VoiceMode != "off",
		FromSettings: t.fromSettings,
		Steps: []testStep{
			step("push", "count", "P01", "fitness.push_hint", fitness.MaxPushUps),
			step("squat", "minute", "L10", "fitness.squat_hint", fitness.MaxSquats),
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

//line fitness.gox:208
func (t testPage) Main() gox.Elem {
	return gox.Elem(func(__c gox.Cursor) (__e error) {
		ctx := __c.Context(); _ = ctx
//line fitness.gox:210
		l := i18n.Lang(t.sess.Lang)
		back, backLabel := "/", "nav.home"
		if t.fromSettings {
			back, backLabel = path.AssessmentSettingsURL, "nav.settings"
		}

		__e = __c.Init("title"); if __e != nil { return }
		{
			__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:216
			__e = __c.Any(i18n.T(l, "fitness.test")); if __e != nil { return }
		}
		__e = __c.Close(); if __e != nil { return }
		__e = __c.Init("div"); if __e != nil { return }
		{
//line fitness.gox:217
			__e = __c.Set("class", "player fit-test"); if __e != nil { return }
			__e = __c.Submit(); if __e != nil { return }
			__e = __c.Init("div"); if __e != nil { return }
			{
//line fitness.gox:218
				__e = __c.Set("class", "player-top"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.Init("a"); if __e != nil { return }
				{
//line fitness.gox:219
					__e = __c.Set("href", back); if __e != nil { return }
//line fitness.gox:219
					__e = __c.Set("class", "quit"); if __e != nil { return }
//line fitness.gox:219
					__e = __c.Set("aria-label", i18n.T(l, backLabel)); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:219
					__e = __c.Any(icon("back", false)); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
				__e = __c.Init("div"); if __e != nil { return }
				{
//line fitness.gox:220
					__e = __c.Set("class", "phase"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:220
					__e = __c.Any(i18n.T(l, "fitness.test")); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
				__e = __c.Init("div"); if __e != nil { return }
				{
//line fitness.gox:221
					__e = __c.Set("class", "pbar fit-bar"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
			__e = __c.Init("div"); if __e != nil { return }
			{
//line fitness.gox:223
				__e = __c.Set("class", "stage"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.Init("div"); if __e != nil { return }
				{
//line fitness.gox:224
					__e = __c.Set("class", "ex-visual"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
					__e = __c.InitVoid("img"); if __e != nil { return }
					{
//line fitness.gox:224
						__e = __c.Set("class", "ex-svg"); if __e != nil { return }
//line fitness.gox:224
						__e = __c.Set("alt", ""); if __e != nil { return }
					}
					__e = __c.Submit(); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
				__e = __c.Init("div"); if __e != nil { return }
				{
//line fitness.gox:225
					__e = __c.Set("class", "ex-name"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
				__e = __c.Init("p"); if __e != nil { return }
				{
//line fitness.gox:226
					__e = __c.Set("class", "fit-hint"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
				__e = __c.Init("div"); if __e != nil { return }
				{
//line fitness.gox:227
					__e = __c.Set("class", "fit-count"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
					__e = __c.Init("button"); if __e != nil { return }
					{
//line fitness.gox:228
						__e = __c.Set("class", "lvl-btn fit-minus"); if __e != nil { return }
//line fitness.gox:228
						__e = __c.Set("type", "button"); if __e != nil { return }
//line fitness.gox:228
						__e = __c.Set("aria-label", "−"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:228
						__e = __c.Any(icon("minus", false)); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
					__e = __c.Init("label"); if __e != nil { return }
					{
//line fitness.gox:229
						__e = __c.Set("class", "fit-entry"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
						__e = __c.InitVoid("input"); if __e != nil { return }
						{
//line fitness.gox:230
							__e = __c.Set("class", "fit-value"); if __e != nil { return }
//line fitness.gox:230
							__e = __c.Set("type", "number"); if __e != nil { return }
//line fitness.gox:230
							__e = __c.Set("inputmode", "numeric"); if __e != nil { return }
//line fitness.gox:230
							__e = __c.Set("enterkeyhint", "done"); if __e != nil { return }
//line fitness.gox:230
							__e = __c.Set("min", "0"); if __e != nil { return }
//line fitness.gox:230
							__e = __c.Set("step", "1"); if __e != nil { return }
							__e = __c.Set("required", true); if __e != nil { return }
//line fitness.gox:230
							__e = __c.Set("placeholder", "—"); if __e != nil { return }
						}
						__e = __c.Submit(); if __e != nil { return }
						__e = __c.Init("span"); if __e != nil { return }
						{
//line fitness.gox:231
							__e = __c.Set("class", "fit-unit"); if __e != nil { return }
							__e = __c.Submit(); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
					__e = __c.Init("button"); if __e != nil { return }
					{
//line fitness.gox:233
						__e = __c.Set("class", "lvl-btn fit-plus"); if __e != nil { return }
//line fitness.gox:233
						__e = __c.Set("type", "button"); if __e != nil { return }
//line fitness.gox:233
						__e = __c.Set("aria-label", "+"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:233
						__e = __c.Any(icon("plus", false)); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
				__e = __c.Init("div"); if __e != nil { return }
				{
//line fitness.gox:235
					__e = __c.Set("class", "fit-clock hidden"); if __e != nil { return }
//line fitness.gox:235
					__e = __c.Set("role", "timer"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
				__e = __c.Init("p"); if __e != nil { return }
				{
//line fitness.gox:236
					__e = __c.Set("class", "err fit-err hidden"); if __e != nil { return }
//line fitness.gox:236
					__e = __c.Set("role", "alert"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
			__e = __c.Init("div"); if __e != nil { return }
			{
//line fitness.gox:238
				__e = __c.Set("class", "done-row"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.Init("button"); if __e != nil { return }
				{
//line fitness.gox:239
					__e = __c.Set("class", "btn fit-timer hidden"); if __e != nil { return }
//line fitness.gox:239
					__e = __c.Set("type", "button"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
				__e = __c.Init("button"); if __e != nil { return }
				{
//line fitness.gox:240
					__e = __c.Set("class", "btn primary fit-main"); if __e != nil { return }
//line fitness.gox:240
					__e = __c.Set("type", "button"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:240
					__e = __c.Any(i18n.T(l, "workout.done")); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
			__e = __c.Init("div"); if __e != nil { return }
			{
//line fitness.gox:242
				__e = __c.Set("class", "controls"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.Init("button"); if __e != nil { return }
				{
//line fitness.gox:243
					__e = __c.Set("class", "btn fit-back"); if __e != nil { return }
//line fitness.gox:243
					__e = __c.Set("type", "button"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:243
					__e = __c.Any(i18n.T(l, "workout.prev")); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
				__e = __c.Init("button"); if __e != nil { return }
				{
//line fitness.gox:244
					__e = __c.Set("class", "btn fit-skip-step"); if __e != nil { return }
//line fitness.gox:244
					__e = __c.Set("type", "button"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:244
					__e = __c.Any(i18n.T(l, "workout.skip")); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
			__e = __c.Init("script"); if __e != nil { return }
			{
//line fitness.gox:246
				__e = __c.Set("src", assets.FitnessTest); if __e != nil { return }
				__e = __c.Set("inline", true); if __e != nil { return }
//line fitness.gox:246
				__e = __c.Set("data:payload", t.payload()); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.Raw(""); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
		}
		__e = __c.Close(); if __e != nil { return }
	return })
//line fitness.gox:248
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
var zoneShare = [5]int{12, 14, 34, 20, 20}

var zoneColor = [5]string{"red", "yellow", "green", "yellow", "red"}

// weightScale draws the five weight zones with a mark where the person is
// and, under the borders between the zones, the weight they stand for.
//line fitness.gox:269
func weightScale(l i18n.Lang, w fitness.Weight) gox.Elem {
	return gox.Elem(func(__c gox.Cursor) (__e error) {
		ctx := __c.Context(); _ = ctx
//line fitness.gox:271
		zone := w.Zone - fitness.ZoneRedLow
		start := 0
		for _, share := range zoneShare[:zone] {
			start += share
		}
		// Keep the mark off the very edge of its zone, so the zone stays in sight.
		at := float64(start) + math.Max(0.06, math.Min(0.94, w.Within))*float64(zoneShare[zone])
		border := 0

		__e = __c.Init("div"); if __e != nil { return }
		{
//line fitness.gox:280
			__e = __c.Set("class", "fit-zones"); if __e != nil { return }
//line fitness.gox:280
			__e = __c.Set("style", "--at:" + strconv.FormatFloat(at, 'f', 1, 64) + "%"); if __e != nil { return }
//line fitness.gox:280
			__e = __c.Set("aria-hidden", "true"); if __e != nil { return }
			__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:281
			for i, share := range zoneShare {
//line fitness.gox:283
				class := "fit-zone " + zoneColor[i]
				if i == zone {
					class += " on"
				}

				__e = __c.Init("i"); if __e != nil { return }
				{
//line fitness.gox:288
					__e = __c.Set("class", class); if __e != nil { return }
//line fitness.gox:288
					__e = __c.Set("style", "flex:" + strconv.Itoa(share)); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
			}
			__e = __c.Init("b"); if __e != nil { return }
			{
//line fitness.gox:290
				__e = __c.Set("class", "fit-zone-mark"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
		}
		__e = __c.Close(); if __e != nil { return }
		__e = __c.Init("div"); if __e != nil { return }
		{
//line fitness.gox:292
			__e = __c.Set("class", "fit-zone-kg"); if __e != nil { return }
//line fitness.gox:292
			__e = __c.Set("aria-hidden", "true"); if __e != nil { return }
			__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:293
			for i, kg := range w.Bounds {
//line fitness.gox:295
				border += zoneShare[i]
				text := strconv.Itoa(kg)
				if i == len(w.Bounds)-1 {
					text = i18n.Tf(l, "fmt.kg", kg)
				}

				__e = __c.Init("span"); if __e != nil { return }
				{
//line fitness.gox:301
					__e = __c.Set("style", "--at:" + strconv.Itoa(border) + "%"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:301
					__e = __c.Any(text); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
			}
		}
		__e = __c.Close(); if __e != nil { return }
	return })
//line fitness.gox:304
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

//line fitness.gox:316
func (f fitnessPage) Main() gox.Elem {
	return gox.Elem(func(__c gox.Cursor) (__e error) {
		ctx := __c.Context(); _ = ctx
//line fitness.gox:318
		l := i18n.Lang(f.sess.Lang)
		back, backLabel := "/", "nav.home"
		test := path.Path{Page: path.Test}
		if f.fromSettings {
			back, backLabel, test.From = path.AssessmentSettingsURL, "nav.settings", "settings"
		}
		latest, previous, has, hasPrev := app.LatestFitness(f.sess.UserID)
		profile, _ := app.FitnessProfile(f.sess.UserID)
		weight, hasWeight := profile.WeightScale()
		plan := app.FitnessPlan(f.sess.UserID)
		prog, _ := content.ReadyByKey(plan.Program)
		built := prog.Build()
		first, peak := content.MinutesSpan(built)
		rows := []struct {
			Key     string
			Value   int
			Seconds bool
		}{
			{"fitness.r_push", latest.Results.PushUps, false}, {"fitness.r_squat", latest.Results.Squats, false},
			{"fitness.r_plank", latest.Results.PlankSec, true}, {"fitness.r_pull", latest.Results.PullUps, false},
		}

		__e = __c.Init("title"); if __e != nil { return }
		{
			__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:340
			__e = __c.Any(i18n.T(l, "fitness.title")); if __e != nil { return }
		}
		__e = __c.Close(); if __e != nil { return }
		__e = __c.Init("main"); if __e != nil { return }
		{
//line fitness.gox:341
			__e = __c.Set("class", "screen"); if __e != nil { return }
			__e = __c.Submit(); if __e != nil { return }
			__e = __c.Init("section"); if __e != nil { return }
			{
//line fitness.gox:342
				__e = __c.Set("class", "fit result"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.Init("div"); if __e != nil { return }
				{
//line fitness.gox:343
					__e = __c.Set("class", "lib-head"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
					__e = __c.Init("a"); if __e != nil { return }
					{
//line fitness.gox:344
						__e = __c.Set("href", back); if __e != nil { return }
//line fitness.gox:344
						__e = __c.Set("class", "lib-back"); if __e != nil { return }
//line fitness.gox:344
						__e = __c.Set("aria-label", i18n.T(l, backLabel)); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:344
						__e = __c.Any(icon("back", false)); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
					__e = __c.Init("h1"); if __e != nil { return }
					{
						__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:345
						__e = __c.Any(i18n.T(l, "fitness.title")); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
//line fitness.gox:347
				if has {
//line fitness.gox:348
					if latest.HasIndex {
						__e = __c.Init("div"); if __e != nil { return }
						{
//line fitness.gox:349
							__e = __c.Set("class", "fit-score"); if __e != nil { return }
							__e = __c.Submit(); if __e != nil { return }
							__e = __c.Init("span"); if __e != nil { return }
							{
//line fitness.gox:350
								__e = __c.Set("class", "fit-index"); if __e != nil { return }
								__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:350
								__e = __c.Any(latest.Index); if __e != nil { return }
							}
							__e = __c.Close(); if __e != nil { return }
							__e = __c.Init("span"); if __e != nil { return }
							{
//line fitness.gox:351
								__e = __c.Set("class", "fit-of"); if __e != nil { return }
								__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:351
								__e = __c.Any(i18n.T(l, "fitness.of100")); if __e != nil { return }
							}
							__e = __c.Close(); if __e != nil { return }
//line fitness.gox:352
							if hasPrev {
								__e = __c.Init("span"); if __e != nil { return }
								{
//line fitness.gox:353
									__e = __c.Set("class", "fit-of"); if __e != nil { return }
									__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:353
									__e = __c.Any(i18n.Tf(l, "fitness.was", previous.Index)); if __e != nil { return }
								}
								__e = __c.Close(); if __e != nil { return }
							}
						}
						__e = __c.Close(); if __e != nil { return }
						__e = __c.Init("p"); if __e != nil { return }
						{
//line fitness.gox:356
							__e = __c.Set("class", "fit-level"); if __e != nil { return }
							__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:356
							__e = __c.Any(i18n.T(l, "fitness.level_"+latest.Level)); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
					} else  {
						__e = __c.Init("p"); if __e != nil { return }
						{
//line fitness.gox:358
							__e = __c.Set("class", "fit-level"); if __e != nil { return }
							__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:358
							__e = __c.Any(i18n.Tf(l, "fitness.completed", latest.Results.Count())); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
						__e = __c.Init("p"); if __e != nil { return }
						{
							__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:359
							__e = __c.Any(i18n.T(l, "fitness.index_requirements")); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
//line fitness.gox:360
						if hasPrev {
							__e = __c.Init("p"); if __e != nil { return }
							{
								__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:361
								__e = __c.Any(i18n.Tf(l, "fitness.last_index", previous.Index)); if __e != nil { return }
							}
							__e = __c.Close(); if __e != nil { return }
						}
//line fitness.gox:363
						if latest.Results.Count() == 4 {
							__e = __c.Init("a"); if __e != nil { return }
							{
//line fitness.gox:364
								__e = __c.Set("class", "btn"); if __e != nil { return }
//line fitness.gox:364
								__e = __c.Set("href", path.ProfileSettingsURL); if __e != nil { return }
								__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:364
								__e = __c.Any(i18n.T(l, "fitness.set_age")); if __e != nil { return }
							}
							__e = __c.Close(); if __e != nil { return }
						}
					}
					__e = __c.Init("div"); if __e != nil { return }
					{
//line fitness.gox:367
						__e = __c.Set("class", "settings-card"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:368
						for _, r := range rows {
							__e = __c.Init("div"); if __e != nil { return }
							{
//line fitness.gox:369
								__e = __c.Set("class", "srow"); if __e != nil { return }
								__e = __c.Submit(); if __e != nil { return }
								__e = __c.Init("span"); if __e != nil { return }
								{
									__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:369
									__e = __c.Any(i18n.T(l, r.Key)); if __e != nil { return }
								}
								__e = __c.Close(); if __e != nil { return }
								__e = __c.Init("span"); if __e != nil { return }
								{
//line fitness.gox:369
									__e = __c.Set("class", "fit-res"); if __e != nil { return }
									__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:369
									__e = __c.Any(resultValue(r.Value, r.Seconds)); if __e != nil { return }
								}
								__e = __c.Close(); if __e != nil { return }
							}
							__e = __c.Close(); if __e != nil { return }
						}
//line fitness.gox:373
						if hasWeight {
							__e = __c.Init("div"); if __e != nil { return }
							{
//line fitness.gox:374
								__e = __c.Set("class", "srow fit-weight"); if __e != nil { return }
								__e = __c.Submit(); if __e != nil { return }
								__e = __c.Init("div"); if __e != nil { return }
								{
//line fitness.gox:375
									__e = __c.Set("class", "fit-weight-top"); if __e != nil { return }
									__e = __c.Submit(); if __e != nil { return }
									__e = __c.Init("span"); if __e != nil { return }
									{
										__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:375
										__e = __c.Any(i18n.T(l, "fitness.weight_row")); if __e != nil { return }
									}
									__e = __c.Close(); if __e != nil { return }
									__e = __c.Init("span"); if __e != nil { return }
									{
//line fitness.gox:375
										__e = __c.Set("class", "fit-res"); if __e != nil { return }
										__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:375
										__e = __c.Any(i18n.Tf(l, "fmt.kg", weight.Kg)); if __e != nil { return }
									}
									__e = __c.Close(); if __e != nil { return }
								}
								__e = __c.Close(); if __e != nil { return }
//line fitness.gox:376
								__e = __c.Any(weightScale(l, weight)); if __e != nil { return }
							}
							__e = __c.Close(); if __e != nil { return }
//line fitness.gox:378
						} else if latest.HasIndex {
							__e = __c.Init("div"); if __e != nil { return }
							{
//line fitness.gox:379
								__e = __c.Set("class", "srow"); if __e != nil { return }
								__e = __c.Submit(); if __e != nil { return }
								__e = __c.Init("span"); if __e != nil { return }
								{
									__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:379
									__e = __c.Any(i18n.T(l, "fitness.weight_row")); if __e != nil { return }
								}
								__e = __c.Close(); if __e != nil { return }
								__e = __c.Init("a"); if __e != nil { return }
								{
//line fitness.gox:379
									__e = __c.Set("class", "fit-score-link"); if __e != nil { return }
//line fitness.gox:379
									__e = __c.Set("href", path.ProfileSettingsURL); if __e != nil { return }
									__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:379
									__e = __c.Any(i18n.T(l, "fitness.set_body")); if __e != nil { return }
//line fitness.gox:379
									__e = __c.Any(icon("next", false)); if __e != nil { return }
								}
								__e = __c.Close(); if __e != nil { return }
							}
							__e = __c.Close(); if __e != nil { return }
						}
					}
					__e = __c.Close(); if __e != nil { return }
				}
//line fitness.gox:383
				__e = (doors.ALink{Model: test}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
					ctx := __c.Context(); _ = ctx
					__e = __c.Init("a"); if __e != nil { return }
					{
//line fitness.gox:383
						__e = __c.Set("class", "btn fit-go"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:383
						__e = __c.Any(i18n.T(l, "fitness.retest")); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
				return })); if __e != nil { return }
				__e = __c.Init("div"); if __e != nil { return }
				{
//line fitness.gox:384
					__e = __c.Set("class", "settings-card fit-plan"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
					__e = __c.Init("p"); if __e != nil { return }
					{
//line fitness.gox:385
						__e = __c.Set("class", "fit-plan-name"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:385
						__e = __c.Any(prog.TitleIn(f.sess.Lang)); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
					__e = __c.Init("p"); if __e != nil { return }
					{
//line fitness.gox:386
						__e = __c.Set("class", "fit-plan-meta"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:387
						if !built.FixedDifficulty {
//line fitness.gox:387
							__e = __c.Many(i18n.T(l, "settings.difficulty"), " ", levelLabel(l, plan.Level), " · "); if __e != nil { return }
						}
//line fitness.gox:388
						__e = __c.Many(i18n.Tn(l, "fmt.rounds", plan.Rounds), " · ", i18n.Tf(l, "fmt.min_range", first, peak)); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
//line fitness.gox:391
				__e = (doors.AClick{On: f.start}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
					ctx := __c.Context(); _ = ctx
					__e = __c.Init("button"); if __e != nil { return }
					{
//line fitness.gox:391
						__e = __c.Set("class", "btn primary fit-go"); if __e != nil { return }
//line fitness.gox:391
						__e = __c.Set("type", "button"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
//line fitness.gox:391
						__e = __c.Any(i18n.T(l, "home.start")); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
				return })); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
		}
		__e = __c.Close(); if __e != nil { return }
	return })
//line fitness.gox:394
}

// start switches to the recommended program and begins its next day.
func (f fitnessPage) start(ctx context.Context, r doors.RequestPointer) bool {
	if err := app.ApplyFitnessPlan(f.sess.UserID, f.sess.Lang); err != nil {
		return false
	}
	f.path.Update(ctx, path.Path{Page: path.Start})
	return false
}
