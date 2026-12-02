package app

import "morning30/internal/content"

// WorkoutKind labels an adult workout for Apple Health and Health Connect.
// An empty kind keeps a child's workout out of the phone owner's history.
func WorkoutKind(userID int64) string {
	if DB == nil {
		return ""
	}
	source, child, err := DB.WorkoutAudience(userID)
	if err != nil || child {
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

// ChildWorkout also treats an unavailable profile as ineligible for external services.
func ChildWorkout(userID int64) bool { return WorkoutKind(userID) == "" }
