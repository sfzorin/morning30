package main

import (
	"context"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/doors-dev/doors"
	"morning30/internal/app"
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
	if err := database.SetMissingFitnessAge(guest.ID, 18); err != nil {
		t.Fatal(err)
	}
	check("coach.allow")
	if err := app.SelectReady(guest.ID, "kids30", "ru"); err != nil {
		t.Fatal(err)
	}
	check("coach.parent_open")
	if err := database.SaveFitnessProfile(guest.ID, db.FitnessProfile{Age: 17}); err != nil {
		t.Fatal(err)
	}
	check("coach.parent_open")
	t.Setenv("AI_API_KEY", "")
	check("coach.parent_open")
	if err := app.SelectReady(guest.ID, "demo", "ru"); err != nil {
		t.Fatal(err)
	}
	if err := database.SaveFitnessProfile(guest.ID, db.FitnessProfile{Age: 18}); err != nil {
		t.Fatal(err)
	}
	check("coach.off")
}
