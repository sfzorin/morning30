package app

import (
	"encoding/json"
	"io"
	"log"
	"mime"
	"net/http"
	"strings"
	"time"

	"morning30/internal/db"
	"morning30/internal/fitness"
)

// The fitness profile: "About you" answers, self-tests and the program they
// recommend. See internal/fitness for the scoring.

// FitnessProfile returns what the user told about themselves, with the figure
// setting as the sex and the age counted today from the year and month of
// birth; ok is false when they never filled it in.
func FitnessProfile(userID int64) (fitness.Profile, bool) {
	stored, ok, err := DB.FitnessProfile(userID)
	if err != nil {
		log.Printf("fitness profile %d: %v", userID, err)
	}
	sex := DB.GetSex(userID)
	return fitness.Profile{
		Child: stored.Child, Sex: sex, BirthYear: stored.BirthYear, BirthMonth: stored.BirthMonth,
		Height: stored.Height, Weight: stored.Weight,
		Concerns: fitness.ParseConcerns(stored.Concerns),
	}.Aged(time.Now()), ok
}

// SaveFitnessProfile stores the answers and sets the figure to match them.
// The age is not stored: it follows from the year and month of birth.
func SaveFitnessProfile(userID int64, p fitness.Profile) error {
	clamp := func(v, lo, hi int) int {
		if v < lo || v > hi {
			return 0
		}
		return v
	}
	year, month := p.BirthYear, p.BirthMonth
	if !fitness.ValidBirth(year, month, time.Now()) {
		year, month = 0, 0
	}
	return DB.SaveProfileFigure(userID, FigureFor(p.Sex, p.Child), &db.FitnessProfile{
		BirthYear: year, BirthMonth: month, Height: clamp(p.Height, 80, 250), Weight: clamp(p.Weight, 15, 300),
		Concerns: strings.Join(fitness.ParseConcerns(strings.Join(p.Concerns, ",")), ","),
	})
}

// FitnessScore is a stored test as the screens show it.
type FitnessScore struct {
	Index    int // the four exercises with the weight counted in
	HasIndex bool
	Level    string // low | fair | good | great
	Results  fitness.Results
}

// LatestFitness returns the newest attempt and the previous complete assessment.
// A saved attempt can have measurements and still have no index.
//
// The exercises are scored once, on the day of the test. The weight is not:
// the newest attempt counts the weight in the profile today, so the index
// follows the scale as the person's weight changes, and the previous one
// keeps the weight of its own day, so "was" stays what the person saw then.
func LatestFitness(userID int64) (latest, previous FitnessScore, hasLatest, hasPrevious bool) {
	tests, err := DB.FitnessSummary(userID)
	if err != nil || len(tests) == 0 {
		return
	}
	p, _ := FitnessProfile(userID)
	today := p.WeightPoints()
	score := func(t db.FitnessTest, newest bool) FitnessScore {
		s := FitnessScore{Results: fitness.Results{PushUps: t.PushUps, Squats: t.Squats, PlankSec: t.PlankSec, PullUps: t.PullUps}}
		if !p.HasAge() || s.Results.Count() != 4 {
			return s
		}
		exercises, weight := t.Score, t.WeightPoints
		if t.Score < 0 {
			// All four measurements were saved before the user supplied an age.
			index, _ := fitness.Index(p, s.Results)
			exercises, weight, err = DB.SetPendingFitnessScore(userID, t.ID, index, today)
			if err != nil {
				log.Printf("fitness score %d: %v", t.ID, err)
				return s
			}
		}
		if newest {
			weight = today
		}
		s.Index = fitness.WithWeight(exercises, weight)
		s.HasIndex = true
		s.Level = fitness.Level(s.Index)
		return s
	}
	latest, hasLatest = score(tests[0], true), true
	if len(tests) > 1 {
		previous = score(tests[1], false)
		hasPrevious = previous.HasIndex
	}
	return
}

// LatestFitnessIndex returns the most recent complete assessment with an index.
func LatestFitnessIndex(userID int64) (int, bool) {
	latest, previous, _, _ := LatestFitness(userID)
	if latest.HasIndex {
		return latest.Index, true
	}
	return previous.Index, previous.HasIndex
}

// RecordFitnessTest stores any measured exercise. The index is optional.
func RecordFitnessTest(userID int64, r fitness.Results) (index *int, saved bool, err error) {
	r = r.Clamp()
	if !r.Done() {
		return nil, false, nil
	}
	t := db.FitnessTest{PushUps: r.PushUps, Squats: r.Squats, PlankSec: r.PlankSec, PullUps: r.PullUps, Score: -1}
	p, _ := FitnessProfile(userID)
	if value, ok := fitness.Index(p, r); ok {
		t.Score, t.WeightPoints = value, p.WeightPoints()
		value = fitness.WithWeight(value, t.WeightPoints)
		index = &value
	}
	_, err = DB.AddFitnessTest(userID, t)
	return index, err == nil, err
}

// FitnessPlan is the program the profile and the latest test recommend.
func FitnessPlan(userID int64) fitness.Plan {
	p, _ := FitnessProfile(userID)
	index, has := LatestFitnessIndex(userID)
	return fitness.Recommend(p, index, has)
}

// ApplyFitnessPlan switches to the recommended program and sets its starting
// difficulty and rounds. The figure keeps what the person chose.
func ApplyFitnessPlan(userID int64, lang string) error {
	plan := FitnessPlan(userID)
	if err := selectReady(userID, plan.Program, lang, false); err != nil {
		return err
	}
	if err := DB.SetLevel(userID, plan.Level); err != nil {
		return err
	}
	return DB.SetRounds(userID, plan.Rounds)
}

// FitnessTestHTTP stores the results the self-test page sends:
// POST /api/fitness/test {"pushUps":12,"squats":34,"plankSec":72,"pullUps":-1}.
func FitnessTestHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	fail := func(status int, message string) {
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
	}
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		fail(http.StatusMethodNotAllowed, "method_not_allowed")
		return
	}
	if err := workoutOriginProtection.Check(r); err != nil {
		fail(http.StatusForbidden, "cross_origin")
		return
	}
	if mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mediaType != "application/json" {
		fail(http.StatusUnsupportedMediaType, "json_required")
		return
	}
	cookie, err := r.Cookie("session")
	if err != nil || cookie.Value == "" {
		fail(http.StatusUnauthorized, "sign_in_required")
		return
	}
	u, ok, err := DB.SessionUser(cookie.Value)
	if err != nil || !ok {
		fail(http.StatusUnauthorized, "sign_in_required")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1024)
	defer r.Body.Close()
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	var measurements struct {
		PushUps  *int `json:"pushUps"`
		Squats   *int `json:"squats"`
		PlankSec *int `json:"plankSec"`
		PullUps  *int `json:"pullUps"`
	}
	if err := dec.Decode(&measurements); err != nil || dec.Decode(new(any)) != io.EOF {
		fail(http.StatusBadRequest, "invalid_results")
		return
	}
	result := func(value *int) int {
		if value == nil {
			return -1
		}
		return *value
	}
	res := fitness.Results{PushUps: result(measurements.PushUps), Squats: result(measurements.Squats),
		PlankSec: result(measurements.PlankSec), PullUps: result(measurements.PullUps)}
	index, done, err := RecordFitnessTest(u.ID, res)
	if err != nil {
		log.Printf("fitness test %d: %v", u.ID, err)
		fail(http.StatusInternalServerError, "save_failed")
		return
	}
	if !done {
		fail(http.StatusBadRequest, "no_results")
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]*int{"index": index})
}
