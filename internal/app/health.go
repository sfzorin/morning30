package app

import (
	"time"

	"morning30/internal/content"
	"morning30/internal/fitness"
)

// WorkoutEligibility describes access to features restricted to adult workouts.
type WorkoutEligibility int

const (
	WorkoutUnavailable WorkoutEligibility = iota
	WorkoutNeedsAge
	WorkoutChildProfile
	WorkoutKidsProgram
	WorkoutEligible
)

func workoutEligibility(userID int64) (WorkoutEligibility, string) {
	if DB == nil {
		return WorkoutUnavailable, ""
	}
	source, child, birthYear, birthMonth, err := DB.WorkoutAudience(userID)
	if err != nil {
		return WorkoutUnavailable, ""
	}
	age, _ := fitness.Age(birthYear, birthMonth, time.Now())
	if birthYear != 0 && age == 0 {
		age = -1 // a year of birth that gives no age is not an adult's
	}
	if child || (age != 0 && (age < 18 || age > 110)) {
		return WorkoutChildProfile, ""
	}
	program, _ := content.ReadyByKey(source)
	switch {
	case program.Kids:
		return WorkoutKidsProgram, ""
	case age == 0:
		return WorkoutNeedsAge, ""
	case program.Category == content.CatStretch:
		return WorkoutEligible, "stretch"
	default:
		return WorkoutEligible, "strength"
	}
}

// WorkoutAccess checks the profile and active program together.
func WorkoutAccess(userID int64) WorkoutEligibility {
	access, _ := workoutEligibility(userID)
	return access
}

// WorkoutKind labels an adult workout for Apple Health and Health Connect.
// An empty kind keeps a child's workout out of the phone owner's history.
func WorkoutKind(userID int64) string {
	_, kind := workoutEligibility(userID)
	return kind
}

// AdultWorkout requires a recorded adult age and an eligible program.
func AdultWorkout(userID int64) bool { return WorkoutAccess(userID) == WorkoutEligible }
