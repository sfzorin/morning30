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
	Score                              int // -1 when no overall index was recorded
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
	return saveFitnessProfile(d.sql, userID, p)
}

func saveFitnessProfile(conn interface {
	Exec(string, ...any) (sql.Result, error)
}, userID int64, p FitnessProfile) error {
	_, err := conn.Exec(`INSERT INTO fitness_profiles (user_id, child, age, height_cm, weight_kg, concerns, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(user_id) DO UPDATE SET child = excluded.child, age = excluded.age, height_cm = excluded.height_cm,
			weight_kg = excluded.weight_kg, concerns = excluded.concerns, updated_at = excluded.updated_at`,
		userID, p.Child, p.Age, p.Height, p.Weight, strings.TrimSpace(p.Concerns), time.Now().UTC().Format(time.RFC3339))
	return err
}

// SaveProfileFigure keeps the selected figure and the audience used by the coach
// in one transaction. An explicit figure-only update preserves measurements.
func (d *DB) SaveProfileFigure(userID int64, figure string, measurements *FitnessProfile) error {
	tx, err := d.sql.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	child := figure == "b" || figure == "g"
	if measurements != nil {
		p := *measurements
		p.Child = child
		err = saveFitnessProfile(tx, userID, p)
	} else {
		_, err = tx.Exec(`INSERT INTO fitness_profiles (user_id, child, updated_at) VALUES (?, ?, ?)
			ON CONFLICT(user_id) DO UPDATE SET child = excluded.child, updated_at = excluded.updated_at`,
			userID, child, time.Now().UTC().Format(time.RFC3339))
	}
	if err != nil {
		return err
	}
	if _, err = tx.Exec(`UPDATE users SET sex = ? WHERE id = ?`, NormalizeSex(figure), userID); err != nil {
		return err
	}
	return tx.Commit()
}

// SetDefaultFigure changes the course illustration only until a profile is saved.
func (d *DB) SetDefaultFigure(userID int64, male, female string) error {
	_, err := d.sql.Exec(`UPDATE users SET sex = CASE WHEN sex IN ('f','g') THEN ? ELSE ? END WHERE id = ?
		AND NOT EXISTS (SELECT 1 FROM fitness_profiles WHERE user_id = users.id)`, female, male, userID)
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

// SetPendingFitnessScore keeps the first index calculated once the age is known.
// Concurrent views of the same attempt receive the same stored index.
func (d *DB) SetPendingFitnessScore(userID, testID int64, score int) (int, error) {
	err := d.sql.QueryRow(`UPDATE fitness_tests SET score = CASE WHEN score < 0 THEN ? ELSE score END
		WHERE user_id = ? AND id = ? RETURNING score`, score, userID, testID).Scan(&score)
	return score, err
}

// Older releases recorded a numeric index even for a skipped exercise.
const fitnessTestColumns = `SELECT id, push_ups, squats, plank_sec, pull_ups,
	CASE WHEN min(push_ups, squats, plank_sec, pull_ups) >= 0 THEN score ELSE -1 END, taken_at
	FROM fitness_tests`

// FitnessTests returns the user's latest self-tests, newest first.
func (d *DB) FitnessTests(userID int64, limit int) ([]FitnessTest, error) {
	return d.fitnessTests(fitnessTestColumns+` WHERE user_id = ? ORDER BY id DESC LIMIT ?`, userID, limit)
}

// FitnessSummary returns the latest attempt and the most recent earlier attempt
// with all four measurements. Both come from the same snapshot.
func (d *DB) FitnessSummary(userID int64) ([]FitnessTest, error) {
	return d.fitnessTests(fitnessTestColumns+` WHERE user_id = ? AND (
		id = (SELECT max(id) FROM fitness_tests WHERE user_id = ?)
		OR min(push_ups, squats, plank_sec, pull_ups) >= 0
	) ORDER BY id DESC LIMIT 2`, userID, userID)
}

func (d *DB) fitnessTests(query string, args ...any) ([]FitnessTest, error) {
	rows, err := d.sql.Query(query, args...)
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
