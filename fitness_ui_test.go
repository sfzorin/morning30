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
	if !strings.Contains(result, `class="settings-card fit-total`) || !strings.Contains(result, "<h2>"+i18n.T("ru", "fitness.index_name")+"</h2>") || !strings.Contains(result, `class="c-red" style="--at:`) || !strings.Contains(result, ">34<") || strings.Contains(result, i18n.T("ru", "fitness.level_low")) {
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
	// Two tests: the index and each exercise open into their history. One
	// weight entered is no history yet.
	if strings.Count(result, `fit-hist"`) != 5 || strings.Count(result, `class="fit-chart"`) != 5 || strings.Count(result, `class="pt last"`) != 5 {
		t.Fatal("the index and each exercise should open into a chart of both tests")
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

func TestHomeOffersTheTestAfterTheThirtiethDay(t *testing.T) {
	database, err := db.Open(filepath.Join(t.TempDir(), "cycle-ui.db"))
	if err != nil {
		t.Fatal(err)
	}
	previous := app.DB
	app.DB = database
	t.Cleanup(func() { app.DB = previous; database.Close() })
	guest, err := database.CreateGuest("guest:cycle-ui", "ru")
	if err != nil {
		t.Fatal(err)
	}
	handler := doors.NewApp(func(_ context.Context, _ doors.Request) App {
		return App{auth: doors.NewSource(app.SessionFromUser(guest))}
	})
	t.Cleanup(func() { handler.Drain(nil) })
	home := func() string {
		t.Helper()
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
		if w.Code != 200 {
			t.Fatalf("home returned HTTP %d", w.Code)
		}
		return w.Body.String()
	}
	done := i18n.T("ru", "home.cycle_done")
	if strings.Contains(home(), done) {
		t.Fatal("a newcomer is offered the end of a cycle")
	}
	if err := database.CompleteCycleDay(guest.ID, 29, 30); err != nil {
		t.Fatal(err)
	}
	finished := time.Now().Add(-time.Minute).UTC()
	if _, err := database.CompleteWorkout(context.Background(), db.WorkoutCompletion{
		EventID: "day-30", UserID: guest.ID, Day: 30, Position: 29,
		CompletedAt: finished.Format(time.RFC3339Nano), CompletedOn: finished.Format("2006-01-02"),
	}); err != nil {
		t.Fatal(err)
	}
	page := home()
	for _, want := range []string{done, i18n.T("ru", "home.cycle_test"), `href="/test"`, i18n.Tf("ru", "home.start_cycle", 2)} {
		if !strings.Contains(page, want) {
			t.Fatalf("home after day 30 is missing %q", want)
		}
	}
	if _, err := database.AddFitnessTest(guest.ID, db.FitnessTest{PushUps: 10, Squats: 12, PlankSec: 40, PullUps: 1, Score: -1}); err != nil {
		t.Fatal(err)
	}
	if page := home(); strings.Contains(page, done) || !strings.Contains(page, i18n.Tf("ru", "fmt.day", 1)) {
		t.Fatal("after the test home should be back on day 1")
	}
}

func TestWeightHistoryOpensUnderTheWeightRow(t *testing.T) {
	database, err := db.Open(filepath.Join(t.TempDir(), "weight-ui.db"))
	if err != nil {
		t.Fatal(err)
	}
	previous := app.DB
	app.DB = database
	t.Cleanup(func() { app.DB = previous; database.Close() })
	guest, err := database.CreateGuest("guest:weight-ui", "ru")
	if err != nil {
		t.Fatal(err)
	}
	handler := doors.NewApp(func(_ context.Context, _ doors.Request) App {
		return App{auth: doors.NewSource(app.SessionFromUser(guest))}
	})
	t.Cleanup(func() { handler.Drain(nil) })
	ctx := context.Background()
	profile := fitness.Profile{BirthYear: time.Now().Year() - 40, Sex: "m", Height: 180, Weight: 90}
	if err := app.SaveFitnessProfile(guest.ID, profile); err != nil {
		t.Fatal(err)
	}
	// Saving the same weight again adds nothing; a new one replaces the day's.
	if err := app.SaveFitnessProfile(guest.ID, profile); err != nil {
		t.Fatal(err)
	}
	if log, _ := database.WeightLog(ctx, guest.ID); len(log) != 1 || log[0].Kg != 90 {
		t.Fatalf("weight log after the first weight = %v", log)
	}
	if err := database.LogWeight(ctx, guest.ID, db.WeightEntry{On: time.Now().AddDate(0, -2, 0).Format(time.DateOnly), Kg: 96}); err != nil {
		t.Fatal(err)
	}
	if _, err := database.AddFitnessTest(guest.ID, db.FitnessTest{PushUps: 12, Squats: 15, PlankSec: 60, PullUps: 3, Score: 40}); err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest("GET", "/fitness", nil))
	page := w.Body.String()
	// One test: only the weight has a history, from 96 kg two months ago to 90 today.
	if strings.Count(page, `class="fit-chart"`) != 1 || !strings.Contains(page, ">96 кг<") || !strings.Contains(page, `class="pt last"`) {
		t.Fatal("the weight row should open into the weights entered")
	}
}
