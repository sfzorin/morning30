package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/doors-dev/doors"
	"morning30/internal/app"
	"morning30/internal/auth"
	"morning30/internal/db"
)

func TestGoogleEntryPoints(t *testing.T) {
	database, err := db.Open(filepath.Join(t.TempDir(), "google-ui.db"))
	if err != nil {
		t.Fatal(err)
	}
	previous := app.DB
	app.DB = database
	t.Cleanup(func() { app.DB = previous; database.Close() })
	guest, err := database.CreateGuest("guest:ui", "en")
	if err != nil {
		t.Fatal(err)
	}
	password, err := database.CreateUser("pw@example.org", "hash", "en", "Test")
	if err != nil {
		t.Fatal(err)
	}
	linked, err := database.SignInGoogle(t.Context(), db.GoogleIdentity{Subject: "sub-ui", Email: "google@example.org"}, 0, "en")
	if err != nil {
		t.Fatal(err)
	}

	render := func(path string, sess auth.Session, enabled bool) string {
		t.Helper()
		handler := doors.NewApp(func(_ context.Context, _ doors.Request) App {
			return App{auth: doors.NewSource(sess), googleSignIn: enabled}
		})
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
		handler.Drain(nil)
		if recorder.Code != http.StatusOK {
			t.Fatalf("GET %s returned %d", path, recorder.Code)
		}
		return recorder.Body.String()
	}
	login := auth.Session{Lang: "en"}
	for _, path := range []string{"/login", "/register"} {
		page := render(path, login, true)
		for _, part := range []string{`href="/auth/google/start"`, `target="_top"`, `name="password"`, "Continue without signing up"} {
			if !strings.Contains(page, part) {
				t.Errorf("%s lacks %q", path, part)
			}
		}
		if strings.Contains(render(path, login, false), "/auth/google/start") {
			t.Errorf("%s exposes a disabled sign-in method", path)
		}
	}

	page := render("/settings", app.SessionFromUser(guest), true)
	if !strings.Contains(page, `href="/auth/google/start"`) || !strings.Contains(page, "guest workouts") || strings.Contains(page, "?link=1") {
		t.Error("guest settings must describe both histories and start normal sign-in")
	}
	if !strings.Contains(render("/settings", app.SessionFromUser(password), true), `href="/auth/google/start?link=1"`) {
		t.Error("password account settings lack the explicit linking option")
	}
	if strings.Contains(render("/settings", app.SessionFromUser(linked), true), "/auth/google/start") {
		t.Error("already-linked account offered another link")
	}
	if strings.Contains(render("/settings", app.SessionFromUser(password), false), "/auth/google/start") {
		t.Error("settings offered a disabled provider")
	}
}
