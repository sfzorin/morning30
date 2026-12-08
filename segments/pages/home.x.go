// Managed by GoX v0.1.36

//line home.gox:1
package pages

import (
	"context"
	"fmt"
	"time"

	"morning30/assets"
	"morning30/internal/app"
	"morning30/internal/coach"
	"morning30/internal/auth"
	"morning30/internal/content"
	"morning30/internal/i18n"
	"morning30/path"

	"github.com/doors-dev/doors"
	"github.com/doors-dev/gox"
)

// homePage is the dashboard: today's session, the date-based streak calendar,
// and the separate looping 30-day cycle track.
type homePage struct {
	sess auth.Session
	auth doors.Source[auth.Session]
	path doors.Source[path.Path]
}

//line home.gox:28
func (h homePage) Main() gox.Elem {
	return gox.Elem(func(__c gox.Cursor) (__e error) {
		ctx := __c.Context(); _ = ctx
//line home.gox:30
		l := i18n.Lang(h.sess.Lang)
		today := app.Today()
		pos := app.CurrentPosition(h.sess.UserID)
		streak, _ := app.DB.Streak(h.sess.UserID, today)
		doneToday, _ := app.DB.HasActivity(h.sess.UserID, today)

		cycle := pos/content.TotalDays + 1
		curDay := pos%content.TotalDays + 1
		w := app.UserWorkout(h.sess.UserID, curDay)
		mainRounds := 1
		for _, item := range w.Items {
			if item.Slot == content.Main && item.Round > mainRounds {
				mainRounds = item.Round
			}
		}

		startLabel := i18n.T(l, "home.start")
		if pos > 0 {
			startLabel = i18n.T(l, "home.continue")
		}
		if doneToday {
			startLabel = i18n.T(l, "home.repeat")
		}

		greeting := i18n.T(l, "home.morning")
		if h.sess.Name != "" {
			greeting += ", " + h.sess.Name
		}
		greeting += "!"

		monthOffset := doors.NewSource(0)
		selected := app.SelectedPrograms(h.sess.UserID)
		resumeData := map[string]any{"userId": h.sess.UserID, "position": pos, "programKey": app.WorkoutProgramKey(h.sess.UserID), "streak": streak, "restartAt": app.CycleRestartAt(h.sess.UserID)}

		__e = __c.Init("title"); if __e != nil { return }
		{
			__e = __c.Submit(); if __e != nil { return }
//line home.gox:64
			__e = __c.Any(i18n.T(l, "app.name")); if __e != nil { return }
		}
		__e = __c.Close(); if __e != nil { return }
		__e = __c.Init("main"); if __e != nil { return }
		{
//line home.gox:65
			__e = __c.Set("class", "screen"); if __e != nil { return }
			__e = __c.Submit(); if __e != nil { return }
//line home.gox:66
			__e = __c.Any(header{sess: h.sess, auth: h.auth, path: h.path, streak: streak, title: greeting}); if __e != nil { return }
//line home.gox:68
			if h.sess.IsGuest {
				__e = __c.Init("div"); if __e != nil { return }
				{
//line home.gox:69
					__e = __c.Set("class", "guest-note"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
					__e = __c.Init("span"); if __e != nil { return }
					{
						__e = __c.Submit(); if __e != nil { return }
//line home.gox:70
						__e = __c.Any(i18n.T(l, "guest.note")); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
//line home.gox:71
					__e = (doors.ALink{Model: path.Path{Page: path.Register}}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
						ctx := __c.Context(); _ = ctx
						__e = __c.Init("a"); if __e != nil { return }
						{
//line home.gox:71
							__e = __c.Set("class", "btn primary small"); if __e != nil { return }
							__e = __c.Submit(); if __e != nil { return }
//line home.gox:71
							__e = __c.Any(i18n.T(l, "auth.register")); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
					return })); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
			}
			__e = __c.Init("section"); if __e != nil { return }
			{
//line home.gox:75
				__e = __c.Set("class", "hero"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
//line home.gox:76
				if doneToday {
					__e = __c.Init("p"); if __e != nil { return }
					{
//line home.gox:77
						__e = __c.Set("class", "done-banner"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
//line home.gox:77
						__e = __c.Any(i18n.T(l, "home.done_today")); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
				}
//line home.gox:79
				__e = (doors.ALink{Model: path.Path{Page: path.Program}}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
					ctx := __c.Context(); _ = ctx
					__e = __c.Init("a"); if __e != nil { return }
					{
//line home.gox:79
						__e = __c.Set("class", "hero-program"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
//line home.gox:79
						__e = __c.Any(app.ProgramTitle(h.sess.UserID, h.sess.Lang)); if __e != nil { return }
//line home.gox:79
						__e = __c.Any(icon("settings", false)); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
				return })); if __e != nil { return }
				__e = __c.Init("div"); if __e != nil { return }
				{
//line home.gox:81
					__e = __c.Set("class", "day-num"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
//line home.gox:81
					__e = __c.Any(i18n.Tf(l, "fmt.day", curDay)); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
				__e = __c.Init("div"); if __e != nil { return }
				{
//line home.gox:82
					__e = __c.Set("class", "day-meta"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
					__e = __c.Init("span"); if __e != nil { return }
					{
						__e = __c.Submit(); if __e != nil { return }
//line home.gox:83
						__e = __c.Many(i18n.T(l, "home.rounds"), ": ", mainRounds); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
//line home.gox:84
					__e = (doors.ALink{Model: path.Path{Page: path.Today}}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
						ctx := __c.Context(); _ = ctx
						__e = __c.Init("a"); if __e != nil { return }
						{
//line home.gox:84
							__e = __c.Set("class", "day-count"); if __e != nil { return }
							__e = __c.Submit(); if __e != nil { return }
//line home.gox:84
							__e = __c.Any(i18n.Tn(l, "fmt.exercises", len(w.Items))); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
					return })); if __e != nil { return }
					__e = __c.Init("span"); if __e != nil { return }
					{
						__e = __c.Submit(); if __e != nil { return }
//line home.gox:85
						__e = __c.Many("≈ ", i18n.Tf(l, "fmt.min", minutes(w.EstSec))); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
//line home.gox:86
					if lv := app.DB.GetLevel(h.sess.UserID); !w.FixedDifficulty && lv != 0 {
						__e = __c.Init("span"); if __e != nil { return }
						{
							__e = __c.Submit(); if __e != nil { return }
//line home.gox:87
							__e = __c.Many(i18n.T(l, "home.level"), " ", levelLabel(l, lv)); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
					}
				}
				__e = __c.Close(); if __e != nil { return }
//line home.gox:91
				__e = (doors.ALink{Model: path.Path{Page: path.Start}}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
					ctx := __c.Context(); _ = ctx
					__e = __c.Init("a"); if __e != nil { return }
					{
//line home.gox:91
						__e = __c.Set("class", "btn primary big start-workout"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
//line home.gox:91
						__e = __c.Any(startLabel); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
				return })); if __e != nil { return }
				__e = __c.Init("a"); if __e != nil { return }
				{
//line home.gox:92
					__e = __c.Set("class", "btn primary big resume-workout hidden"); if __e != nil { return }
//line home.gox:92
					__e = __c.Set("href", "/"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
//line home.gox:92
					__e = __c.Any(i18n.T(l, "home.continue")); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
				__e = __c.Init("p"); if __e != nil { return }
				{
//line home.gox:93
					__e = __c.Set("class", "home-save-status hidden"); if __e != nil { return }
//line home.gox:93
					__e = __c.Set("role", "status"); if __e != nil { return }
//line home.gox:93
					__e = __c.Set("data-pending", i18n.T(l, "done.save_pending")); if __e != nil { return }
//line home.gox:93
					__e = __c.Set("data-saved", i18n.T(l, "done.saved")); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
//line home.gox:96
			__e = __c.Any(h.programs(selected)); if __e != nil { return }
			__e = __c.Init("details"); if __e != nil { return }
			{
//line home.gox:100
				__e = __c.Set("class", "streak"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.Init("summary"); if __e != nil { return }
				{
//line home.gox:101
					__e = __c.Set("class", "streak-row"); if __e != nil { return }
//line home.gox:101
					__e = __c.Set("aria-label", i18n.T(l, "home.calendar")); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
					__e = __c.Init("span"); if __e != nil { return }
					{
//line home.gox:102
						__e = __c.Set("class", "fire"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
//line home.gox:102
						__e = __c.Any(flameMark(30)); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
					__e = __c.Init("span"); if __e != nil { return }
					{
//line home.gox:104
						__e = __c.Set("class", "streak-n"); if __e != nil { return }
//line home.gox:104
						__e = __c.Set("aria-label", i18n.T(l, "home.streak") + " " + fmt.Sprint(streak)); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
//line home.gox:104
						__e = __c.Any(streak); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
//line home.gox:105
					__e = __c.Any(h.week(l, today)); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
				__e = __c.Init("section"); if __e != nil { return }
				{
//line home.gox:108
					__e = __c.Set("class", "calendar"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
//line home.gox:109
					__e = __c.Any(h.month(monthOffset)); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
			__e = __c.Init("section"); if __e != nil { return }
			{
//line home.gox:114
				__e = __c.Set("class", "cycle"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.Init("h3"); if __e != nil { return }
				{
					__e = __c.Submit(); if __e != nil { return }
//line home.gox:115
					__e = __c.Any(i18n.Tf(l, "fmt.cycle", cycle)); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
//line home.gox:118
				load := app.CycleLoad(h.sess.UserID)
				shown := make([]int, len(load))
				for i, sec := range load {
					shown[i] = minutes(sec)
				}
				light := content.LightDays(shown)

				__e = __c.Init("div"); if __e != nil { return }
				{
//line home.gox:125
					__e = __c.Set("class", "cyc-grid"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
//line home.gox:126
					for d := 1; d <= content.TotalDays; d++ {
//line home.gox:127
						__e = __c.Any(h.cycleCell(l, d, curDay, load[d-1], light[d])); if __e != nil { return }
					}
				}
				__e = __c.Close(); if __e != nil { return }
//line home.gox:130
				if len(light) > 0 {
					__e = __c.Init("p"); if __e != nil { return }
					{
//line home.gox:131
						__e = __c.Set("class", "cyc-legend"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
						__e = __c.Init("i"); if __e != nil { return }
						{
							__e = __c.Submit(); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
//line home.gox:131
						__e = __c.Any(i18n.T(l, "landing.light")); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
				}
			}
			__e = __c.Close(); if __e != nil { return }
			__e = __c.Init("script"); if __e != nil { return }
			{
//line home.gox:134
				__e = __c.Set("src", assets.WorkoutHome()); if __e != nil { return }
				__e = __c.Set("inline", true); if __e != nil { return }
//line home.gox:134
				__e = __c.Set("data:resume", resumeData); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.Raw(""); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
//line home.gox:135
			if coach.FromEnv().Enabled() || coach.ParentContext(app.WorkoutAccess(h.sess.UserID)) {
//line home.gox:136
				__e = (doors.ALink{Model: path.Path{Page: path.Coach}}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
					ctx := __c.Context(); _ = ctx
					__e = __c.Init("a"); if __e != nil { return }
					{
//line home.gox:136
						__e = __c.Set("class", "coach-fab"); if __e != nil { return }
//line home.gox:136
						__e = __c.Set("aria-label", i18n.T(l, "coach.title")); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
//line home.gox:136
						__e = __c.Any(icon("sparkles", false)); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
				return })); if __e != nil { return }
			}
		}
		__e = __c.Close(); if __e != nil { return }
	return })
//line home.gox:139
}

// programs offers quick switching. A newcomer who has not picked anything sees
// popular ready programs and the link to all of them; once the user has
// programs of their own, only their other selected programs are shown (and
// nothing when there are none), so the home screen stays quiet.
//line home.gox:145
func (h homePage) programs(selected []app.SelectedView) gox.Elem {
	return gox.Elem(func(__c gox.Cursor) (__e error) {
		ctx := __c.Context(); _ = ctx
//line home.gox:147
		l := i18n.Lang(h.sess.Lang)
		var others []app.SelectedView
		for _, p := range selected {
			if !p.Current {
				others = append(others, p)
			}
		}
		newcomer := len(selected) == 0 && !app.HasCustomProgram(h.sess.UserID)
		current := app.CurrentSource(h.sess.UserID)

//line home.gox:157
		if newcomer {
			__e = __c.Init("section"); if __e != nil { return }
			{
//line home.gox:158
				__e = __c.Set("class", "courses"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.Init("div"); if __e != nil { return }
				{
//line home.gox:159
					__e = __c.Set("class", "courses-head"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
					__e = __c.Init("h3"); if __e != nil { return }
					{
						__e = __c.Submit(); if __e != nil { return }
//line home.gox:160
						__e = __c.Any(i18n.T(l, "home.programs_ready")); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
//line home.gox:161
					__e = (doors.ALink{Model: path.Path{Page: path.Programs}}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
						ctx := __c.Context(); _ = ctx
						__e = __c.Init("a"); if __e != nil { return }
						{
//line home.gox:161
							__e = __c.Set("class", "all-link"); if __e != nil { return }
							__e = __c.Submit(); if __e != nil { return }
//line home.gox:161
							__e = __c.Any(i18n.T(l, "home.all_programs")); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
					return })); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
				__e = __c.Init("div"); if __e != nil { return }
				{
//line home.gox:163
					__e = __c.Set("class", "course-list"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
//line home.gox:164
					for _, key := range content.PopularKeys() {
//line home.gox:166
						p, _ := content.ReadyByKey(key)
						first, peak := content.MinutesSpan(p.Build())

//line home.gox:169
						__e = (doors.ALink{Model: path.Path{Page: path.Programs, From: "home", Course: key}}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
							ctx := __c.Context(); _ = ctx
							__e = __c.Init("a"); if __e != nil { return }
							{
//line home.gox:169
								__e = __c.Set("class", courseClass(key == current)); if __e != nil { return }
								__e = __c.Submit(); if __e != nil { return }
								__e = __c.Init("span"); if __e != nil { return }
								{
//line home.gox:170
									__e = __c.Set("class", "course-title"); if __e != nil { return }
									__e = __c.Submit(); if __e != nil { return }
//line home.gox:170
									__e = __c.Any(p.TitleIn(h.sess.Lang)); if __e != nil { return }
								}
								__e = __c.Close(); if __e != nil { return }
								__e = __c.Init("span"); if __e != nil { return }
								{
//line home.gox:171
									__e = __c.Set("class", "course-meta"); if __e != nil { return }
									__e = __c.Submit(); if __e != nil { return }
//line home.gox:171
									__e = __c.Any(i18n.Tf(l, "fmt.min_range", first, peak)); if __e != nil { return }
								}
								__e = __c.Close(); if __e != nil { return }
							}
							__e = __c.Close(); if __e != nil { return }
						return })); if __e != nil { return }
					}
				}
				__e = __c.Close(); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
		} else  {
			__e = __c.Init("section"); if __e != nil { return }
			{
//line home.gox:178
				__e = __c.Set("class", "courses"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
//line home.gox:179
				if len(others) > 0 {
					__e = __c.Init("div"); if __e != nil { return }
					{
//line home.gox:180
						__e = __c.Set("class", "courses-head"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
						__e = __c.Init("h3"); if __e != nil { return }
						{
							__e = __c.Submit(); if __e != nil { return }
//line home.gox:181
							__e = __c.Any(i18n.T(l, "home.switch")); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
				}
				__e = __c.Init("div"); if __e != nil { return }
				{
//line home.gox:184
					__e = __c.Set("class", "course-list"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
//line home.gox:185
					for _, p := range others {
//line home.gox:186
						__e = (doors.AClick{On: h.pickSelected(p.ID)}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
							ctx := __c.Context(); _ = ctx
							__e = __c.Init("button"); if __e != nil { return }
							{
//line home.gox:186
								__e = __c.Set("class", "course-card"); if __e != nil { return }
//line home.gox:186
								__e = __c.Set("type", "button"); if __e != nil { return }
								__e = __c.Submit(); if __e != nil { return }
								__e = __c.Init("span"); if __e != nil { return }
								{
//line home.gox:187
									__e = __c.Set("class", "course-title"); if __e != nil { return }
									__e = __c.Submit(); if __e != nil { return }
//line home.gox:187
									__e = __c.Any(p.Name); if __e != nil { return }
								}
								__e = __c.Close(); if __e != nil { return }
								__e = __c.Init("span"); if __e != nil { return }
								{
//line home.gox:188
									__e = __c.Set("class", "course-meta"); if __e != nil { return }
									__e = __c.Submit(); if __e != nil { return }
//line home.gox:188
									__e = __c.Any(i18n.Tf(l, "fmt.on_day", p.Day)); if __e != nil { return }
								}
								__e = __c.Close(); if __e != nil { return }
							}
							__e = __c.Close(); if __e != nil { return }
						return })); if __e != nil { return }
					}
//line home.gox:191
					__e = (doors.ALink{Model: path.Path{Page: path.Programs}}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
						ctx := __c.Context(); _ = ctx
						__e = __c.Init("a"); if __e != nil { return }
						{
//line home.gox:191
							__e = __c.Set("class", "course-card add-card"); if __e != nil { return }
							__e = __c.Submit(); if __e != nil { return }
//line home.gox:192
							__e = __c.Any(icon("plus", false)); if __e != nil { return }
							__e = __c.Init("span"); if __e != nil { return }
							{
//line home.gox:193
								__e = __c.Set("class", "course-title"); if __e != nil { return }
								__e = __c.Submit(); if __e != nil { return }
//line home.gox:193
								__e = __c.Any(i18n.T(l, "home.add_program")); if __e != nil { return }
							}
							__e = __c.Close(); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
					return })); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
		}
	return })
//line home.gox:198
}

func courseClass(on bool) string {
	if on {
		return "course-card on"
	}
	return "course-card"
}

// pickSelected switches to one of the user's selected programs.
func (h homePage) pickSelected(id int64) func(context.Context, doors.RequestPointer) bool {
	return func(ctx context.Context, r doors.RequestPointer) bool {
		if app.SelectByID(h.sess.UserID, id) == nil {
			_ = r.After(doors.ActionLocationReload{})
		}
		return false
	}
}

// week renders Monday to Sunday of this week: a flame for a day with a
// workout, the date otherwise, and a ring around today.
//line home.gox:219
func (h homePage) week(l i18n.Lang, todayStr string) gox.Elem {
	return gox.Elem(func(__c gox.Cursor) (__e error) {
		ctx := __c.Context(); _ = ctx
//line home.gox:221
		day, err := time.ParseInLocation("2006-01-02", todayStr, time.Local)
		if err != nil {
			day = time.Now()
		}
		monday := day.AddDate(0, 0, -((int(day.Weekday()) + 6) % 7))
		sunday := monday.AddDate(0, 0, 6)
		acts, _ := app.DB.ActivityInRange(h.sess.UserID, monday.Format("2006-01-02"), sunday.Format("2006-01-02"))

		__e = __c.Init("span"); if __e != nil { return }
		{
//line home.gox:229
			__e = __c.Set("class", "week"); if __e != nil { return }
//line home.gox:229
			__e = __c.Set("aria-hidden", "true"); if __e != nil { return }
			__e = __c.Submit(); if __e != nil { return }
//line home.gox:230
			for wd := 0; wd < 7; wd++ {
//line home.gox:232
				date := monday.AddDate(0, 0, wd)
				ds := date.Format("2006-01-02")
				cls := "wk-day"
				if ds == todayStr {
					cls += " today"
				}
				if ds > todayStr {
					cls += " future"
				}

				__e = __c.Init("span"); if __e != nil { return }
				{
//line home.gox:242
					__e = __c.Set("class", cls); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
					__e = __c.Init("small"); if __e != nil { return }
					{
						__e = __c.Submit(); if __e != nil { return }
//line home.gox:243
						__e = __c.Any(i18n.Weekday(l, wd)); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
					__e = __c.Init("b"); if __e != nil { return }
					{
						__e = __c.Submit(); if __e != nil { return }
//line home.gox:244
						if acts[ds] {
//line home.gox:244
							__e = __c.Any(flameMark(14)); if __e != nil { return }
						} else  {
//line home.gox:244
							__e = __c.Any(date.Day()); if __e != nil { return }
						}
					}
					__e = __c.Close(); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
			}
		}
		__e = __c.Close(); if __e != nil { return }
	return })
//line home.gox:248
}

// month renders the date calendar for the current month ± offset, reactively.
//line home.gox:251
func (h homePage) month(monthOffset doors.Source[int]) gox.Elem {
	return gox.Elem(func(__c gox.Cursor) (__e error) {
		ctx := __c.Context(); _ = ctx
//line home.gox:252
		__e = __c.Any(monthOffset.Bind(func(off int) gox.Elem {
		return gox.Elem(func(__c gox.Cursor) (__e error) {
			ctx := __c.Context(); _ = ctx
//line home.gox:254
			now := time.Now()
			base := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.Local)
			disp := base.AddDate(0, off, 0)
			year := disp.Year()
			month := int(disp.Month())
			daysIn := time.Date(year, time.Month(month)+1, 0, 0, 0, 0, 0, time.Local).Day()
			lead := (int(disp.Weekday()) + 6) % 7 // Monday-first leading blanks
			first := disp.Format("2006-01-02")
			last := time.Date(year, time.Month(month), daysIn, 0, 0, 0, 0, time.Local).Format("2006-01-02")
			acts, _ := app.DB.ActivityInRange(h.sess.UserID, first, last)
			todayStr := app.Today()
			l := i18n.Lang(h.sess.Lang)

			__e = __c.Init("div"); if __e != nil { return }
			{
//line home.gox:267
				__e = __c.Set("class", "cal-head"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
//line home.gox:268
				__e = (doors.AClick{On: func(ctx context.Context, r doors.RequestPointer) bool {
				monthOffset.Mutate(ctx, func(o int) int { return o - 1 })
				return false
			}}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
					ctx := __c.Context(); _ = ctx
					__e = __c.Init("button"); if __e != nil { return }
					{
						__e = __c.Set("data-early-action", true); if __e != nil { return }
//line home.gox:271
						__e = __c.Set("class", "cal-nav"); if __e != nil { return }
//line home.gox:271
						__e = __c.Set("type", "button"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
//line home.gox:271
						__e = __c.Any(icon("prev", false)); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
				return })); if __e != nil { return }
				__e = __c.Init("span"); if __e != nil { return }
				{
//line home.gox:272
					__e = __c.Set("class", "cal-title"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
//line home.gox:272
					__e = __c.Many(i18n.Month(l, month), " ", year); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
//line home.gox:273
				__e = (doors.AClick{On: func(ctx context.Context, r doors.RequestPointer) bool {
				monthOffset.Mutate(ctx, func(o int) int { return o + 1 })
				return false
			}}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
					ctx := __c.Context(); _ = ctx
					__e = __c.Init("button"); if __e != nil { return }
					{
						__e = __c.Set("data-early-action", true); if __e != nil { return }
//line home.gox:276
						__e = __c.Set("class", "cal-nav"); if __e != nil { return }
//line home.gox:276
						__e = __c.Set("type", "button"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
//line home.gox:276
						__e = __c.Any(icon("next", false)); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
				return })); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
			__e = __c.Init("div"); if __e != nil { return }
			{
//line home.gox:278
				__e = __c.Set("class", "cal-week"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
//line home.gox:279
				for wd := 0; wd < 7; wd++ {
					__e = __c.Init("span"); if __e != nil { return }
					{
						__e = __c.Submit(); if __e != nil { return }
//line home.gox:280
						__e = __c.Any(i18n.Weekday(l, wd)); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
				}
			}
			__e = __c.Close(); if __e != nil { return }
			__e = __c.Init("div"); if __e != nil { return }
			{
//line home.gox:283
				__e = __c.Set("class", "cal-grid month"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
//line home.gox:284
				for b := 0; b < lead; b++ {
					__e = __c.Init("div"); if __e != nil { return }
					{
//line home.gox:285
						__e = __c.Set("class", "cal-blank"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
				}
//line home.gox:287
				for dd := 1; dd <= daysIn; dd++ {
//line home.gox:288
					__e = __c.Any(h.dayCell(year, month, dd, acts, todayStr)); if __e != nil { return }
				}
			}
			__e = __c.Close(); if __e != nil { return }
		return })
//line home.gox:291
	})); if __e != nil { return }
	return })
//line home.gox:292
}

// dayCell renders one date cell, marked when the user worked out that day.
//line home.gox:295
func (h homePage) dayCell(year, month, dd int, acts map[string]bool, todayStr string) gox.Elem {
	return gox.Elem(func(__c gox.Cursor) (__e error) {
		ctx := __c.Context(); _ = ctx
//line home.gox:297
		ds := fmt.Sprintf("%04d-%02d-%02d", year, month, dd)
		cls := "cal-day"
		if acts[ds] {
			cls += " act"
		}
		if ds == todayStr {
			cls += " today"
		}
		if ds > todayStr {
			cls += " future"
		}

		__e = __c.Init("div"); if __e != nil { return }
		{
//line home.gox:311
			__e = __c.Set("class", cls); if __e != nil { return }
			__e = __c.Submit(); if __e != nil { return }
			__e = __c.Init("div"); if __e != nil { return }
			{
//line home.gox:312
				__e = __c.Set("class", "cal-in"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.Init("span"); if __e != nil { return }
				{
					__e = __c.Submit(); if __e != nil { return }
//line home.gox:313
					__e = __c.Any(dd); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
				__e = __c.Init("i"); if __e != nil { return }
				{
					__e = __c.Submit(); if __e != nil { return }
//line home.gox:314
					if acts[ds] {
//line home.gox:314
						__e = __c.Any(flameMark(12)); if __e != nil { return }
					}
				}
				__e = __c.Close(); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
		}
		__e = __c.Close(); if __e != nil { return }
	return })
//line home.gox:317
}

// cycleCell renders one of the 30 program days; sequential, looping each cycle.
// Days ahead show how long they take, so the build-up and the lighter days
// (green, found from the actual load) are visible right in the grid.
//line home.gox:322
func (h homePage) cycleCell(l i18n.Lang, d, current, sec int, light bool) gox.Elem {
	return gox.Elem(func(__c gox.Cursor) (__e error) {
		ctx := __c.Context(); _ = ctx
//line home.gox:324
		done := d < current
		isCurrent := d == current
		locked := d > current
		cls := "cell"
		if done {
			cls += " done"
		}
		if isCurrent {
			cls += " current"
		}
		if locked {
			cls += " locked"
		}
		if light && !done {
			cls += " light"
		}

//line home.gox:342
		__e = (doors.ALink{Model: path.Path{Page: path.Day, Day: d}}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
			ctx := __c.Context(); _ = ctx
			__e = __c.Init("a"); if __e != nil { return }
			{
//line home.gox:342
				__e = __c.Set("class", cls); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
//line home.gox:345
				__e = __c.Any(d); if __e != nil { return }
				__e = __c.Init("small"); if __e != nil { return }
				{
					__e = __c.Submit(); if __e != nil { return }
//line home.gox:346
					__e = __c.Any(i18n.Tf(l, "fmt.min", minutes(sec))); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
		return })); if __e != nil { return }
	return })
//line home.gox:348
}
