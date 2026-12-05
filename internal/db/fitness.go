package db

import (
	"database/sql"
	"errors"
	"strings"
	"time"
)

// FitnessProfile is the stored "About you" answers.
type FitnessProfile struct {
	Child    bool
	Age      int
	Height   int // cm
	Weight   int // kg
	Concerns string
}

// WorkoutAudience reads the active program's source and the profile that will
// use it. A guest without a profile or a selected program still has a user row.
func (d *DB) WorkoutAudience(userID int64) (source string, child bool, age int, err error) {
	err = d.sql.QueryRow(`SELECT COALESCE(p.source, ''), COALESCE(f.child != 0, 0), COALESCE(f.age, 0)
		FROM users u
		LEFT JOIN selected_programs p ON p.id = u.current_selected AND p.user_id = u.id
		LEFT JOIN fitness_profiles f ON f.user_id = u.id
		WHERE u.id = ?`, userID).Scan(&source, &child, &age)
	return
}

// FitnessTest is one stored self-test.
type FitnessTest struct {
	ID                                 int64
	PushUps, Squats, PlankSec, PullUps int
	Score                              int
	TakenAt                            time.Time
}

// FitnessProfile returns the user's answers; ok is false when there are none.
func (d *DB) FitnessProfile(userID int64) (p FitnessProfile, ok bool, err error) {
	var child int
	err = d.sql.QueryRow(`SELECT child, age, height_cm, weight_kg, concerns FROM fitness_profiles WHERE user_id = ?`, userID).
		Scan(&child, &p.Age, &p.Height, &p.Weight, &p.Concerns)
	if errors.Is(err, sql.ErrNoRows) {
		return FitnessProfile{}, false, nil
	}
	if err != nil {
		return FitnessProfile{}, false, err
	}
	p.Child = child != 0
	return p, true, nil
}

// SaveFitnessProfile stores the user's answers, replacing earlier ones.
func (d *DB) SaveFitnessProfile(userID int64, p FitnessProfile) error {
	child := 0
	if p.Child {
		child = 1
	}
	_, err := d.sql.Exec(`INSERT INTO fitness_profiles (user_id, child, age, height_cm, weight_kg, concerns, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(user_id) DO UPDATE SET child = excluded.child, age = excluded.age, height_cm = excluded.height_cm,
			weight_kg = excluded.weight_kg, concerns = excluded.concerns, updated_at = excluded.updated_at`,
		userID, child, p.Age, p.Height, p.Weight, strings.TrimSpace(p.Concerns), time.Now().UTC().Format(time.RFC3339))
	return err
}

// SetMissingFitnessAge records the first age supplied for a non-child profile.
func (d *DB) SetMissingFitnessAge(userID int64, age int) error {
	if age < 3 || age > 110 {
		return errors.New("fitness age must be between 3 and 110")
	}
	_, err := d.sql.Exec(`INSERT INTO fitness_profiles (user_id, age, updated_at) VALUES (?, ?, ?)
		ON CONFLICT(user_id) DO UPDATE SET age = excluded.age, updated_at = excluded.updated_at
		WHERE fitness_profiles.age = 0 AND NOT fitness_profiles.child`,
		userID, age, time.Now().UTC().Format(time.RFC3339))
	return err
}

// AddFitnessTest stores a self-test and returns its id.
func (d *DB) AddFitnessTest(userID int64, t FitnessTest) (int64, error) {
	res, err := d.sql.Exec(`INSERT INTO fitness_tests (user_id, push_ups, squats, plank_sec, pull_ups, score, taken_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		userID, t.PushUps, t.Squats, t.PlankSec, t.PullUps, t.Score, time.Now().UTC().Format(time.RFC3339))
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// FitnessTests returns the user's latest self-tests, newest first.
func (d *DB) FitnessTests(userID int64, limit int) ([]FitnessTest, error) {
	rows, err := d.sql.Query(`SELECT id, push_ups, squats, plank_sec, pull_ups, score, taken_at FROM fitness_tests
		WHERE user_id = ? ORDER BY id DESC LIMIT ?`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []FitnessTest
	for rows.Next() {
		var t FitnessTest
		var at string
		if err := rows.Scan(&t.ID, &t.PushUps, &t.Squats, &t.PlankSec, &t.PullUps, &t.Score, &at); err != nil {
			return nil, err
		}
		t.TakenAt, _ = time.Parse(time.RFC3339, at)
		out = append(out, t)
	}
	return out, rows.Err()
}
