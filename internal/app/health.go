package app

import "morning30/internal/content"

// WorkoutKind labels an adult workout for Apple Health and Health Connect.
// An empty kind keeps a child's workout out of the phone owner's history.
func WorkoutKind(userID int64) string {
	if DB == nil {
		return ""
	}
	source, adult, err := DB.WorkoutAudience(userID)
	if err != nil || !adult {
		return ""
	}
	if p, ok := content.ReadyByKey(source); ok {
		if p.Kids {
			return ""
		}
		if p.Category == content.CatStretch {
			return "stretch"
		}
	}
	return "strength"
}

// AdultWorkout requires a recorded adult age and an eligible program.
func AdultWorkout(userID int64) bool { return WorkoutKind(userID) != "" }
