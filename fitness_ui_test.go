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
	"morning30/internal/fitness"
	"morning30/internal/i18n"
)

func TestSettingsAlwaysOffersFitnessTestAlongsideLatestResult(t *testing.T) {
	database, err := db.Open(filepath.Join(t.TempDir(), "fitness-ui.db"))
	if err != nil {
		t.Fatal(err)
	}
	previous := app.DB
	app.DB = database
	t.Cleanup(func() { app.DB = previous; database.Close() })
	guest, err := database.CreateGuest("guest:fitness-ui", "ru")
	if err != nil {
		t.Fatal(err)
	}
	handler := doors.NewApp(func(_ context.Context, _ doors.Request) App {
		return App{auth: doors.NewSource(app.SessionFromUser(guest))}
	})
	t.Cleanup(func() { handler.Drain(nil) })
	render := func(url string) string {
		t.Helper()
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest("GET", url, nil))
		if w.Code != 200 {
			t.Fatalf("%s returned HTTP %d", url, w.Code)
		}
		return w.Body.String()
	}
	check := func(hasScore bool) {
		t.Helper()
		page := render("/settings")
		for _, want := range []string{`id="profile"`, `name="age"`, `name="height"`, `name="weight"`, `id="assessment"`, `href="/test?from=settings"`, i18n.T("ru", "fitness.retest")} {
			if !strings.Contains(page, want) {
				t.Fatalf("settings missing %q", want)
			}
		}
		if strings.Count(page, `name="figure"`) != 4 || strings.Contains(page, `href="/about`) || strings.Contains(page, i18n.T("ru", "fitness.test_tasks")) {
			t.Fatal("profile should offer one figure selection, and the assessment should open directly")
		}
		if strings.Contains(page, `href="/fitness?from=settings"`) != hasScore {
			t.Fatalf("result link visibility disagrees with recorded score: %t", hasScore)
		}
	}
	check(false)
	if _, err := database.AddFitnessTest(guest.ID, db.FitnessTest{PushUps: 12, Squats: 20, PlankSec: 30, PullUps: 2, Score: -1}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(render("/fitness?from=settings"), `href="/settings#profile"`) {
		t.Fatal("an assessment awaiting age should link to the profile in settings")
	}
	if err := app.SaveFitnessProfile(guest.ID, fitness.Profile{Age: 37, Sex: "m"}); err != nil {
		t.Fatal(err)
	}
	if _, err := database.AddFitnessTest(guest.ID, db.FitnessTest{PushUps: 12, Squats: 20, PlankSec: 30, PullUps: 2, Score: 34}); err != nil {
		t.Fatal(err)
	}
	check(true)
	if !strings.Contains(render("/fitness"), `class="fit-index">34<`) {
		t.Fatal("complete score missing from results")
	}
	if _, err := database.AddFitnessTest(guest.ID, db.FitnessTest{PushUps: -1, Squats: -1, PlankSec: 180, PullUps: -1, Score: 100}); err != nil {
		t.Fatal(err)
	}
	result := render("/fitness")
	for _, want := range []string{i18n.Tf("ru", "fitness.completed", 1), i18n.Tf("ru", "fitness.last_index", 34), "3:00"} {
		if !strings.Contains(result, want) {
			t.Fatalf("partial assessment missing %q", want)
		}
	}
	if strings.Contains(result, `class="fit-index"`) || !strings.Contains(render("/settings"), i18n.Tf("ru", "fitness.completed", 1)) {
		t.Fatal("partial measurements shown as a complete score")
	}
	for _, url := range []string{"/test?from=settings", "/fitness?from=settings"} {
		if !strings.Contains(render(url), `href="/settings#assessment"`) {
			t.Fatalf("%s is missing the return link to the assessment in settings", url)
		}
	}
}
