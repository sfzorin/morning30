// Command appcontent writes everything the phone app carries inside itself:
// the ready programs, the exercise library with its texts and pictures, and
// the interface strings. The server code stays the only place where content
// is defined; the app reads these files and never asks the network for them.
//
//	go run ./cmd/appcontent -out apps/flutter/assets/content -fixtures apps/flutter/test/fixtures
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"morning30/assets"
	"morning30/internal/app"
	"morning30/internal/brand"
	"morning30/internal/catalog"
	"morning30/internal/content"
	"morning30/internal/db"
	"morning30/internal/fitness"
	"morning30/internal/i18n"
	"morning30/internal/langs"
	"morning30/segments/pages"
)

func main() {
	out := flag.String("out", "apps/flutter/assets/content", "directory for the app's content files")
	fixtures := flag.String("fixtures", "", "directory for the expected results the app's tests compare against (optional)")
	flag.Parse()

	// Start clean so a removed program, language or picture does not linger.
	must(os.RemoveAll(*out))
	for _, dir := range []string{"programs", "i18n", "exercises", "art", "characters", "sounds"} {
		must(os.MkdirAll(filepath.Join(*out, dir), 0o755))
	}

	writeJSON(filepath.Join(*out, "manifest.json"), manifest())
	writePrograms(*out)
	writeLocales(*out)
	art := copyArt(*out)
	writeExercises(*out, art)
	writeJSON(filepath.Join(*out, "fitness.json"), fitness.ExportTables())
	// The four figures a user chooses between.
	for _, figure := range app.Figures {
		name := "characters/" + figure + "-front.webp"
		raw, err := fs.ReadFile(assets.Static(), name)
		must(err)
		must(os.WriteFile(filepath.Join(*out, name), raw, 0o644))
	}
	// The crowd that cheers a finished workout.
	cheer, err := fs.ReadFile(assets.Static(), "sounds/cheer.mp3")
	must(err)
	must(os.WriteFile(filepath.Join(*out, "sounds", "cheer.mp3"), cheer, 0o644))
	// The sun of the sign-in screen and Google's own button mark.
	must(os.WriteFile(filepath.Join(*out, "art", "logo.svg"), []byte(brand.Mark("logo", 100)), 0o644))
	google, err := fs.ReadFile(assets.Static(), "google-signin.png")
	must(err)
	must(os.WriteFile(filepath.Join(*out, "art", "google-signin.png"), google, 0o644))
	if *fixtures != "" {
		must(os.MkdirAll(*fixtures, 0o755))
		writeJSON(filepath.Join(*fixtures, "workouts.json"), workoutCases())
		writeJSON(filepath.Join(*fixtures, "plurals.json"), pluralCases())
		writeJSON(filepath.Join(*fixtures, "edits.json"), editCases())
		writeJSON(filepath.Join(*fixtures, "similar.json"), similarCases())
		writeJSON(filepath.Join(*fixtures, "library.json"), libraryCases())
		writeJSON(filepath.Join(*fixtures, "editor.json"), editorCases())
		writeJSON(filepath.Join(*fixtures, "imports.json"), importCases())
		writeJSON(filepath.Join(*fixtures, "fitness.json"), fitnessCases())
	}
	fmt.Printf("app content: %d programs, %d exercises, %d languages, %d pictures -> %s\n",
		len(content.Catalog()), len(content.Library()), len(langs.All), len(art), *out)
}

type language struct {
	Code  string `json:"code"`
	Name  string `json:"name"`
	BCP47 string `json:"bcp47"`
	RTL   bool   `json:"rtl,omitempty"`
}

// programMeta is what the lists of programs show; the 30 days themselves are
// in programs/<key>.json and are read only when a program is opened.
type programMeta struct {
	Key      string            `json:"key"`
	Category string            `json:"category"`
	Kids     bool              `json:"kids,omitempty"`
	Title    map[string]string `json:"title"`
	About    map[string]string `json:"about"`
	Tags     content.Tags      `json:"tags"`
	// Session length on day 1 and on the peak day, with a new account's settings.
	FirstMin int `json:"firstMin"`
	PeakMin  int `json:"peakMin"`
}

func manifest() any {
	languages := make([]language, len(langs.All))
	for i, m := range langs.All {
		languages[i] = language{Code: m.Code, Name: m.Name, BCP47: m.BCP47, RTL: m.RTL}
	}
	var programs []programMeta
	for _, p := range content.Catalog() {
		first, peak := content.MinutesSpan(p.Build())
		programs = append(programs, programMeta{Key: p.Key, Category: p.Category, Kids: p.Kids,
			Title: p.Title, About: p.About, Tags: p.Tags(), FirstMin: first, PeakMin: peak})
	}
	return map[string]any{
		"languages":      languages,
		"defaultProgram": content.DemoKey,
		"popular":        content.PopularKeys(),
		"categories":     content.Categories(),
		"programs":       programs,
		"figures":        app.Figures,
		"libraryGroups":  app.LibraryGroups(),
	}
}

func writePrograms(out string) {
	for _, p := range content.Catalog() {
		must(os.WriteFile(filepath.Join(out, "programs", p.Key+".json"), []byte(p.Build().Marshal()), 0o644))
	}
}

// writeLocales copies the interface strings; exercise names travel with the
// exercise texts instead.
func writeLocales(out string) {
	for _, m := range langs.All {
		raw, err := os.ReadFile(filepath.Join("internal", "i18n", "locales", m.Code+".json"))
		must(err)
		var loc struct {
			UI       map[string]string `json:"ui"`
			Months   []string          `json:"months"`
			Weekdays []string          `json:"weekdays"`
		}
		must(json.Unmarshal(raw, &loc))
		writeJSON(filepath.Join(out, "i18n", m.Code+".json"), loc)
	}
}

// copyArt puts every picture next to the others under a flat name (the app's
// bundle lists folders one level deep) and returns the names by exercise and
// figure.
func copyArt(out string) map[string]map[string]app.ArtFile {
	files := assets.Static()
	copied := map[string]string{}
	flat := func(name string) string {
		if name == "" {
			return ""
		}
		if to, ok := copied[name]; ok {
			return to
		}
		raw, err := fs.ReadFile(files, name)
		must(err)
		to := strings.ReplaceAll(strings.TrimPrefix(name, "exercise-art/v1/"), "/", "_")
		must(os.WriteFile(filepath.Join(out, "art", to), raw, 0o644))
		copied[name] = to
		return to
	}
	art := app.ExerciseArtFiles()
	for _, figures := range art {
		for sex, f := range figures {
			f.Still, f.Strip = flat(f.Still), flat(f.Strip)
			figures[sex] = f
		}
	}
	return art
}

type exerciseDef struct {
	ID          string                 `json:"id"`
	Slot        string                 `json:"slot"`
	Unit        string                 `json:"unit"`
	PerSide     bool                   `json:"perSide,omitempty"`
	KneeLoad    string                 `json:"kneeLoad,omitempty"`
	Difficulty  int                    `json:"difficulty"`
	Group       string                 `json:"group"`
	Replacement string                 `json:"replacement,omitempty"`
	Jumps       bool                   `json:"jumps,omitempty"`
	Equipment   bool                   `json:"equipment,omitempty"`
	Reaction    *catalog.Reaction      `json:"reaction,omitempty"`
	Art         map[string]app.ArtFile `json:"art,omitempty"`
}

// writeExercises writes the definitions once and the texts per language, so
// the app reads only the language on screen.
func writeExercises(out string, art map[string]map[string]app.ArtFile) {
	var defs []exerciseDef
	builtin := catalog.New("")
	texts := map[string]map[string]catalog.Loc{}
	for _, m := range langs.All {
		texts[m.Code] = map[string]catalog.Loc{}
	}
	for _, ex := range content.Library() {
		doc, ok := catalog.Builtin(ex.ID)
		if !ok {
			log.Fatalf("exercise %s has no document", ex.ID)
		}
		defs = append(defs, exerciseDef{
			ID: ex.ID, Slot: string(ex.Slot), Unit: string(ex.Unit), PerSide: ex.PerSide,
			KneeLoad: string(ex.KneeLoad), Difficulty: ex.Difficulty, Group: app.ExerciseGroup(builtin, ex.ID),
			Replacement: ex.Replacement,
			Jumps:       content.IsJump(ex.ID), Equipment: content.NeedsEquipment(ex.ID),
			Reaction: doc.Reaction, Art: art[ex.ID],
		})
		for _, m := range langs.All {
			loc, ok := doc.Content[m.Code]
			if !ok || loc.Name == "" {
				loc = doc.Content["en"] // the same fallback the site uses
			}
			texts[m.Code][ex.ID] = loc
		}
	}
	writeJSON(filepath.Join(out, "exercises.json"), defs)
	for lang, text := range texts {
		writeJSON(filepath.Join(out, "exercises", lang+".json"), text)
	}
}

// ---- Expected results for the app's own tests ----

type workoutCase struct {
	Program string          `json:"program"`
	Day     int             `json:"day"`
	Level   int             `json:"level"`
	Rounds  int             `json:"rounds"`
	Warmup  int             `json:"warmupRest"`
	Main    int             `json:"mainRest"`
	Cool    int             `json:"cooldownRest"`
	Workout content.Workout `json:"workout"`
}

// workoutCases records what the server builds for every program on a spread
// of days and settings. The app must build exactly the same sessions.
func workoutCases() any {
	settings := []struct{ level, rounds, w, m, c int }{
		{0, 2, 10, 20, 10}, // a new account
		{3, 1, 0, 5, 0},
		{-3, 3, 40, 40, 40},
		{1, 10, 15, 25, 5},
		{-1, 0, -5, 0, 99}, // out of range: clamped like the settings
	}
	var cases []workoutCase
	for _, p := range content.Catalog() {
		r := p.Build()
		for _, day := range []int{0, 1, 4, 13, 29, 30, 31} {
			for _, s := range settings {
				cases = append(cases, workoutCase{Program: p.Key, Day: day, Level: s.level, Rounds: s.rounds,
					Warmup: s.w, Main: s.m, Cool: s.c,
					Workout: r.WorkoutRounds(day, s.level, s.rounds, content.Rests{Warmup: s.w, Main: s.m, Cooldown: s.c})})
			}
		}
	}
	// The light days of each program as a new account sees them on the home screen.
	type lightCase struct {
		Program string `json:"program"`
		Minutes []int  `json:"minutes"`
		Light   []int  `json:"light"`
	}
	var light []lightCase
	for _, p := range content.Catalog() {
		r := p.Build()
		minutes := make([]int, content.TotalDays)
		for d := 1; d <= content.TotalDays; d++ {
			sec := r.Workout(d, 0, content.Rests{Warmup: 10, Main: 20, Cooldown: 10}).EstSec
			minutes[d-1] = max((sec+59)/60, 1)
		}
		c := lightCase{Program: p.Key, Minutes: minutes, Light: []int{}}
		marked := content.LightDays(minutes)
		for d := 1; d <= content.TotalDays; d++ {
			if marked[d] {
				c.Light = append(c.Light, d)
			}
		}
		light = append(light, c)
	}
	return map[string]any{"workouts": cases, "lightDays": light}
}

// pluralCases records counted phrases in every language.
func pluralCases() any {
	type pluralCase struct {
		Lang string `json:"lang"`
		Key  string `json:"key"`
		N    int    `json:"n"`
		Text string `json:"text"`
	}
	var cases []pluralCase
	for _, m := range langs.All {
		for _, n := range []int{0, 1, 2, 3, 4, 5, 10, 11, 12, 14, 20, 21, 22, 25, 100, 101, 102, 111} {
			cases = append(cases, pluralCase{Lang: m.Code, Key: "fmt.exercises", N: n, Text: i18n.Tn(i18n.Lang(m.Code), "fmt.exercises", n)})
		}
	}
	return cases
}

// editStep is one change to a program and what the server makes of it: the
// changed program, or why it refused.
type editStep struct {
	Op     string       `json:"op"` // replace, remove or add
	ID     string       `json:"id"`
	To     string       `json:"to,omitempty"`
	Part   string       `json:"part,omitempty"`
	Value  int          `json:"value,omitempty"` // of an added exercise; 0 is the usual dose
	Days   content.Days `json:"days"`
	Error  string       `json:"error,omitempty"` // empty, missing or days
	Result string       `json:"result,omitempty"`
}

type editCase struct {
	Program string     `json:"program"`
	Steps   []editStep `json:"steps"`
}

// editCases records chains of changes to ready programs; every step works on
// what the step before it left. The app must change programs the same way.
func editCases() any {
	var cases []editCase
	for _, key := range []string{content.DemoKey, "plank30"} {
		var r content.Resolved
		for _, p := range content.Catalog() {
			if p.Key == key {
				r = p.Build()
			}
		}
		if len(r.Days) == 0 {
			log.Fatalf("no program %s for the edit cases", key)
		}
		warm, main, cool := r.Warmup[0].ID, r.Days[0].Items[0].ID, r.Cooldown[0].ID
		other := otherExercise
		steps := []editStep{
			{Op: "replace", ID: main, To: other(main), Days: content.OneDay(1)},
			{Op: "replace", ID: main, To: other(main), Days: content.OneDay(1)}, // no longer there
			{Op: "replace", ID: warm, To: other(warm), Days: content.Days{List: []int{2, 5, 5}}},
			{Op: "replace", ID: warm, To: other(warm), Days: content.AllDays()},
			{Op: "replace", ID: cool, To: other(cool), Days: content.AllDays()},
			{Op: "replace", ID: main, To: other(main), Days: content.Days{List: []int{0}}},
			{Op: "replace", ID: main, To: other(main), Days: content.Days{}},
			{Op: "remove", ID: r.Warmup[1].ID, Part: "warmup", Days: content.OneDay(3)},
			{Op: "remove", ID: r.Warmup[1].ID, Part: "warmup", Days: content.AllDays()},
			{Op: "remove", ID: r.Cooldown[1].ID, Part: "cooldown", Days: content.Days{List: []int{30, 29}}},
			{Op: "remove", ID: r.Days[1].Items[0].ID, Part: "main", Days: content.OneDay(2)},
			{Op: "remove", ID: r.Days[1].Items[0].ID, Part: "main", Days: content.AllDays()},
			{Op: "remove", ID: r.Days[1].Items[0].ID, Part: "warmup", Days: content.AllDays()},
		}
		// Empty one part of a day: the last removal must be refused.
		for _, it := range r.Days[6].Items {
			steps = append(steps, editStep{Op: "remove", ID: it.ID, Part: "main", Days: content.OneDay(7)})
		}
		for _, it := range r.Cooldown {
			steps = append(steps, editStep{Op: "remove", ID: it.ID, Part: "cooldown", Days: content.AllDays()})
		}
		// From the library: an exercise goes last in a part of the chosen days.
		steps = append(steps,
			editStep{Op: "add", ID: other(main), Part: "main", Days: content.OneDay(2), Value: 12},
			editStep{Op: "add", ID: other(warm), Part: "warmup", Days: content.Days{List: []int{4, 9, 4}}},
			editStep{Op: "add", ID: main, Part: "warmup", Days: content.AllDays(), Value: 35},
			editStep{Op: "add", ID: other(cool), Part: "cooldown", Days: content.AllDays()},
			editStep{Op: "add", ID: warm, Part: "main", Days: content.AllDays(), Value: 7},
			editStep{Op: "add", ID: cool, Part: "cooldown", Days: content.Days{}},
			editStep{Op: "add", ID: cool, Part: "cooldown", Days: content.Days{List: []int{31}}},
		)
		for i := range steps {
			s := &steps[i]
			var out content.Resolved
			var err error
			switch s.Op {
			case "replace":
				def, _ := content.Get(s.To)
				out, _, err = content.ReplaceExercise(r, s.ID, def, s.Days)
			case "add":
				def, _ := content.Get(s.ID)
				out, err = content.AddExercise(r, def, content.Slot(s.Part), s.Days, s.Value)
			default:
				out, _, err = content.RemoveExercise(r, s.ID, content.Slot(s.Part), s.Days)
			}
			switch {
			case err == nil:
				r = out
				s.Result = r.Marshal()
			case errors.Is(err, content.ErrEmptyPhase):
				s.Error = "empty"
			case errors.Is(err, content.ErrNotInProgram):
				s.Error = "missing"
			case errors.Is(err, content.ErrNoDays):
				s.Error = "days"
			default:
				log.Fatalf("edit case %s %s: %v", s.Op, s.ID, err)
			}
		}
		cases = append(cases, editCase{Program: key, Steps: steps})
	}
	return cases
}

// otherExercise is another exercise of the same part of the workout: one
// measured differently where there is one, so that the dose is converted.
func otherExercise(id string) string {
	def, _ := content.Get(id)
	same := ""
	for _, ex := range content.Library() {
		if ex.ID == id || ex.Slot != def.Slot {
			continue
		}
		if ex.Unit != def.Unit {
			return ex.ID
		}
		if same == "" {
			same = ex.ID
		}
	}
	return same
}

func readyProgram(key string) content.Resolved {
	for _, p := range content.Catalog() {
		if p.Key == key {
			return p.Build()
		}
	}
	log.Fatalf("no program %s for the test cases", key)
	return content.Resolved{}
}

// editorStep is one action in the day editor: on which day and list, which
// row, and the program it leaves.
type editorStep struct {
	Day    int    `json:"day"`
	Target string `json:"target"`
	Op     string `json:"op"` // replace, value, up, down, remove, add
	Index  int    `json:"index"`
	ID     string `json:"id,omitempty"`
	Value  int    `json:"value,omitempty"`
	Result string `json:"result"`
}

type editorCase struct {
	Program string       `json:"program"`
	Steps   []editorStep `json:"steps"`
}

// applyEditorStep does what the editor's handlers do with a list
// (segments/pages: editReplace, editSetValue, editorOrder, editorAdd).
func applyEditorStep(p *content.Resolved, s editorStep) {
	slot := pages.SlotForTarget(s.Target)
	def, known := content.Get(s.ID)
	if (s.Op == "replace" || s.Op == "add") && !known {
		return
	}
	pages.EditProgramList(p, s.Day, s.Target, func(items []content.RItem) []content.RItem {
		i := s.Index
		inside := i >= 0 && i < len(items)
		switch s.Op {
		case "replace":
			if inside {
				old := items[i]
				items[i] = content.RItem{ID: s.ID, Unit: def.Unit, PerSide: def.PerSide, Slot: slot,
					Value: content.ConvertValue(old.WorkoutItem(slot, 1, 0, true).Unit, def.Unit, old.Value), Round: old.Round}
			}
		case "value":
			if inside {
				items[i].Value = min(max(s.Value, 1), 600)
			}
		case "up", "down":
			j := i + 1
			if s.Op == "up" {
				j = i - 1
			}
			if inside && j >= 0 && j < len(items) {
				items[i], items[j] = items[j], items[i]
			}
		case "remove":
			if inside && len(items) >= 2 {
				return append(items[:i], items[i+1:]...)
			}
		case "add":
			return append(items, content.RItem{ID: s.ID, Unit: def.Unit, Value: content.DefaultValue(def.Unit),
				PerSide: def.PerSide, Slot: slot, Round: 1})
		}
		return items
	})
}

// editorCases records chains of actions in the day editor; every step works
// on the program the step before it left, as the editor's draft does.
func editorCases() any {
	var cases []editorCase
	for _, key := range []string{content.DemoKey, "plank30"} {
		r := readyProgram(key)
		warm, cool := r.Warmup[0].ID, r.Cooldown[0].ID
		main := r.Days[4].Items[0].ID
		steps := []editorStep{
			// Nothing moves, so the day gets no warm-up of its own.
			{Day: 3, Target: "day-warmup", Op: "up", Index: 0},
			{Day: 3, Target: "day-warmup", Op: "replace", Index: 0, ID: otherExercise(warm)},
			{Day: 3, Target: "day-warmup", Op: "down", Index: 0},
			{Day: 3, Target: "day-warmup", Op: "value", Index: 1, Value: 45},
			{Day: 3, Target: "day-warmup", Op: "value", Index: 0, Value: 0},
			{Day: 3, Target: "day-warmup", Op: "value", Index: 0, Value: 9999},
			{Day: 3, Target: "day-warmup", Op: "add", ID: cool},
			{Day: 3, Target: "day-warmup", Op: "remove", Index: 2},
			{Day: 3, Target: "day-warmup", Op: "replace", Index: 99, ID: warm},
			{Day: 3, Target: "day-warmup", Op: "replace", Index: 0, ID: "no-such-exercise"},
			{Day: 3, Target: "day-warmup", Op: "add", ID: "no-such-exercise"},
			{Day: 1, Target: "warmup", Op: "add", ID: main},
			{Day: 1, Target: "warmup", Op: "up", Index: len(r.Warmup)},
			{Day: 1, Target: "warmup", Op: "remove", Index: 0},
			{Day: 1, Target: "warmup", Op: "replace", Index: 0, ID: otherExercise(r.Warmup[1].ID)},
			{Day: 5, Target: "day", Op: "replace", Index: 0, ID: otherExercise(main)},
			{Day: 5, Target: "day", Op: "add", ID: warm},
			{Day: 5, Target: "day", Op: "down", Index: 0},
			{Day: 5, Target: "day", Op: "down", Index: len(r.Days[4].Items)},
			{Day: 5, Target: "day", Op: "value", Index: 1, Value: 7},
			{Day: 30, Target: "day-cooldown", Op: "remove", Index: 0},
			{Day: 30, Target: "day-cooldown", Op: "add", ID: cool},
			{Day: 1, Target: "cooldown", Op: "value", Index: 0, Value: 40},
			{Day: 1, Target: "cooldown", Op: "replace", Index: 1, ID: otherExercise(r.Cooldown[1].ID)},
			// Putting a day's part back as the shared one leaves its own copy.
			{Day: 12, Target: "day-cooldown", Op: "down", Index: 0},
			{Day: 12, Target: "day-cooldown", Op: "up", Index: 1},
		}
		// Empty a part of a day, then a shared part: the last exercise stays.
		for range r.Days[6].Items {
			steps = append(steps, editorStep{Day: 7, Target: "day", Op: "remove", Index: 0})
		}
		for range r.Cooldown {
			steps = append(steps, editorStep{Day: 1, Target: "cooldown", Op: "remove", Index: 0})
		}
		draft := r.Marshal()
		for i := range steps {
			p, err := content.ParseResolved(draft)
			must(err)
			applyEditorStep(&p, steps[i])
			draft = p.Marshal()
			steps[i].Result = draft
		}
		cases = append(cases, editorCase{Program: key, Steps: steps})
	}
	return cases
}

// importCase is a text given to "Import" and what becomes of it: the program
// that is kept, its name and the ready program it is an untouched copy of.
type importCase struct {
	Raw    string `json:"raw"`
	Error  bool   `json:"error,omitempty"`
	Source string `json:"source,omitempty"`
	Name   string `json:"name,omitempty"`
	Result string `json:"result,omitempty"`
}

// importCases records what app.ImportProgram accepts, repairs and refuses.
func importCases() any {
	plank := readyProgram("plank30")
	edit := func(change func(m map[string]any)) string {
		var m map[string]any
		must(json.Unmarshal([]byte(plank.Marshal()), &m))
		change(m)
		raw, err := json.Marshal(m)
		must(err)
		return string(raw)
	}
	days := func(m map[string]any) []any { return m["days"].([]any) }
	day := func(m map[string]any, i int) map[string]any { return days(m)[i].(map[string]any) }
	item := func(id, unit string, value int, more string) string {
		return fmt.Sprintf(`{"id":%q,"unit":%q,"value":%d%s}`, id, unit, value, more)
	}
	raws := []string{
		plank.Marshal(),
		"  \n" + plank.Marshal() + "\n\t",
		edit(func(m map[string]any) { m["name"] = "  My   own \t plan  " }),
		edit(func(m map[string]any) { m["name"] = strings.Repeat("Длинное название ", 6) }),
		edit(func(m map[string]any) { m["name"] = "   " }),
		edit(func(m map[string]any) { day(m, 0)["items"].([]any)[0].(map[string]any)["value"] = 99 }),
		edit(func(m map[string]any) { m["totalDays"], m["warmupRounds"], m["version"] = 5, 3, 7 }),
		edit(func(m map[string]any) { m["days"] = append(days(m), days(m)[0], days(m)[1]) }),
		edit(func(m map[string]any) { m["days"] = days(m)[:2] }),
		edit(func(m map[string]any) { m["days"] = nil }),
		edit(func(m map[string]any) { m["warmup"] = []any{}; m["cooldown"] = nil }),
		edit(func(m map[string]any) {
			day(m, 2)["warmup"] = []any{}
			day(m, 3)["warmup"] = m["warmup"]
			day(m, 4)["cooldown"] = m["warmup"]
			day(m, 5)["items"] = []any{}
		}),
		edit(func(m map[string]any) {
			m["fixedDifficulty"], m["selfManagedSides"], m["extra"] = true, true, "ignored"
		}),
		edit(func(m map[string]any) {
			first := day(m, 0)["items"].([]any)[0].(map[string]any)
			first["repSeconds"], first["rest"], first["slot"], first["round"] = 4, 30, "cooldown", 0
		}),
		edit(func(m map[string]any) {
			m["Name"] = m["name"]
			delete(m, "name")
			m["DAYS"] = m["days"]
			delete(m, "days")
		}),
		`{}`,
		`null`,
		`{"name":"Only a name"}`,
		// An old file: every day lists its whole session, part by part.
		`{"version":1,"name":"Old","days":[` +
			`{"items":[` + item("W01", "seconds", 15, `,"slot":"warmup"`) + "," + item("C01", "seconds", 20, `,"slot":"main","round":1`) + "," +
			item("C01", "seconds", 20, `,"slot":"main","round":2,"rest":15`) + "," + item("CD01", "seconds", 25, `,"slot":"cooldown"`) + `]},` +
			`{"items":[` + item("W03", "reps", 6, `,"slot":"warmup","perSide":true`) + "," + item("C09", "reps", 6, "") + `]},` +
			`{"items":[` + item("C01", "seconds", 30, `,"round":2`) + "," + item("C09", "reps", 8, `,"round":2`) + `]}]}`,
		// The same exercise twice with no round given is twice in the part.
		`{"version":2,"warmup":[` + item("W01", "seconds", 15, "") + "," + item("W01", "seconds", 15, "") + `],` +
			`"cooldown":[` + item("CD01", "seconds", 25, `,"round":3`) + "," + item("CD07", "seconds", 25, `,"round":3`) + `],` +
			`"days":[{"items":[` + item("W01", "seconds", 15, `,"slot":"warmup"`) + "," + item("X-unknown", "minutes", 3, "") + `]}]}`,
		// Rounds that differ cannot become one sequence.
		`{"days":[{"items":[` + item("C01", "seconds", 20, `,"round":1`) + "," + item("C01", "seconds", 30, `,"round":2`) + `]}]}`,
		`{"version":2,"warmup":[` + item("W01", "seconds", 15, `,"round":1`) + "," + item("W02", "seconds", 15, `,"round":2`) + `],"cooldown":[` + item("CD01", "seconds", 25, "") + `]}`,
		`{"version":2,"warmup":[` + item("W01", "seconds", 15, "") + `],"cooldown":[` + item("CD01", "seconds", 25, "") + `],"days":[{"cooldown":[` +
			item("CD01", "seconds", 25, `,"round":1`) + "," + item("CD01", "seconds", 25, `,"round":2,"perSide":true`) + `]}]}`,
		``,
		`not a program`,
		`[]`,
		`"text"`,
		`42`,
		`{} {}`,
		`{"days":"x"}`,
		`{"name":5}`,
		`{"days":[{"items":[{"id":"C01","unit":"seconds","value":"20"}]}]}`,
		`{"days":[{"items":[{"id":"C01","unit":"seconds","value":20.5}]}]}`,
		`{"days":[{"items":[{"id":"C01","unit":"seconds","value":2e1}]}]}`,
		`{"warmup":[{"id":"W01","unit":"seconds","value":15,"perSide":1}]}`,
		`{"days":[[]]}`,
	}
	cases := make([]importCase, len(raws))
	for i, raw := range raws {
		c := importCase{Raw: raw}
		r, err := content.ParseResolved(strings.TrimSpace(raw))
		if strings.TrimSpace(raw) == "" || err != nil || len(r.Days) == 0 {
			c.Error = true
		} else {
			if strings.TrimSpace(r.Name) == "" {
				r.Name = "My program"
			}
			r.Name = app.CleanProgramName(r.Name)
			c.Name, c.Source, c.Result = r.Name, content.MatchReady(r), r.Marshal()
		}
		cases[i] = c
	}
	return cases
}

// similarCases records, for every exercise, what the replace screen offers
// instead of it: easier, alike and harder, in the order shown.
func similarCases() any {
	defer emptyDB()()
	ids := exerciseIDs
	cases := map[string]map[string][]string{}
	for _, ex := range content.Library() {
		sim, err := app.SimilarExercises(0, "en", ex.ID)
		must(err)
		cases[ex.ID] = map[string][]string{"easier": ids(sim.Easier), "same": ids(sim.Same), "harder": ids(sim.Harder)}
	}
	return cases
}

func writeJSON(name string, v any) {
	raw, err := json.Marshal(v)
	must(err)
	must(os.WriteFile(name, raw, 0o644))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

// emptyDB gives the server's library code a database with nothing of a
// user's own in it; the returned function takes it away again.
func emptyDB() func() {
	dir, err := os.MkdirTemp("", "appcontent")
	must(err)
	database, err := db.Open(filepath.Join(dir, "library.db"))
	must(err)
	app.DB = database
	return func() {
		database.Close()
		os.RemoveAll(dir)
	}
}

func exerciseIDs(list []app.ExerciseInfo) []string {
	out := make([]string, len(list))
	for i, e := range list {
		out[i] = e.ID
	}
	return out
}

// libraryCase is one way to look through the library and what the server
// lists for it, in order.
type libraryCase struct {
	Lang    string   `json:"lang"`
	Group   string   `json:"group"`
	Query   string   `json:"query"`
	NoJumps bool     `json:"noJumps"`
	IDs     []string `json:"ids"`
}

// libraryCases records what the library screen lists for a section, a search
// and the "no jumps" filter. The app must list the same.
func libraryCases() any {
	defer emptyDB()()
	var cases []libraryCase
	queries := map[string][]string{
		"en": {"", "plank", "  PLANK ", "w0", "zzz"},
		"ru": {"", "план", " ПЛАН", "Ёж", "c1"},
		"de": {"", "über", "Ü"},
		"tr": {"", "ı", "I", "İ"},
	}
	for _, lang := range []string{"en", "ru", "de", "tr"} {
		for _, q := range queries[lang] {
			for _, group := range []string{"", "core", "cardio", "kids", "custom"} {
				for _, noJumps := range []bool{false, true} {
					cases = append(cases, libraryCase{Lang: lang, Group: group, Query: q, NoJumps: noJumps,
						IDs: exerciseIDs(app.Library(0, lang, group, q, noJumps))})
				}
			}
		}
	}
	return cases
}

// fitnessCase is one person and one test, and how the server scores them.
type fitnessCase struct {
	Profile fitnessProfile  `json:"profile"`
	Results [4]int          `json:"results"`
	Index   *int            `json:"index"` // the four exercises; null without an index
	Level   string          `json:"level"`
	Weight  *fitnessWeight  `json:"weight"` // null when the weight cannot be judged
	Scales  []*fitnessScale `json:"scales"` // each exercise; null when skipped or without an age
	Total   *int            `json:"total"`  // the index with the weight counted in
	Plan    fitness.Plan    `json:"plan"`
}

type fitnessProfile struct {
	Child    bool     `json:"child"`
	Sex      string   `json:"sex"`
	Age      int      `json:"age"`
	Months   int      `json:"months"`
	Height   int      `json:"height"`
	Weight   int      `json:"weight"`
	Concerns []string `json:"concerns"`
}

type fitnessWeight struct {
	Zone   int     `json:"zone"`
	Bounds [4]int  `json:"bounds"`
	Within float64 `json:"within"`
	Points int     `json:"points"`
}

type fitnessScale struct {
	Zone   int     `json:"zone"`
	Bounds [3]int  `json:"bounds"`
	Within float64 `json:"within"`
}

type ageCase struct {
	Year   int    `json:"year"`
	Month  int    `json:"month"`
	Now    string `json:"now"` // YYYY-MM-DD
	Years  int    `json:"years"`
	Months int    `json:"months"`
	Valid  bool   `json:"valid"`
}

// fitnessCases records how the server scores a spread of people and tests:
// the index, the weight zone and its points, and the recommended program;
// and how a year and month of birth turn into an age. The app must agree.
func fitnessCases() any {
	type body struct{ height, weight int }
	bodies := []body{{0, 0}, {175, 0}, {175, 100}, {175, 84}, {175, 72}, {175, 52}, {175, 44}, {175, 140},
		{130, 33}, {130, 27}, {104, 19}, {150, 90}, {190, 45}, {120, 16}, {160, 60}}
	results := [][4]int{{21, 15, 63, 4}, {9, 11, 35, 1}, {60, 40, 400, 25}, {0, 0, 0, 0}, {12, -1, 70, 3}, {16, 16, 65, 2}}
	concerns := [][]string{{}, {fitness.Back}, {fitness.Knees}, {fitness.Pressure}, {fitness.Feet}, {fitness.Knees, fitness.Pressure}}
	var cases []fitnessCase
	n := 0
	for _, sex := range []string{"m", "f", "b", "g"} {
		child := sex == "b" || sex == "g"
		ages := [][2]int{{0, 0}, {25, 0}, {25, 305}, {35, 425}, {45, 545}, {55, 665}, {65, 785}, {19, 228}, {19, 229}, {12, 0}}
		if child {
			ages = [][2]int{{0, 0}, {3, 36}, {4, 54}, {5, 60}, {5, 61}, {8, 100}, {10, 130}, {14, 170}, {18, 216}, {19, 228}, {9, 0}}
		}
		for _, age := range ages {
			for _, b := range bodies {
				for _, r := range results {
					c := concerns[n%len(concerns)]
					n++
					p := fitness.Profile{Child: child, Sex: sex, Age: age[0], Months: age[1], Height: b.height, Weight: b.weight, Concerns: c}
					res := fitness.Results{PushUps: r[0], Squats: r[1], PlankSec: r[2], PullUps: r[3]}
					fc := fitnessCase{Profile: fitnessProfile{child, sex, age[0], age[1], b.height, b.weight, c}, Results: r}
					index, ok := fitness.Index(p, res)
					total := 0
					if ok {
						total = fitness.WithWeight(index, p.WeightPoints())
						fc.Index, fc.Total, fc.Level = &index, &total, fitness.Level(total)
					}
					if w, ok := p.WeightScale(); ok {
						fc.Weight = &fitnessWeight{w.Zone, w.Bounds, w.Within, w.Points}
					}
					scales, measured := p.Scales(res)
					fc.Scales = make([]*fitnessScale, 4)
					for i, sc := range scales {
						if measured[i] {
							fc.Scales[i] = &fitnessScale{sc.Zone, sc.Bounds, sc.Within}
						}
					}
					fc.Plan = fitness.Recommend(p, total, ok)
					cases = append(cases, fc)
				}
			}
		}
	}
	var ages []ageCase
	for _, now := range []string{"2026-01-15", "2026-06-01", "2026-12-07"} {
		day, err := time.Parse("2006-01-02", now)
		must(err)
		for _, year := range []int{0, 1900, 1915, 1916, 1984, 2000, 2018, 2023, 2024, 2026, 2027} {
			for _, month := range []int{0, 1, 6, 7, 12, 13, -1} {
				years, months := fitness.Age(year, month, day)
				ages = append(ages, ageCase{year, month, now, years, months, fitness.ValidBirth(year, month, day)})
			}
		}
	}
	return map[string]any{"cases": cases, "ages": ages}
}
