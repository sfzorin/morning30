package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"morning30/internal/db"
	"morning30/internal/fitness"
)

func TestFitnessHTTPPreservesMissingMeasurements(t *testing.T) {
	d := openAppDB(t)
	u, err := d.CreateGuest("fitness@example.test", "en")
	if err != nil {
		t.Fatal(err)
	}
	if err := d.CreateSession("test-session", u.ID, time.Hour); err != nil {
		t.Fatal(err)
	}
	post := func(body string, status int, want string) {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, "/api/fitness/test", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(&http.Cookie{Name: "session", Value: "test-session"})
		w := httptest.NewRecorder()
		FitnessTestHTTP(w, req)
		if w.Code != status || strings.TrimSpace(w.Body.String()) != want {
			t.Fatalf("POST %s = %d %s, want %d %s", body, w.Code, w.Body, status, want)
		}
	}
	for _, body := range []string{`{}`, `{"plankSec":null}`, `{"pushUps":-1,"squats":-1,"plankSec":-1,"pullUps":-1}`} {
		post(body, 400, `{"error":"no_results"}`)
	}
	post(`{"squats":5,"typo":0}`, 400, `{"error":"invalid_results"}`)
	if _, _, has, _ := LatestFitness(u.ID); has {
		t.Fatal("empty or invalid submission created an attempt")
	}
	post(`{"squats":0,"plankSec":null}`, 200, `{"index":null}`)
	latest, _, has, hasPrev := LatestFitness(u.ID)
	if !has || hasPrev || latest.HasIndex || latest.Results != (fitness.Results{PushUps: -1, Squats: 0, PlankSec: -1, PullUps: -1}) {
		t.Fatalf("partially filled form = %+v, has=%v hasPrevious=%v", latest, has, hasPrev)
	}
	post(`{"pushUps":16,"squats":17,"plankSec":70,"pullUps":5}`, 200, `{"index":null}`)
	if _, ok := LatestFitnessIndex(u.ID); ok {
		t.Fatal("unknown age produced an index")
	}
	if err := SaveFitnessProfile(u.ID, fitness.Profile{BirthYear: time.Now().Year() - 41, Sex: "m"}); err != nil {
		t.Fatal(err)
	}
	if index, ok := LatestFitnessIndex(u.ID); !ok || index != 50 {
		t.Fatalf("filling in age after all four exercises = %d, %v; want 50, true", index, ok)
	}
	if err := SaveFitnessProfile(u.ID, fitness.Profile{BirthYear: time.Now().Year() - 25, Sex: "m"}); err != nil {
		t.Fatal(err)
	}
	if index, ok := LatestFitnessIndex(u.ID); !ok || index != 50 {
		t.Fatalf("changing the profile recalculated a historical index: %d, %v", index, ok)
	}
	post(`{"pushUps":0,"squats":0,"plankSec":0,"pullUps":0}`, 200, `{"index":0}`)
	latest, previous, _, hasPrev := LatestFitness(u.ID)
	if !latest.HasIndex || latest.Index != 0 || !hasPrev || previous.Index != 50 {
		t.Fatalf("measured zeros or prior complete result lost: %+v, %+v", latest, previous)
	}
}

func TestLatestCompleteFitnessSurvivesPartialAttempts(t *testing.T) {
	d := openAppDB(t)
	u, err := d.CreateGuest("fitness@example.test", "en")
	if err != nil {
		t.Fatal(err)
	}
	if err := SaveFitnessProfile(u.ID, fitness.Profile{BirthYear: time.Now().Year() - 41, Sex: "m"}); err != nil {
		t.Fatal(err)
	}
	partial := db.FitnessTest{PushUps: -1, Squats: 150, PlankSec: -1, PullUps: -1, Score: 100}
	add := func(row db.FitnessTest) {
		t.Helper()
		if _, err := d.AddFitnessTest(u.ID, row); err != nil {
			t.Fatal(err)
		}
	}
	add(partial)
	if _, ok := LatestFitnessIndex(u.ID); ok || FitnessPlan(u.ID).Level != 0 {
		t.Fatal("a legacy partial score changed the initial training plan")
	}
	add(db.FitnessTest{PushUps: 8, Squats: 22, PlankSec: 54, PullUps: 4, Score: 34})
	for range 3 {
		add(partial)
	}
	latest, previous, has, hasPrevious := LatestFitness(u.ID)
	if !has || latest.HasIndex || latest.Level != "" || !hasPrevious || !previous.HasIndex || previous.Index != 34 {
		t.Fatalf("partial attempt and prior complete one = %+v, %+v", latest, previous)
	}
	if index, ok := LatestFitnessIndex(u.ID); !ok || index != 34 || FitnessPlan(u.ID).Level != -2 {
		t.Fatalf("recommendation lost last full index: %d, %v", index, ok)
	}
	add(db.FitnessTest{PushUps: 16, Squats: 17, PlankSec: 70, PullUps: 5, Score: 50})
	latest, previous, _, hasPrevious = LatestFitness(u.ID)
	if !latest.HasIndex || latest.Index != 50 || !hasPrevious || previous.Index != 34 {
		t.Fatalf("comparison included an incomplete attempt: %+v, %+v", latest, previous)
	}
}

// The weight is counted into the index: the newest test with today's weight,
// so the score follows the person's weight; an earlier one with the weight of
// its own day, so "was" stays what the person saw then.
func TestWeightCountsInTheIndex(t *testing.T) {
	d := openAppDB(t)
	u, err := d.CreateGuest("weight@example.test", "en")
	if err != nil {
		t.Fatal(err)
	}
	born := time.Now().Year() - 41
	profile := func(weight int) {
		t.Helper()
		if err := SaveFitnessProfile(u.ID, fitness.Profile{BirthYear: born, Sex: "m", Height: 175, Weight: weight}); err != nil {
			t.Fatal(err)
		}
	}
	test := fitness.Results{PushUps: 16, Squats: 17, PlankSec: 70, PullUps: 5} // 50 for a man of 41

	profile(100) // red zone: 10 points
	if index, saved, err := RecordFitnessTest(u.ID, test); err != nil || !saved || index == nil || *index != 40 {
		t.Fatalf("test at 100 kg = %v, %v, %v; want 40", index, saved, err)
	}
	profile(84) // yellow zone: 2 points
	latest, _, _, _ := LatestFitness(u.ID)
	if latest.Index != 48 || latest.Level != "fair" {
		t.Fatalf("after losing weight the index is %+v; want 48", latest)
	}
	profile(72) // green zone
	if index, _ := LatestFitnessIndex(u.ID); index != 50 {
		t.Fatalf("in the green zone the index is %d; want 50", index)
	}
	if plan := FitnessPlan(u.ID); plan.Level != 0 {
		t.Fatalf("plan for 50 = %+v", plan)
	}

	// A new test at 72 kg: the earlier one keeps the 10 points of its day.
	if index, _, _ := RecordFitnessTest(u.ID, test); index == nil || *index != 50 {
		t.Fatalf("second test = %v; want 50", index)
	}
	latest, previous, _, hasPrevious := LatestFitness(u.ID)
	if latest.Index != 50 || !hasPrevious || previous.Index != 40 {
		t.Fatalf("latest %+v, previous %+v; want 50, was 40", latest, previous)
	}

	// Without a weight nothing is taken off.
	profile(0)
	if index, _ := LatestFitnessIndex(u.ID); index != 50 {
		t.Fatalf("without a weight the index is %d; want 50", index)
	}
}

// A test taken before the year of birth was known gets its score, and the
// weight of the day it is scored, when the year is given.
func TestPendingScoreKeepsTheWeight(t *testing.T) {
	d := openAppDB(t)
	u, err := d.CreateGuest("pending-weight@example.test", "en")
	if err != nil {
		t.Fatal(err)
	}
	if err := SaveFitnessProfile(u.ID, fitness.Profile{Sex: "m", Height: 175, Weight: 100}); err != nil {
		t.Fatal(err)
	}
	if index, saved, _ := RecordFitnessTest(u.ID, fitness.Results{PushUps: 16, Squats: 17, PlankSec: 70, PullUps: 5}); index != nil || !saved {
		t.Fatalf("a test without a year of birth = %v, %v", index, saved)
	}
	if err := SaveFitnessProfile(u.ID, fitness.Profile{BirthYear: time.Now().Year() - 41, Sex: "m", Height: 175, Weight: 100}); err != nil {
		t.Fatal(err)
	}
	if index, ok := LatestFitnessIndex(u.ID); !ok || index != 40 {
		t.Fatalf("pending score = %d, %v; want 40", index, ok)
	}
	tests, err := d.FitnessTests(u.ID, 1)
	if err != nil || len(tests) != 1 || tests[0].Score != 50 || tests[0].WeightPoints != 10 {
		t.Fatalf("stored test = %+v, %v; want 50 and 10 points", tests, err)
	}
}

// A year that makes the person younger than 3 or older than 110 is not kept.
func TestSaveFitnessProfileDropsImpossibleBirth(t *testing.T) {
	d := openAppDB(t)
	u, err := d.CreateGuest("birth@example.test", "en")
	if err != nil {
		t.Fatal(err)
	}
	year := time.Now().Year()
	for _, born := range [][2]int{{year - 1, 5}, {year - 120, 1}, {year - 30, 13}} {
		if err := SaveFitnessProfile(u.ID, fitness.Profile{BirthYear: born[0], BirthMonth: born[1], Sex: "m"}); err != nil {
			t.Fatal(err)
		}
		if p, _ := FitnessProfile(u.ID); p.BirthYear != 0 || p.BirthMonth != 0 || p.Age != 0 {
			t.Fatalf("born %v kept as %+v", born, p)
		}
	}
	if err := SaveFitnessProfile(u.ID, fitness.Profile{BirthYear: year - 8, BirthMonth: 1, Sex: "g", Child: true}); err != nil {
		t.Fatal(err)
	}
	if p, _ := FitnessProfile(u.ID); p.Age != 8 || p.Months != 8*12+int(time.Now().Month())-1 || !p.Child {
		t.Fatalf("a girl born in January %d = %+v", year-8, p)
	}
}
