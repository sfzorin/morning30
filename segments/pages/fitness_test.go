package pages

import (
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/doors-dev/doors"
	"morning30/internal/app"
)

func itoa(n int) string { return strconv.Itoa(n) }

// Each control of the profile in settings is stored as it changes; choosing a
// child's figure makes the profile a child's, and a value outside its range
// is reported without touching what is stored.
func TestProfileControlsSaveAsTheyChange(t *testing.T) {
	database, settings, _ := settingsTestPage(t)
	uid := settings.sess.UserID
	status := doors.NewSource("")
	saved := 0
	save := saveProfile(uid, status, func(context.Context) { saved++ })
	change := func(name, value string, checked bool) {
		save(context.Background(), changeRequest{ev: doors.ChangeEvent{Name: name, Value: value, Checked: checked}})
	}

	year := time.Now().Year()
	change("birth_month", "8", false)
	change("birth_year", itoa(year-12), false)
	change("height", "145", false)
	change("figure", "g", false)
	change("c_back", "1", true)
	change("c_knees", "1", true)
	change("c_knees", "1", false)
	p, ok, err := database.FitnessProfile(uid)
	if err != nil || !ok || !p.Child || p.BirthYear != year-12 || p.BirthMonth != 8 || p.Height != 145 || p.Weight != 0 || p.Concerns != "back" ||
		database.GetSex(uid) != "g" || app.AdultWorkout(uid) || status.Get() != "" || saved != 7 {
		t.Fatalf("saved child profile = %+v, figure %q, status %q, saves %d: %v", p, database.GetSex(uid), status.Get(), saved, err)
	}

	for _, bad := range [][2]string{{"birth_year", itoa(year - 2)}, {"birth_year", itoa(year - 111)}, {"birth_year", "old"}, {"birth_month", "13"}, {"birth_month", "0"}, {"age", "12"}, {"height", "20"}, {"weight", "900"}, {"figure", "x"}, {"c_mood", "1"}, {"other", "1"}} {
		change(bad[0], bad[1], true)
		want := "settings.save_failed"
		if bad[0] == "birth_year" || bad[0] == "birth_month" {
			want = "fitness.birth_invalid"
		}
		if status.Get() != want {
			t.Fatalf("%s=%q reported %q", bad[0], bad[1], status.Get())
		}
	}
	after, _, _ := database.FitnessProfile(uid)
	if after.BirthYear != year-12 || after.BirthMonth != 8 || after.Height != 145 || after.Concerns != "back" || !after.Child || database.GetSex(uid) != "g" || saved != 7 {
		t.Fatalf("rejected values changed the profile: %+v", after)
	}

	change("figure", "m", false)
	change("birth_year", "", false)
	p, _, _ = database.FitnessProfile(uid)
	if p.Child || p.BirthYear != 0 || p.BirthMonth != 8 || p.Height != 145 || database.GetSex(uid) != "m" || status.Get() != "" {
		t.Fatalf("adult figure or cleared age not saved: %+v, figure %q", p, database.GetSex(uid))
	}
}
