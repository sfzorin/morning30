package db

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"
	"net/mail"
	"strings"

	"morning30/internal/auth"
)

var ErrAppleRevocationPending = errors.New("Apple revocation is pending")

// SignInApple resolves only Apple's verified, app-specific subject. The email
// may be a relay address and may be absent on a returning authorization.
// encryptedToken holds the credential needed when the account is deleted.
func (d *DB) SignInApple(ctx context.Context, subject, email, lang string, viewerID int64, encryptedToken []byte) (User, error) {
	if subject == "" || len(subject) > 255 || subject != strings.TrimSpace(subject) {
		return User{}, ErrIdentityConflict
	}
	tx, err := d.sql.BeginTx(ctx, nil)
	if err != nil {
		return User{}, err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, "UPDATE apple_identities SET subject = subject WHERE 0"); err != nil {
		return User{}, err
	}
	tag := sha256.Sum256([]byte(subject))
	var pending bool
	if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM apple_revocations WHERE subject_tag = ?)", tag[:]).Scan(&pending); err != nil {
		return User{}, err
	}
	if pending {
		return User{}, ErrAppleRevocationPending
	}
	var viewer User
	if viewerID != 0 {
		viewer, err = scanUser(tx.QueryRowContext(ctx, "SELECT "+userCols+" FROM users WHERE id = ?", viewerID))
		if err != nil {
			return User{}, err
		}
	}
	var id int64
	err = tx.QueryRowContext(ctx, "SELECT user_id FROM apple_identities WHERE subject = ?", subject).Scan(&id)
	switch {
	case err == nil:
		if viewer.ID != 0 && !viewer.IsGuest && viewer.ID != id {
			return User{}, ErrIdentityConflict
		}
		if len(encryptedToken) != 0 {
			_, err = tx.ExecContext(ctx, "UPDATE apple_identities SET refresh_token = ? WHERE subject = ?", encryptedToken, subject)
		}
	case errors.Is(err, sql.ErrNoRows):
		email = auth.NormalizeEmail(email)
		if len(encryptedToken) == 0 {
			return User{}, ErrIdentityConflict
		}
		if email == "" {
			// Some Apple accounts do not provide an email. The unique internal
			// value cannot collide with an address or be used for password login.
			placeholder, err := auth.NewToken()
			if err != nil {
				return User{}, err
			}
			email = "apple:" + placeholder
		} else if address, parseErr := mail.ParseAddress(email); parseErr != nil || address.Address != email {
			return User{}, ErrIdentityConflict
		}
		if lang == "" {
			lang = "en"
		}
		id, err = createIdentityAccount(ctx, tx, viewer, email, "", lang)
		if errors.Is(err, ErrEmailTaken) || errors.Is(err, ErrIdentityConflict) {
			// Apple already exchanged the code. Retire this unused grant without
			// touching the account that owns the colliding address.
			if _, e := tx.ExecContext(ctx, "INSERT INTO apple_revocations(subject_tag,refresh_token) VALUES (?,?)", tag[:], encryptedToken); e != nil {
				return User{}, e
			}
			if e := tx.Commit(); e != nil {
				return User{}, e
			}
			return User{}, err
		}
		if err == nil {
			_, err = tx.ExecContext(ctx, "INSERT INTO apple_identities(subject, subject_tag, user_id, refresh_token) VALUES (?, ?, ?, ?)", subject, tag[:], id, encryptedToken)
		}
	}
	if err != nil {
		return User{}, err
	}
	u, err := scanUser(tx.QueryRowContext(ctx, "SELECT "+userCols+" FROM users WHERE id = ?", id))
	if err != nil {
		return User{}, err
	}
	return u, tx.Commit()
}

type AppleRevocation struct {
	ID    int64
	Token []byte
}

// Lease the next pending task. A crashed worker's lease expires so another
// instance can finish it. Retrying revocation of an invalid token is harmless.
func (d *DB) NextAppleRevocation(ctx context.Context) (*AppleRevocation, error) {
	var job AppleRevocation
	err := d.sql.QueryRowContext(ctx, `UPDATE apple_revocations SET retry_after = unixepoch() + 60
		WHERE id = (SELECT id FROM apple_revocations WHERE retry_after <= unixepoch() ORDER BY id LIMIT 1)
		RETURNING id, refresh_token`).Scan(&job.ID, &job.Token)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return &job, err
}

func (d *DB) FinishAppleRevocation(ctx context.Context, id int64) error {
	_, err := d.sql.ExecContext(ctx, "DELETE FROM apple_revocations WHERE id = ?", id)
	return err
}

func (d *DB) StartAppleChallenge(ctx context.Context, cookieHash, sessionHash []byte, viewer int64, nonce string) error {
	tx, err := d.sql.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, "DELETE FROM apple_challenges WHERE expires_at <= unixepoch()"); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "INSERT INTO apple_challenges(cookie_hash,session_hash,viewer_id,nonce,expires_at) VALUES (?,?,?,?,unixepoch()+300)", cookieHash, sessionHash, viewer, nonce); err != nil {
		return err
	}
	return tx.Commit()
}

// An authorization attempt can consume its nonce only once, on its original session.
func (d *DB) TakeAppleChallenge(ctx context.Context, cookieHash, sessionHash []byte, viewer int64) (string, error) {
	var nonce string
	err := d.sql.QueryRowContext(ctx, `DELETE FROM apple_challenges WHERE cookie_hash = ?
		AND session_hash = ? AND viewer_id = ? AND expires_at > unixepoch() RETURNING nonce`, cookieHash, sessionHash, viewer).Scan(&nonce)
	return nonce, err
}
