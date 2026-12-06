// The parent coach edits one main exercise in the next day of a kids course.
// Only the public, finite exercise-selection problem can leave morning30.
package coach

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"morning30/internal/app"
	"morning30/internal/catalog"
	"morning30/internal/content"
	"morning30/internal/db"
	"morning30/internal/i18n"
)

var (
	ErrParentCourse  = errors.New("choose a kids course")
	ErrParentChanged = errors.New("parent workout preview is stale")
	ErrParentOption  = errors.New("no matching exercise adjustment")
)

type ParentGoal string

const (
	ParentLighter ParentGoal = "lighter"
	ParentNoJumps ParentGoal = "no_jumps"
	ParentReduce  ParentGoal = "reduce"
)

// ParentContext is also available when the remote coach is disabled.
func ParentContext(access app.WorkoutEligibility) bool {
	return access == app.WorkoutChildProfile || access == app.WorkoutKidsProgram
}

type ParentItem struct {
	Name                                          string
	Unit                                          content.Unit
	Value                                         int
	PerSide, CanReduce, CanLighten, CanAvoidJumps bool
}

type ParentWorkout struct {
	Day      int
	Items    []ParentItem
	revision db.ActiveProgramRevision
}

func LoadParentWorkout(uid int64, lang i18n.Lang) (*ParentWorkout, error) {
	rev, err := app.DB.ActiveRevision(uid)
	if err != nil {
		return nil, err
	}
	course, _ := content.ReadyByKey(rev.Source)
	if !course.Kids || rev.ID == 0 {
		return nil, ErrParentCourse
	}
	r, err := content.ParseResolved(rev.Program)
	if err != nil {
		return nil, err
	}
	w := &ParentWorkout{Day: rev.Position%len(r.Days) + 1, revision: rev}
	cat := catalog.New(rev.CustomExercises)
	items := r.Days[w.Day-1].Items
	for _, item := range items {
		view := parentItem(item, r.FixedDifficulty, rev.Level, lang, cat)
		if source, kids := publicKidsExercises()[item.ID]; kids && !cat.IsCustom(item.ID) {
			hasChoice := func(goal ParentGoal) bool {
				return slices.ContainsFunc(replacementOptions(source, goal), func(id string) bool {
					return availableAlternative(items, cat, id)
				})
			}
			view.CanLighten = hasChoice(ParentLighter)
			view.CanAvoidJumps = content.IsJump(item.ID) && hasChoice(ParentNoJumps)
		}
		w.Items = append(w.Items, view)
	}
	return w, nil
}

func parentItem(item content.RItem, fixed bool, level int, lang i18n.Lang, cat catalog.Catalog) ParentItem {
	unit, side := item.Unit, item.PerSide
	if ex, ok := content.Get(item.ID); ok {
		unit, side = ex.Unit, ex.PerSide
	}
	dose := func(value int) int {
		if fixed {
			return value
		}
		return content.ScaleValue(unit, value, level)
	}
	value := dose(item.Value)
	return ParentItem{Name: cat.Name(lang, item.ID), Unit: unit, PerSide: side, Value: value,
		CanReduce: dose(reducedDose(item.Value, unit)) < value}
}

func availableAlternative(items []content.RItem, cat catalog.Catalog, id string) bool {
	return !cat.IsCustom(id) && !slices.ContainsFunc(items, func(it content.RItem) bool { return it.ID == id })
}

func reducedDose(value int, unit content.Unit) int {
	floor := 1
	if unit == content.Seconds {
		floor = 5
	}
	return min(value, max(floor, value-max(1, value/4)))
}

// Each entry comes from the published kids courses, independent of any user.
type kidsExercise struct {
	def       content.Exercise
	name      string
	startDose int
}

var publicKidsExercises = sync.OnceValue(func() map[string]kidsExercise {
	out := map[string]kidsExercise{}
	public := catalog.New("")
	for _, p := range content.Catalog() {
		if !p.Kids {
			continue
		}
		for _, day := range p.Build().Days {
			for _, item := range day.Items {
				if old, ok := out[item.ID]; ok {
					old.startDose = min(old.startDose, item.Value)
					out[item.ID] = old
					continue
				}
				ex, ok := content.Get(item.ID)
				if ok && ex.Slot == content.Main {
					out[item.ID] = kidsExercise{def: ex, name: public.Name(i18n.Lang("en"), ex.ID), startDose: item.Value}
				}
			}
		}
	}
	return out
})

// Some children’s exercises share units and difficulty while training entirely
// different movements. Only offer alternatives from a matching movement group.
var kidsMovementGroups = [][]string{
	strings.Fields("IT08 IT25 IT38 IT42 IT44 IT47 IT70 IT73 IT75 IT76"),                                              // squat or lunge
	strings.Fields("IT03 IT08 IT11 IT25 IT32 IT38 IT42 IT44 IT45 IT47 IT68 IT69 IT70 IT73 IT75 IT76 IT86"),           // legs and balance
	strings.Fields("IT07 IT15 IT16 IT18 IT24 IT29 IT30 IT31 IT33 IT34 IT35 IT36 IT37 IT43 IT49 IT71 IT72 IT74 IT76"), // footwork
	strings.Fields("IT09 IT39 IT40 IT48 IT77"),                                                                       // push and shoulder support
	strings.Fields("IT12 IT22 IT27 IT28 IT39 IT40 IT41 IT48 IT59 IT62 IT63 IT64 IT65 IT66"),                          // trunk stability
	strings.Fields("IT10 IT20 IT21 IT26 IT46 IT55 IT57 IT58 IT60"),                                                   // back and shoulder mobility
	strings.Fields("IT17 IT19 IT32 IT33 IT45 IT61 IT67 IT68 IT69"),                                                   // balance and coordination
	strings.Fields("IT03 IT11 IT82 IT83 IT84 IT85 IT86"),                                                             // foot and ankle control
}

func replacementOptions(from kidsExercise, goal ParentGoal) []string {
	var ids []string
	overlap := map[string]int{}
	for _, group := range kidsMovementGroups {
		if slices.Contains(group, from.def.ID) {
			for _, id := range group {
				overlap[id]++
			}
		}
	}
	for id, candidate := range publicKidsExercises() {
		ex := candidate.def
		if overlap[id] == 0 || id == from.def.ID || ex.Difficulty > from.def.Difficulty || ex.Unit != from.def.Unit ||
			ex.PerSide != from.def.PerSide || content.IsJump(id) || content.NeedsEquipment(id) ||
			(ex.KneeLoad != content.KneeNone && ex.KneeLoad != from.def.KneeLoad && !(ex.KneeLoad == content.KneeLow && from.def.KneeLoad == content.KneeMedium)) {
			continue
		}
		if goal == ParentLighter && ex.Difficulty >= from.def.Difficulty {
			continue
		}
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool {
		if overlap[ids[i]] != overlap[ids[j]] {
			return overlap[ids[i]] > overlap[ids[j]]
		}
		return ids[i] < ids[j]
	})
	return ids
}

// Queries have a finite key space (public source ID and goal) and are the same
// across families, languages, custom exercises, program names and histories.
var parentRankings sync.Map

func rankPublicOptions(ctx context.Context, cfg Config, from kidsExercise, goal ParentGoal, ids []string) []string {
	if !cfg.Enabled() || len(ids) < 2 {
		return ids
	}
	key := [4]string{cfg.BaseURL, cfg.Model, from.def.ID, string(goal)}
	compute := sync.OnceValues(func() ([]string, error) {
		var choices []string
		for _, id := range ids {
			choices = append(choices, id+" "+publicKidsExercises()[id].name)
		}
		task := "An easier movement"
		if goal == ParentNoJumps {
			task = "A jump-free movement"
		}
		msgs := []Message{
			{Role: "system", Content: "Rank the supplied exercise alternatives by similarity of movement and purpose for a family workout catalog. Return only a comma-separated list of the supplied IDs, best fit first."},
			{Role: "user", Content: fmt.Sprintf("%s instead of %s. Catalog options:\n%s", task, from.name, strings.Join(choices, "\n"))},
		}
		reply, _, err := cfg.chat(ctx, msgs, nil)
		if err != nil {
			return nil, err
		}
		var ranked []string
		for token := range strings.SplitSeq(reply.Content, ",") {
			id := strings.TrimSpace(token)
			if slices.Contains(ids, id) && !slices.Contains(ranked, id) {
				ranked = append(ranked, id)
			}
		}
		if len(ranked) == 0 {
			return nil, ErrParentOption
		}
		for _, id := range ids {
			if !slices.Contains(ranked, id) {
				ranked = append(ranked, id)
			}
		}
		return ranked, nil
	})
	entry, _ := parentRankings.LoadOrStore(key, compute)
	ranked, err := entry.(func() ([]string, error))()
	if err != nil {
		parentRankings.Delete(key)
		return ids // a public catalog suggestion also works offline
	}
	return ranked
}

type ParentProposal struct {
	From, To ParentItem
	revision db.ActiveProgramRevision
	next     string
}

func (w *ParentWorkout) Suggest(ctx context.Context, cfg Config, uid int64, lang i18n.Lang, idx int, goal ParentGoal) (*ParentProposal, error) {
	actual, err := app.DB.ActiveRevision(uid)
	if err != nil {
		return nil, err
	}
	if actual != w.revision {
		return nil, ErrParentChanged
	}
	if idx < 0 || idx >= len(w.Items) {
		return nil, ErrParentOption
	}
	r, err := content.ParseResolved(actual.Program)
	if err != nil {
		return nil, err
	}
	items := r.Days[w.Day-1].Items
	item := items[idx]
	cat := catalog.New(actual.CustomExercises)
	from := w.Items[idx]
	switch goal {
	case ParentReduce:
		if !from.CanReduce {
			return nil, ErrParentOption
		}
		item.Value = reducedDose(item.Value, from.Unit)
	case ParentLighter, ParentNoJumps:
		if (goal == ParentLighter && !from.CanLighten) || (goal == ParentNoJumps && !from.CanAvoidJumps) {
			return nil, ErrParentOption
		}
		source := publicKidsExercises()[item.ID]
		ids := replacementOptions(source, goal)
		ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
		defer cancel()
		found := false
		for _, id := range rankPublicOptions(ctx, cfg, source, goal, ids) {
			if !availableAlternative(items, cat, id) {
				continue
			}
			ex := publicKidsExercises()[id]
			item = content.RItem{ID: id, Slot: content.Main, Round: item.Round, Unit: ex.def.Unit, PerSide: ex.def.PerSide,
				Value: min(item.Value, ex.startDose)}
			found = true
			break
		}
		if !found {
			return nil, ErrParentOption
		}
	default:
		return nil, ErrParentOption
	}
	items[idx] = item
	return &ParentProposal{From: from, To: parentItem(item, r.FixedDifficulty, actual.Level, lang, cat),
		revision: actual, next: r.Marshal()}, nil
}

func (p *ParentProposal) Apply(uid int64) error {
	ok, err := app.DB.SavePreviewedProgram(uid, p.revision, p.next)
	if err == nil && !ok {
		return ErrParentChanged
	}
	return err
}
