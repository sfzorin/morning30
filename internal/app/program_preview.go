package app

import "morning30/internal/content"

type CoursePreview struct {
	Program       content.Resolved
	Day           int
	Saved         bool
	rounds, level int
	rests         content.Rests
}

// PreviewCourse uses a saved copy and its own settings when starting the
// course would resume that copy. Browsing neither adopts nor selects a course.
func PreviewCourse(userID int64, course content.ReadyProgram) CoursePreview {
	p := CoursePreview{Program: course.Build(), Day: 1, rounds: content.MainRounds,
		rests: content.Rests{Warmup: 10, Main: 20, Cooldown: 10}}
	slot, err := DB.PreviewSlot(userID, course.Key)
	if err != nil {
		return p
	}
	if slot.Program != "" {
		if r, err := content.ParseResolved(slot.Program); err == nil {
			p.Program = r
		}
	}
	p.Day = slot.Position%content.TotalDays + 1
	p.Saved = slot.SelectedID != 0
	p.level, p.rounds = slot.Level, slot.Rounds
	p.rests = content.Rests{Warmup: slot.WarmupRest, Main: slot.MainRest, Cooldown: slot.CooldownRest}
	return p
}

func (p CoursePreview) Workout(day int) content.Workout {
	return p.Program.WorkoutRounds(day, p.level, p.rounds, p.rests)
}
