package pages

import (
	"context"
	"testing"

	"github.com/doors-dev/doors"
	"morning30/internal/app"
	"morning30/path"
)

type aboutRequest struct {
	doors.RequestForm[aboutForm]
	form aboutForm
}

func (r aboutRequest) Data() aboutForm { return r.form }

func TestProfileSaveReturnsToSettingsOrContinuesOnboarding(t *testing.T) {
	database, settings, _ := settingsTestPage(t)
	for _, tc := range []struct {
		name         string
		fromSettings bool
		want         path.Page
	}{
		{"settings", true, path.Settings},
		{"onboarding", false, path.Test},
	} {
		t.Run(tc.name, func(t *testing.T) {
			page := aboutPage{sess: settings.sess, path: doors.NewSource(path.Path{Page: path.About}), fromSettings: tc.fromSettings}
			status := doors.NewSource("")
			req := aboutRequest{form: aboutForm{Age: "12", Who: "child", Sex: "2", Height: "145", Back: "1"}}
			page.submit(status)(context.Background(), req)
			if page.path.Get().Page != tc.want || status.Get() != "" {
				t.Fatalf("saved with next page %v, status %q", page.path.Get().Page, status.Get())
			}
			p, ok, err := database.FitnessProfile(page.sess.UserID)
			if err != nil || !ok || !p.Child || p.Age != 12 || p.Height != 145 || p.Concerns != "back" || app.AdultWorkout(page.sess.UserID) {
				t.Fatalf("saved child profile = %+v, %v, %v", p, ok, err)
			}
		})
	}
	edit := path.Path{Page: path.About, From: "settings"}
	page := aboutPage{sess: settings.sess, path: doors.NewSource(edit), fromSettings: true}
	status := doors.NewSource("")
	page.submit(status)(context.Background(), aboutRequest{form: aboutForm{Age: "invalid"}})
	p, _, err := database.FitnessProfile(page.sess.UserID)
	if err != nil || p.Age != 12 || !p.Child || page.path.Get() != edit || status.Get() != "coach.age_invalid" {
		t.Fatalf("invalid edit changed profile %+v or navigation, status %q", p, status.Get())
	}
}
