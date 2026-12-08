// Package weblogin handles morning30's browser session after provider authentication.
package weblogin

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"morning30/internal/auth"
	"morning30/internal/db"
)

func Cookie(name, value string, age int) *http.Cookie {
	return &http.Cookie{Name: name, Value: value, MaxAge: age, Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode}
}

// App reports whether the request comes from the phone app ("app" on the
// iPhone, "app-android" on Android). The app keeps its session as a bearer
// token, not a cookie, and reads answers as JSON.
func App(r *http.Request) bool {
	mode := r.Header.Get("X-Morning30-Auth")
	return mode == "app" || mode == "app-android"
}

// Bearer is the app's session token, if it sent one.
func Bearer(r *http.Request) string {
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok {
		return ""
	}
	return strings.TrimSpace(token)
}

func Viewer(database *db.DB, r *http.Request) (db.User, string, error) {
	if App(r) {
		token := Bearer(r)
		if token == "" {
			return db.User{}, "", nil
		}
		u, _, err := database.SessionUser(token)
		return u, token, err
	}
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

// AppSignIn opens an app session for user and answers with its token. The
// session the app had before, if any, ends: the app keeps one.
func AppSignIn(database *db.DB, w http.ResponseWriter, user db.User, oldSession string) error {
	token, err := auth.NewToken()
	if err != nil {
		return err
	}
	if err = database.CreateSession(token, user.ID, auth.SessionTTL); err != nil {
		return err
	}
	if oldSession != "" {
		_ = database.DeleteSession(oldSession)
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	return json.NewEncoder(w).Encode(map[string]string{"token": token})
}

// AppProblem answers the app with the key of the message it shows.
func AppProblem(w http.ResponseWriter, status int, key string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": key})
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
