package db

import (
	"testing"
	"time"
)

func TestFitnessProfileAndTests(t *testing.T) {
	d := openTest(t)
	u, err := d.CreateUser("fit@example.com", "hash", "ru", "Fit")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok, err := d.FitnessProfile(u.ID); err != nil || ok {
		t.Fatalf("new user has a profile: %v %v", ok, err)
	}
	if err := d.SaveFitnessProfile(u.ID, FitnessProfile{BirthYear: time.Now().Year() - 41, Height: 180, Weight: 82, Concerns: "back"}); err != nil {
		t.Fatal(err)
	}
	if err := d.SaveFitnessProfile(u.ID, FitnessProfile{Child: true, BirthYear: time.Now().Year() - 9, Concerns: "feet"}); err != nil {
		t.Fatal(err)
	}
	p, ok, err := d.FitnessProfile(u.ID)
	if err != nil || !ok || !p.Child || p.BirthYear != time.Now().Year()-9 || p.Height != 0 || p.Concerns != "feet" {
		t.Fatalf("profile = %+v %v %v", p, ok, err)
	}
	for _, test := range []FitnessTest{
		{PushUps: 12, Squats: 34, PlankSec: 72, PullUps: 0, Score: 40},
		{PushUps: 12, Squats: 34, PlankSec: 72, PullUps: -1, Score: 57},
	} {
		if _, err := d.AddFitnessTest(u.ID, test); err != nil {
			t.Fatal(err)
		}
	}
	tests, err := d.FitnessTests(u.ID, 2)
	if err != nil || len(tests) != 2 || tests[0].Score != -1 || tests[1].Score != 40 || tests[0].PullUps != -1 {
		t.Fatalf("tests = %+v %v", tests, err)
	}
	if tests[0].TakenAt.IsZero() {
		t.Fatal("no time")
	}
}

func TestSetMissingBirthYear(t *testing.T) {
	d := openTest(t)
	u, err := d.CreateUser("age@example.test", "hash", "en", "Test")
	if err != nil {
		t.Fatal(err)
	}
	year := time.Now().Year()
	for _, bad := range []int{-1, 0, 1899, year + 1} {
		if err := d.SetMissingBirthYear(u.ID, bad); err == nil {
			t.Fatalf("accepted the year %d", bad)
		}
	}
	if _, ok, err := d.FitnessProfile(u.ID); ok || err != nil {
		t.Fatalf("an impossible year created a profile: %v, %v", ok, err)
	}
	check := func(born int, want FitnessProfile) {
		t.Helper()
		if err := d.SetMissingBirthYear(u.ID, born); err != nil {
			t.Fatal(err)
		}
		got, ok, err := d.FitnessProfile(u.ID)
		if err != nil || !ok || got != want {
			t.Fatalf("set the year %d: profile = %+v, %v, %v; want %+v", born, got, ok, err, want)
		}
	}
	check(year-3, FitnessProfile{BirthYear: year - 3})
	check(year-40, FitnessProfile{BirthYear: year - 3})

	p := FitnessProfile{BirthMonth: 5, Height: 178, Weight: 70, Concerns: "back,knees"}
	if err := d.SaveFitnessProfile(u.ID, p); err != nil {
		t.Fatal(err)
	}
	p.BirthYear = year - 110
	check(year-110, p)
	check(year-30, p)

	p.Child, p.BirthYear = true, 0
	if err := d.SaveFitnessProfile(u.ID, p); err != nil {
		t.Fatal(err)
	}
	check(year-30, p)
}

// A profile from before birth dates were asked for keeps its age as a year of
// birth, once: a year the person cleared later does not come back.
func TestAgeBecomesBirthYear(t *testing.T) {
	d := openTest(t)
	u, err := d.CreateUser("old@example.test", "hash", "en", "Test")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := d.sql.Exec(`INSERT INTO fitness_profiles (user_id, age, height_cm, updated_at) VALUES (?, 41, 180, '')`, u.ID); err != nil {
		t.Fatal(err)
	}
	year := time.Now().Year()
	for range 2 {
		if err := d.migrate(); err != nil {
			t.Fatal(err)
		}
		if p, _, err := d.FitnessProfile(u.ID); err != nil || p != (FitnessProfile{BirthYear: year - 41, Height: 180}) {
			t.Fatalf("migrated profile = %+v, %v", p, err)
		}
	}
	if err := d.SaveFitnessProfile(u.ID, FitnessProfile{Height: 180}); err != nil {
		t.Fatal(err)
	}
	if err := d.migrate(); err != nil {
		t.Fatal(err)
	}
	if p, _, _ := d.FitnessProfile(u.ID); p.BirthYear != 0 {
		t.Fatalf("a cleared year of birth came back: %+v", p)
	}
}
