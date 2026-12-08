// Managed by GoX v0.1.36

//line coach.gox:1
package pages

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"sync/atomic"
	"time"

	"morning30/assets"
	"morning30/internal/app"
	"morning30/internal/auth"
	"morning30/internal/coach"
	"morning30/internal/db"
	"morning30/internal/i18n"
	"morning30/path"

	"github.com/doors-dev/doors"
	"github.com/doors-dev/gox"
)

// The AI coach: a chat on the program page that edits the current program.

type coachPage struct {
	sess    auth.Session
	path    doors.Source[path.Path]
	access  doors.Source[app.WorkoutEligibility]
	allowed doors.Source[bool]
	cfg     coach.Config
	busy    *atomic.Bool // a reply is in progress on this page
}

type coachAgeForm struct {
	Age string `form:"age"`
}

type coachForm struct {
	Text string `form:"text"`
}

// coachLine is one message as the screen shows it.
type coachLine struct {
	ID       int64
	Mine     bool
	Text     string
	Changes  []coach.Change
	CanUndo  bool
	Undone   bool
	Reported bool
}

// coachView is the whole screen state in one comparable-by-replacement value.
type coachView struct {
	Lines   []coachLine
	Pending string // the message being answered
	Err     string // i18n key or ready text of the last problem
}

const (
	coachMaxText = 600            // the longest message the coach accepts, in characters
	coachKeep    = 50             // messages kept per program's conversation
	coachMemory  = 24 * time.Hour // how far back the model sees the conversation
)

func coachProgramID(userID int64) int64 { return app.DB.CurrentSelected(userID) }

func loadCoach(userID int64) coachView {
	rows, err := app.DB.CoachMessages(userID, coachProgramID(userID), coachKeep)
	if err != nil {
		log.Printf("coach history %d: %v", userID, err)
	}
	var v coachView
	lastEdit := -1
	for i, m := range rows {
		line := coachLine{ID: m.ID, Mine: m.Role == "user", Text: m.Text, Undone: m.Undone, Reported: m.Reported}
		if m.Changes != "" {
			_ = json.Unmarshal([]byte(m.Changes), &line.Changes)
		}
		if m.Undo != "" && len(line.Changes) > 0 && !m.Undone {
			lastEdit = i
		}
		v.Lines = append(v.Lines, line)
	}
	// Only the latest edit can be undone: earlier ones would undo later ones too.
	if lastEdit >= 0 {
		v.Lines[lastEdit].CanUndo = true
		for _, l := range v.Lines[lastEdit+1:] {
			if !l.Mine && len(l.Changes) > 0 {
				v.Lines[lastEdit].CanUndo = false
			}
		}
	}
	return v
}

//line coach.gox:98
func (c coachPage) Main() gox.Elem {
	return gox.Elem(func(__c gox.Cursor) (__e error) {
		ctx := __c.Context(); _ = ctx
//line coach.gox:100
		c.cfg = coach.FromEnv()
		l := i18n.Lang(c.sess.Lang)
		c.access = doors.NewSource(c.eligibility())

		__e = __c.Init("title"); if __e != nil { return }
		{
			__e = __c.Submit(); if __e != nil { return }
//line coach.gox:104
			__e = __c.Any(i18n.T(l, coachTitleKey(c.access.Get()))); if __e != nil { return }
		}
		__e = __c.Close(); if __e != nil { return }
		__e = __c.Init("main"); if __e != nil { return }
		{
//line coach.gox:105
			__e = __c.Set("class", "screen coach"); if __e != nil { return }
			__e = __c.Submit(); if __e != nil { return }
			__e = __c.Init("div"); if __e != nil { return }
			{
//line coach.gox:106
				__e = __c.Set("class", "lib-head"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
//line coach.gox:107
				__e = (doors.ALink{Model: path.Path{Page: path.Program}}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
					ctx := __c.Context(); _ = ctx
					__e = __c.Init("a"); if __e != nil { return }
					{
//line coach.gox:107
						__e = __c.Set("class", "lib-back"); if __e != nil { return }
//line coach.gox:107
						__e = __c.Set("data-back-paths", "/ /program"); if __e != nil { return }
//line coach.gox:107
						__e = __c.Set("aria-label", i18n.T(l, "workout.prev")); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
//line coach.gox:107
						__e = __c.Any(icon("back", false)); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
				return })); if __e != nil { return }
				__e = __c.Init("div"); if __e != nil { return }
				{
					__e = __c.Submit(); if __e != nil { return }
					__e = __c.Init("h1"); if __e != nil { return }
					{
						__e = __c.Submit(); if __e != nil { return }
//line coach.gox:109
						__e = __c.Any(c.access.Bind(func(access app.WorkoutEligibility) gox.Elem {
					return gox.Elem(func(__c gox.Cursor) (__e error) {
						ctx := __c.Context(); _ = ctx
//line coach.gox:109
						__e = __c.Any(i18n.T(l, coachTitleKey(access))); if __e != nil { return }
					return })
//line coach.gox:109
				})); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
					__e = __c.Init("p"); if __e != nil { return }
					{
//line coach.gox:110
						__e = __c.Set("class", "coach-sub"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
//line coach.gox:110
						__e = __c.Any(app.ProgramTitle(c.sess.UserID, c.sess.Lang)); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
//line coach.gox:113
			__e = __c.Any(c.access.Bind(func(access app.WorkoutEligibility) gox.Elem {
			return gox.Elem(func(__c gox.Cursor) (__e error) {
				ctx := __c.Context(); _ = ctx
//line coach.gox:114
				if access == app.WorkoutEligible {
//line coach.gox:115
					__e = __c.Any(c.chat(l)); if __e != nil { return }
				} else  {
//line coach.gox:117
					__e = __c.Any(c.accessNotice(l, access)); if __e != nil { return }
				}
			return })
//line coach.gox:119
		})); if __e != nil { return }
			__e = __c.Init("script"); if __e != nil { return }
			{
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.Raw("$on(\"coach-sent\", () => {\n\t\t\t\tconst field = document.querySelector(\".coach-input input[name=text]\")\n\t\t\t\tif (field) field.value = \"\"\n\t\t\t})"); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
		}
		__e = __c.Close(); if __e != nil { return }
	return })
//line coach.gox:127
}

func (c coachPage) eligibility() app.WorkoutEligibility {
	access := app.WorkoutAccess(c.sess.UserID)
	if !coach.ParentContext(access) && !c.cfg.Enabled() {
		return app.WorkoutUnavailable
	}
	return access
}

func coachTitleKey(access app.WorkoutEligibility) string {
	if coach.ParentContext(access) { return "coach.parent_title" }
	return "coach.title"
}

//line coach.gox:142
func (c coachPage) accessNotice(l i18n.Lang, access app.WorkoutEligibility) gox.Elem {
	return gox.Elem(func(__c gox.Cursor) (__e error) {
		ctx := __c.Context(); _ = ctx
//line coach.gox:143
		if access == app.WorkoutNeedsAge {
//line coach.gox:145
			problem := doors.NewSource("")

//line coach.gox:147
			__e = (doors.ASubmit[coachAgeForm]{On: c.saveAge(problem)}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
				ctx := __c.Context(); _ = ctx
				__e = __c.Init("form"); if __e != nil { return }
				{
//line coach.gox:147
					__e = __c.Set("method", "post"); if __e != nil { return }
//line coach.gox:147
					__e = __c.Set("class", "coach-permission"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
					__e = __c.Init("p"); if __e != nil { return }
					{
						__e = __c.Submit(); if __e != nil { return }
//line coach.gox:148
						__e = __c.Any(i18n.T(l, "coach.age_prompt")); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
					__e = __c.Init("label"); if __e != nil { return }
					{
						__e = __c.Submit(); if __e != nil { return }
						__e = __c.Init("span"); if __e != nil { return }
						{
//line coach.gox:149
							__e = __c.Set("class", "fit-label"); if __e != nil { return }
							__e = __c.Submit(); if __e != nil { return }
//line coach.gox:149
							__e = __c.Any(i18n.T(l, "fitness.age")); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
						__e = __c.InitVoid("input"); if __e != nil { return }
						{
//line coach.gox:149
							__e = __c.Set("class", "text-input"); if __e != nil { return }
//line coach.gox:149
							__e = __c.Set("type", "number"); if __e != nil { return }
//line coach.gox:149
							__e = __c.Set("inputmode", "numeric"); if __e != nil { return }
//line coach.gox:149
							__e = __c.Set("name", "age"); if __e != nil { return }
//line coach.gox:149
							__e = __c.Set("min", "3"); if __e != nil { return }
//line coach.gox:149
							__e = __c.Set("max", "110"); if __e != nil { return }
							__e = __c.Set("required", true); if __e != nil { return }
						}
						__e = __c.Submit(); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
//line coach.gox:150
					__e = __c.Any(problem.Bind(func(key string) gox.Elem {
				return gox.Elem(func(__c gox.Cursor) (__e error) {
					ctx := __c.Context(); _ = ctx
//line coach.gox:151
					if key != "" {
						__e = __c.Init("p"); if __e != nil { return }
						{
//line coach.gox:152
							__e = __c.Set("class", "err"); if __e != nil { return }
//line coach.gox:152
							__e = __c.Set("role", "alert"); if __e != nil { return }
							__e = __c.Submit(); if __e != nil { return }
//line coach.gox:152
							__e = __c.Any(i18n.T(l, key)); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
					}
				return })
//line coach.gox:154
			})); if __e != nil { return }
					__e = __c.Init("button"); if __e != nil { return }
					{
//line coach.gox:155
						__e = __c.Set("class", "btn primary"); if __e != nil { return }
//line coach.gox:155
						__e = __c.Set("type", "submit"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
//line coach.gox:155
						__e = __c.Any(i18n.T(l, "home.continue")); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
			return })); if __e != nil { return }
//line coach.gox:157
		} else if coach.ParentContext(access) {
//line coach.gox:158
			__e = __c.Any(c.parentCoach(l)); if __e != nil { return }
		} else  {
			__e = __c.Init("div"); if __e != nil { return }
			{
//line coach.gox:160
				__e = __c.Set("class", "coach-permission"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.Init("p"); if __e != nil { return }
				{
					__e = __c.Submit(); if __e != nil { return }
//line coach.gox:160
					__e = __c.Any(i18n.T(l, "coach.off")); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
		}
	return })
//line coach.gox:162
}

func (c coachPage) saveAge(problem doors.Source[string]) func(context.Context, doors.RequestForm[coachAgeForm]) bool {
	return func(ctx context.Context, r doors.RequestForm[coachAgeForm]) bool {
		if access := c.eligibility(); access != app.WorkoutNeedsAge {
			c.access.Update(ctx, access)
			return false
		}
		age := atoi(r.Data().Age)
		if age < 3 || age > 110 {
			problem.Update(ctx, "coach.age_invalid")
			return false
		}
		// The profile keeps the year of birth, so the age grows by itself.
		if err := app.DB.SetMissingBirthYear(c.sess.UserID, time.Now().Year()-age); err != nil {
			log.Printf("coach age: %v", err)
			problem.Update(ctx, "settings.save_failed")
			return false
		}
		c.access.Update(ctx, c.eligibility())
		return false
	}
}

//line coach.gox:186
func (c coachPage) chat(l i18n.Lang) gox.Elem {
	return gox.Elem(func(__c gox.Cursor) (__e error) {
		ctx := __c.Context(); _ = ctx
//line coach.gox:188
		c.busy = new(atomic.Bool)
		// Asked once; asked again only when the services receiving the data change.
		recipients := c.cfg.Recipients()
		c.allowed = doors.NewSource(recipients != "" && app.DB.CoachConsent(c.sess.UserID) == recipients)
		view := doors.NewSourceEqual(loadCoach(c.sess.UserID), func(coachView, coachView) bool { return false })
		examples := []string{i18n.T(l, "coach.ex1"), i18n.T(l, "coach.ex2"), i18n.T(l, "coach.ex3")}

//line coach.gox:195
		__e = __c.Any(view.Bind(func(v coachView) gox.Elem {
		return gox.Elem(func(__c gox.Cursor) (__e error) {
			ctx := __c.Context(); _ = ctx
			__e = __c.Init("div"); if __e != nil { return }
			{
//line coach.gox:196
				__e = __c.Set("class", "coach-thread"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
//line coach.gox:197
				if len(v.Lines) == 0 && v.Pending == "" {
					__e = __c.Init("p"); if __e != nil { return }
					{
//line coach.gox:198
						__e = __c.Set("class", "coach-lead"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
//line coach.gox:198
						__e = __c.Any(i18n.T(l, "coach.lead")); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
//line coach.gox:199
					__e = __c.Any(c.allowed.Bind(func(allowed bool) gox.Elem {
					return gox.Elem(func(__c gox.Cursor) (__e error) {
						ctx := __c.Context(); _ = ctx
//line coach.gox:200
						if allowed {
							__e = __c.Init("div"); if __e != nil { return }
							{
//line coach.gox:201
								__e = __c.Set("class", "coach-examples"); if __e != nil { return }
								__e = __c.Submit(); if __e != nil { return }
//line coach.gox:202
								for _, ex := range examples {
//line coach.gox:203
									__e = (doors.AClick{On: c.sendText(view, ex)}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
										ctx := __c.Context(); _ = ctx
										__e = __c.Init("button"); if __e != nil { return }
										{
//line coach.gox:203
											__e = __c.Set("class", "chip-btn"); if __e != nil { return }
//line coach.gox:203
											__e = __c.Set("type", "button"); if __e != nil { return }
											__e = __c.Submit(); if __e != nil { return }
//line coach.gox:203
											__e = __c.Any(ex); if __e != nil { return }
										}
										__e = __c.Close(); if __e != nil { return }
									return })); if __e != nil { return }
								}
							}
							__e = __c.Close(); if __e != nil { return }
						}
					return })
//line coach.gox:207
				})); if __e != nil { return }
				}
//line coach.gox:209
				for _, line := range v.Lines {
//line coach.gox:210
					if line.Mine {
						__e = __c.Init("div"); if __e != nil { return }
						{
//line coach.gox:211
							__e = __c.Set("class", "bubble me"); if __e != nil { return }
							__e = __c.Submit(); if __e != nil { return }
//line coach.gox:211
							__e = __c.Any(line.Text); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
					} else  {
						__e = __c.Init("div"); if __e != nil { return }
						{
//line coach.gox:213
							__e = __c.Set("class", "bubble ai"); if __e != nil { return }
							__e = __c.Submit(); if __e != nil { return }
							__e = __c.Init("p"); if __e != nil { return }
							{
								__e = __c.Submit(); if __e != nil { return }
//line coach.gox:214
								__e = __c.Any(line.Text); if __e != nil { return }
							}
							__e = __c.Close(); if __e != nil { return }
//line coach.gox:215
							if len(line.Changes) > 0 {
								__e = __c.Init("ul"); if __e != nil { return }
								{
//line coach.gox:216
									__e = __c.Set("class", coachChangesClass(line.Undone)); if __e != nil { return }
									__e = __c.Submit(); if __e != nil { return }
//line coach.gox:217
									for _, ch := range line.Changes {
										__e = __c.Init("li"); if __e != nil { return }
										{
											__e = __c.Submit(); if __e != nil { return }
//line coach.gox:218
											__e = __c.Any(coachChange(l, ch)); if __e != nil { return }
										}
										__e = __c.Close(); if __e != nil { return }
									}
								}
								__e = __c.Close(); if __e != nil { return }
							}
//line coach.gox:222
							if line.CanUndo {
//line coach.gox:223
								__e = (doors.AClick{On: c.undo(view, line.ID)}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
									ctx := __c.Context(); _ = ctx
									__e = __c.Init("button"); if __e != nil { return }
									{
//line coach.gox:223
										__e = __c.Set("class", "coach-undo"); if __e != nil { return }
//line coach.gox:223
										__e = __c.Set("type", "button"); if __e != nil { return }
										__e = __c.Submit(); if __e != nil { return }
//line coach.gox:223
										__e = __c.Any(i18n.T(l, "coach.undo")); if __e != nil { return }
									}
									__e = __c.Close(); if __e != nil { return }
								return })); if __e != nil { return }
//line coach.gox:224
							} else if line.Undone {
								__e = __c.Init("p"); if __e != nil { return }
								{
//line coach.gox:225
									__e = __c.Set("class", "coach-undone"); if __e != nil { return }
									__e = __c.Submit(); if __e != nil { return }
//line coach.gox:225
									__e = __c.Any(i18n.T(l, "coach.undone")); if __e != nil { return }
								}
								__e = __c.Close(); if __e != nil { return }
							}
//line coach.gox:227
							if line.Reported {
								__e = __c.Init("p"); if __e != nil { return }
								{
//line coach.gox:228
									__e = __c.Set("class", "coach-undone"); if __e != nil { return }
//line coach.gox:228
									__e = __c.Set("role", "status"); if __e != nil { return }
									__e = __c.Submit(); if __e != nil { return }
//line coach.gox:228
									__e = __c.Any(i18n.T(l, "coach.reported")); if __e != nil { return }
								}
								__e = __c.Close(); if __e != nil { return }
							} else  {
//line coach.gox:230
								__e = (doors.AClick{On: c.report(view, line.ID)}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
									ctx := __c.Context(); _ = ctx
									__e = __c.Init("button"); if __e != nil { return }
									{
//line coach.gox:230
										__e = __c.Set("type", "button"); if __e != nil { return }
//line coach.gox:230
										__e = __c.Set("class", "coach-undo"); if __e != nil { return }
										__e = __c.Submit(); if __e != nil { return }
//line coach.gox:230
										__e = __c.Any(i18n.T(l, "coach.report")); if __e != nil { return }
									}
									__e = __c.Close(); if __e != nil { return }
								return })); if __e != nil { return }
							}
						}
						__e = __c.Close(); if __e != nil { return }
					}
				}
//line coach.gox:235
				if v.Pending != "" {
					__e = __c.Init("div"); if __e != nil { return }
					{
//line coach.gox:236
						__e = __c.Set("class", "bubble me"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
//line coach.gox:236
						__e = __c.Any(v.Pending); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
					__e = __c.Init("div"); if __e != nil { return }
					{
//line coach.gox:237
						__e = __c.Set("class", "bubble ai typing"); if __e != nil { return }
//line coach.gox:237
						__e = __c.Set("role", "status"); if __e != nil { return }
//line coach.gox:237
						__e = __c.Set("aria-label", i18n.T(l, "coach.thinking")); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
						__e = __c.Init("span"); if __e != nil { return }
						{
							__e = __c.Submit(); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
						__e = __c.Init("span"); if __e != nil { return }
						{
							__e = __c.Submit(); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
						__e = __c.Init("span"); if __e != nil { return }
						{
							__e = __c.Submit(); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
				}
//line coach.gox:239
				if v.Err != "" {
					__e = __c.Init("p"); if __e != nil { return }
					{
//line coach.gox:240
						__e = __c.Set("class", "err"); if __e != nil { return }
//line coach.gox:240
						__e = __c.Set("role", "alert"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
//line coach.gox:240
						__e = __c.Any(coachErr(l, v.Err)); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
				}
				__e = __c.Init("script"); if __e != nil { return }
				{
//line coach.gox:242
					__e = __c.Set("src", assets.CoachScroll); if __e != nil { return }
					__e = __c.Set("inline", true); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
					__e = __c.Raw(""); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
		return })
//line coach.gox:244
	})); if __e != nil { return }
//line coach.gox:245
		__e = __c.Any(c.allowed.Bind(func(allowed bool) gox.Elem {
		return gox.Elem(func(__c gox.Cursor) (__e error) {
			ctx := __c.Context(); _ = ctx
//line coach.gox:246
			if allowed {
//line coach.gox:247
				__e = (doors.ASubmit[coachForm]{On: c.submit(view)}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
					ctx := __c.Context(); _ = ctx
					__e = __c.Init("form"); if __e != nil { return }
					{
//line coach.gox:247
						__e = __c.Set("method", "post"); if __e != nil { return }
//line coach.gox:247
						__e = __c.Set("class", "coach-input"); if __e != nil { return }
//line coach.gox:247
						__e = __c.Set("autocomplete", "off"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
						__e = __c.InitVoid("input"); if __e != nil { return }
						{
//line coach.gox:248
							__e = __c.Set("class", "text-input"); if __e != nil { return }
//line coach.gox:248
							__e = __c.Set("name", "text"); if __e != nil { return }
//line coach.gox:248
							__e = __c.Set("type", "text"); if __e != nil { return }
//line coach.gox:248
							__e = __c.Set("maxlength", coachMaxText); if __e != nil { return }
//line coach.gox:248
							__e = __c.Set("placeholder", i18n.T(l, "coach.placeholder")); if __e != nil { return }
//line coach.gox:248
							__e = __c.Set("aria-label", i18n.T(l, "coach.placeholder")); if __e != nil { return }
						}
						__e = __c.Submit(); if __e != nil { return }
						__e = __c.Init("button"); if __e != nil { return }
						{
//line coach.gox:249
							__e = __c.Set("class", "coach-send"); if __e != nil { return }
//line coach.gox:249
							__e = __c.Set("type", "submit"); if __e != nil { return }
//line coach.gox:249
							__e = __c.Set("aria-label", i18n.T(l, "coach.send")); if __e != nil { return }
							__e = __c.Submit(); if __e != nil { return }
//line coach.gox:249
							__e = __c.Any(icon("up", false)); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
				return })); if __e != nil { return }
			} else  {
				__e = __c.Init("div"); if __e != nil { return }
				{
//line coach.gox:252
					__e = __c.Set("class", "coach-permission"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
					__e = __c.Init("p"); if __e != nil { return }
					{
						__e = __c.Submit(); if __e != nil { return }
//line coach.gox:253
						__e = __c.Any(i18n.Tf(l, "coach.permission", recipients)); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
					__e = __c.Init("a"); if __e != nil { return }
					{
//line coach.gox:254
						__e = __c.Set("href", "/privacy?lang=" + string(l)); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
//line coach.gox:254
						__e = __c.Any(i18n.T(l, "app.privacy")); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
//line coach.gox:255
					__e = (doors.AClick{On: func(ctx context.Context, _ doors.RequestPointer) bool {
					if err := app.DB.SetCoachConsent(c.sess.UserID, recipients); err != nil {
						log.Printf("coach consent %d: %v", c.sess.UserID, err)
					}
					c.allowed.Update(ctx, true)
					return false
				}}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
						ctx := __c.Context(); _ = ctx
						__e = __c.Init("button"); if __e != nil { return }
						{
//line coach.gox:261
							__e = __c.Set("class", "btn primary"); if __e != nil { return }
//line coach.gox:261
							__e = __c.Set("type", "button"); if __e != nil { return }
							__e = __c.Submit(); if __e != nil { return }
//line coach.gox:261
							__e = __c.Any(i18n.T(l, "coach.allow")); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
					return })); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
			}
		return })
//line coach.gox:264
	})); if __e != nil { return }
	return })
//line coach.gox:265
}

func coachChangesClass(undone bool) string {
	if undone {
		return "coach-changes undone"
	}
	return "coach-changes"
}

func coachErr(l i18n.Lang, key string) string {
	if key == "coach.limit" {
		return i18n.Tf(l, key, coach.DailyLimit)
	}
	return i18n.T(l, key)
}

// coachDays writes the days of a change: "All days", "Day 5", "Days 4–30".
func coachDays(l i18n.Lang, days []int) string {
	switch {
	case len(days) == 0:
		return ""
	case len(days) >= 30:
		return i18n.T(l, "coach.all_days")
	case len(days) == 1:
		return i18n.Tf(l, "fmt.day", days[0])
	}
	return i18n.Tf(l, "coach.days", coach.DayRanges(days))
}

func coachPart(l i18n.Lang, part string) string {
	switch part {
	case "warmup":
		return i18n.T(l, "workout.warmup")
	case "cooldown":
		return i18n.T(l, "workout.cooldown")
	case "main":
		return i18n.T(l, "workout.main")
	}
	return ""
}

//line coach.gox:306
func coachChange(l i18n.Lang, ch coach.Change) gox.Elem {
	return gox.Elem(func(__c gox.Cursor) (__e error) {
		ctx := __c.Context(); _ = ctx
//line coach.gox:308
		days := coachDays(l, ch.Days)
		prefix := days
		if part := coachPart(l, ch.Part); part != "" {
			prefix = days + ", " + strings.ToLower(part)
		}

//line coach.gox:314
		if ch.Kind == "replace" {
			__e = __c.Init("span"); if __e != nil { return }
			{
//line coach.gox:315
				__e = __c.Set("class", "muted"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
//line coach.gox:315
				__e = __c.Any(prefix + ": "); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
//line coach.gox:315
			__e = __c.Any(ch.From); if __e != nil { return }
//line coach.gox:315
			__e = __c.Any(icon("to", false)); if __e != nil { return }
//line coach.gox:315
			__e = __c.Any(ch.To); if __e != nil { return }
//line coach.gox:316
		} else if ch.Kind == "add" {
			__e = __c.Init("span"); if __e != nil { return }
			{
//line coach.gox:317
				__e = __c.Set("class", "muted"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
//line coach.gox:317
				__e = __c.Any(prefix + ": "); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
//line coach.gox:317
			__e = __c.Any(i18n.Tf(l, "coach.added", ch.To)); if __e != nil { return }
//line coach.gox:318
		} else if ch.Kind == "remove" {
			__e = __c.Init("span"); if __e != nil { return }
			{
//line coach.gox:319
				__e = __c.Set("class", "muted"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
//line coach.gox:319
				__e = __c.Any(prefix + ": "); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
//line coach.gox:319
			__e = __c.Any(i18n.Tf(l, "coach.removed", ch.To)); if __e != nil { return }
//line coach.gox:320
		} else if ch.Kind == "dose" {
			__e = __c.Init("span"); if __e != nil { return }
			{
//line coach.gox:321
				__e = __c.Set("class", "muted"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
//line coach.gox:321
				__e = __c.Any(days + ": "); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
//line coach.gox:321
			__e = __c.Any(ch.To); if __e != nil { return }
//line coach.gox:322
			if ch.Pct != 0 {
//line coach.gox:323
				__e = __c.Many(" ", fmt.Sprintf("%+d%%", ch.Pct)); if __e != nil { return }
			} else  {
//line coach.gox:325
				__e = __c.Many(" ", ch.Old); if __e != nil { return }
//line coach.gox:325
				__e = __c.Any(icon("to", false)); if __e != nil { return }
//line coach.gox:325
				__e = __c.Any(ch.New); if __e != nil { return }
			}
//line coach.gox:327
		} else if ch.Kind == "new" {
//line coach.gox:328
			__e = __c.Any(i18n.Tf(l, "coach.new", ch.To)); if __e != nil { return }
//line coach.gox:329
		} else if ch.Kind == "rename" {
//line coach.gox:330
			__e = __c.Any(i18n.Tf(l, "coach.renamed", ch.To)); if __e != nil { return }
//line coach.gox:331
		} else if ch.Kind == "rounds" {
			__e = __c.Init("span"); if __e != nil { return }
			{
//line coach.gox:332
				__e = __c.Set("class", "muted"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
//line coach.gox:332
				__e = __c.Any(i18n.T(l, "settings.rounds") + ": "); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
//line coach.gox:332
			__e = __c.Any(ch.Old); if __e != nil { return }
//line coach.gox:332
			__e = __c.Any(icon("to", false)); if __e != nil { return }
//line coach.gox:332
			__e = __c.Any(ch.New); if __e != nil { return }
//line coach.gox:333
		} else if ch.Kind == "level" {
			__e = __c.Init("span"); if __e != nil { return }
			{
//line coach.gox:334
				__e = __c.Set("class", "muted"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
//line coach.gox:334
				__e = __c.Any(i18n.T(l, "settings.difficulty") + ": "); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
//line coach.gox:334
			__e = __c.Any(levelLabel(l, ch.Old)); if __e != nil { return }
//line coach.gox:334
			__e = __c.Any(icon("to", false)); if __e != nil { return }
//line coach.gox:334
			__e = __c.Any(levelLabel(l, ch.New)); if __e != nil { return }
		} else  {
			__e = __c.Init("span"); if __e != nil { return }
			{
//line coach.gox:336
				__e = __c.Set("class", "muted"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
//line coach.gox:336
				__e = __c.Any(i18n.T(l, "settings."+ch.Kind) + ": "); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
//line coach.gox:336
			__e = __c.Any(i18n.Tf(l, "fmt.sec", ch.Old)); if __e != nil { return }
//line coach.gox:336
			__e = __c.Any(icon("to", false)); if __e != nil { return }
//line coach.gox:336
			__e = __c.Any(i18n.Tf(l, "fmt.sec", ch.New)); if __e != nil { return }
		}
	return })
//line coach.gox:338
}

func (c coachPage) submit(view doors.Source[coachView]) func(context.Context, doors.RequestForm[coachForm]) bool {
	return func(ctx context.Context, r doors.RequestForm[coachForm]) bool {
		c.send(ctx, view, r.Data().Text)
		r.After(doors.ActionEmit{Name: "coach-sent"}) // empties the field (see the script by the form)
		return false
	}
}

func (c coachPage) sendText(view doors.Source[coachView], text string) func(context.Context, doors.RequestPointer) bool {
	return func(ctx context.Context, _ doors.RequestPointer) bool {
		c.send(ctx, view, text)
		return false
	}
}

// send shows the message at once and lets the coach answer in the background.
func (c coachPage) send(ctx context.Context, view doors.Source[coachView], text string) {
	if !c.allowed.Get() {
		return
	}
	text = strings.TrimSpace(text)
	if r := []rune(text); len(r) > coachMaxText {
		text = string(r[:coachMaxText])
	}
	v := loadCoach(c.sess.UserID)
	if text == "" {
		return
	}
	if !c.busy.CompareAndSwap(false, true) {
		return // one message at a time
	}
	if coach.LimitReached(c.sess.UserID) {
		c.busy.Store(false)
		v.Err = "coach.limit"
		view.Update(ctx, v)
		return
	}
	v.Pending = text
	view.Update(ctx, v)
	uid, lang := c.sess.UserID, c.sess.Lang
	bg := doors.InstanceContext(ctx)
	go func() {
		defer c.busy.Store(false)
		before := coachProgramID(uid)
		// Only today's conversation goes to the model; the program itself is
		// always sent in full.
		history, _ := app.DB.CoachRecent(uid, before, time.Now().Add(-coachMemory), 10)
		askCtx, cancel := context.WithTimeout(bg, 2*time.Minute)
		res, snap, err := coach.Ask(askCtx, c.cfg, uid, lang, history, text)
		cancel()
		if err != nil {
			log.Printf("coach %d: %v", uid, err)
			if err == coach.ErrDisabled {
				if access := c.eligibility(); access != app.WorkoutEligible {
					<-c.access.XUpdate(bg, access)
					return
				}
			}
			next := loadCoach(uid)
			next.Err = "coach.error"
			<-view.XUpdate(bg, next)
			return
		}
		program := coachProgramID(uid)
		reply := res.Reply
		if reply == "" {
			reply = i18n.T(i18n.Lang(lang), "coach.done")
		}
		changes, undo := "", ""
		if len(res.Changes) > 0 {
			b, _ := json.Marshal(res.Changes)
			changes, undo = string(b), coach.SnapshotJSON(snap)
		}
		if _, err := app.DB.AddCoachMessage(uid, db.CoachMessage{ProgramID: program, Role: "user", Text: text}); err != nil {
			log.Printf("coach save %d: %v", uid, err)
		}
		if _, err := app.DB.AddCoachMessage(uid, db.CoachMessage{ProgramID: program, Role: "coach", Text: reply, Changes: changes, Undo: undo}); err != nil {
			log.Printf("coach save %d: %v", uid, err)
		}
		if err := app.DB.PruneCoach(uid, program, coachKeep); err != nil {
			log.Printf("coach prune %d: %v", uid, err)
		}
		<-view.XUpdate(bg, loadCoach(uid))
	}()
}

// report stores the selected reply for review by the operator.
func (c coachPage) report(view doors.Source[coachView], id int64) func(context.Context, doors.RequestPointer) bool {
	return func(ctx context.Context, _ doors.RequestPointer) bool {
		err := app.DB.ReportCoachReply(c.sess.UserID, id)
		v := loadCoach(c.sess.UserID)
		if err != nil {
			log.Printf("coach report %d: %v", id, err)
			v.Err = "coach.report_error"
		}
		view.Update(ctx, v)
		return false
	}
}

// undo brings the program back to how it was before a reply.
func (c coachPage) undo(view doors.Source[coachView], id int64) func(context.Context, doors.RequestPointer) bool {
	return func(ctx context.Context, _ doors.RequestPointer) bool {
		m, err := app.DB.CoachMessage(c.sess.UserID, id)
		if err == nil && !m.Undone && m.Undo != "" {
			if err = coach.Undo(c.sess.UserID, m.Undo); err == nil {
				err = app.DB.MarkCoachUndone(c.sess.UserID, id)
			}
		}
		v := loadCoach(c.sess.UserID)
		if err != nil {
			log.Printf("coach undo %d: %v", c.sess.UserID, err)
			v.Err = "coach.error"
		}
		view.Update(ctx, v)
		return false
	}
}

type parentCoachView struct {
	Open, Pending bool
	Index int
	Workout *coach.ParentWorkout
	Preview *coach.ParentProposal
	Message string
}

func parentWorkoutView(uid int64, l i18n.Lang) parentCoachView {
	w, err := coach.LoadParentWorkout(uid, l)
	v := parentCoachView{Open: true, Index: -1, Workout: w}
	if err == coach.ErrParentCourse {
		v.Message = "coach.parent_kids"
	} else if err != nil {
		v.Message = "coach.error"
	}
	return v
}

func (c coachPage) openParentCoach(l i18n.Lang, st doors.Source[parentCoachView]) func(context.Context, doors.RequestPointer) bool {
	return func(ctx context.Context, _ doors.RequestPointer) bool {
		if access := c.eligibility(); !coach.ParentContext(access) {
			c.access.Update(ctx, access)
			return false
		}
		st.Update(ctx, parentWorkoutView(c.sess.UserID, l))
		return false
	}
}

//line coach.gox:489
func (c coachPage) parentCoach(l i18n.Lang) gox.Elem {
	return gox.Elem(func(__c gox.Cursor) (__e error) {
		ctx := __c.Context(); _ = ctx
//line coach.gox:491
		st := doors.NewSource(parentCoachView{})

//line coach.gox:493
		__e = __c.Any(st.Bind(func(v parentCoachView) gox.Elem {
		return gox.Elem(func(__c gox.Cursor) (__e error) {
			ctx := __c.Context(); _ = ctx
//line coach.gox:494
			if !v.Open {
				__e = __c.Init("div"); if __e != nil { return }
				{
//line coach.gox:495
					__e = __c.Set("class", "coach-permission"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
					__e = __c.Init("p"); if __e != nil { return }
					{
						__e = __c.Submit(); if __e != nil { return }
//line coach.gox:496
						__e = __c.Any(i18n.T(l, "coach.parent_intro")); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
//line coach.gox:497
					__e = (doors.AClick{On: c.openParentCoach(l, st)}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
						ctx := __c.Context(); _ = ctx
						__e = __c.Init("button"); if __e != nil { return }
						{
							__e = __c.Set("data-early-action", true); if __e != nil { return }
//line coach.gox:497
							__e = __c.Set("class", "btn primary"); if __e != nil { return }
//line coach.gox:497
							__e = __c.Set("type", "button"); if __e != nil { return }
							__e = __c.Submit(); if __e != nil { return }
//line coach.gox:497
							__e = __c.Any(i18n.T(l, "coach.parent_open")); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
					return })); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
//line coach.gox:499
			} else if v.Workout == nil {
				__e = __c.Init("div"); if __e != nil { return }
				{
//line coach.gox:500
					__e = __c.Set("class", "coach-permission"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
					__e = __c.Init("p"); if __e != nil { return }
					{
						__e = __c.Submit(); if __e != nil { return }
//line coach.gox:501
						__e = __c.Any(i18n.T(l, v.Message)); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
//line coach.gox:502
					__e = (doors.ALink{Model: path.Path{Page: path.Programs, From: "kids"}}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
						ctx := __c.Context(); _ = ctx
						__e = __c.Init("a"); if __e != nil { return }
						{
//line coach.gox:502
							__e = __c.Set("class", "courses-link"); if __e != nil { return }
							__e = __c.Submit(); if __e != nil { return }
//line coach.gox:502
							__e = __c.Any(i18n.T(l, "cat.kids")); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
					return })); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
			} else  {
				__e = __c.Init("div"); if __e != nil { return }
				{
//line coach.gox:505
					__e = __c.Set("class", "coach-permission"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
					__e = __c.Init("h2"); if __e != nil { return }
					{
						__e = __c.Submit(); if __e != nil { return }
//line coach.gox:506
						__e = __c.Any(i18n.Tf(l, "fmt.day", v.Workout.Day)); if __e != nil { return }
						__e = __c.Text(" · "); if __e != nil { return }
//line coach.gox:506
						__e = __c.Any(i18n.T(l, "workout.main")); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
//line coach.gox:507
					if v.Message != "" {
						__e = __c.Init("p"); if __e != nil { return }
						{
//line coach.gox:507
							__e = __c.Set("role", "status"); if __e != nil { return }
							__e = __c.Submit(); if __e != nil { return }
//line coach.gox:507
							__e = __c.Any(i18n.T(l, v.Message)); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
					}
//line coach.gox:508
					if v.Index == -1 {
						__e = __c.Init("p"); if __e != nil { return }
						{
							__e = __c.Submit(); if __e != nil { return }
//line coach.gox:509
							__e = __c.Any(i18n.T(l, "coach.parent_exercise")); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
//line coach.gox:510
						for i, item := range v.Workout.Items {
//line coach.gox:511
							__e = (doors.AClick{On: func(ctx context.Context, _ doors.RequestPointer) bool {
							st.Update(ctx, parentCoachView{Open: true, Workout: v.Workout, Index: i})
							return false
						}}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
								ctx := __c.Context(); _ = ctx
								__e = __c.Init("button"); if __e != nil { return }
								{
//line coach.gox:514
									__e = __c.Set("class", "btn"); if __e != nil { return }
//line coach.gox:514
									__e = __c.Set("type", "button"); if __e != nil { return }
									__e = __c.Submit(); if __e != nil { return }
//line coach.gox:514
									__e = __c.Any(parentExerciseLabel(l, item)); if __e != nil { return }
								}
								__e = __c.Close(); if __e != nil { return }
							return })); if __e != nil { return }
						}
//line coach.gox:516
					} else if v.Pending {
						__e = __c.Init("p"); if __e != nil { return }
						{
//line coach.gox:517
							__e = __c.Set("role", "status"); if __e != nil { return }
							__e = __c.Submit(); if __e != nil { return }
//line coach.gox:517
							__e = __c.Any(i18n.T(l, "coach.thinking")); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
					} else  {
//line coach.gox:520
						item := v.Workout.Items[v.Index]

//line coach.gox:522
						if v.Preview != nil {
							__e = __c.Init("p"); if __e != nil { return }
							{
								__e = __c.Submit(); if __e != nil { return }
//line coach.gox:523
								__e = __c.Any(parentExerciseLabel(l, v.Preview.From)); if __e != nil { return }
//line coach.gox:523
								__e = __c.Any(icon("to", false)); if __e != nil { return }
//line coach.gox:523
								__e = __c.Any(parentExerciseLabel(l, v.Preview.To)); if __e != nil { return }
							}
							__e = __c.Close(); if __e != nil { return }
//line coach.gox:524
							__e = (doors.AClick{On: c.applyParentChange(l, st, v.Preview)}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
								ctx := __c.Context(); _ = ctx
								__e = __c.Init("button"); if __e != nil { return }
								{
//line coach.gox:524
									__e = __c.Set("class", "btn primary"); if __e != nil { return }
//line coach.gox:524
									__e = __c.Set("type", "button"); if __e != nil { return }
									__e = __c.Submit(); if __e != nil { return }
//line coach.gox:524
									__e = __c.Any(i18n.T(l, "coach.parent_apply")); if __e != nil { return }
								}
								__e = __c.Close(); if __e != nil { return }
							return })); if __e != nil { return }
						} else  {
							__e = __c.Init("p"); if __e != nil { return }
							{
								__e = __c.Submit(); if __e != nil { return }
								__e = __c.Init("strong"); if __e != nil { return }
								{
									__e = __c.Submit(); if __e != nil { return }
//line coach.gox:526
									__e = __c.Any(parentExerciseLabel(l, item)); if __e != nil { return }
								}
								__e = __c.Close(); if __e != nil { return }
							}
							__e = __c.Close(); if __e != nil { return }
//line coach.gox:527
							if item.CanReduce {
								__e = __c.Init("p"); if __e != nil { return }
								{
									__e = __c.Submit(); if __e != nil { return }
//line coach.gox:528
									__e = __c.Any(i18n.T(l, "coach.parent_local")); if __e != nil { return }
								}
								__e = __c.Close(); if __e != nil { return }
//line coach.gox:529
								__e = (doors.AClick{On: c.parentSuggestion(l, st, v, coach.ParentReduce)}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
									ctx := __c.Context(); _ = ctx
									__e = __c.Init("button"); if __e != nil { return }
									{
//line coach.gox:529
										__e = __c.Set("class", "btn"); if __e != nil { return }
//line coach.gox:529
										__e = __c.Set("type", "button"); if __e != nil { return }
										__e = __c.Submit(); if __e != nil { return }
//line coach.gox:529
										__e = __c.Any(i18n.T(l, "coach.parent_less")); if __e != nil { return }
									}
									__e = __c.Close(); if __e != nil { return }
								return })); if __e != nil { return }
							}
//line coach.gox:531
							if item.CanLighten || item.CanAvoidJumps {
//line coach.gox:532
								if c.cfg.Enabled() {
									__e = __c.Init("p"); if __e != nil { return }
									{
										__e = __c.Submit(); if __e != nil { return }
//line coach.gox:532
										__e = __c.Any(i18n.Tf(l, "coach.parent_ai", c.cfg.Recipients())); if __e != nil { return }
									}
									__e = __c.Close(); if __e != nil { return }
								}
//line coach.gox:533
								if item.CanLighten {
//line coach.gox:534
									__e = (doors.AClick{On: c.parentSuggestion(l, st, v, coach.ParentLighter)}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
										ctx := __c.Context(); _ = ctx
										__e = __c.Init("button"); if __e != nil { return }
										{
//line coach.gox:534
											__e = __c.Set("class", "btn"); if __e != nil { return }
//line coach.gox:534
											__e = __c.Set("type", "button"); if __e != nil { return }
											__e = __c.Submit(); if __e != nil { return }
//line coach.gox:534
											__e = __c.Any(i18n.T(l, "coach.parent_easier")); if __e != nil { return }
										}
										__e = __c.Close(); if __e != nil { return }
									return })); if __e != nil { return }
								}
//line coach.gox:536
								if item.CanAvoidJumps {
//line coach.gox:537
									__e = (doors.AClick{On: c.parentSuggestion(l, st, v, coach.ParentNoJumps)}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
										ctx := __c.Context(); _ = ctx
										__e = __c.Init("button"); if __e != nil { return }
										{
//line coach.gox:537
											__e = __c.Set("class", "btn"); if __e != nil { return }
//line coach.gox:537
											__e = __c.Set("type", "button"); if __e != nil { return }
											__e = __c.Submit(); if __e != nil { return }
//line coach.gox:537
											__e = __c.Any(i18n.T(l, "coach.parent_no_jumps")); if __e != nil { return }
										}
										__e = __c.Close(); if __e != nil { return }
									return })); if __e != nil { return }
								}
							}
//line coach.gox:540
							if !item.CanReduce && !item.CanLighten && !item.CanAvoidJumps {
								__e = __c.Init("p"); if __e != nil { return }
								{
									__e = __c.Submit(); if __e != nil { return }
//line coach.gox:540
									__e = __c.Any(i18n.T(l, "coach.parent_empty")); if __e != nil { return }
								}
								__e = __c.Close(); if __e != nil { return }
							}
						}
//line coach.gox:542
						__e = (doors.AClick{On: func(ctx context.Context, _ doors.RequestPointer) bool {
						st.Update(ctx, parentWorkoutView(c.sess.UserID, l))
						return false
					}}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
							ctx := __c.Context(); _ = ctx
							__e = __c.Init("button"); if __e != nil { return }
							{
//line coach.gox:545
								__e = __c.Set("class", "btn"); if __e != nil { return }
//line coach.gox:545
								__e = __c.Set("type", "button"); if __e != nil { return }
								__e = __c.Submit(); if __e != nil { return }
//line coach.gox:545
								__e = __c.Any(i18n.T(l, "settings.cancel")); if __e != nil { return }
							}
							__e = __c.Close(); if __e != nil { return }
						return })); if __e != nil { return }
					}
				}
				__e = __c.Close(); if __e != nil { return }
			}
		return })
//line coach.gox:549
	})); if __e != nil { return }
	return })
//line coach.gox:550
}

func parentExerciseLabel(l i18n.Lang, item coach.ParentItem) string {
	return item.Name + " · " + doseLabel(l, string(item.Unit), item.Value, item.PerSide)
}

func (c coachPage) parentSuggestion(l i18n.Lang, st doors.Source[parentCoachView], v parentCoachView, goal coach.ParentGoal) func(context.Context, doors.RequestPointer) bool {
	return func(ctx context.Context, _ doors.RequestPointer) bool {
		if v != st.Get() || !v.Open || v.Pending { return false }
		v.Pending, v.Message = true, ""
		st.Update(ctx, v)
		bg := doors.InstanceContext(ctx)
		go func() {
			p, err := v.Workout.Suggest(bg, c.cfg, c.sess.UserID, l, v.Index, goal)
			v.Pending = false
			switch err {
			case nil:
				v.Preview = p
			case coach.ErrParentChanged:
				v = parentWorkoutView(c.sess.UserID, l)
				if v.Workout != nil { v.Message = "coach.parent_changed" }
			case coach.ErrParentOption:
				v.Message = "coach.parent_empty"
			default:
				v.Message = "coach.error"
			}
			<-st.XUpdate(bg, v)
		}()
		return false
	}
}

func (c coachPage) applyParentChange(l i18n.Lang, st doors.Source[parentCoachView], p *coach.ParentProposal) func(context.Context, doors.RequestPointer) bool {
	return func(ctx context.Context, _ doors.RequestPointer) bool {
		if v := st.Get(); !v.Open || v.Preview != p { return false }
		err := p.Apply(c.sess.UserID)
		v := parentWorkoutView(c.sess.UserID, l)
		if v.Workout != nil {
			switch err {
			case nil: v.Message = "coach.parent_saved"
			case coach.ErrParentChanged: v.Message = "coach.parent_changed"
			default: v.Message = "settings.save_failed"
			}
		}
		st.Update(ctx, v)
		return false
	}
}
