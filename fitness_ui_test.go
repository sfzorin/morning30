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
		for _, want := range []string{`id="profile"`, `name="birth_year"`, `name="birth_month"`, `name="height"`, `name="weight"`, `id="assessment"`} {
			if !strings.Contains(page, want) {
				t.Fatalf("settings missing %q", want)
			}
		}
		// Before the first test the button starts it; after, it opens the
		// result, which has the way into the test.
		start := strings.Contains(page, `href="/test?from=settings"`) && strings.Contains(page, i18n.T("ru", "fitness.retest"))
		details := strings.Contains(page, i18n.T("ru", "fitness.details"))
		if start == hasScore || details != hasScore {
			t.Fatalf("with a score %t the button should be the details, without it the test", hasScore)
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
	if err := app.SaveFitnessProfile(guest.ID, fitness.Profile{BirthYear: time.Now().Year() - 37, Sex: "m"}); err != nil {
		t.Fatal(err)
	}
	if _, err := database.AddFitnessTest(guest.ID, db.FitnessTest{PushUps: 12, Squats: 20, PlankSec: 30, PullUps: 2, Score: 34}); err != nil {
		t.Fatal(err)
	}
	check(true)
	result := render("/fitness")
	// The index, named, on the same scale as in settings, with no level written.
	if !strings.Contains(result, `class="settings-card fit-total"`) || !strings.Contains(result, "<h2>"+i18n.T("ru", "fitness.index_name")+"</h2>") || !strings.Contains(result, `class="c-red" style="--at:`) || !strings.Contains(result, ">34<") || strings.Contains(result, i18n.T("ru", "fitness.level_low")) {
		t.Fatal("complete score missing from results")
	}
	// Without a height and a weight the weight row leads to where they are entered.
	// The index and the four exercises have their scales; the weight has none.
	if !strings.Contains(result, i18n.T("ru", "fitness.set_body")) || strings.Count(result, `class="fit-zones"`) != 5 {
		t.Fatal("the weight row should ask for the height and weight")
	}
	// With them, the scale shows the zone and the borders for the person's height, and the index counts the weight.
	if err := app.SaveFitnessProfile(guest.ID, fitness.Profile{BirthYear: time.Now().Year() - 37, Sex: "m", Height: 175, Weight: 100}); err != nil {
		t.Fatal(err)
	}
	result = render("/fitness")
	for _, want := range []string{">24<", `class="fit-zones"`, `class="fit-zone red on"`, ">49<", ">57<", ">77<", ">92 кг<", ">100 кг<"} {
		if !strings.Contains(result, want) {
			t.Fatalf("result with weight is missing %q", want)
		}
	}
	// Four zones for the index and each exercise and five for the weight, one
	// lit on each scale.
	if strings.Count(result, `class="fit-zone `) != 5*4+5 || strings.Count(result, " on\"") != 6 || strings.Contains(result, i18n.T("ru", "fitness.set_body")) {
		t.Fatal("each scale should have its zones with one of them lit")
	}
	// The page offers no program.
	if strings.Contains(result, i18n.T("ru", "home.start")) {
		t.Fatal("the program offer should be gone")
	}
	if err := app.SaveFitnessProfile(guest.ID, fitness.Profile{BirthYear: time.Now().Year() - 37, Sex: "m"}); err != nil {
		t.Fatal(err)
	}
	if _, err := database.AddFitnessTest(guest.ID, db.FitnessTest{PushUps: -1, Squats: -1, PlankSec: 180, PullUps: -1, Score: 100}); err != nil {
		t.Fatal(err)
	}
	result = render("/fitness")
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
