package db

import (
	"database/sql"
	"errors"
	"time"
)

// CreateSession stores a session token for a user with the given lifetime.
func (d *DB) CreateSession(token string, userID int64, ttl time.Duration) error {
	exp := time.Now().Add(ttl).Unix()
	_, err := d.sql.Exec(
		`INSERT INTO sessions (token, user_id, expires_at) VALUES (?, ?, ?)`,
		token, userID, exp,
	)
	return err
}

// SessionUser returns the user for a valid, unexpired session token.
func (d *DB) SessionUser(token string) (User, bool, error) {
	// Resolve the session and its user's current privileges in one snapshot.
	var expiry int64
	u, err := scanUser(d.sql.QueryRow(`SELECT `+userCols+`, sessions.expires_at FROM sessions
		JOIN users ON users.id = sessions.user_id WHERE sessions.token = ?`, token), &expiry)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, false, nil
	}
	if err != nil {
		return User{}, false, err
	}
	if time.Now().Unix() > expiry {
		_ = d.DeleteSession(token)
		return User{}, false, nil
	}
	return u, true, nil
}

// DeleteSession removes a session token (logout).
func (d *DB) DeleteSession(token string) error {
	_, err := d.sql.Exec(`DELETE FROM sessions WHERE token = ?`, token)
	return err
}
