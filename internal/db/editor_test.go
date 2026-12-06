package db

import "testing"

func TestEditorDraftSavesOnlyItsOriginalProgram(t *testing.T) {
	d := openTest(t)
	u, err := d.CreateGuest("draft@example.test", "en")
	if err != nil {
		t.Fatal(err)
	}
	base, err := d.ActiveRevision(u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := d.sql.Exec("UPDATE users SET position=8, level=2, main_rounds=3 WHERE id=?", u.ID); err != nil {
		t.Fatal(err)
	}
	next, ok, err := d.SaveEditorDraft(u.ID, base, "demo", "Demo", "first")
	if err != nil || !ok || next.ID == 0 {
		t.Fatalf("first save: %+v %t %v", next, ok, err)
	}
	var position, level, rounds int
	if err := d.sql.QueryRow("SELECT position, level, rounds FROM selected_programs WHERE id=?", next.ID).Scan(&position, &level, &rounds); err != nil || position != 8 || level != 2 || rounds != 3 {
		t.Fatalf("saved slot: day %d, level %d, rounds %d: %v", position, level, rounds, err)
	}
	stale := func(rev ActiveProgramRevision) {
		t.Helper()
		if _, ok, err := d.SaveEditorDraft(u.ID, rev, "demo", "Old tab", "stale"); err != nil || ok {
			t.Fatalf("stale draft accepted: %t %v", ok, err)
		}
	}
	stale(base)
	second, ok, err := d.SaveEditorDraft(u.ID, next, "demo", "Demo", "second")
	if err != nil || !ok {
		t.Fatal("second save failed", err)
	}
	stale(next)
	other, err := d.AddSelected(u.ID, "another", "Other", "other", 12)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.SwitchSelected(u.ID, other); err != nil {
		t.Fatal(err)
	}
	stale(second)
	if got, _ := d.GetProgramJSON(u.ID); got != "other" {
		t.Fatalf("other course overwritten: %s", got)
	}
	if err := d.SwitchSelected(u.ID, second.ID); err != nil {
		t.Fatal(err)
	}
	stale(second)
	if got, _ := d.GetProgramJSON(u.ID); got != "second" {
		t.Fatalf("lost the latest saved edit: %s", got)
	}
}
