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
	post(`{"pushUps":16,"squats":32,"plankSec":70,"pullUps":5}`, 200, `{"index":null}`)
	if _, ok := LatestFitnessIndex(u.ID); ok {
		t.Fatal("unknown age produced an index")
	}
	if err := SaveFitnessProfile(u.ID, fitness.Profile{Age: 41, Sex: "m"}); err != nil {
		t.Fatal(err)
	}
	if index, ok := LatestFitnessIndex(u.ID); !ok || index != 50 {
		t.Fatalf("filling in age after all four exercises = %d, %v; want 50, true", index, ok)
	}
	if err := SaveFitnessProfile(u.ID, fitness.Profile{Age: 25, Sex: "m"}); err != nil {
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
	if err := SaveFitnessProfile(u.ID, fitness.Profile{Age: 41, Sex: "m"}); err != nil {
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
	add(db.FitnessTest{PushUps: 16, Squats: 32, PlankSec: 70, PullUps: 5, Score: 50})
	latest, previous, _, hasPrevious = LatestFitness(u.ID)
	if !latest.HasIndex || latest.Index != 50 || !hasPrevious || previous.Index != 34 {
		t.Fatalf("comparison included an incomplete attempt: %+v, %+v", latest, previous)
	}
}
