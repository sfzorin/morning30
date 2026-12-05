package app

import (
	"testing"

	"morning30/internal/db"
)

func TestWorkoutKindRespectsProfileAndSelectedProgram(t *testing.T) {
	database := openAppDB(t)
	user, err := database.CreateUser("health@example.test", "hash", "en", "Test")
	if err != nil {
		t.Fatal(err)
	}
	check := func(wantAccess WorkoutEligibility, wantKind string) {
		t.Helper()
		if got := WorkoutAccess(user.ID); got != wantAccess {
			t.Fatalf("workout access = %v, want %v", got, wantAccess)
		}
		if got := WorkoutKind(user.ID); got != wantKind {
			t.Fatalf("workout kind = %q, want %q", got, wantKind)
		}
		if AdultWorkout(user.ID) != (wantAccess == WorkoutEligible) {
			t.Fatalf("adult workout disagrees with access %v", wantAccess)
		}
	}
	check(WorkoutNeedsAge, "")
	for _, row := range []struct {
		program string
		profile db.FitnessProfile
		access  WorkoutEligibility
		kind    string
	}{
		{"stretch30", db.FitnessProfile{}, WorkoutNeedsAge, ""},
		{"stretch30", db.FitnessProfile{Child: true, Age: 32}, WorkoutChildProfile, ""},
		{"stretch30", db.FitnessProfile{Age: 18}, WorkoutEligible, "stretch"},
		{"plank30", db.FitnessProfile{Age: 110}, WorkoutEligible, "strength"},
		{"kids30", db.FitnessProfile{Age: 40}, WorkoutKidsProgram, ""},
		{"kids30", db.FitnessProfile{}, WorkoutKidsProgram, ""},
		{"stretch30", db.FitnessProfile{Child: true}, WorkoutChildProfile, ""},
		{"stretch30", db.FitnessProfile{Age: 17}, WorkoutChildProfile, ""},
		{"stretch30", db.FitnessProfile{Age: 111}, WorkoutChildProfile, ""},
		{"stretch30", db.FitnessProfile{Age: -1}, WorkoutChildProfile, ""},
	} {
		if err := SelectReady(user.ID, row.program, "en"); err != nil {
			t.Fatal(err)
		}
		if err := database.SaveFitnessProfile(user.ID, row.profile); err != nil {
			t.Fatal(err)
		}
		check(row.access, row.kind)
	}
	if WorkoutAccess(-1) != WorkoutUnavailable || AdultWorkout(-1) {
		t.Fatal("missing user must be unavailable")
	}
}

func TestWorkoutAccessWithoutDatabase(t *testing.T) {
	previous := DB
	DB = nil
	t.Cleanup(func() { DB = previous })
	if WorkoutAccess(1) != WorkoutUnavailable || WorkoutKind(1) != "" || AdultWorkout(1) {
		t.Fatal("workout must be unavailable without a database")
	}
}
