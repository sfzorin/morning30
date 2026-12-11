package pages

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"morning30/internal/app"
	"morning30/internal/auth"
	"morning30/internal/content"
	"morning30/internal/db"
)

func TestEditorPreservesExercisesWithoutPrivateRestsOrEmptyPhases(t *testing.T) {
	p, err := content.ParseResolved(`{"fixedDifficulty":true,"selfManagedSides":true,"warmup":[{"id":"w","value":45}],"cooldown":[{"id":"c","value":20}],"days":[{"rounds":1,"warmup":[],"cooldown":[],"items":[{"id":"a","value":6,"rest":0,"sideRest":10,"repSeconds":4}]}]}`)
	if err != nil {
		t.Fatal(err)
	}
	editProgramList(&p, 1, "day", func(items []content.RItem) []content.RItem { items[0].Value = 7; return items })
	editProgramList(&p, 1, "day-warmup", func(items []content.RItem) []content.RItem {
		return append(items, content.RItem{ID: "local", Value: 20})
	})
	editProgramList(&p, 1, "day-cooldown", func(items []content.RItem) []content.RItem { return nil })
	encoded := p.Marshal()
	if strings.Contains(encoded, `"rest"`) || strings.Contains(encoded, `"sideRest"`) {
		t.Fatal("editor exported private exercise pauses")
	}
	q, err := content.ParseResolved(encoded)
	if err != nil {
		t.Fatal(err)
	}
	it := q.Days[0].Items[0]
	if !q.FixedDifficulty || !q.SelfManagedSides || it.Value != 7 || it.RepSeconds != 4 {
		t.Fatalf("editor lost exercise data: %+v", it)
	}
	if len(q.Warmup) != 1 || q.Warmup[0].ID != "w" || len(q.WarmupFor(0)) != 2 || q.WarmupFor(0)[1].ID != "local" {
		t.Fatal("day phase edits changed shared phases")
	}
	if len(q.CooldownFor(0)) != 1 || q.CooldownFor(0)[0].ID != "c" {
		t.Fatal("editor removed the mandatory cooldown")
	}
	if q.WarmupRounds != 1 || q.Days[0].Rounds != 2 {
		t.Fatal("editor must retain one warmup and two main circuits")
	}
}

func TestEditorCannotDeleteTheLastExerciseOfAnyPhase(t *testing.T) {
	for _, target := range []string{"warmup", "day-warmup", "day", "cooldown", "day-cooldown"} {
		t.Run(target, func(t *testing.T) {
			p, err := content.ParseResolved(`{"warmup":[{"id":"w","value":45}],"cooldown":[{"id":"c","value":20}],"days":[{"items":[{"id":"a","value":6}]}]}`)
			if err != nil {
				t.Fatal(err)
			}
			editProgramList(&p, 1, target, func(items []content.RItem) []content.RItem {
				return append(append([]content.RItem{}, items...), items[0])
			})
			removeFirst := func(items []content.RItem) []content.RItem { return items[1:] }
			editProgramList(&p, 1, target, removeFirst)
			before := p.Marshal()
			editProgramList(&p, 1, target, removeFirst)
			if p.Marshal() != before {
				t.Fatal("deleting the last exercise must leave the phase intact")
			}
		})
	}
}

func TestEditorCopiesInheritedPhaseBeforeChangingSelectedDay(t *testing.T) {
	for _, target := range []string{"day-warmup", "day-cooldown"} {
		p := content.ResolveDemo()
		phase := p.WarmupFor
		if target == "day-cooldown" {
			phase = p.CooldownFor
		}
		old := phase(0)[0].Value
		editProgramList(&p, 2, target, func(items []content.RItem) []content.RItem { items[0].Value++; return items })
		editProgramList(&p, 1, strings.TrimPrefix(target, "day-"), func(items []content.RItem) []content.RItem { items[0].Value += 4; return items })
		q, err := content.ParseResolved(p.Marshal())
		if err != nil {
			t.Fatal(err)
		}
		phase = q.WarmupFor
		if target == "day-cooldown" {
			phase = q.CooldownFor
		}
		if phase(1)[0].Value != old+1 || phase(0)[0].Value != old+4 || phase(2)[0].Value != old+4 {
			t.Fatalf("%s edits leaked across scopes", target)
		}
	}
}

func settingsTestUser(t *testing.T) (*db.DB, auth.Session) {
	t.Helper()
	database, err := db.Open(filepath.Join(t.TempDir(), "settings.db"))
	if err != nil {
		t.Fatal(err)
	}
	previous := app.DB
	app.DB = database
	t.Cleanup(func() { app.DB = previous; database.Close() })
	u, err := database.CreateUser("settings@example.com", "hash", "ru", "Test")
	if err != nil {
		t.Fatal(err)
	}
	sess := auth.Session{Authorized: true, UserID: u.ID, Name: u.Name, Lang: u.Lang, Rest: u.Rest, VoiceMode: u.VoiceMode, Voice: u.Voice}
	return database, sess
}

func TestSettingsAutosaveRestVoiceAndName(t *testing.T) {
	database, sess := settingsTestUser(t)
	for _, rests := range []content.Rests{{Warmup: 0, Main: 5, Cooldown: 10}, {Warmup: 30, Main: 35, Cooldown: 0}, {Warmup: -5, Main: 95, Cooldown: 80}} {
		if status := saveRestForUser(&sess, "warmup", rests.Warmup); status != "" {
			t.Fatalf("warmup status: %s", status)
		}
		if status := saveRestForUser(&sess, "main", rests.Main); status != "" {
			t.Fatalf("main status: %s", status)
		}
		if status := saveRestForUser(&sess, "cooldown", rests.Cooldown); status != "" {
			t.Fatalf("cooldown status: %s", status)
		}
		want := rests.Normalize()
		warmup, main, cooldown := database.Rests(sess.UserID)
		if (content.Rests{Warmup: warmup, Main: main, Cooldown: cooldown}) != want {
			t.Fatalf("saved rests = %d/%d/%d, want %+v", warmup, main, cooldown, want)
		}
		if sess.Rest != want.Main {
			t.Fatalf("session rest = %d, want %d", sess.Rest, want.Main)
		}
		workout := app.UserWorkout(sess.UserID, 1)
		for i, item := range workout.Items {
			pause := 0
			if i+1 < len(workout.Items) {
				switch workout.Items[i+1].Slot {
				case content.Warmup:
					pause = want.Warmup
				case content.Main:
					pause = want.Main
				case content.Cooldown:
					pause = want.Cooldown
				}
			}
			if item.Rest != pause {
				t.Fatalf("exercise %d rest=%d want %d", i, item.Rest, pause)
			}
		}
	}
	st1 := saveSettingForUser(&sess, "voice", "min")
	st2 := saveSettingForUser(&sess, "name", "  Updated  ")
	if sess.Name != "Updated" || sess.VoiceMode != "min" || !sess.Voice || st1 != "" || st2 != "" {
		t.Fatalf("session %+v statuses %q/%q", sess, st1, st2)
	}
}

func TestSettingsSaveFailureDoesNotChangeSession(t *testing.T) {
	database, sess := settingsTestUser(t)
	before := sess
	if err := database.Close(); err != nil {
		t.Fatal(err)
	}
	st1 := saveSettingForUser(&sess, "name", "Changed")
	st2 := saveRestForUser(&sess, "main", 35)
	if st1 != "settings.save_failed" || st2 != "settings.save_failed" {
		t.Fatalf("failed save showed %q / %q", st1, st2)
	}
	if sess != before {
		t.Fatal("failed save changed the session")
	}
}

func TestInvalidProgramImportShowsErrorAndPreservesSavedProgramAndProgress(t *testing.T) {
	database, sess := settingsTestUser(t)
	if err := app.SetUserProgram(sess.UserID, content.ResolveDemo().Marshal()); err != nil {
		t.Fatal(err)
	}
	if err := database.AdvancePosition(sess.UserID); err != nil {
		t.Fatal(err)
	}
	if err := database.RecordActivity(sess.UserID, "2026-10-28"); err != nil {
		t.Fatal(err)
	}
	before, err := database.GetProgramJSON(sess.UserID)
	if err != nil {
		t.Fatal(err)
	}
	for _, invalid := range []struct {
		raw      string
		parseErr error
	}{
		{raw: "{"},
		{raw: "   "},
		{parseErr: errors.New("form too large")},
		{raw: `{"days":[{"items":[{"id":"P01","unit":"reps","value":6,"round":1},{"id":"P01","unit":"reps","value":8,"round":2}]}]}`},
	} {
		errKey, ok := importProgramRaw(sess.UserID, invalid.raw, invalid.parseErr)
		if errKey != "settings.import_failed" || ok {
			t.Fatalf("invalid import did not retain the form with an error: %q, ok=%v", errKey, ok)
		}
		after, err := database.GetProgramJSON(sess.UserID)
		if err != nil || after != before {
			t.Fatalf("invalid import overwrote the saved program: %v", err)
		}
		if active, err := database.ActiveProgram(sess.UserID); err != nil || active != "custom" {
			t.Fatalf("invalid import changed active program: %q %v", active, err)
		}
		if position, err := database.Position(sess.UserID); err != nil || position != 1 {
			t.Fatalf("invalid import changed position: %d %v", position, err)
		}
		if streak, err := database.Streak(sess.UserID, "2026-10-28"); err != nil || streak != 1 {
			t.Fatalf("invalid import changed streak: %d %v", streak, err)
		}
	}
}
