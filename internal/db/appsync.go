package db

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"strings"
	"time"
)

// Synchronisation with the phone apps. The apps work offline and keep their
// own copy of the account; when they reach the server they send what changed
// on the phone and take the account back whole.
//
// Every piece the user can change on either side — the name, the language,
// the voice cues, "About you" and the programs — is a unit with a clock: the
// moment it last changed. The site's own changes set the clocks through
// triggers, so no handler has to remember them; a change from the phone wins
// only when it was made later than the last change on the server.
//
// Progress is not a unit. Workouts arrive as receipts (CompleteWorkout) and
// move the cycle on the server exactly as they did on the phone; positions are
// therefore never copied from the phone, except into an empty account.

// Sync units.
const (
	UnitName     = "name"
	UnitLang     = "lang"
	UnitVoice    = "voice"
	UnitProfile  = "profile"
	UnitPrograms = "programs"
)

// nowMillis is SQLite's current time in Unix milliseconds.
const nowMillis = `CAST((julianday('now') - 2440587.5) * 86400000 AS INTEGER)`

func stamp(trigger, event, table, unit, when string) string {
	if when != "" {
		when = " WHEN " + when
	}
	return `CREATE TRIGGER IF NOT EXISTS ` + trigger + ` AFTER ` + event + ` ON ` + table + when + `
		BEGIN INSERT INTO sync_clocks (user_id, unit, changed_at) VALUES (` +
		map[bool]string{true: "OLD", false: "NEW"}[event == "DELETE"] + `.` +
		map[bool]string{true: "id", false: "user_id"}[table == "users"] + `, '` + unit + `', ` + nowMillis + `)
		ON CONFLICT(user_id, unit) DO UPDATE SET changed_at = excluded.changed_at; END`
}

// changed is a WHEN clause true when any of the columns differs.
func changed(cols ...string) string {
	parts := make([]string, len(cols))
	for i, c := range cols {
		parts[i] = "OLD." + c + " IS NOT NEW." + c
	}
	return strings.Join(parts, " OR ")
}

func (d *DB) migrateAppSync() error {
	programCols := []string{"program_json", "active_program", "current_selected", "level", "main_rounds",
		"rest_warmup", "rest_seconds", "rest_cooldown", "custom_exercises"}
	rowCols := []string{"source", "name", "program_json", "level", "rounds", "rest_warmup", "rest_main", "rest_cooldown"}
	for _, stmt := range []string{
		`CREATE TABLE IF NOT EXISTS sync_clocks (
			user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			unit TEXT NOT NULL,
			changed_at INTEGER NOT NULL,
			PRIMARY KEY (user_id, unit)
		)`,
		// One-time codes that carry a signed-in browser over into the app.
		`CREATE TABLE IF NOT EXISTS app_handoffs (
			code_hash BLOB PRIMARY KEY,
			challenge TEXT NOT NULL,
			user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			expires_at INTEGER NOT NULL
		)`,
		stamp("sync_name", "UPDATE OF name", "users", UnitName, changed("name")),
		stamp("sync_lang", "UPDATE OF lang", "users", UnitLang, changed("lang")),
		stamp("sync_voice", "UPDATE OF voice_mode", "users", UnitVoice, changed("voice_mode")),
		stamp("sync_figure", "UPDATE OF sex", "users", UnitProfile, changed("sex")),
		stamp("sync_slot", "UPDATE OF "+strings.Join(programCols, ", "), "users", UnitPrograms, changed(programCols...)),
		stamp("sync_rows_insert", "INSERT", "selected_programs", UnitPrograms, ""),
		// A row removed with its whole account leaves no clock behind.
		`DROP TRIGGER IF EXISTS sync_rows_delete`,
		stamp("sync_rows_delete", "DELETE", "selected_programs", UnitPrograms,
			"EXISTS (SELECT 1 FROM users WHERE id = OLD.user_id)"),
		stamp("sync_rows_update", "UPDATE OF "+strings.Join(rowCols, ", "), "selected_programs", UnitPrograms, changed(rowCols...)),
		stamp("sync_profile_insert", "INSERT", "fitness_profiles", UnitProfile, ""),
		stamp("sync_profile_update", "UPDATE", "fitness_profiles", UnitProfile, ""),
	} {
		if _, err := d.sql.Exec(stmt); err != nil {
			return err
		}
	}
	// A test taken on a phone keeps the phone's id, so sending it twice stores it once.
	if _, err := d.sql.Exec(`ALTER TABLE fitness_tests ADD COLUMN client_id TEXT`); err != nil &&
		!strings.Contains(err.Error(), "duplicate column") {
		return err
	}
	_, err := d.sql.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS idx_fitness_tests_client ON fitness_tests(user_id, client_id)
		WHERE client_id IS NOT NULL`)
	return err
}

// ---- the account as the app sees it ----------------------------------------

// AppAccount says how the user signs in.
type AppAccount struct {
	Email  string `json:"email"`
	Guest  bool   `json:"guest"`
	Google bool   `json:"google"`
	Apple  bool   `json:"apple"`
}

// AppProfile is "About you" with the figure the exercises show.
type AppProfile struct {
	Saved      bool   `json:"saved"`
	Figure     string `json:"figure"`
	BirthYear  int    `json:"birthYear"`
	BirthMonth int    `json:"birthMonth"`
	Height     int    `json:"height"`
	Weight     int    `json:"weight"`
	Concerns   string `json:"concerns"`
}

// AppProgramRow is one selected program as stored. The current one's program
// and settings live in the slot (AppPrograms) and may be newer than its row.
type AppProgramRow struct {
	ID           int64  `json:"id"`
	Source       string `json:"source"`
	Name         string `json:"name"`
	Program      string `json:"program"`
	Position     int    `json:"position"`
	AddedAt      string `json:"addedAt"`
	Level        int    `json:"level"`
	Rounds       int    `json:"rounds"`
	RestWarmup   *int   `json:"restWarmup"`
	RestMain     *int   `json:"restMain"`
	RestCooldown *int   `json:"restCooldown"`
}

// AppPrograms is the active slot and the selected programs.
type AppPrograms struct {
	Current      int64           `json:"current"` // row in the slot, 0 for the plain morning workout
	Program      string          `json:"program"` // the slot's program, "" for the plain morning workout
	Position     int             `json:"position"`
	Level        int             `json:"level"`
	Rounds       int             `json:"rounds"`
	RestWarmup   int             `json:"restWarmup"`
	RestMain     int             `json:"restMain"`
	RestCooldown int             `json:"restCooldown"`
	Rows         []AppProgramRow `json:"rows"`
}

// AppTest is a self-test. Tests taken on the site get an id of their own.
type AppTest struct {
	ID           string `json:"id"`
	PushUps      int    `json:"pushUps"`
	Squats       int    `json:"squats"`
	PlankSec     int    `json:"plankSec"`
	PullUps      int    `json:"pullUps"`
	Score        int    `json:"score"`
	WeightPoints int    `json:"weightPoints"`
	TakenAt      string `json:"takenAt"`
}

// AppState is the whole account the app keeps.
type AppState struct {
	Account   AppAccount  `json:"account"`
	Name      string      `json:"name"`
	Lang      string      `json:"lang"`
	VoiceMode string      `json:"voiceMode"`
	Profile   AppProfile  `json:"profile"`
	Programs  AppPrograms `json:"programs"`
	Activity  []string    `json:"activity"`
	Tests     []AppTest   `json:"tests"`
	// Every weight entered, oldest first.
	Weights []WeightEntry `json:"weights"`
	// Nothing done yet: no workout, test, profile or program of the user's.
	Empty bool `json:"empty"`
}

// AppState reads the user's account.
func (d *DB) AppState(ctx context.Context, userID int64) (AppState, error) {
	var s AppState
	var email string
	var guest int
	p := &s.Programs
	err := d.sql.QueryRowContext(ctx, `SELECT email, is_guest, name, lang, voice_mode, sex, current_selected, program_json,
		position, level, main_rounds, rest_warmup, rest_seconds, rest_cooldown,
		EXISTS (SELECT 1 FROM google_identities WHERE user_id = users.id),
		EXISTS (SELECT 1 FROM apple_identities WHERE user_id = users.id)
		FROM users WHERE id = ?`, userID).Scan(&email, &guest, &s.Name, &s.Lang, &s.VoiceMode, &s.Profile.Figure,
		&p.Current, &p.Program, &p.Position, &p.Level, &p.Rounds, &p.RestWarmup, &p.RestMain, &p.RestCooldown,
		&s.Account.Google, &s.Account.Apple)
	if err != nil {
		return s, err
	}
	s.Account.Guest = guest != 0
	if !s.Account.Guest && !strings.HasPrefix(email, "apple:") {
		s.Account.Email = email
	}
	s.Profile.Figure = NormalizeSex(s.Profile.Figure)
	var child int
	err = d.sql.QueryRowContext(ctx, `SELECT child, birth_year, birth_month, height_cm, weight_kg, concerns
		FROM fitness_profiles WHERE user_id = ?`, userID).Scan(&child, &s.Profile.BirthYear, &s.Profile.BirthMonth,
		&s.Profile.Height, &s.Profile.Weight, &s.Profile.Concerns)
	switch {
	case errors.Is(err, sql.ErrNoRows):
	case err != nil:
		return s, err
	default:
		s.Profile.Saved = true
	}

	rows, err := d.sql.QueryContext(ctx, `SELECT id, source, name, program_json, position, added_at, level, rounds,
		rest_warmup, rest_main, rest_cooldown FROM selected_programs WHERE user_id = ? ORDER BY id`, userID)
	if err != nil {
		return s, err
	}
	p.Rows = []AppProgramRow{}
	for rows.Next() {
		var r AppProgramRow
		var warm, main, cool sql.NullInt64
		if err := rows.Scan(&r.ID, &r.Source, &r.Name, &r.Program, &r.Position, &r.AddedAt, &r.Level, &r.Rounds,
			&warm, &main, &cool); err != nil {
			rows.Close()
			return s, err
		}
		r.RestWarmup, r.RestMain, r.RestCooldown = optional(warm), optional(main), optional(cool)
		p.Rows = append(p.Rows, r)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return s, err
	}

	s.Activity = []string{}
	days, err := d.sql.QueryContext(ctx, `SELECT done_on FROM activity WHERE user_id = ? ORDER BY done_on`, userID)
	if err != nil {
		return s, err
	}
	for days.Next() {
		var day string
		if err := days.Scan(&day); err != nil {
			days.Close()
			return s, err
		}
		s.Activity = append(s.Activity, day)
	}
	days.Close()
	if err := days.Err(); err != nil {
		return s, err
	}

	s.Tests = []AppTest{}
	tests, err := d.sql.QueryContext(ctx, `SELECT id, COALESCE(client_id, ''), push_ups, squats, plank_sec, pull_ups,
		CASE WHEN min(push_ups, squats, plank_sec, pull_ups) >= 0 THEN score ELSE -1 END, weight_points, taken_at
		FROM fitness_tests WHERE user_id = ? ORDER BY id`, userID)
	if err != nil {
		return s, err
	}
	for tests.Next() {
		var t AppTest
		var id int64
		if err := tests.Scan(&id, &t.ID, &t.PushUps, &t.Squats, &t.PlankSec, &t.PullUps, &t.Score, &t.WeightPoints,
			&t.TakenAt); err != nil {
			tests.Close()
			return s, err
		}
		if t.ID == "" {
			t.ID = "s" + strconv.FormatInt(id, 10)
		}
		s.Tests = append(s.Tests, t)
	}
	tests.Close()
	if err := tests.Err(); err != nil {
		return s, err
	}

	if s.Weights, err = d.WeightLog(ctx, userID); err != nil {
		return s, err
	}

	var receipts int
	if err := d.sql.QueryRowContext(ctx, `SELECT count(*) FROM workout_completions WHERE user_id = ?`, userID).
		Scan(&receipts); err != nil {
		return s, err
	}
	s.Empty = receipts == 0 && len(s.Activity) == 0 && len(s.Tests) == 0 && !s.Profile.Saved &&
		len(p.Rows) == 0 && p.Program == "" && p.Position == 0
	return s, nil
}

func optional(v sql.NullInt64) *int {
	if !v.Valid {
		return nil
	}
	n := int(v.Int64)
	return &n
}

// ---- changes from the phone -------------------------------------------------

// Stamped is a unit's value with the moment it changed on the phone (Unix ms).
type Stamped[T any] struct {
	Value T     `json:"value"`
	At    int64 `json:"at"`
}

// Sync modes.
const (
	// SyncAdopt fills an empty account with everything the phone has,
	// cycle positions included: someone used the app before signing up.
	SyncAdopt = "adopt"
	// SyncMerge adds the phone's history to an account that has its own:
	// someone used the app without an account and then signed in to one.
	// The account's settings and programs stay.
	SyncMerge = "merge"
)

// AppChanges is what the phone sends. Workouts and tests are applied first,
// then the units.
type AppChanges struct {
	Mode        string                `json:"mode"`
	Reset       int64                 `json:"reset"` // the moment the user started over, 0 when not
	Completions []WorkoutCompletion   `json:"completions"`
	Activity    []string              `json:"activity"` // only with SyncAdopt or SyncMerge
	Tests       []AppTest             `json:"tests"`
	Weights     []WeightEntry         `json:"weights"`
	Name        *Stamped[string]      `json:"name"`
	Lang        *Stamped[string]      `json:"lang"`
	VoiceMode   *Stamped[string]      `json:"voiceMode"`
	Profile     *Stamped[AppProfile]  `json:"profile"`
	Programs    *Stamped[AppPrograms] `json:"programs"`
}

// ApplyAppChanges stores what the phone sends. Each workout, test and unit
// is applied atomically and only once, so a request that fails half way can
// simply be sent again. demoKey is the plain morning workout's catalog key.
func (d *DB) ApplyAppChanges(ctx context.Context, userID int64, c AppChanges, demoKey string) error {
	if c.Reset > 0 && c.Mode == "" {
		if err := d.ResetProgress(userID); err != nil {
			return err
		}
	}
	history := c.Mode == SyncAdopt || c.Mode == SyncMerge
	for _, event := range c.Completions {
		event.UserID = userID
		if history {
			if err := d.addHistory(ctx, event); err != nil {
				return err
			}
			continue
		}
		if _, err := d.CompleteWorkout(ctx, event); err != nil && !errors.Is(err, ErrCompletionConflict) {
			return err
		}
	}
	if history {
		for _, day := range c.Activity {
			if _, err := time.Parse("2006-01-02", day); err != nil {
				continue
			}
			if _, err := d.sql.ExecContext(ctx, `INSERT INTO activity (user_id, done_on) VALUES (?, ?)
				ON CONFLICT DO NOTHING`, userID, day); err != nil {
				return err
			}
		}
	}
	for _, t := range c.Tests {
		if err := d.addAppTest(ctx, userID, t); err != nil {
			return err
		}
	}
	for _, e := range c.Weights {
		if err := d.LogWeight(ctx, userID, e); err != nil {
			return err
		}
	}
	if c.Mode == SyncMerge {
		return nil
	}
	adopt := c.Mode == SyncAdopt
	if c.Name != nil {
		if err := d.applyUnit(ctx, userID, UnitName, c.Name.At, adopt, func(tx *sql.Tx) error {
			_, err := tx.Exec(`UPDATE users SET name = ? WHERE id = ?`, c.Name.Value, userID)
			return err
		}); err != nil {
			return err
		}
	}
	if c.Lang != nil {
		if err := d.applyUnit(ctx, userID, UnitLang, c.Lang.At, adopt, func(tx *sql.Tx) error {
			_, err := tx.Exec(`UPDATE users SET lang = ? WHERE id = ?`, c.Lang.Value, userID)
			return err
		}); err != nil {
			return err
		}
	}
	if c.VoiceMode != nil {
		if err := d.applyUnit(ctx, userID, UnitVoice, c.VoiceMode.At, adopt, func(tx *sql.Tx) error {
			voice := 1
			if c.VoiceMode.Value == "off" {
				voice = 0
			}
			_, err := tx.Exec(`UPDATE users SET voice_mode = ?, voice = ? WHERE id = ?`, c.VoiceMode.Value, voice, userID)
			return err
		}); err != nil {
			return err
		}
	}
	if c.Profile != nil {
		if err := d.applyUnit(ctx, userID, UnitProfile, c.Profile.At, adopt, func(tx *sql.Tx) error {
			return applyProfile(tx, userID, c.Profile.Value)
		}); err != nil {
			return err
		}
	}
	if c.Programs != nil {
		if err := d.applyUnit(ctx, userID, UnitPrograms, c.Programs.At, adopt, func(tx *sql.Tx) error {
			return applyPrograms(tx, userID, c.Programs.Value, adopt, demoKey)
		}); err != nil {
			return err
		}
	}
	return nil
}

// applyUnit runs change when the phone's change is later than the server's
// (always into an empty account) and sets the unit's clock to its moment.
func (d *DB) applyUnit(ctx context.Context, userID int64, unit string, at int64, adopt bool, change func(*sql.Tx) error) error {
	tx, err := d.sql.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var clock int64
	err = tx.QueryRow(`SELECT changed_at FROM sync_clocks WHERE user_id = ? AND unit = ?`, userID, unit).Scan(&clock)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if !adopt && at <= clock {
		return nil
	}
	if err := change(tx); err != nil {
		return err
	}
	if _, err := tx.Exec(`INSERT INTO sync_clocks (user_id, unit, changed_at) VALUES (?, ?, ?)
		ON CONFLICT(user_id, unit) DO UPDATE SET changed_at = excluded.changed_at`, userID, unit, at); err != nil {
		return err
	}
	return tx.Commit()
}

func applyProfile(tx *sql.Tx, userID int64, p AppProfile) error {
	figure := NormalizeSex(p.Figure)
	if _, err := tx.Exec(`UPDATE users SET sex = ? WHERE id = ?`, figure, userID); err != nil {
		return err
	}
	if !p.Saved {
		return nil
	}
	return saveFitnessProfile(tx, userID, FitnessProfile{
		Child:      figure == "b" || figure == "g",
		BirthYear:  p.BirthYear,
		BirthMonth: p.BirthMonth,
		Height:     p.Height,
		Weight:     p.Weight,
		Concerns:   p.Concerns,
	})
}

// applyPrograms puts the phone's programs in place of the server's. Rows the
// server knows keep the server's cycle day: the receipts have already moved it.
func applyPrograms(tx *sql.Tx, userID int64, p AppPrograms, adopt bool, demoKey string) error {
	var current int64
	var live string
	var position, epoch int
	if err := tx.QueryRow(`SELECT current_selected, program_json, position, program_epoch FROM users WHERE id = ?`, userID).
		Scan(&current, &live, &position, &epoch); err != nil {
		return err
	}
	if current != 0 {
		if err := saveSlot(tx, userID, current, live, position); err != nil {
			return err
		}
	}
	known := map[int64]int{}
	rows, err := tx.Query(`SELECT id, position FROM selected_programs WHERE user_id = ?`, userID)
	if err != nil {
		return err
	}
	for rows.Next() {
		var id int64
		var pos int
		if err := rows.Scan(&id, &pos); err != nil {
			rows.Close()
			return err
		}
		known[id] = pos
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	ids := map[int64]int64{} // the phone's row id -> the server's
	kept := map[int64]bool{}
	for _, r := range p.Rows {
		if _, ok := ids[r.ID]; ok {
			continue
		}
		pos, ok := known[r.ID]
		if ok && r.ID > 0 && !kept[r.ID] {
			if adopt {
				pos = r.Position
			}
			if _, err := tx.Exec(`UPDATE selected_programs SET source = ?, name = ?, program_json = ?, position = ?,
				level = ?, rounds = ?, rest_warmup = ?, rest_main = ?, rest_cooldown = ? WHERE id = ? AND user_id = ?`,
				r.Source, r.Name, r.Program, pos, r.Level, r.Rounds, r.RestWarmup, r.RestMain, r.RestCooldown,
				r.ID, userID); err != nil {
				return err
			}
			ids[r.ID] = r.ID
		} else {
			added := r.AddedAt
			if _, err := time.Parse(time.RFC3339Nano, added); err != nil {
				added = time.Now().UTC().Format(time.RFC3339)
			}
			res, err := tx.Exec(`INSERT INTO selected_programs (user_id, source, name, program_json, position, added_at,
				level, rounds, rest_warmup, rest_main, rest_cooldown) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				userID, r.Source, r.Name, r.Program, r.Position, added, r.Level, r.Rounds, r.RestWarmup, r.RestMain, r.RestCooldown)
			if err != nil {
				return err
			}
			id, err := res.LastInsertId()
			if err != nil {
				return err
			}
			ids[r.ID] = id
		}
		kept[ids[r.ID]] = true
	}
	for id := range known {
		if !kept[id] {
			if _, err := tx.Exec(`DELETE FROM selected_programs WHERE id = ? AND user_id = ?`, id, userID); err != nil {
				return err
			}
		}
	}

	target := ids[p.Current] // 0 when the phone runs the plain morning workout
	active := "custom"
	switch {
	case target != 0:
		if !adopt {
			if err := tx.QueryRow(`SELECT position FROM selected_programs WHERE id = ?`, target).Scan(&position); err != nil {
				return err
			}
		} else {
			position = p.Position
		}
	case p.Program == "":
		active = demoKey
		fallthrough
	default:
		if adopt || current != 0 {
			position = p.Position
		}
	}
	if target != current {
		epoch++
	}
	_, err = tx.Exec(`UPDATE users SET program_json = ?, active_program = ?, position = ?, current_selected = ?,
		program_epoch = ?, level = ?, main_rounds = ?, rest_warmup = ?, rest_seconds = ?, rest_cooldown = ? WHERE id = ?`,
		p.Program, active, position, target, epoch, p.Level, p.Rounds, p.RestWarmup, p.RestMain, p.RestCooldown, userID)
	return err
}

// addHistory keeps a receipt and its day without moving the cycle.
func (d *DB) addHistory(ctx context.Context, e WorkoutCompletion) error {
	if _, err := time.Parse("2006-01-02", e.CompletedOn); err != nil {
		return nil
	}
	tx, err := d.sql.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`INSERT INTO workout_completions (user_id, event_id, day, position, completed_at, completed_on)
		VALUES (?, ?, ?, ?, ?, ?) ON CONFLICT DO NOTHING`,
		e.UserID, e.EventID, e.Day, e.Position, e.CompletedAt, e.CompletedOn); err != nil {
		return err
	}
	if _, err := tx.Exec(`INSERT INTO activity (user_id, done_on) VALUES (?, ?) ON CONFLICT DO NOTHING`,
		e.UserID, e.CompletedOn); err != nil {
		return err
	}
	return tx.Commit()
}

func (d *DB) addAppTest(ctx context.Context, userID int64, t AppTest) error {
	taken, err := time.Parse(time.RFC3339Nano, t.TakenAt)
	if err != nil || t.ID == "" || strings.HasPrefix(t.ID, "s") {
		return nil // a test the server already has, or one it cannot read
	}
	_, err = d.sql.ExecContext(ctx, `INSERT INTO fitness_tests (user_id, client_id, push_ups, squats, plank_sec, pull_ups,
		score, weight_points, taken_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?) ON CONFLICT DO NOTHING`,
		userID, t.ID, t.PushUps, t.Squats, t.PlankSec, t.PullUps, t.Score, t.WeightPoints, taken.UTC().Format(time.RFC3339))
	return err
}

// ---- sessions of the apps ------------------------------------------------------

// RenewSession moves a session's expiry to ttl from now once less than ttl
// minus a day is left, so an app in use stays signed in.
func (d *DB) RenewSession(token string, ttl time.Duration) error {
	now := time.Now()
	_, err := d.sql.Exec(`UPDATE sessions SET expires_at = ? WHERE token = ? AND expires_at < ?`,
		now.Add(ttl).Unix(), token, now.Add(ttl-24*time.Hour).Unix())
	return err
}

// StartHandoff stores a one-time code for the signed-in user, redeemable
// within two minutes by whoever holds the verifier behind challenge.
func (d *DB) StartHandoff(codeHash []byte, challenge string, userID int64) error {
	now := time.Now().Unix()
	if _, err := d.sql.Exec(`DELETE FROM app_handoffs WHERE expires_at < ?`, now); err != nil {
		return err
	}
	_, err := d.sql.Exec(`INSERT INTO app_handoffs (code_hash, challenge, user_id, expires_at) VALUES (?, ?, ?, ?)`,
		codeHash, challenge, userID, now+120)
	return err
}

// TakeHandoff spends a code and returns its user and challenge.
func (d *DB) TakeHandoff(codeHash []byte) (userID int64, challenge string, ok bool, err error) {
	var expires int64
	err = d.sql.QueryRow(`DELETE FROM app_handoffs WHERE code_hash = ? RETURNING user_id, challenge, expires_at`, codeHash).
		Scan(&userID, &challenge, &expires)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, "", false, nil
	}
	if err != nil || time.Now().Unix() > expires {
		return 0, "", false, err
	}
	return userID, challenge, true, nil
}
