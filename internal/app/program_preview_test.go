package app

import (
	"reflect"
	"testing"

	"morning30/internal/content"
)

// The preview must be identical to what the player builds after choosing the
// course, even if the user is currently training with very different settings.
func TestPreviewMatchesSelectionWithoutSwitching(t *testing.T) {
	d := openAppDB(t)
	u, err := d.CreateUser("preview@example.com", "h", "en", "Preview")
	if err != nil {
		t.Fatal(err)
	}
	set := func(level, rounds, rest int) {
		t.Helper()
		if _, err := UpdateSettings(u.ID, SettingsPatch{Level: &level, Rounds: &rounds, RestMain: &rest}); err != nil {
			t.Fatal(err)
		}
	}
	pick := func(key string) {
		t.Helper()
		if err := SelectReady(u.ID, key, "en"); err != nil {
			t.Fatal(err)
		}
	}
	course, _ := content.ReadyByKey("kids30")
	pick("abs30")
	set(2, 4, 35)
	advance(d, u.ID, 3)
	preview := func() CoursePreview {
		t.Helper()
		before, err := d.ActiveRevision(u.ID)
		if err != nil {
			t.Fatal(err)
		}
		list, _ := d.SelectedPrograms(u.ID)
		v := PreviewCourse(u.ID, course)
		_ = v.Workout(30)
		after, err := d.ActiveRevision(u.ID)
		if err != nil {
			t.Fatal(err)
		}
		next, _ := d.SelectedPrograms(u.ID)
		if before != after || !reflect.DeepEqual(list, next) {
			t.Fatal("browsing modified the current or saved courses")
		}
		return v
	}
	check := func(v CoursePreview) {
		t.Helper()
		pick(course.Key)
		for day := 1; day <= content.TotalDays; day++ {
			if got, want := v.Workout(day), UserWorkout(u.ID, day); !reflect.DeepEqual(got, want) {
				t.Fatalf("preview differs from selected workout on day %d", day)
			}
		}
	}
	newCourse := preview()
	if newCourse.Saved || newCourse.Day != 1 || newCourse.rounds != content.MainRounds || newCourse.level != 0 || newCourse.rests.Main != 35 {
		t.Fatalf("wrong first-time settings: day=%d rounds=%d level=%d rest=%d", newCourse.Day, newCourse.rounds, newCourse.level, newCourse.rests.Main)
	}
	check(newCourse)
	set(-2, 1, 15)
	advance(d, u.ID, 7)
	if err := SetPartInCurrent(u.ID, content.Main, content.OneDay(8), []PartItem{{ID: "IT12", Value: 6}}); err != nil {
		t.Fatal(err)
	}
	if err := SetPartInCurrent(u.ID, content.Warmup, content.OneDay(8), []PartItem{{ID: "W01", Value: 25}}); err != nil {
		t.Fatal(err)
	}
	if err := SetPartInCurrent(u.ID, content.Cooldown, content.OneDay(8), []PartItem{{ID: "CD01", Value: 30}}); err != nil {
		t.Fatal(err)
	}
	active := preview()
	if !active.Saved || active.Day != 8 {
		t.Fatalf("active preview started on day %d", active.Day)
	}
	check(active)
	pick("abs30")
	saved := preview()
	if !saved.Saved || saved.Day != 8 || saved.rounds != 1 || saved.level != -2 || saved.rests.Main != 15 {
		t.Fatal("saved course settings or progress were lost in preview")
	}
	check(saved)
}

func TestPreviewOfPlainMorningWorkoutKeepsProgress(t *testing.T) {
	d := openAppDB(t)
	u, err := d.CreateUser("plain@example.com", "h", "en", "Preview")
	if err != nil {
		t.Fatal(err)
	}
	course, _ := content.ReadyByKey(content.DemoKey)
	advance(d, u.ID, 2)
	if err := d.SetRounds(u.ID, 3); err != nil {
		t.Fatal(err)
	}
	v := PreviewCourse(u.ID, course)
	if v.Day != 3 || v.rounds != 3 || d.CurrentSelected(u.ID) != 0 {
		t.Fatal("preview adopted or reset the plain morning course")
	}
	if err := SelectReady(u.ID, course.Key, "en"); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(v.Workout(v.Day), UserWorkout(u.ID, CurrentDay(u.ID))) {
		t.Fatal("preview and first selection do not agree")
	}
}
