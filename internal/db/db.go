// Package db is the SQLite persistence layer (pure-Go driver, no CGO).
package db

import (
	"database/sql"
	"fmt"
	"strings"

	_ "modernc.org/sqlite"
)

// DB wraps the connection pool.
type DB struct {
	sql *sql.DB
}

// User is an account row.
type User struct {
	ID        int64
	Email     string
	Name      string
	Lang      string
	Rest      int    // rest seconds between exercises (10..40)
	Voice     bool   // voice cues enabled (derived: VoiceMode != "off")
	VoiceMode string // off | min | normal | detailed
	Jokes     bool   // unused leftover column; jokes were removed from the UI
	IsGuest   bool   // anonymous cookie-only account
	Level     int    // universal difficulty level (−3..+3); ±10% per step
	Created   string
}

// Open opens (creating if needed) the SQLite database at path and migrates it.
func Open(path string) (*DB, error) {
	// _pragma busy_timeout avoids "database is locked" under concurrent writes.
	dsn := fmt.Sprintf("file:%s?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)", path)
	sqlDB, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(1) // SQLite: serialize writes; simplest correct setting
	d := &DB{sql: sqlDB}
	if err := d.migrate(); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	return d, nil
}

// Close closes the pool.
func (d *DB) Close() error { return d.sql.Close() }

func (d *DB) migrate() error {
	const schema = `
CREATE TABLE IF NOT EXISTS users (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    email        TEXT NOT NULL UNIQUE,
    pass_hash    TEXT NOT NULL,
    name         TEXT NOT NULL DEFAULT '',
    lang         TEXT NOT NULL DEFAULT 'en',
    rest_seconds INTEGER NOT NULL DEFAULT 20,    -- rest in the main set (10..40)
    rest_warmup   INTEGER NOT NULL DEFAULT 10,    -- rest in the warm-up
    rest_cooldown INTEGER NOT NULL DEFAULT 10,    -- rest in the cool-down
    voice        INTEGER NOT NULL DEFAULT 1,
    voice_mode   TEXT NOT NULL DEFAULT 'normal', -- off | min | normal | detailed
    sex          TEXT NOT NULL DEFAULT 'm',     -- m | f; picks the figure variant
    is_guest     INTEGER NOT NULL DEFAULT 0,    -- anonymous cookie-only account
    position     INTEGER NOT NULL DEFAULT 0,   -- completed sessions in the looping 30-day cycle
    cycle_restart_on TEXT NOT NULL DEFAULT '', -- UTC instant of a scheduled cycle restart
    adapt_level    INTEGER NOT NULL DEFAULT 0,  -- variant delta for the next workout
    adapt_force_r  INTEGER NOT NULL DEFAULT 0,  -- force the next workout to recovery
    knee_block     INTEGER NOT NULL DEFAULT 0,  -- sessions left without mini-squat
    shoulder_block INTEGER NOT NULL DEFAULT 0,  -- sessions left without narrow push-ups
    back_block     INTEGER NOT NULL DEFAULT 0,  -- sessions left swapping scissors/flutter
    low_energy     INTEGER NOT NULL DEFAULT 0,  -- consecutive "worse" energy reports
    safety_ack     INTEGER NOT NULL DEFAULT 0,  -- safety disclaimer acknowledged
    program_json   TEXT NOT NULL DEFAULT '',     -- custom program (Resolved JSON); empty = none
    active_program TEXT NOT NULL DEFAULT 'demo', -- demo | custom | legacy named keys
    custom_exercises TEXT NOT NULL DEFAULT '',   -- per-user custom exercise library (map id -> Doc JSON)
    level          INTEGER NOT NULL DEFAULT 0,   -- universal difficulty level (−3..+3)
    jokes        INTEGER NOT NULL DEFAULT 0,   -- silly rest-pause jokes
    mcp_token_hash TEXT NOT NULL DEFAULT '', -- unused: per-user API tokens were removed
    created_at   TEXT NOT NULL DEFAULT (datetime('now'))
);

-- One row per submitted post-workout questionnaire.
CREATE TABLE IF NOT EXISTS feedback (
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    on_date    TEXT NOT NULL,
    day        INTEGER NOT NULL,
    difficulty INTEGER NOT NULL DEFAULT 0,
    knee       INTEGER NOT NULL DEFAULT 0,
    back       INTEGER NOT NULL DEFAULT 0,
    shoulder   INTEGER NOT NULL DEFAULT 0,
    energy     TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL DEFAULT (datetime('now'))
);

-- Global exercise library: one self-contained Doc (JSON) per exercise. Seeded
-- from the built-in catalog at startup; the canonical base every user reads.
CREATE TABLE IF NOT EXISTS exercises (
    id         TEXT PRIMARY KEY,
    doc        TEXT NOT NULL,                  -- catalog.Doc as JSON
    updated_at TEXT NOT NULL DEFAULT (datetime('now'))
);

-- Shared pose catalog. Taxonomy (kind) is a free slug until the pose table
-- arrives; images are BLOBs, one row per pose × sex (m/f).
CREATE TABLE IF NOT EXISTS poses (
    id         TEXT PRIMARY KEY,
    kind       TEXT NOT NULL DEFAULT '',
    label      TEXT NOT NULL DEFAULT '',
    updated_at TEXT NOT NULL DEFAULT (datetime('now'))
);
CREATE TABLE IF NOT EXISTS pose_images (
    pose_id TEXT NOT NULL REFERENCES poses(id) ON DELETE CASCADE,
    sex     TEXT NOT NULL,                     -- m | f
    mime    TEXT NOT NULL DEFAULT 'image/png',
    data    BLOB NOT NULL,
    PRIMARY KEY (pose_id, sex)
);

-- One row per calendar day the user worked out (drives streaks + date calendar).
CREATE TABLE IF NOT EXISTS activity (
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    done_on TEXT NOT NULL,                     -- YYYY-MM-DD (local calendar day)
    PRIMARY KEY (user_id, done_on)
);

-- Durable completion receipts make retries safe after a lost response or reload.
CREATE TABLE IF NOT EXISTS workout_completions (
    user_id      INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    event_id     TEXT NOT NULL,
    day          INTEGER NOT NULL,
    position     INTEGER NOT NULL,
    completed_at TEXT NOT NULL,
    completed_on TEXT NOT NULL,
    PRIMARY KEY (user_id, event_id)
);

CREATE TABLE IF NOT EXISTS sessions (
    token      TEXT PRIMARY KEY,
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    expires_at INTEGER NOT NULL               -- unix seconds
);
CREATE INDEX IF NOT EXISTS idx_sessions_user ON sessions(user_id);

CREATE TABLE IF NOT EXISTS google_identities (
    subject TEXT PRIMARY KEY NOT NULL,
    user_id INTEGER NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS apple_challenges (
    cookie_hash BLOB PRIMARY KEY NOT NULL,
    session_hash BLOB NOT NULL,
    viewer_id INTEGER NOT NULL,
    nonce TEXT NOT NULL,
    expires_at INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_apple_challenge_expiry ON apple_challenges(expires_at);

CREATE TABLE IF NOT EXISTS apple_identities (
    subject TEXT PRIMARY KEY NOT NULL,
    subject_tag BLOB NOT NULL,
    user_id INTEGER NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
    refresh_token BLOB NOT NULL
);

-- A deletion commits locally even when Apple is temporarily unavailable.
-- An opaque marker prevents re-enrolment during a pending revocation.
CREATE TABLE IF NOT EXISTS apple_revocations (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    subject_tag BLOB NOT NULL,
    refresh_token BLOB NOT NULL,
    retry_after INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_apple_revocation_subject ON apple_revocations(subject_tag);
CREATE TRIGGER IF NOT EXISTS enqueue_apple_revocation BEFORE DELETE ON apple_identities
BEGIN
    INSERT INTO apple_revocations(subject_tag,refresh_token) VALUES (OLD.subject_tag,OLD.refresh_token);
END;

-- Personal programs that were replaced, kept so the user can bring them back.
CREATE TABLE IF NOT EXISTS saved_programs (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id      INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name         TEXT NOT NULL,
    program_json TEXT NOT NULL,
    saved_at     TEXT NOT NULL                -- UTC, RFC 3339
);
CREATE INDEX IF NOT EXISTS idx_saved_programs_user ON saved_programs(user_id);

-- A user's selected programs: each keeps its own copy and its own cycle day.
CREATE TABLE IF NOT EXISTS selected_programs (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id      INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    source       TEXT NOT NULL DEFAULT '',  -- catalog key it came from, '' for the user's own
    name         TEXT NOT NULL,
    program_json TEXT NOT NULL,
    position     INTEGER NOT NULL DEFAULT 0,
    added_at     TEXT NOT NULL               -- UTC, RFC 3339
);
CREATE INDEX IF NOT EXISTS idx_selected_programs_user ON selected_programs(user_id);

-- What the person told about themselves on the "About you" screen.
CREATE TABLE IF NOT EXISTS fitness_profiles (
    user_id    INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    child      INTEGER NOT NULL DEFAULT 0,
    age        INTEGER NOT NULL DEFAULT 0,
    height_cm  INTEGER NOT NULL DEFAULT 0,
    weight_kg  INTEGER NOT NULL DEFAULT 0,
    concerns   TEXT NOT NULL DEFAULT '',     -- comma-separated: back,knees,pressure,feet
    updated_at TEXT NOT NULL
);

-- One row per fitness self-test; -1 = that test was skipped.
CREATE TABLE IF NOT EXISTS fitness_tests (
    id        INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id   INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    push_ups  INTEGER NOT NULL,
    squats    INTEGER NOT NULL,
    plank_sec INTEGER NOT NULL,
    pull_ups  INTEGER NOT NULL,
    score     INTEGER NOT NULL,             -- fitness index 0..100, -1 when unavailable
    taken_at  TEXT NOT NULL                 -- UTC, RFC 3339
);
CREATE INDEX IF NOT EXISTS idx_fitness_tests_user ON fitness_tests(user_id);

-- Every weight the person entered, one per day: the last of a day wins.
CREATE TABLE IF NOT EXISTS weight_log (
    user_id     INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    measured_on TEXT NOT NULL,              -- YYYY-MM-DD (local calendar day)
    kg          INTEGER NOT NULL,
    PRIMARY KEY (user_id, measured_on)
);

-- The AI coach conversation, one thread per selected program.
CREATE TABLE IF NOT EXISTS coach_messages (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    program_id INTEGER NOT NULL DEFAULT 0,   -- selected_programs.id the thread belongs to
    role       TEXT NOT NULL,                -- user | coach
    text       TEXT NOT NULL,
    changes    TEXT NOT NULL DEFAULT '',     -- JSON list of change lines shown under a reply
    undo       TEXT NOT NULL DEFAULT '',     -- JSON snapshot taken before the reply's edits
    undone     INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL                 -- UTC, RFC 3339
);
CREATE INDEX IF NOT EXISTS idx_coach_messages_user ON coach_messages(user_id, program_id);

-- Preserve the reported reply for operator review even after normal chat pruning.
CREATE TABLE IF NOT EXISTS coach_reports (
    message_id INTEGER PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    reply TEXT NOT NULL,
    reported_at TEXT NOT NULL DEFAULT (datetime('now'))
);

DROP TABLE IF EXISTS progress;
`
	if _, err := d.sql.Exec(schema); err != nil {
		return err
	}
	// Add columns to pre-existing user tables (ignore if already present).
	for _, alter := range []string{
		`ALTER TABLE users ADD COLUMN position INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE users ADD COLUMN cycle_restart_on TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE users ADD COLUMN name TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE users ADD COLUMN is_guest INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE users ADD COLUMN adapt_level INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE users ADD COLUMN adapt_force_r INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE users ADD COLUMN knee_block INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE users ADD COLUMN shoulder_block INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE users ADD COLUMN back_block INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE users ADD COLUMN low_energy INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE users ADD COLUMN safety_ack INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE users ADD COLUMN voice_mode TEXT NOT NULL DEFAULT 'normal'`,
		`ALTER TABLE users ADD COLUMN program_json TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE users ADD COLUMN active_program TEXT NOT NULL DEFAULT 'builtin'`,
		`ALTER TABLE users ADD COLUMN custom_exercises TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE users ADD COLUMN level INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE users ADD COLUMN sex TEXT NOT NULL DEFAULT 'm'`,
		`ALTER TABLE users ADD COLUMN rest_warmup INTEGER NOT NULL DEFAULT 10`,
		`ALTER TABLE users ADD COLUMN rest_cooldown INTEGER NOT NULL DEFAULT 10`,
		`ALTER TABLE users ADD COLUMN jokes INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE users ADD COLUMN mcp_token_hash TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE users ADD COLUMN current_selected INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE users ADD COLUMN program_epoch INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE users ADD COLUMN main_rounds INTEGER NOT NULL DEFAULT 2`,
		`ALTER TABLE users ADD COLUMN coach_consent TEXT NOT NULL DEFAULT ''`, // AI services the user allowed the coach chat to share with
		`ALTER TABLE selected_programs ADD COLUMN level INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE selected_programs ADD COLUMN rounds INTEGER NOT NULL DEFAULT 2`,
		`ALTER TABLE selected_programs ADD COLUMN rest_warmup INTEGER`,
		`ALTER TABLE selected_programs ADD COLUMN rest_main INTEGER`,
		`ALTER TABLE selected_programs ADD COLUMN rest_cooldown INTEGER`,
		`ALTER TABLE fitness_profiles ADD COLUMN birth_year INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE fitness_profiles ADD COLUMN birth_month INTEGER NOT NULL DEFAULT 0`, // 1..12, 0 = not given
		`ALTER TABLE fitness_tests ADD COLUMN weight_points INTEGER NOT NULL DEFAULT 0`,  // taken off the index for the weight that day
	} {
		if _, err := d.sql.Exec(alter); err != nil {
			if !strings.Contains(err.Error(), "duplicate column") {
				return err
			}
		}
	}
	// Profiles used to hold an age; they hold the year of birth now, so the
	// age grows by itself. The month stays unknown until the person gives it.
	if _, err := d.sql.Exec(`UPDATE fitness_profiles SET birth_year = CAST(strftime('%Y', 'now') AS INTEGER) - age
		WHERE age > 0 AND birth_year = 0`); err != nil {
		return err
	}
	// Install after migrating the is_guest column on older databases. Both
	// password and Google registration issue a fresh session after promotion.
	if _, err := d.sql.Exec(`CREATE TRIGGER IF NOT EXISTS revoke_guest_sessions
		AFTER UPDATE OF is_guest ON users WHEN OLD.is_guest = 1 AND NEW.is_guest = 0
		BEGIN DELETE FROM sessions WHERE user_id = NEW.id; END`); err != nil {
		return err
	}
	// Per-user API tokens were removed: forget any issued ones.
	_, _ = d.sql.Exec(`DROP INDEX IF EXISTS idx_users_mcp_token`)
	_, _ = d.sql.Exec(`UPDATE users SET mcp_token_hash = '' WHERE mcp_token_hash != ''`)
	return d.migrateAppSync()
}
