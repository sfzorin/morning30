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
	check := func(want string) {
		t.Helper()
		if got := WorkoutKind(user.ID); got != want {
			t.Fatalf("workout kind = %q, want %q", got, want)
		}
	}
	check("")
	for _, row := range []struct {
		program string
		profile db.FitnessProfile
		want    string
	}{
		{"stretch30", db.FitnessProfile{}, ""},
		{"stretch30", db.FitnessProfile{Child: true, Age: 32}, ""},
		{"stretch30", db.FitnessProfile{Age: 18}, "stretch"},
		{"kids30", db.FitnessProfile{Age: 40}, ""},
		{"stretch30", db.FitnessProfile{Child: true}, ""},
		{"stretch30", db.FitnessProfile{Age: 17}, ""},
	} {
		if err := SelectReady(user.ID, row.program, "en"); err != nil {
			t.Fatal(err)
		}
		if err := database.SaveFitnessProfile(user.ID, row.profile); err != nil {
			t.Fatal(err)
		}
		check(row.want)
	}
	if AdultWorkout(-1) {
		t.Fatal("missing user must not send data to external services")
	}
}
