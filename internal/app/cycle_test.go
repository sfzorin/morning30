package app

import (
	"context"
	"testing"
	"time"

	"morning30/internal/db"
)

func TestCycleTestDueAfterTheThirtiethDayUntilTested(t *testing.T) {
	d := openAppDB(t)
	u, err := d.CreateGuest("cycle@example.test", "en")
	if err != nil {
		t.Fatal(err)
	}
	// Day 29 done, then day 30 finished a minute ago.
	if err := d.CompleteCycleDay(u.ID, 29, 30); err != nil {
		t.Fatal(err)
	}
	if CycleTestDue(u.ID, 29) {
		t.Fatal("the test is offered before the cycle ends")
	}
	finished := time.Now().Add(-time.Minute).UTC()
	if _, err := d.CompleteWorkout(context.Background(), db.WorkoutCompletion{
		EventID: "day-30", UserID: u.ID, Day: 30, Position: 29,
		CompletedAt: finished.Format(time.RFC3339Nano), CompletedOn: finished.Format("2006-01-02"),
	}); err != nil {
		t.Fatal(err)
	}
	pos := CurrentPosition(u.ID)
	if pos != 30 || !CycleTestDue(u.ID, pos) {
		t.Fatalf("after day 30 (position %d) the test should be offered", pos)
	}
	if _, err := d.AddFitnessTest(u.ID, db.FitnessTest{PushUps: 10, Squats: 12, PlankSec: 40, PullUps: 1, Score: -1}); err != nil {
		t.Fatal(err)
	}
	if CycleTestDue(u.ID, pos) {
		t.Fatal("a test taken after the cycle should end the offer")
	}

	// A cycle that ended without day 30 being done offers nothing.
	other, err := d.CreateGuest("restart@example.test", "en")
	if err != nil {
		t.Fatal(err)
	}
	if err := d.CompleteCycleDay(other.ID, 30, 30); err != nil {
		t.Fatal(err)
	}
	if CycleTestDue(other.ID, 30) {
		t.Fatal("the test is offered without day 30 done")
	}
}
