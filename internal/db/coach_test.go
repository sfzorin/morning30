package db

import (
	"testing"
	"time"
)

func TestCoachHistoryIsBounded(t *testing.T) {
	d := openTest(t)
	u, err := d.CreateUser("talk@example.com", "hash", "ru", "Talk")
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 60; i++ {
		undo := ""
		if i%2 == 1 {
			undo = `{"program":"x"}`
		}
		if _, err := d.AddCoachMessage(u.ID, CoachMessage{ProgramID: 7, Role: "coach", Text: "m", Undo: undo}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := d.AddCoachMessage(u.ID, CoachMessage{ProgramID: 8, Role: "user", Text: "other program"}); err != nil {
		t.Fatal(err)
	}
	if err := d.PruneCoach(u.ID, 7, 50); err != nil {
		t.Fatal(err)
	}
	msgs, _ := d.CoachMessages(u.ID, 7, 100)
	if len(msgs) != 50 {
		t.Fatalf("%d messages kept, want 50", len(msgs))
	}
	undos := 0
	for _, m := range msgs {
		if m.Undo != "" {
			undos++
		}
	}
	if undos != 1 || msgs[len(msgs)-1].Undo == "" {
		t.Fatalf("%d undo copies kept, want only the newest", undos)
	}
	if other, _ := d.CoachMessages(u.ID, 8, 10); len(other) != 1 {
		t.Fatal("another program's thread was touched")
	}
	recent, _ := d.CoachRecent(u.ID, 7, time.Now().Add(-time.Hour), 10)
	if len(recent) != 10 {
		t.Fatalf("recent = %d, want 10", len(recent))
	}
	if old, _ := d.CoachRecent(u.ID, 7, time.Now().Add(time.Hour), 10); len(old) != 0 {
		t.Fatal("messages older than the window were returned")
	}
}

func TestCoachReportSurvivesPruningAndIsDeletedWithAccount(t *testing.T) {
	d := openTest(t)
	u, err := d.CreateUser("report@example.com", "hash", "en", "Test")
	if err != nil {
		t.Fatal(err)
	}
	userMessage, err := d.AddCoachMessage(u.ID, CoachMessage{Role: "user", Text: "private question"})
	if err != nil {
		t.Fatal(err)
	}
	reply, err := d.AddCoachMessage(u.ID, CoachMessage{Role: "coach", Text: "flagged answer"})
	if err != nil {
		t.Fatal(err)
	}
	for _, call := range [][2]int64{{u.ID + 1, reply}, {u.ID, userMessage}} {
		if err := d.ReportCoachReply(call[0], call[1]); err != nil {
			t.Fatal(err)
		}
	}
	msgs, err := d.CoachMessages(u.ID, 0, 2)
	if err != nil || len(msgs) != 2 || msgs[0].Reported || msgs[1].Reported {
		t.Fatalf("unauthorized report: %+v, %v", msgs, err)
	}
	for range 2 {
		if err := d.ReportCoachReply(u.ID, reply); err != nil {
			t.Fatal(err)
		}
	}
	msgs, err = d.CoachMessages(u.ID, 0, 2)
	if err != nil || len(msgs) != 2 || !msgs[1].Reported {
		t.Fatalf("missing report: %+v, %v", msgs, err)
	}
	if err := d.PruneCoach(u.ID, 0, 0); err != nil {
		t.Fatal(err)
	}
	var n int
	var flagged string
	if err := d.sql.QueryRow("SELECT COUNT(*), reply FROM coach_reports").Scan(&n, &flagged); err != nil || n != 1 || flagged != "flagged answer" {
		t.Fatalf("pruned report: %d, %s, %v", n, flagged, err)
	}
	if err := d.DeleteUser(u.ID); err != nil {
		t.Fatal(err)
	}
	if err := d.sql.QueryRow("SELECT COUNT(*) FROM coach_reports").Scan(&n); err != nil || n != 0 {
		t.Fatalf("leftover reports: %d, %v", n, err)
	}
}
