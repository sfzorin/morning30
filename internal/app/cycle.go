package app

import (
	"log"

	"morning30/internal/content"
)

// CycleLoad estimates how long each of the 30 days takes for this user (index
// 0 = day 1), with their level, rounds and rests, reading the settings once.
func CycleLoad(userID int64) []int {
	w, m, c := DB.Rests(userID)
	rests := content.Rests{Warmup: w, Main: m, Cooldown: c}
	level, rounds := DB.GetLevel(userID), DB.GetRounds(userID)
	prog := UserProgram(userID)
	est := make([]int, content.TotalDays)
	for d := 1; d <= content.TotalDays; d++ {
		est[d-1] = prog.WorkoutRounds(d, level, rounds, rests).EstSec
	}
	return est
}

// CycleTestDue is true when the person has just finished the 30 days and
// has not tested their form since: home then offers the test before the
// next cycle.
func CycleTestDue(userID int64, position int) bool {
	if position <= 0 || position%content.TotalDays != 0 {
		return false
	}
	finished, ok, err := DB.CycleFinishedAt(userID, position)
	if err != nil {
		log.Printf("cycle end: %v", err)
	}
	if !ok {
		return false
	}
	tests, err := DB.FitnessSummary(userID)
	if err != nil {
		log.Printf("fitness tests: %v", err)
		return false
	}
	return len(tests) == 0 || tests[0].TakenAt.Before(finished)
}
