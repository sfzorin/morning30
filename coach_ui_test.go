package main

import (
	"context"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/doors-dev/doors"
	"morning30/internal/app"
	"morning30/internal/coach"
	"morning30/internal/db"
	"morning30/internal/i18n"
)

func TestCoachShowsHowToOpenChat(t *testing.T) {
	database, err := db.Open(filepath.Join(t.TempDir(), "coach-ui.db"))
	if err != nil {
		t.Fatal(err)
	}
	previous := app.DB
	app.DB = database
	t.Cleanup(func() { app.DB = previous; database.Close() })

	guest, err := database.CreateGuest("guest:coach-ui", "ru")
	if err != nil {
		t.Fatal(err)
	}
	sess := app.SessionFromUser(guest)
	handler := doors.NewApp(func(_ context.Context, _ doors.Request) App {
		return App{auth: doors.NewSource(sess)}
	})
	t.Cleanup(func() { handler.Drain(nil) })
	t.Setenv("AI_API_KEY", "local-test")

	check := func(want string) {
		t.Helper()
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest("GET", "/coach", nil))
		body := w.Body.String()
		for _, key := range []string{"coach.age_prompt", "coach.allow", "coach.parent_open", "coach.off"} {
			if strings.Contains(body, i18n.T("ru", key)) != (key == want) {
				t.Fatalf("expected %s on the coach screen, unexpected visibility for %s", want, key)
			}
		}
		if strings.Contains(body, `name="age"`) != (want == "coach.age_prompt") {
			t.Fatal("the inline age field must only be offered for a missing age")
		}
		if strings.Contains(body, `class="coach-input"`) {
			t.Fatal("chat composer visible before consent")
		}
	}
	check("coach.age_prompt")
	if err := database.SetMissingBirthYear(guest.ID, time.Now().Year()-18); err != nil {
		t.Fatal(err)
	}
	check("coach.allow")
	if err := app.SelectReady(guest.ID, "kids30", "ru"); err != nil {
		t.Fatal(err)
	}
	check("coach.parent_open")
	if err := database.SaveFitnessProfile(guest.ID, db.FitnessProfile{BirthYear: time.Now().Year() - 17}); err != nil {
		t.Fatal(err)
	}
	check("coach.parent_open")
	t.Setenv("AI_API_KEY", "")
	check("coach.parent_open")
	if err := app.SelectReady(guest.ID, "demo", "ru"); err != nil {
		t.Fatal(err)
	}
	if err := database.SaveFitnessProfile(guest.ID, db.FitnessProfile{BirthYear: time.Now().Year() - 18}); err != nil {
		t.Fatal(err)
	}
	check("coach.off")
}

// Permission to share with the AI services is asked once per account, and
// again only when the services named in the request change.
func TestCoachAsksForSharingPermissionOnce(t *testing.T) {
	database, err := db.Open(filepath.Join(t.TempDir(), "coach-consent.db"))
	if err != nil {
		t.Fatal(err)
	}
	previous := app.DB
	app.DB = database
	t.Cleanup(func() { app.DB = previous; database.Close() })

	guest, err := database.CreateGuest("guest:coach-consent", "ru")
	if err != nil {
		t.Fatal(err)
	}
	if err := database.SetMissingBirthYear(guest.ID, time.Now().Year()-30); err != nil {
		t.Fatal(err)
	}
	sess := app.SessionFromUser(guest)
	handler := doors.NewApp(func(_ context.Context, _ doors.Request) App {
		return App{auth: doors.NewSource(sess)}
	})
	t.Cleanup(func() { handler.Drain(nil) })
	t.Setenv("AI_API_KEY", "local-test")

	asks := func() bool {
		t.Helper()
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest("GET", "/coach", nil))
		body := w.Body.String()
		ask := strings.Contains(body, i18n.T("ru", "coach.allow"))
		if ask != strings.Contains(body, `href="/privacy`) || ask == strings.Contains(body, `class="coach-input"`) {
			t.Fatal("the permission request, its privacy link and the composer disagree")
		}
		return ask
	}
	if !asks() {
		t.Fatal("the first visit must ask for permission")
	}
	if err := database.SetCoachConsent(guest.ID, coach.FromEnv().Recipients()); err != nil {
		t.Fatal(err)
	}
	if asks() {
		t.Fatal("permission asked again after it was given")
	}
	if err := database.SetCoachConsent(guest.ID, "another-service.example"); err != nil {
		t.Fatal(err)
	}
	if !asks() {
		t.Fatal("different AI services need a new permission")
	}
}
