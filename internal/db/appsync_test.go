package db

import (
	"context"
	"testing"
	"time"
)

func receipt(id string, day, position int, on string) WorkoutCompletion {
	return WorkoutCompletion{EventID: id, Day: day, Position: position, CompletedAt: on + "T07:00:00Z", CompletedOn: on}
}

func stateOf(t *testing.T, d *DB, userID int64) AppState {
	t.Helper()
	s, err := d.AppState(context.Background(), userID)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func clockOf(t *testing.T, d *DB, userID int64, unit string) int64 {
	t.Helper()
	var at int64
	_ = d.sql.QueryRow(`SELECT changed_at FROM sync_clocks WHERE user_id = ? AND unit = ?`, userID, unit).Scan(&at)
	return at
}

func TestAppStateOfNewAccountIsEmpty(t *testing.T) {
	d := openTest(t)
	u, _ := d.CreateUser("new@example.com", "hash", "ru", "Аня")
	s := stateOf(t, d, u.ID)
	if !s.Empty || s.Account.Email != "new@example.com" || s.Account.Guest || s.Name != "Аня" || s.Lang != "ru" ||
		s.Profile.Saved || s.Profile.Figure != "m" || len(s.Programs.Rows) != 0 || s.Programs.Rounds != 2 {
		t.Fatalf("state = %+v", s)
	}
	_ = d.RecordActivity(u.ID, "2026-12-01")
	if stateOf(t, d, u.ID).Empty {
		t.Fatal("an account with a workout day is not empty")
	}
}

func TestSiteChangesSetTheClocks(t *testing.T) {
	d := openTest(t)
	u, _ := d.CreateUser("clock@example.com", "hash", "en", "")
	before := time.Now().UnixMilli() - 1000
	if err := d.UpdateSettings(u.ID, "Sam", "en", 10, 20, 10, "min"); err != nil {
		t.Fatal(err)
	}
	if clockOf(t, d, u.ID, UnitName) < before || clockOf(t, d, u.ID, UnitVoice) < before {
		t.Fatal("a settings change did not set its clocks")
	}
	if clockOf(t, d, u.ID, UnitLang) != 0 || clockOf(t, d, u.ID, UnitPrograms) != 0 {
		t.Fatal("unchanged values set their clocks")
	}
	if _, err := d.AddSelected(u.ID, "plank30", "Plank", `{"name":"Plank"}`, 0); err != nil {
		t.Fatal(err)
	}
	if clockOf(t, d, u.ID, UnitPrograms) < before {
		t.Fatal("a new selected program did not set the programs' clock")
	}
	if err := d.SaveFitnessProfile(u.ID, FitnessProfile{BirthYear: 1990}); err != nil {
		t.Fatal(err)
	}
	if clockOf(t, d, u.ID, UnitProfile) < before {
		t.Fatal("a profile did not set its clock")
	}
}

func TestTheLaterChangeWins(t *testing.T) {
	d := openTest(t)
	ctx := context.Background()
	u, _ := d.CreateUser("later@example.com", "hash", "en", "Site")
	if err := d.UpdateSettings(u.ID, "Site name", "en", 10, 20, 10, "normal"); err != nil {
		t.Fatal(err)
	}
	site := clockOf(t, d, u.ID, UnitName)
	// Changed on the phone before the site's change: the site's stays.
	if err := d.ApplyAppChanges(ctx, u.ID, AppChanges{Name: &Stamped[string]{"Phone, earlier", site - 1}}, "demo"); err != nil {
		t.Fatal(err)
	}
	if s := stateOf(t, d, u.ID); s.Name != "Site name" {
		t.Fatalf("an earlier phone change won: %q", s.Name)
	}
	// Changed on the phone later: the phone's wins and its moment is kept.
	if err := d.ApplyAppChanges(ctx, u.ID, AppChanges{
		Name:      &Stamped[string]{"Phone", site + 5},
		VoiceMode: &Stamped[string]{"off", site + 5},
		Lang:      &Stamped[string]{"de", site + 5},
	}, "demo"); err != nil {
		t.Fatal(err)
	}
	s := stateOf(t, d, u.ID)
	if s.Name != "Phone" || s.VoiceMode != "off" || s.Lang != "de" || clockOf(t, d, u.ID, UnitName) != site+5 {
		t.Fatalf("state = %+v, clock %d", s, clockOf(t, d, u.ID, UnitName))
	}
	if voiceOn, _ := d.UserByID(u.ID); voiceOn.Voice {
		t.Fatal("voice cues stayed on")
	}
}

func TestPhoneProgramsKeepTheServersCycleDays(t *testing.T) {
	d := openTest(t)
	ctx := context.Background()
	u, _ := d.CreateUser("programs@example.com", "hash", "en", "")
	a, _ := d.AddSelected(u.ID, "plank30", "Plank", `{"name":"Plank"}`, 0)
	b, _ := d.AddSelected(u.ID, "abs30", "Abs", `{"name":"Abs"}`, 0)
	if err := d.SwitchSelected(u.ID, a); err != nil {
		t.Fatal(err)
	}
	// Two workouts on the site move the plank to day 3.
	for i, on := range []string{"2026-12-01", "2026-12-02"} {
		if _, err := d.CompleteWorkout(ctx, WorkoutCompletion{UserID: u.ID, EventID: "site-workout-receipt-0000000000" + on,
			Day: i + 1, Position: i, CompletedAt: on + "T07:00:00Z", CompletedOn: on}); err != nil {
			t.Fatal(err)
		}
	}
	// The phone, last in sync at day 1, renamed the plank, dropped abs,
	// added a program of its own and stayed on the plank.
	warm := 15
	phone := AppPrograms{
		Current: a, Program: `{"name":"My plank"}`, Position: 0, Level: 2, Rounds: 3,
		RestWarmup: 15, RestMain: 25, RestCooldown: 5,
		Rows: []AppProgramRow{
			{ID: a, Source: "plank30", Name: "My plank", Program: `{"name":"My plank"}`, Position: 0, Level: 2, Rounds: 3, RestWarmup: &warm},
			{ID: -1, Source: "", Name: "Mine", Program: `{"name":"Mine"}`, Position: 4, Rounds: 2},
		},
	}
	if err := d.ApplyAppChanges(ctx, u.ID, AppChanges{Programs: &Stamped[AppPrograms]{phone, time.Now().UnixMilli() + 1000}}, "demo"); err != nil {
		t.Fatal(err)
	}
	s := stateOf(t, d, u.ID).Programs
	if s.Current != a || s.Program != `{"name":"My plank"}` || s.Position != 2 || s.Level != 2 || s.Rounds != 3 ||
		s.RestWarmup != 15 || s.RestMain != 25 || s.RestCooldown != 5 {
		t.Fatalf("slot = %+v", s)
	}
	if len(s.Rows) != 2 || s.Rows[0].ID != a || s.Rows[0].Name != "My plank" || s.Rows[1].Name != "Mine" ||
		s.Rows[1].Position != 4 || s.Rows[1].ID == b {
		t.Fatalf("rows = %+v", s.Rows)
	}

	// Switching on the phone to its own program loads that program's day.
	phone = s
	phone.Current = s.Rows[1].ID
	phone.Program = `{"name":"Mine"}`
	if err := d.ApplyAppChanges(ctx, u.ID, AppChanges{Programs: &Stamped[AppPrograms]{phone, time.Now().UnixMilli() + 2000}}, "demo"); err != nil {
		t.Fatal(err)
	}
	s = stateOf(t, d, u.ID).Programs
	if s.Current != phone.Current || s.Position != 4 || s.Rows[0].Position != 2 {
		t.Fatalf("after the switch: %+v", s)
	}
	if d.ProgramEpoch(u.ID) < 2 {
		t.Fatal("a switch from the phone kept the epoch")
	}

	// Back to the plain morning workout.
	phone = s
	phone.Current, phone.Program, phone.Rows = 0, "", s.Rows[:1]
	if err := d.ApplyAppChanges(ctx, u.ID, AppChanges{Programs: &Stamped[AppPrograms]{phone, time.Now().UnixMilli() + 3000}}, "demo"); err != nil {
		t.Fatal(err)
	}
	s = stateOf(t, d, u.ID).Programs
	var active string
	_ = d.sql.QueryRow(`SELECT active_program FROM users WHERE id = ?`, u.ID).Scan(&active)
	if s.Current != 0 || s.Program != "" || active != "demo" || len(s.Rows) != 1 {
		t.Fatalf("plain workout: %+v, active %q", s, active)
	}
}

func TestAdoptFillsAnEmptyAccount(t *testing.T) {
	d := openTest(t)
	ctx := context.Background()
	u, _ := d.CreateUser("adopt@example.com", "hash", "en", "")
	err := d.ApplyAppChanges(ctx, u.ID, AppChanges{
		Mode:        SyncAdopt,
		Completions: []WorkoutCompletion{receipt("phone-receipt-0000000000000000000001", 1, 0, "2026-12-05")},
		Activity:    []string{"2026-12-05", "2026-12-06"},
		Tests:       []AppTest{{ID: "phone-test-1", PushUps: 20, Squats: 30, PlankSec: 60, PullUps: 4, Score: 51, TakenAt: "2026-12-06T07:00:00Z"}},
		Weights:     []WeightEntry{{On: "2026-11-06", Kg: 62}, {On: "2026-12-06", Kg: 60}},
		Name:        &Stamped[string]{"Phone", 1},
		Profile:     &Stamped[AppProfile]{AppProfile{Saved: true, Figure: "f", BirthYear: 1990, Height: 170, Weight: 60, Concerns: "back"}, 1},
		Programs: &Stamped[AppPrograms]{AppPrograms{Current: -1, Program: `{"name":"Plank"}`, Position: 7, Rounds: 2,
			RestWarmup: 10, RestMain: 20, RestCooldown: 10,
			Rows: []AppProgramRow{{ID: -1, Source: "plank30", Name: "Plank", Program: `{"name":"Plank"}`, Position: 3, Rounds: 2}}}, 1},
	}, "demo")
	if err != nil {
		t.Fatal(err)
	}
	s := stateOf(t, d, u.ID)
	if s.Name != "Phone" || !s.Profile.Saved || s.Profile.Figure != "f" || s.Profile.Weight != 60 ||
		s.Programs.Position != 7 || len(s.Programs.Rows) != 1 || s.Programs.Current != s.Programs.Rows[0].ID ||
		len(s.Activity) != 2 || len(s.Tests) != 1 || s.Tests[0].ID != "phone-test-1" ||
		len(s.Weights) != 2 || s.Weights[0] != (WeightEntry{On: "2026-11-06", Kg: 62}) || s.Weights[1].Kg != 60 {
		t.Fatalf("state = %+v", s)
	}
	if p, _, _ := d.FitnessProfile(u.ID); p.Child {
		t.Fatal("an adult's profile was kept as a child's")
	}
}

func TestMergeAddsOnlyHistory(t *testing.T) {
	d := openTest(t)
	ctx := context.Background()
	u, _ := d.CreateUser("merge@example.com", "hash", "en", "Account")
	_, _ = d.CompleteWorkout(ctx, WorkoutCompletion{UserID: u.ID, EventID: "account-receipt-000000000000000000001",
		Day: 1, Position: 0, CompletedAt: "2026-12-01T07:00:00Z", CompletedOn: "2026-12-01"})
	err := d.ApplyAppChanges(ctx, u.ID, AppChanges{
		Mode:        SyncMerge,
		Completions: []WorkoutCompletion{receipt("phone-receipt-0000000000000000000001", 1, 1, "2026-12-03")},
		Activity:    []string{"2026-12-03", "not a day"},
		Tests:       []AppTest{{ID: "phone-test-1", PushUps: 10, Squats: 10, PlankSec: 10, PullUps: -1, Score: -1, TakenAt: "2026-12-03T07:00:00Z"}},
		Name:        &Stamped[string]{"Phone", time.Now().UnixMilli() + 10000},
	}, "demo")
	if err != nil {
		t.Fatal(err)
	}
	s := stateOf(t, d, u.ID)
	if s.Name != "Account" || s.Programs.Position != 1 || len(s.Activity) != 2 || len(s.Tests) != 1 {
		t.Fatalf("state = %+v", s)
	}
}

func TestSyncIsSafeToRepeat(t *testing.T) {
	d := openTest(t)
	ctx := context.Background()
	u, _ := d.CreateUser("repeat@example.com", "hash", "en", "")
	changes := AppChanges{
		Completions: []WorkoutCompletion{receipt("phone-receipt-0000000000000000000001", 1, 0, "2026-12-05")},
		Tests:       []AppTest{{ID: "phone-test-1", PushUps: 1, Squats: 1, PlankSec: 1, PullUps: 1, Score: 5, TakenAt: "2026-12-05T07:00:00Z"}},
	}
	for range 3 {
		if err := d.ApplyAppChanges(ctx, u.ID, changes, "demo"); err != nil {
			t.Fatal(err)
		}
	}
	s := stateOf(t, d, u.ID)
	if s.Programs.Position != 1 || len(s.Tests) != 1 || len(s.Activity) != 1 {
		t.Fatalf("state = %+v", s)
	}
	// Starting over on the phone clears the days and the cycle.
	if err := d.ApplyAppChanges(ctx, u.ID, AppChanges{Reset: time.Now().UnixMilli()}, "demo"); err != nil {
		t.Fatal(err)
	}
	if s := stateOf(t, d, u.ID); s.Programs.Position != 0 || len(s.Activity) != 0 || len(s.Tests) != 1 {
		t.Fatalf("after starting over: %+v", s)
	}
}

func TestHandoffCodeWorksOnceAndExpires(t *testing.T) {
	d := openTest(t)
	u, _ := d.CreateUser("handoff@example.com", "hash", "en", "")
	if err := d.StartHandoff([]byte("code"), "challenge", u.ID); err != nil {
		t.Fatal(err)
	}
	if id, challenge, ok, err := d.TakeHandoff([]byte("code")); err != nil || !ok || id != u.ID || challenge != "challenge" {
		t.Fatalf("take = %d %q %v %v", id, challenge, ok, err)
	}
	if _, _, ok, _ := d.TakeHandoff([]byte("code")); ok {
		t.Fatal("a code worked twice")
	}
	_ = d.StartHandoff([]byte("old"), "challenge", u.ID)
	_, _ = d.sql.Exec(`UPDATE app_handoffs SET expires_at = 1`)
	if _, _, ok, _ := d.TakeHandoff([]byte("old")); ok {
		t.Fatal("an expired code worked")
	}
}

func TestRenewSessionExtendsOnlyWhenNeeded(t *testing.T) {
	d := openTest(t)
	u, _ := d.CreateUser("renew@example.com", "hash", "en", "")
	ttl := 90 * 24 * time.Hour
	_ = d.CreateSession("fresh", u.ID, ttl)
	_ = d.CreateSession("old", u.ID, 10*24*time.Hour)
	_ = d.RenewSession("fresh", ttl)
	_ = d.RenewSession("old", ttl)
	var old int64
	_ = d.sql.QueryRow(`SELECT expires_at FROM sessions WHERE token = 'old'`).Scan(&old)
	if old < time.Now().Add(89*24*time.Hour).Unix() {
		t.Fatal("an app in use was not kept signed in")
	}
}
