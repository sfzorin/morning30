package db

import (
	"time"
)

// CoachMessage is one line of the AI coach conversation.
type CoachMessage struct {
	ID        int64
	ProgramID int64
	Role      string // user | coach
	Text      string
	Changes   string // JSON
	Undo      string // JSON snapshot before the edits ("" = nothing to undo)
	Undone    bool
	Reported  bool
	Created   time.Time
}

// CoachConsent returns the AI services the user allowed the coach chat to
// share data with, as they were named when asked ("" = never allowed).
func (d *DB) CoachConsent(userID int64) string {
	var s string
	_ = d.sql.QueryRow(`SELECT coach_consent FROM users WHERE id = ?`, userID).Scan(&s)
	return s
}

// SetCoachConsent records the services named when the user allowed sharing.
func (d *DB) SetCoachConsent(userID int64, recipients string) error {
	_, err := d.sql.Exec(`UPDATE users SET coach_consent = ? WHERE id = ?`, recipients, userID)
	return err
}

// AddCoachMessage stores one message and returns its id.
func (d *DB) AddCoachMessage(userID int64, m CoachMessage) (int64, error) {
	res, err := d.sql.Exec(`INSERT INTO coach_messages (user_id, program_id, role, text, changes, undo, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`, userID, m.ProgramID, m.Role, m.Text, m.Changes, m.Undo, time.Now().UTC().Format(time.RFC3339))
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// CoachMessages returns the latest messages of one program's thread, oldest first.
func (d *DB) CoachMessages(userID, programID int64, limit int) ([]CoachMessage, error) {
	rows, err := d.sql.Query(`SELECT id, program_id, role, text, changes, undo, undone, created_at,
		EXISTS(SELECT 1 FROM coach_reports WHERE message_id = recent.id) FROM (
		SELECT * FROM coach_messages WHERE user_id = ? AND program_id = ? ORDER BY id DESC LIMIT ?) AS recent ORDER BY id`,
		userID, programID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []CoachMessage
	for rows.Next() {
		var m CoachMessage
		var undone int
		var at string
		if err := rows.Scan(&m.ID, &m.ProgramID, &m.Role, &m.Text, &m.Changes, &m.Undo, &undone, &at, &m.Reported); err != nil {
			return nil, err
		}
		m.Undone = undone != 0
		m.Created, _ = time.Parse(time.RFC3339, at)
		out = append(out, m)
	}
	return out, rows.Err()
}

// CoachMessage returns one message of the user.
func (d *DB) CoachMessage(userID, id int64) (CoachMessage, error) {
	var m CoachMessage
	var undone int
	var at string
	err := d.sql.QueryRow(`SELECT id, program_id, role, text, changes, undo, undone, created_at,
		EXISTS(SELECT 1 FROM coach_reports WHERE message_id = coach_messages.id) FROM coach_messages
		WHERE user_id = ? AND id = ?`, userID, id).
		Scan(&m.ID, &m.ProgramID, &m.Role, &m.Text, &m.Changes, &m.Undo, &undone, &at, &m.Reported)
	m.Undone = undone != 0
	m.Created, _ = time.Parse(time.RFC3339, at)
	return m, err
}

// ReportCoachReply copies a reply from the user's conversation for developer review.
func (d *DB) ReportCoachReply(userID, id int64) error {
	_, err := d.sql.Exec(`INSERT INTO coach_reports (message_id, user_id, reply)
  SELECT id, user_id, text FROM coach_messages WHERE id = ? AND user_id = ? AND role = 'coach'
  ON CONFLICT(message_id) DO NOTHING`, id, userID)
	return err
}

// MarkCoachUndone records that a reply's edits were undone.
func (d *DB) MarkCoachUndone(userID, id int64) error {
	_, err := d.sql.Exec(`UPDATE coach_messages SET undone = 1 WHERE user_id = ? AND id = ?`, userID, id)
	return err
}

// CoachRequestsSince counts the user's own messages since t (the daily limit).
func (d *DB) CoachRequestsSince(userID int64, t time.Time) int {
	var n int
	_ = d.sql.QueryRow(`SELECT COUNT(*) FROM coach_messages WHERE user_id = ? AND role = 'user' AND created_at >= ?`,
		userID, t.UTC().Format(time.RFC3339)).Scan(&n)
	return n
}

// CoachRecent returns up to limit messages of a thread written since t,
// oldest first: the conversation the model still needs to see.
func (d *DB) CoachRecent(userID, programID int64, since time.Time, limit int) ([]CoachMessage, error) {
	all, err := d.CoachMessages(userID, programID, limit)
	if err != nil {
		return nil, err
	}
	out := all[:0]
	for _, m := range all {
		if !m.Created.Before(since) {
			out = append(out, m)
		}
	}
	return out, nil
}

// PruneCoach keeps the newest keep messages of a thread and only the newest
// undo copy: an older edit can no longer be undone, so its copy of the
// program is dropped.
func (d *DB) PruneCoach(userID, programID int64, keep int) error {
	if _, err := d.sql.Exec(`DELETE FROM coach_messages WHERE user_id = ? AND program_id = ? AND id NOT IN (
		SELECT id FROM coach_messages WHERE user_id = ? AND program_id = ? ORDER BY id DESC LIMIT ?)`,
		userID, programID, userID, programID, keep); err != nil {
		return err
	}
	_, err := d.sql.Exec(`UPDATE coach_messages SET undo = '' WHERE user_id = ? AND program_id = ? AND undo != '' AND id < (
		SELECT MAX(id) FROM coach_messages WHERE user_id = ? AND program_id = ? AND undo != '')`,
		userID, programID, userID, programID)
	return err
}
