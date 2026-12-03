package db

import (
	"context"
	"database/sql"
	"errors"
	"net/mail"
	"strings"

	"morning30/internal/auth"
)

// GoogleIdentity contains claims from a verified Google issuer and audience.
// The caller must also verify the provider's email_verified claim.
type GoogleIdentity struct {
	Subject string
	Email   string
	Name    string
}

var ErrIdentityConflict = errors.New("sign-in identity conflicts with the current account")
var ErrGoogleAccountConflict = ErrIdentityConflict

// SignInGoogle signs in the subject's existing account, upgrades the current
// guest in place, or creates a new account. viewerID is zero for a new visitor.
func (d *DB) SignInGoogle(ctx context.Context, identity GoogleIdentity, viewerID int64, lang string) (User, error) {
	return d.googleAccount(ctx, identity, viewerID, lang, false)
}

// LinkGoogle binds a verified identity to an explicitly consenting, signed-in
// account with the same email. The OAuth request must be bound to that viewer.
func (d *DB) LinkGoogle(ctx context.Context, identity GoogleIdentity, viewerID int64) (User, error) {
	return d.googleAccount(ctx, identity, viewerID, "", true)
}

// HasGoogleIdentity reports whether a user can sign in through Google.
func (d *DB) HasGoogleIdentity(ctx context.Context, userID int64) (bool, error) {
	var linked bool
	err := d.sql.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM google_identities WHERE user_id = ?)`, userID).Scan(&linked)
	return linked, err
}

func (d *DB) googleAccount(ctx context.Context, identity GoogleIdentity, viewerID int64, lang string, link bool) (User, error) {
	identity.Email = auth.NormalizeEmail(identity.Email)
	address, err := mail.ParseAddress(identity.Email)
	if err != nil || address.Address != identity.Email || identity.Subject == "" ||
		len(identity.Subject) > 255 || strings.TrimSpace(identity.Subject) != identity.Subject {
		return User{}, errors.New("invalid Google identity")
	}
	name := []rune(strings.TrimSpace(identity.Name))
	if len(name) > 40 {
		name = name[:40]
	}
	identity.Name = string(name)
	if lang == "" {
		lang = "en"
	}

	tx, err := d.sql.BeginTx(ctx, nil)
	if err != nil {
		return User{}, err
	}
	defer tx.Rollback()
	// Acquire SQLite's writer lock before reading either owner. A read-first
	// transaction on another connection could otherwise see a stale WAL snapshot.
	if _, err := tx.ExecContext(ctx, `UPDATE google_identities SET subject = subject WHERE 0`); err != nil {
		return User{}, err
	}
	var viewer User
	if viewerID != 0 {
		viewer, err = scanUser(tx.QueryRowContext(ctx, `SELECT `+userCols+` FROM users WHERE id = ?`, viewerID))
		if errors.Is(err, sql.ErrNoRows) {
			return User{}, ErrAccountNotFound
		}
		if err != nil {
			return User{}, err
		}
	}
	if link && (viewer.ID == 0 || viewer.IsGuest || !strings.EqualFold(viewer.Email, identity.Email)) {
		return User{}, ErrGoogleAccountConflict
	}
	user, err := scanUser(tx.QueryRowContext(ctx, `SELECT `+userCols+` FROM users
		WHERE id = (SELECT user_id FROM google_identities WHERE subject = ?)`, identity.Subject))
	switch {
	case err == nil:
		if viewer.ID != 0 && !viewer.IsGuest && user.ID != viewer.ID {
			return User{}, ErrGoogleAccountConflict
		}
	case errors.Is(err, sql.ErrNoRows):
		user, err = bindGoogle(ctx, tx, identity, viewer, lang, link)
		if err != nil {
			return User{}, err
		}
	default:
		return User{}, err
	}
	if err := tx.Commit(); err != nil {
		return User{}, err
	}
	return user, nil
}

func bindGoogle(ctx context.Context, tx *sql.Tx, identity GoogleIdentity, viewer User, lang string, link bool) (User, error) {
	userID := viewer.ID
	if link {
		// Both accounts have already been authenticated and their emails match.
		// Existing links can never be replaced by a different Google subject.
		var linked bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM google_identities WHERE user_id = ?)`, userID).Scan(&linked); err != nil {
			return User{}, err
		}
		if linked {
			return User{}, ErrGoogleAccountConflict
		}
	} else {
		var err error
		userID, err = createIdentityAccount(ctx, tx, viewer, identity.Email, identity.Name, lang)
		if err != nil {
			return User{}, err
		}
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO google_identities (subject, user_id) VALUES (?, ?)`, identity.Subject, userID); err != nil {
		return User{}, err
	}
	return scanUser(tx.QueryRowContext(ctx, `SELECT `+userCols+` FROM users WHERE id = ?`, userID))
}

// createIdentityAccount never joins two accounts on an email match. Only the
// current guest may be upgraded, retaining the same row and workout history.
func createIdentityAccount(ctx context.Context, tx *sql.Tx, viewer User, email, name, lang string) (int64, error) {
	userID := viewer.ID
	var emailTaken bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE email = ? COLLATE NOCASE)`, email).Scan(&emailTaken); err != nil {
		return 0, err
	}
	if emailTaken {
		return 0, ErrEmailTaken
	}
	switch {
	case viewer.IsGuest:
		// The guest's progress, program and settings remain on the same row.
		// The revoke_guest_sessions trigger retires its pre-upgrade sessions.
		_, err := tx.ExecContext(ctx, `UPDATE users SET email = ?, is_guest = 0,
			name = CASE WHEN name = '' THEN ? ELSE name END WHERE id = ?`, email, name, userID)
		if err != nil {
			return 0, err
		}
	case userID == 0:
		res, err := tx.ExecContext(ctx, `INSERT INTO users (email, pass_hash, lang, name, rest_warmup, rest_cooldown, active_program)
			VALUES (?, '', ?, ?, 10, 10, 'demo')`, email, lang, name)
		if err != nil {
			return 0, err
		}
		userID, err = res.LastInsertId()
		if err != nil {
			return 0, err
		}
	default:
		return 0, ErrIdentityConflict
	}
	return userID, nil
}
