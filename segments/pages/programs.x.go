// Managed by GoX v0.1.36

//line programs.gox:1
package pages

import (
	"context"
	"slices"
	"strconv"

	"morning30/internal/app"
	"morning30/internal/auth"
	"morning30/internal/catalog"
	"morning30/internal/content"
	"morning30/internal/i18n"
	"morning30/path"

	"github.com/doors-dev/doors"
	"github.com/doors-dev/gox"
)

// programsPage is the program catalog with the user's selected programs on
// top. One tap on a program switches to it; the star adds or removes it from
// the selected ones; the arrow opens a preview with the 30-day plan.
type programsPage struct {
	sess auth.Session
	auth doors.Source[auth.Session]
	path doors.Source[path.Path]
}

type progState struct {
	Cat        string // category filter ("" = all)
	NoJumps    bool
	NoEquip    bool
	Preview    string // catalog key shown in preview
	Rename     bool   // renaming the current program
	ConfirmID  int64  // selected program waiting for "discard edits"
	ConfirmKey string // catalog program waiting for "discard edits"
}

//line programs.gox:38
func (p programsPage) Main() gox.Elem {
	return gox.Elem(func(__c gox.Cursor) (__e error) {
		ctx := __c.Context(); _ = ctx
//line programs.gox:40
		l := i18n.Lang(p.sess.Lang)
		cat := content.CatStart
		if src, ok := content.ReadyByKey(app.CurrentSource(p.sess.UserID)); ok {
			cat = src.Category
		}
		if p.path.Get().From == content.CatKids {
			cat = content.CatKids
		}
		initial := progState{Cat: cat}
		if key := p.path.Get().Course; key != "" {
			if course, ok := content.ReadyByKey(key); ok {
				initial.Cat, initial.Preview = course.Category, course.Key
			}
		}
		st := doors.NewSource(initial)

		__e = __c.Init("title"); if __e != nil { return }
		{
			__e = __c.Submit(); if __e != nil { return }
//line programs.gox:56
			__e = __c.Any(i18n.T(l, "programs.title")); if __e != nil { return }
		}
		__e = __c.Close(); if __e != nil { return }
		__e = __c.Init("main"); if __e != nil { return }
		{
//line programs.gox:57
			__e = __c.Set("class", "screen"); if __e != nil { return }
			__e = __c.Submit(); if __e != nil { return }
			__e = __c.Init("section"); if __e != nil { return }
			{
//line programs.gox:58
				__e = __c.Set("class", "library programs"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
//line programs.gox:59
				__e = __c.Any(st.Bind(func(s progState) gox.Elem {
				return gox.Elem(func(__c gox.Cursor) (__e error) {
					ctx := __c.Context(); _ = ctx
//line programs.gox:60
					if s.Preview != "" {
//line programs.gox:61
						__e = __c.Any(p.preview(l, st, s)); if __e != nil { return }
					} else  {
//line programs.gox:63
						__e = __c.Any(p.catalog(l, st, s)); if __e != nil { return }
					}
				return })
//line programs.gox:65
			})); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
		}
		__e = __c.Close(); if __e != nil { return }
	return })
//line programs.gox:68
}

//line programs.gox:70
func (p programsPage) catalog(l i18n.Lang, st doors.Source[progState], s progState) gox.Elem {
	return gox.Elem(func(__c gox.Cursor) (__e error) {
		ctx := __c.Context(); _ = ctx
//line programs.gox:72
		selected := app.SelectedPrograms(p.sess.UserID)
		starred := map[string]app.SelectedView{}
		for _, sp := range selected {
			if sp.Source != "" {
				starred[sp.Source] = sp
			}
		}
		ready := content.Catalog()

		__e = __c.Init("div"); if __e != nil { return }
		{
//line programs.gox:81
			__e = __c.Set("class", "lib-head"); if __e != nil { return }
			__e = __c.Submit(); if __e != nil { return }
//line programs.gox:82
			__e = (doors.ALink{Model: path.Path{Page: path.Home}}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
				ctx := __c.Context(); _ = ctx
				__e = __c.Init("a"); if __e != nil { return }
				{
//line programs.gox:82
					__e = __c.Set("class", "lib-back"); if __e != nil { return }
//line programs.gox:82
					__e = __c.Set("data-back-paths", "/ /program /coach"); if __e != nil { return }
//line programs.gox:82
					__e = __c.Set("aria-label", i18n.T(l, "workout.prev")); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
//line programs.gox:82
					__e = __c.Any(icon("back", false)); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
			return })); if __e != nil { return }
			__e = __c.Init("h1"); if __e != nil { return }
			{
				__e = __c.Submit(); if __e != nil { return }
//line programs.gox:83
				__e = __c.Any(i18n.T(l, "programs.title")); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
		}
		__e = __c.Close(); if __e != nil { return }
//line programs.gox:86
		if len(selected) > 0 {
			__e = __c.Init("h2"); if __e != nil { return }
			{
//line programs.gox:87
				__e = __c.Set("class", "lib-grp"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
//line programs.gox:87
				__e = __c.Any(i18n.T(l, "programs.selected")); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
			__e = __c.Init("div"); if __e != nil { return }
			{
//line programs.gox:88
				__e = __c.Set("class", "sel-list"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
//line programs.gox:89
				for _, sp := range selected {
//line programs.gox:90
					if s.ConfirmID == sp.ID {
						__e = __c.Init("div"); if __e != nil { return }
						{
//line programs.gox:91
							__e = __c.Set("class", "sel-row confirm"); if __e != nil { return }
							__e = __c.Submit(); if __e != nil { return }
							__e = __c.Init("span"); if __e != nil { return }
							{
								__e = __c.Submit(); if __e != nil { return }
//line programs.gox:92
								__e = __c.Any(i18n.Tf(l, "programs.remove_confirm", sp.Name)); if __e != nil { return }
							}
							__e = __c.Close(); if __e != nil { return }
							__e = __c.Init("div"); if __e != nil { return }
							{
//line programs.gox:93
								__e = __c.Set("class", "confirm-actions"); if __e != nil { return }
								__e = __c.Submit(); if __e != nil { return }
//line programs.gox:94
								__e = (doors.AClick{On: p.unselect(sp.ID, true)}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
									ctx := __c.Context(); _ = ctx
									__e = __c.Init("button"); if __e != nil { return }
									{
//line programs.gox:94
										__e = __c.Set("class", "btn danger small"); if __e != nil { return }
//line programs.gox:94
										__e = __c.Set("type", "button"); if __e != nil { return }
										__e = __c.Submit(); if __e != nil { return }
//line programs.gox:94
										__e = __c.Any(i18n.T(l, "programs.remove")); if __e != nil { return }
									}
									__e = __c.Close(); if __e != nil { return }
								return })); if __e != nil { return }
//line programs.gox:95
								__e = (doors.AClick{On: func(ctx context.Context, r doors.RequestPointer) bool {
								st.Update(ctx, progState{Cat: s.Cat, NoJumps: s.NoJumps, NoEquip: s.NoEquip})
								return false
							}}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
									ctx := __c.Context(); _ = ctx
									__e = __c.Init("button"); if __e != nil { return }
									{
//line programs.gox:98
										__e = __c.Set("class", "btn small"); if __e != nil { return }
//line programs.gox:98
										__e = __c.Set("type", "button"); if __e != nil { return }
										__e = __c.Submit(); if __e != nil { return }
//line programs.gox:98
										__e = __c.Any(i18n.T(l, "settings.cancel")); if __e != nil { return }
									}
									__e = __c.Close(); if __e != nil { return }
								return })); if __e != nil { return }
							}
							__e = __c.Close(); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
//line programs.gox:101
					} else if sp.Current && s.Rename {
						__e = __c.Init("div"); if __e != nil { return }
						{
//line programs.gox:102
							__e = __c.Set("class", "sel-row on"); if __e != nil { return }
							__e = __c.Submit(); if __e != nil { return }
							__e = __c.InitVoid("input"); if __e != nil { return }
							{
//line programs.gox:103
								__e = __c.Set("class", "text-input"); if __e != nil { return }
//line programs.gox:103
								__e = __c.Set("type", "text"); if __e != nil { return }
//line programs.gox:103
								__e = __c.Set("maxlength", app.ProgramNameMax); if __e != nil { return }
//line programs.gox:103
								__e = __c.Set("value", sp.Name); if __e != nil { return }
//line programs.gox:103
								__e = __c.Set("aria-label", i18n.T(l, "programs.rename")); if __e != nil { return }
								__e = __c.Set("autofocus", true); if __e != nil { return }
//line programs.gox:104
								__e = __c.Modify(doors.AChange{On: func(ctx context.Context, r doors.RequestEvent[doors.ChangeEvent]) bool {
								if app.RenameProgram(p.sess.UserID, r.Event().Value) == nil {
									_ = r.After(doors.ActionLocationReload{})
								}
								return false
							}}); if __e != nil { return }
							}
							__e = __c.Submit(); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
					} else  {
						__e = __c.Init("div"); if __e != nil { return }
						{
//line programs.gox:112
							__e = __c.Set("class", selRowClass(sp.Current)); if __e != nil { return }
							__e = __c.Submit(); if __e != nil { return }
//line programs.gox:113
							__e = (doors.AClick{On: p.pickSelected(sp.ID)}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
								ctx := __c.Context(); _ = ctx
								__e = __c.Init("button"); if __e != nil { return }
								{
//line programs.gox:113
									__e = __c.Set("class", "sel-main"); if __e != nil { return }
//line programs.gox:113
									__e = __c.Set("type", "button"); if __e != nil { return }
									__e = __c.Submit(); if __e != nil { return }
									__e = __c.Init("span"); if __e != nil { return }
									{
//line programs.gox:114
										__e = __c.Set("class", "sel-name"); if __e != nil { return }
										__e = __c.Submit(); if __e != nil { return }
//line programs.gox:114
										__e = __c.Any(sp.Name); if __e != nil { return }
									}
									__e = __c.Close(); if __e != nil { return }
								}
								__e = __c.Close(); if __e != nil { return }
							return })); if __e != nil { return }
//line programs.gox:116
							if sp.Current {
//line programs.gox:117
								__e = (doors.AClick{On: func(ctx context.Context, r doors.RequestPointer) bool {
								st.Update(ctx, progState{Cat: s.Cat, NoJumps: s.NoJumps, NoEquip: s.NoEquip, Rename: true})
								return false
							}}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
									ctx := __c.Context(); _ = ctx
									__e = __c.Init("button"); if __e != nil { return }
									{
//line programs.gox:120
										__e = __c.Set("class", "icon-mini"); if __e != nil { return }
//line programs.gox:120
										__e = __c.Set("type", "button"); if __e != nil { return }
//line programs.gox:120
										__e = __c.Set("aria-label", i18n.T(l, "programs.rename")); if __e != nil { return }
										__e = __c.Submit(); if __e != nil { return }
//line programs.gox:120
										__e = __c.Any(icon("edit", false)); if __e != nil { return }
									}
									__e = __c.Close(); if __e != nil { return }
								return })); if __e != nil { return }
							}
							__e = __c.Init("span"); if __e != nil { return }
							{
//line programs.gox:122
								__e = __c.Set("class", "sel-day"); if __e != nil { return }
								__e = __c.Submit(); if __e != nil { return }
//line programs.gox:122
								__e = __c.Any(i18n.Tf(l, "fmt.on_day", sp.Day)); if __e != nil { return }
							}
							__e = __c.Close(); if __e != nil { return }
//line programs.gox:123
							__e = (doors.AClick{On: func(ctx context.Context, r doors.RequestPointer) bool {
							if sp.Edited {
								st.Update(ctx, progState{Cat: s.Cat, NoJumps: s.NoJumps, NoEquip: s.NoEquip, ConfirmID: sp.ID})
								return false
							}
							if app.Unselect(p.sess.UserID, sp.ID, false) == nil {
								_ = r.After(doors.ActionLocationReload{})
							}
							return false
						}}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
								ctx := __c.Context(); _ = ctx
								__e = __c.Init("button"); if __e != nil { return }
								{
//line programs.gox:132
									__e = __c.Set("class", "star on"); if __e != nil { return }
//line programs.gox:132
									__e = __c.Set("type", "button"); if __e != nil { return }
//line programs.gox:132
									__e = __c.Set("aria-label", i18n.T(l, "programs.unstar")); if __e != nil { return }
									__e = __c.Submit(); if __e != nil { return }
//line programs.gox:132
									__e = __c.Any(icon("star", true)); if __e != nil { return }
								}
								__e = __c.Close(); if __e != nil { return }
							return })); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
					}
				}
			}
			__e = __c.Close(); if __e != nil { return }
		}
		__e = __c.Init("div"); if __e != nil { return }
		{
//line programs.gox:139
			__e = __c.Set("class", "chips"); if __e != nil { return }
			__e = __c.Submit(); if __e != nil { return }
//line programs.gox:140
			__e = (doors.AClick{On: func(ctx context.Context, r doors.RequestPointer) bool {
			st.Update(ctx, progState{NoJumps: s.NoJumps, NoEquip: s.NoEquip})
			return false
		}}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
				ctx := __c.Context(); _ = ctx
				__e = __c.Init("button"); if __e != nil { return }
				{
//line programs.gox:143
					__e = __c.Set("type", "button"); if __e != nil { return }
//line programs.gox:143
					__e = __c.Set("class", chipClass(s.Cat == "")); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
//line programs.gox:143
					__e = __c.Any(i18n.T(l, "programs.all")); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
			return })); if __e != nil { return }
//line programs.gox:144
			for _, c := range content.Categories() {
//line programs.gox:145
				if slices.ContainsFunc(ready, func(rp content.ReadyProgram) bool { return rp.InCategory(c) }) {
//line programs.gox:146
					__e = (doors.AClick{On: func(ctx context.Context, r doors.RequestPointer) bool {
					st.Update(ctx, progState{Cat: c, NoJumps: s.NoJumps, NoEquip: s.NoEquip})
					return false
				}}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
						ctx := __c.Context(); _ = ctx
						__e = __c.Init("button"); if __e != nil { return }
						{
//line programs.gox:149
							__e = __c.Set("type", "button"); if __e != nil { return }
//line programs.gox:149
							__e = __c.Set("class", chipClass(s.Cat == c)); if __e != nil { return }
							__e = __c.Submit(); if __e != nil { return }
//line programs.gox:149
							__e = __c.Any(i18n.T(l, "cat."+c)); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
					return })); if __e != nil { return }
				}
			}
		}
		__e = __c.Close(); if __e != nil { return }
		__e = __c.Init("div"); if __e != nil { return }
		{
//line programs.gox:153
			__e = __c.Set("class", "toggles"); if __e != nil { return }
			__e = __c.Submit(); if __e != nil { return }
//line programs.gox:154
			__e = (doors.AClick{On: func(ctx context.Context, r doors.RequestPointer) bool {
			st.Update(ctx, progState{Cat: s.Cat, NoJumps: !s.NoJumps, NoEquip: s.NoEquip})
			return false
		}}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
				ctx := __c.Context(); _ = ctx
				__e = __c.Init("button"); if __e != nil { return }
				{
//line programs.gox:157
					__e = __c.Set("type", "button"); if __e != nil { return }
//line programs.gox:157
					__e = __c.Set("class", toggleClass(s.NoJumps)); if __e != nil { return }
//line programs.gox:157
					__e = __c.Set("aria-pressed", strconv.FormatBool(s.NoJumps)); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
					__e = __c.Init("span"); if __e != nil { return }
					{
//line programs.gox:157
						__e = __c.Set("class", "sw"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
//line programs.gox:157
					__e = __c.Any(i18n.T(l, "filter.nojumps")); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
			return })); if __e != nil { return }
//line programs.gox:158
			__e = (doors.AClick{On: func(ctx context.Context, r doors.RequestPointer) bool {
			st.Update(ctx, progState{Cat: s.Cat, NoJumps: s.NoJumps, NoEquip: !s.NoEquip})
			return false
		}}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
				ctx := __c.Context(); _ = ctx
				__e = __c.Init("button"); if __e != nil { return }
				{
//line programs.gox:161
					__e = __c.Set("type", "button"); if __e != nil { return }
//line programs.gox:161
					__e = __c.Set("class", toggleClass(s.NoEquip)); if __e != nil { return }
//line programs.gox:161
					__e = __c.Set("aria-pressed", strconv.FormatBool(s.NoEquip)); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
					__e = __c.Init("span"); if __e != nil { return }
					{
//line programs.gox:161
						__e = __c.Set("class", "sw"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
//line programs.gox:161
					__e = __c.Any(i18n.T(l, "filter.noequipment")); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
			return })); if __e != nil { return }
		}
		__e = __c.Close(); if __e != nil { return }
		__e = __c.Init("div"); if __e != nil { return }
		{
//line programs.gox:164
			__e = __c.Set("class", "prog-list"); if __e != nil { return }
			__e = __c.Submit(); if __e != nil { return }
//line programs.gox:165
			for _, rp := range ready {
//line programs.gox:167
				r := rp.Build()
				tags := content.ProgramTags(r)
				first, peak := content.MinutesSpan(r)
				show := rp.InCategory(s.Cat) && !(s.NoJumps && tags.Jumps) && !(s.NoEquip && tags.Equipment)
				mine, isStarred := starred[rp.Key]

//line programs.gox:173
				if show {
//line programs.gox:174
					if s.ConfirmKey == rp.Key {
						__e = __c.Init("div"); if __e != nil { return }
						{
//line programs.gox:175
							__e = __c.Set("class", "sel-row confirm"); if __e != nil { return }
							__e = __c.Submit(); if __e != nil { return }
							__e = __c.Init("span"); if __e != nil { return }
							{
								__e = __c.Submit(); if __e != nil { return }
//line programs.gox:176
								__e = __c.Any(i18n.Tf(l, "programs.remove_confirm", mine.Name)); if __e != nil { return }
							}
							__e = __c.Close(); if __e != nil { return }
							__e = __c.Init("div"); if __e != nil { return }
							{
//line programs.gox:177
								__e = __c.Set("class", "confirm-actions"); if __e != nil { return }
								__e = __c.Submit(); if __e != nil { return }
//line programs.gox:178
								__e = (doors.AClick{On: p.unselect(mine.ID, true)}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
									ctx := __c.Context(); _ = ctx
									__e = __c.Init("button"); if __e != nil { return }
									{
//line programs.gox:178
										__e = __c.Set("class", "btn danger small"); if __e != nil { return }
//line programs.gox:178
										__e = __c.Set("type", "button"); if __e != nil { return }
										__e = __c.Submit(); if __e != nil { return }
//line programs.gox:178
										__e = __c.Any(i18n.T(l, "programs.remove")); if __e != nil { return }
									}
									__e = __c.Close(); if __e != nil { return }
								return })); if __e != nil { return }
//line programs.gox:179
								__e = (doors.AClick{On: func(ctx context.Context, r doors.RequestPointer) bool {
								st.Update(ctx, progState{Cat: s.Cat, NoJumps: s.NoJumps, NoEquip: s.NoEquip})
								return false
							}}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
									ctx := __c.Context(); _ = ctx
									__e = __c.Init("button"); if __e != nil { return }
									{
//line programs.gox:182
										__e = __c.Set("class", "btn small"); if __e != nil { return }
//line programs.gox:182
										__e = __c.Set("type", "button"); if __e != nil { return }
										__e = __c.Submit(); if __e != nil { return }
//line programs.gox:182
										__e = __c.Any(i18n.T(l, "settings.cancel")); if __e != nil { return }
									}
									__e = __c.Close(); if __e != nil { return }
								return })); if __e != nil { return }
							}
							__e = __c.Close(); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
					} else  {
						__e = __c.Init("div"); if __e != nil { return }
						{
//line programs.gox:186
							__e = __c.Set("class", "prog-row"); if __e != nil { return }
							__e = __c.Submit(); if __e != nil { return }
//line programs.gox:187
							__e = (doors.AClick{On: func(ctx context.Context, r doors.RequestPointer) bool {
							st.Update(ctx, progState{Cat: s.Cat, NoJumps: s.NoJumps, NoEquip: s.NoEquip, Preview: rp.Key})
							toTop(r)
							return false
						}}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
								ctx := __c.Context(); _ = ctx
								__e = __c.Init("button"); if __e != nil { return }
								{
									__e = __c.Set("data-early-action", true); if __e != nil { return }
//line programs.gox:191
									__e = __c.Set("class", "prog-main"); if __e != nil { return }
//line programs.gox:191
									__e = __c.Set("type", "button"); if __e != nil { return }
									__e = __c.Submit(); if __e != nil { return }
									__e = __c.Init("span"); if __e != nil { return }
									{
//line programs.gox:192
										__e = __c.Set("class", "prog-top"); if __e != nil { return }
										__e = __c.Submit(); if __e != nil { return }
										__e = __c.Init("b"); if __e != nil { return }
										{
											__e = __c.Submit(); if __e != nil { return }
//line programs.gox:192
											__e = __c.Any(rp.TitleIn(p.sess.Lang)); if __e != nil { return }
										}
										__e = __c.Close(); if __e != nil { return }
										__e = __c.Init("span"); if __e != nil { return }
										{
//line programs.gox:192
											__e = __c.Set("class", "m"); if __e != nil { return }
											__e = __c.Submit(); if __e != nil { return }
//line programs.gox:192
											__e = __c.Any(i18n.Tf(l, "fmt.min_range", first, peak)); if __e != nil { return }
										}
										__e = __c.Close(); if __e != nil { return }
									}
									__e = __c.Close(); if __e != nil { return }
									__e = __c.Init("span"); if __e != nil { return }
									{
//line programs.gox:193
										__e = __c.Set("class", "prog-about"); if __e != nil { return }
										__e = __c.Submit(); if __e != nil { return }
//line programs.gox:193
										__e = __c.Any(rp.AboutIn(p.sess.Lang)); if __e != nil { return }
									}
									__e = __c.Close(); if __e != nil { return }
//line programs.gox:194
									if tags.Jumps || tags.Equipment {
										__e = __c.Init("span"); if __e != nil { return }
										{
//line programs.gox:195
											__e = __c.Set("class", "prog-tags"); if __e != nil { return }
											__e = __c.Submit(); if __e != nil { return }
//line programs.gox:196
											if tags.Jumps {
												__e = __c.Init("span"); if __e != nil { return }
												{
//line programs.gox:196
													__e = __c.Set("class", "tag"); if __e != nil { return }
													__e = __c.Submit(); if __e != nil { return }
//line programs.gox:196
													__e = __c.Any(i18n.T(l, "tag.jumps")); if __e != nil { return }
												}
												__e = __c.Close(); if __e != nil { return }
											}
//line programs.gox:197
											if tags.Equipment {
												__e = __c.Init("span"); if __e != nil { return }
												{
//line programs.gox:197
													__e = __c.Set("class", "tag"); if __e != nil { return }
													__e = __c.Submit(); if __e != nil { return }
//line programs.gox:197
													__e = __c.Any(i18n.T(l, "tag.equipment")); if __e != nil { return }
												}
												__e = __c.Close(); if __e != nil { return }
											}
										}
										__e = __c.Close(); if __e != nil { return }
									}
								}
								__e = __c.Close(); if __e != nil { return }
							return })); if __e != nil { return }
//line programs.gox:201
							__e = (doors.AClick{On: func(ctx context.Context, r doors.RequestPointer) bool {
							if isStarred {
								if mine.Edited {
									st.Update(ctx, progState{Cat: s.Cat, NoJumps: s.NoJumps, NoEquip: s.NoEquip, ConfirmKey: rp.Key})
									return false
								}
								if app.Unselect(p.sess.UserID, mine.ID, false) == nil {
									_ = r.After(doors.ActionLocationReload{})
								}
								return false
							}
							if _, err := app.StarReady(p.sess.UserID, rp.Key, p.sess.Lang); err == nil {
								_ = r.After(doors.ActionLocationReload{})
							}
							return false
						}}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
								ctx := __c.Context(); _ = ctx
								__e = __c.Init("button"); if __e != nil { return }
								{
//line programs.gox:216
									__e = __c.Set("class", starClass(isStarred)); if __e != nil { return }
//line programs.gox:216
									__e = __c.Set("type", "button"); if __e != nil { return }
//line programs.gox:216
									__e = __c.Set("aria-label", starLabel(l, isStarred)); if __e != nil { return }
									__e = __c.Submit(); if __e != nil { return }
//line programs.gox:216
									__e = __c.Any(icon("star", isStarred)); if __e != nil { return }
								}
								__e = __c.Close(); if __e != nil { return }
							return })); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
					}
				}
			}
		}
		__e = __c.Close(); if __e != nil { return }
	return })
//line programs.gox:222
}

// preview shows one ready program before choosing it.
//line programs.gox:225
func (p programsPage) preview(l i18n.Lang, st doors.Source[progState], s progState) gox.Elem {
	return gox.Elem(func(__c gox.Cursor) (__e error) {
		ctx := __c.Context(); _ = ctx
//line programs.gox:227
		rp, _ := content.ReadyByKey(s.Preview)
		preview := app.PreviewCourse(p.sess.UserID, rp)
		tags := content.ProgramTags(preview.Program)
		first := (preview.Workout(1).EstSec + 59) / 60
		peak := (preview.Workout(content.TotalDays - 1).EstSec + 59) / 60
		cat := app.UserCatalog(p.sess.UserID)
		day := doors.NewSource(preview.Day)
		starred := doors.NewSource(preview.Saved)

		__e = __c.Init("div"); if __e != nil { return }
		{
//line programs.gox:236
			__e = __c.Set("class", "lib-head"); if __e != nil { return }
			__e = __c.Submit(); if __e != nil { return }
//line programs.gox:237
			if p.path.Get().From == "home" && p.path.Get().Course == rp.Key {
				__e = __c.Init("a"); if __e != nil { return }
				{
//line programs.gox:238
					__e = __c.Set("class", "lib-back"); if __e != nil { return }
//line programs.gox:238
					__e = __c.Set("data-back-paths", "/"); if __e != nil { return }
//line programs.gox:238
					__e = __c.Set("href", "/"); if __e != nil { return }
//line programs.gox:238
					__e = __c.Set("aria-label", i18n.T(l, "nav.home")); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
//line programs.gox:238
					__e = __c.Any(icon("back", false)); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
			} else  {
//line programs.gox:240
				__e = __c.Any(nestedBack(i18n.T(l, "programs.title"), func(ctx context.Context, _ doors.RequestAfter) {
				st.Update(ctx, progState{Cat: s.Cat, NoJumps: s.NoJumps, NoEquip: s.NoEquip})
			})); if __e != nil { return }
			}
			__e = __c.Init("h1"); if __e != nil { return }
			{
				__e = __c.Submit(); if __e != nil { return }
//line programs.gox:244
				__e = __c.Any(rp.TitleIn(p.sess.Lang)); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
		}
		__e = __c.Close(); if __e != nil { return }
		__e = __c.Init("p"); if __e != nil { return }
		{
//line programs.gox:246
			__e = __c.Set("class", "lib-desc"); if __e != nil { return }
			__e = __c.Submit(); if __e != nil { return }
//line programs.gox:246
			__e = __c.Any(rp.AboutIn(p.sess.Lang)); if __e != nil { return }
		}
		__e = __c.Close(); if __e != nil { return }
		__e = __c.Init("div"); if __e != nil { return }
		{
//line programs.gox:247
			__e = __c.Set("class", "pills"); if __e != nil { return }
			__e = __c.Submit(); if __e != nil { return }
			__e = __c.Init("span"); if __e != nil { return }
			{
//line programs.gox:248
				__e = __c.Set("class", "pill"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
//line programs.gox:248
				__e = __c.Many(i18n.Tf(l, "fmt.min_range", first, peak), " ", i18n.T(l, "landing.a_day")); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
			__e = __c.Init("span"); if __e != nil { return }
			{
//line programs.gox:249
				__e = __c.Set("class", "pill"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
//line programs.gox:249
				if tags.Jumps {
//line programs.gox:249
					__e = __c.Any(i18n.T(l, "tag.jumps")); if __e != nil { return }
				} else  {
//line programs.gox:249
					__e = __c.Any(i18n.T(l, "tag.nojumps")); if __e != nil { return }
				}
			}
			__e = __c.Close(); if __e != nil { return }
			__e = __c.Init("span"); if __e != nil { return }
			{
//line programs.gox:250
				__e = __c.Set("class", "pill"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
//line programs.gox:250
				if tags.Equipment {
//line programs.gox:250
					__e = __c.Any(i18n.T(l, "tag.equipment")); if __e != nil { return }
				} else  {
//line programs.gox:250
					__e = __c.Any(i18n.T(l, "tag.noequipment")); if __e != nil { return }
				}
			}
			__e = __c.Close(); if __e != nil { return }
		}
		__e = __c.Close(); if __e != nil { return }
		__e = __c.Init("div"); if __e != nil { return }
		{
//line programs.gox:252
			__e = __c.Set("class", "preview-actions"); if __e != nil { return }
			__e = __c.Submit(); if __e != nil { return }
//line programs.gox:253
			__e = (doors.AClick{On: func(ctx context.Context, r doors.RequestPointer) bool {
			if app.SelectReady(p.sess.UserID, rp.Key, p.sess.Lang) == nil {
				p.path.Update(ctx, path.Path{Page: path.Home})
			}
			return false
		}}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
				ctx := __c.Context(); _ = ctx
				__e = __c.Init("button"); if __e != nil { return }
				{
//line programs.gox:258
					__e = __c.Set("class", "btn primary"); if __e != nil { return }
//line programs.gox:258
					__e = __c.Set("type", "button"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
//line programs.gox:258
					__e = __c.Any(i18n.T(l, "programs.start")); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
			return })); if __e != nil { return }
//line programs.gox:259
			__e = __c.Any(starred.Bind(func(saved bool) gox.Elem {
			return gox.Elem(func(__c gox.Cursor) (__e error) {
				ctx := __c.Context(); _ = ctx
//line programs.gox:260
				if !saved {
//line programs.gox:261
					__e = (doors.AClick{On: func(ctx context.Context, _ doors.RequestPointer) bool {
					if _, err := app.StarReady(p.sess.UserID, rp.Key, p.sess.Lang); err == nil {
						starred.Update(ctx, true)
					}
					return false
				}}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
						ctx := __c.Context(); _ = ctx
						__e = __c.Init("button"); if __e != nil { return }
						{
//line programs.gox:266
							__e = __c.Set("class", "btn"); if __e != nil { return }
//line programs.gox:266
							__e = __c.Set("type", "button"); if __e != nil { return }
							__e = __c.Submit(); if __e != nil { return }
//line programs.gox:266
							__e = __c.Any(icon("star", false)); if __e != nil { return }
//line programs.gox:266
							__e = __c.Any(i18n.T(l, "programs.star")); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
					return })); if __e != nil { return }
				} else  {
					__e = __c.Init("span"); if __e != nil { return }
					{
//line programs.gox:268
						__e = __c.Set("class", "pill on"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
//line programs.gox:268
						__e = __c.Any(icon("star", true)); if __e != nil { return }
//line programs.gox:268
						__e = __c.Any(i18n.T(l, "programs.in_selected")); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
				}
			return })
//line programs.gox:270
		})); if __e != nil { return }
		}
		__e = __c.Close(); if __e != nil { return }
		__e = __c.Init("h2"); if __e != nil { return }
		{
//line programs.gox:272
			__e = __c.Set("class", "lib-grp"); if __e != nil { return }
			__e = __c.Submit(); if __e != nil { return }
//line programs.gox:272
			__e = __c.Any(i18n.T(l, "landing.plan")); if __e != nil { return }
		}
		__e = __c.Close(); if __e != nil { return }
		__e = __c.Init("select"); if __e != nil { return }
		{
			__e = __c.Set("data-early-change", true); if __e != nil { return }
//line programs.gox:273
			__e = __c.Set("class", "lang-select preview-day-select"); if __e != nil { return }
//line programs.gox:273
			__e = __c.Set("aria-label", i18n.T(l, "home.day")); if __e != nil { return }
//line programs.gox:274
			__e = __c.Modify(doors.AChange{On: func(ctx context.Context, req doors.RequestEvent[doors.ChangeEvent]) bool {
			d, err := strconv.Atoi(req.Event().Value)
			if err == nil && d >= 1 && d <= content.TotalDays {
				day.Update(ctx, d)
			}
			return false
		}}); if __e != nil { return }
			__e = __c.Submit(); if __e != nil { return }
//line programs.gox:281
			for d := 1; d <= content.TotalDays; d++ {
				__e = __c.Init("option"); if __e != nil { return }
				{
//line programs.gox:282
					__e = __c.Set("value", d); if __e != nil { return }
//line programs.gox:282
					__e = __c.Set("selected", func() any { return d == preview.Day }()); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
//line programs.gox:282
					__e = __c.Any(i18n.Tf(l, "fmt.day", d)); if __e != nil { return }
//line programs.gox:282
					if content.IsRecoveryDay(d) {
//line programs.gox:282
						__e = __c.Many(" · ", i18n.T(l, "landing.light")); if __e != nil { return }
					}
				}
				__e = __c.Close(); if __e != nil { return }
			}
		}
		__e = __c.Close(); if __e != nil { return }
//line programs.gox:285
		__e = __c.Any(day.Bind(func(d int) gox.Elem {
		return gox.Elem(func(__c gox.Cursor) (__e error) {
			ctx := __c.Context(); _ = ctx
//line programs.gox:286
			__e = __c.Any(courseDayPreview(l, preview.Workout(d), cat)); if __e != nil { return }
		return })
//line programs.gox:287
	})); if __e != nil { return }
	return })
//line programs.gox:288
}

// Render just the chosen day's workout. A repeated main sequence is shown
// once with its actual round count, like the editable day screen.
//line programs.gox:292
func courseDayPreview(l i18n.Lang, w content.Workout, cat catalog.Catalog) gox.Elem {
	return gox.Elem(func(__c gox.Cursor) (__e error) {
		ctx := __c.Context(); _ = ctx
//line programs.gox:294
		rounds := 0
		for _, it := range w.Items {
			if it.Slot == content.Main {
				rounds = max(rounds, it.Round)
			}
		}

		__e = __c.Init("div"); if __e != nil { return }
		{
//line programs.gox:301
			__e = __c.Set("class", "preview-day"); if __e != nil { return }
//line programs.gox:301
			__e = __c.Set("data-day", w.Day); if __e != nil { return }
			__e = __c.Submit(); if __e != nil { return }
			__e = __c.Init("p"); if __e != nil { return }
			{
//line programs.gox:302
				__e = __c.Set("class", "m"); if __e != nil { return }
//line programs.gox:302
				__e = __c.Set("role", "status"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
//line programs.gox:302
				__e = __c.Many(i18n.Tf(l, "fmt.day", w.Day), " · ≈ ", i18n.Tf(l, "fmt.min", (w.EstSec + 59) / 60)); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
//line programs.gox:303
			for _, phase := range []content.Slot{content.Warmup, content.Main, content.Cooldown} {
				__e = __c.Init("section"); if __e != nil { return }
				{
//line programs.gox:304
					__e = __c.Set("class", "preview-phase"); if __e != nil { return }
//line programs.gox:304
					__e = __c.Set("data-phase", string(phase)); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
					__e = __c.Init("h3"); if __e != nil { return }
					{
						__e = __c.Submit(); if __e != nil { return }
//line programs.gox:305
						__e = __c.Any(i18n.T(l, "workout." + string(phase))); if __e != nil { return }
//line programs.gox:305
						if phase == content.Main {
//line programs.gox:305
							__e = __c.Many(" · ", i18n.Tn(l, "fmt.rounds", rounds)); if __e != nil { return }
						}
					}
					__e = __c.Close(); if __e != nil { return }
					__e = __c.Init("ol"); if __e != nil { return }
					{
//line programs.gox:306
						__e = __c.Set("class", "preview-exercises"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
//line programs.gox:307
						for _, it := range w.Items {
//line programs.gox:308
							if it.Slot == phase && (phase != content.Main || it.Round == 1) {
								__e = __c.Init("li"); if __e != nil { return }
								{
//line programs.gox:309
									__e = __c.Set("class", "preview-exercise"); if __e != nil { return }
									__e = __c.Submit(); if __e != nil { return }
									__e = __c.Init("span"); if __e != nil { return }
									{
//line programs.gox:310
										__e = __c.Set("class", "preview-exercise-name"); if __e != nil { return }
										__e = __c.Submit(); if __e != nil { return }
//line programs.gox:310
										__e = __c.Any(cat.Name(l, it.ExerciseID)); if __e != nil { return }
									}
									__e = __c.Close(); if __e != nil { return }
									__e = __c.Init("span"); if __e != nil { return }
									{
//line programs.gox:311
										__e = __c.Set("class", "preview-exercise-dose"); if __e != nil { return }
										__e = __c.Submit(); if __e != nil { return }
//line programs.gox:311
										__e = __c.Any(doseLabel(l, string(it.Unit), it.Value, it.PerSide)); if __e != nil { return }
									}
									__e = __c.Close(); if __e != nil { return }
								}
								__e = __c.Close(); if __e != nil { return }
							}
						}
					}
					__e = __c.Close(); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
			}
		}
		__e = __c.Close(); if __e != nil { return }
	return })
//line programs.gox:319
}

func selRowClass(current bool) string {
	if current {
		return "sel-row on"
	}
	return "sel-row"
}

func chipClass(on bool) string {
	if on {
		return "chip on"
	}
	return "chip"
}

func toggleClass(on bool) string {
	if on {
		return "toggle on"
	}
	return "toggle"
}

func starClass(on bool) string {
	if on {
		return "star on"
	}
	return "star"
}

func starLabel(l i18n.Lang, on bool) string {
	if on {
		return i18n.T(l, "programs.unstar")
	}
	return i18n.T(l, "programs.star")
}

func (p programsPage) pickSelected(id int64) func(context.Context, doors.RequestPointer) bool {
	return func(ctx context.Context, r doors.RequestPointer) bool {
		if app.SelectByID(p.sess.UserID, id) == nil {
			_ = r.After(doors.ActionLocationReload{})
		}
		return false
	}
}

func (p programsPage) unselect(id int64, discard bool) func(context.Context, doors.RequestPointer) bool {
	return func(ctx context.Context, r doors.RequestPointer) bool {
		if app.Unselect(p.sess.UserID, id, discard) == nil {
			_ = r.After(doors.ActionLocationReload{})
		}
		return false
	}
}

var _ = gox.Elem(nil)
