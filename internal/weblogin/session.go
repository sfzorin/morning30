// Package weblogin handles morning30's browser session after provider authentication.
package weblogin

import (
	"errors"
	"net/http"

	"morning30/internal/auth"
	"morning30/internal/db"
)

func Cookie(name, value string, age int) *http.Cookie {
	return &http.Cookie{Name: name, Value: value, MaxAge: age, Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode}
}

func Viewer(database *db.DB, r *http.Request) (db.User, string, error) {
	c, err := r.Cookie("session")
	if errors.Is(err, http.ErrNoCookie) {
		return db.User{}, "", nil
	}
	if err != nil {
		return db.User{}, "", err
	}
	u, _, err := database.SessionUser(c.Value)
	return u, c.Value, err
}

// Complete rotates the HTTP and reactive sessions. A guest switching to an
// existing account can resume the original guest history after signing out.
func Complete(database *db.DB, w http.ResponseWriter, r *http.Request, viewer, user db.User, oldSession string, endSessions func(string, int64)) error {
	token, err := auth.NewToken()
	if err != nil {
		return err
	}
	if err = database.CreateSession(token, user.ID, auth.SessionTTL); err != nil {
		return err
	}
	if endSessions != nil {
		var doorsID string
		if c, err := r.Cookie("doors"); err == nil {
			doorsID = c.Value
		}
		var upgraded int64
		if viewer.IsGuest && viewer.ID == user.ID {
			upgraded = user.ID
		}
		endSessions(doorsID, upgraded)
	}
	maxAge := int(auth.SessionTTL.Seconds())
	if viewer.IsGuest && viewer.ID != user.ID {
		http.SetCookie(w, Cookie(auth.GuestReturnCookie, oldSession, maxAge))
	}
	http.SetCookie(w, Cookie("session", token, maxAge))
	http.SetCookie(w, Cookie("doors", "", -1))
	return nil
}
