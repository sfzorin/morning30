package appapi

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"morning30/internal/db"
)

type server struct {
	t   *testing.T
	db  *db.DB
	mux *http.ServeMux
}

func newServer(t *testing.T) *server {
	t.Helper()
	d, err := db.Open(filepath.Join(t.TempDir(), "app.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	mux := http.NewServeMux()
	Register(mux, d)
	return &server{t, d, mux}
}

func (s *server) call(path, token string, body any) (int, map[string]any) {
	s.t.Helper()
	raw, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "https://morning30.com"+path, bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Morning30-Auth", "app")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	s.mux.ServeHTTP(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

func (s *server) token(path string, body any) string {
	s.t.Helper()
	code, out := s.call(path, "", body)
	token, _ := out["token"].(string)
	if code != http.StatusOK || token == "" {
		s.t.Fatalf("%s = %d %v", path, code, out)
	}
	return token
}

func TestRegisterAndSignInAsOnTheSite(t *testing.T) {
	s := newServer(t)
	for _, c := range []struct {
		body credentials
		key  string
	}{
		{credentials{Email: "", Password: "secret"}, "auth.err_required"},
		{credentials{Email: "not an address", Password: "secret"}, "auth.err_bad_email"},
		{credentials{Email: "a@example.com", Password: "12345"}, "auth.err_short_pass"},
	} {
		if code, out := s.call("/api/app/register", "", c.body); code != http.StatusBadRequest || out["error"] != c.key {
			t.Fatalf("register %+v = %d %v", c.body, code, out)
		}
	}
	token := s.token("/api/app/register", credentials{Email: " A@Example.com ", Password: "secret", Name: "Аня", Lang: "ru"})
	if u, ok, _ := s.db.SessionUser(token); !ok || u.Email != "a@example.com" || u.Name != "Аня" || u.Lang != "ru" {
		t.Fatalf("registered %+v", u)
	}
	if code, out := s.call("/api/app/register", "", credentials{Email: "a@example.com", Password: "secret"}); code != http.StatusConflict || out["error"] != "auth.err_exists" {
		t.Fatalf("second register = %d %v", code, out)
	}
	if code, out := s.call("/api/app/login", "", credentials{Email: "a@example.com", Password: "wrong!"}); code != http.StatusUnauthorized || out["error"] != "auth.err_invalid" {
		t.Fatalf("wrong password = %d %v", code, out)
	}
	again := s.token("/api/app/login", credentials{Email: "a@example.com", Password: "secret"})
	if again == token {
		t.Fatal("a new sign-in reused the session")
	}
}

// Someone who used the old app as a guest keeps that guest's history when
// signing up in the new app.
func TestRegisterTurnsTheOldAppsGuestIntoTheAccount(t *testing.T) {
	s := newServer(t)
	guest, _ := s.db.CreateGuest("guest:1", "en")
	_ = s.db.CreateSession("old-app-cookie", guest.ID, time.Hour)
	_ = s.db.RecordActivity(guest.ID, "2026-12-01")
	code, out := s.call("/api/app/register", "old-app-cookie", credentials{Email: "kept@example.com", Password: "secret"})
	token, _ := out["token"].(string)
	if code != http.StatusOK {
		t.Fatalf("register = %d %v", code, out)
	}
	u, ok, _ := s.db.SessionUser(token)
	if !ok || u.ID != guest.ID || u.IsGuest {
		t.Fatalf("account = %+v", u)
	}
	if _, ok, _ := s.db.SessionUser("old-app-cookie"); ok {
		t.Fatal("the old session lived on")
	}
}

func TestSyncNeedsASession(t *testing.T) {
	s := newServer(t)
	if code, out := s.call("/api/app/sync", "", db.AppChanges{}); code != http.StatusUnauthorized || out["error"] != "sign_in_required" {
		t.Fatalf("sync without a token = %d %v", code, out)
	}
	if code, _ := s.call("/api/app/sync", "made-up", db.AppChanges{}); code != http.StatusUnauthorized {
		t.Fatalf("sync with a made-up token = %d", code)
	}
}

func TestSyncStoresWhatIsValidAndAnswersWithTheAccount(t *testing.T) {
	s := newServer(t)
	token := s.token("/api/app/register", credentials{Email: "sync@example.com", Password: "secret"})
	now := time.Now().UTC()
	today := now.Format(time.DateOnly)
	program := `{"version":2,"name":"Mine","days":[{"main":[{"id":"squats","reps":10}]}]}`
	changes := db.AppChanges{
		Mode: db.SyncAdopt,
		Completions: []db.WorkoutCompletion{
			{EventID: strings.Repeat("a", 32), Day: 1, Position: 0, CompletedAt: now.Add(-24 * time.Hour).Format(time.RFC3339), CompletedOn: now.Add(-24 * time.Hour).Format(time.DateOnly)},
			{EventID: "short", Day: 1, CompletedAt: now.Format(time.RFC3339), CompletedOn: today},
			{EventID: strings.Repeat("b", 32), Day: 1, CompletedAt: now.AddDate(0, 0, 3).Format(time.RFC3339), CompletedOn: today},
		},
		Activity: []string{today, "someday", "2099-01-01"},
		Tests: []db.AppTest{
			{ID: "t1", PushUps: 10, Squats: 20, PlankSec: 30, PullUps: 4, Score: 40, TakenAt: now.Format(time.RFC3339)},
			{ID: "t2", PushUps: 5000, Squats: 1, PlankSec: 1, PullUps: 1, Score: 1, TakenAt: now.Format(time.RFC3339)},
		},
		Name:      &db.Stamped[string]{Value: "  Sam  ", At: 1},
		Lang:      &db.Stamped[string]{Value: "klingon", At: 1},
		VoiceMode: &db.Stamped[string]{Value: "loud", At: 1},
		Profile:   &db.Stamped[db.AppProfile]{Value: db.AppProfile{Saved: true, Figure: "f", BirthYear: 1990, BirthMonth: 5, Height: 20, Weight: 60, Concerns: "back,nonsense"}, At: 1},
		Programs: &db.Stamped[db.AppPrograms]{Value: db.AppPrograms{Current: -1, Program: program, Rounds: 99, Level: 9,
			Rows: []db.AppProgramRow{
				{ID: -1, Name: "  Mine  ", Program: program, Rounds: 2},
				{ID: -2, Name: "Broken", Program: `{"days": "none"`, Rounds: 2},
			}}, At: 1},
	}
	code, out := s.call("/api/app/sync", token, changes)
	if code != http.StatusOK {
		t.Fatalf("sync = %d %v", code, out)
	}
	raw, _ := json.Marshal(out)
	var state db.AppState
	_ = json.Unmarshal(raw, &state)
	p := state.Programs
	if state.Name != "Sam" || state.Lang == "klingon" || state.VoiceMode == "loud" || len(state.Activity) != 2 || len(state.Tests) != 1 || state.Tests[0].Score != 40 ||
		state.Profile.Height != 0 || state.Profile.Weight != 60 || state.Profile.Concerns != "back" ||
		len(p.Rows) != 1 || p.Rows[0].Name != "Mine" || p.Current != p.Rows[0].ID || p.Program != program || p.Rounds != 10 || p.Level != 3 ||
		state.Account.Email != "sync@example.com" || state.Empty {
		t.Fatalf("state = %s", raw)
	}
}

func TestLogoutAndDelete(t *testing.T) {
	s := newServer(t)
	token := s.token("/api/app/register", credentials{Email: "gone@example.com", Password: "secret"})
	if code, _ := s.call("/api/app/logout", token, nil); code != http.StatusNoContent {
		t.Fatalf("logout = %d", code)
	}
	if code, _ := s.call("/api/app/sync", token, db.AppChanges{}); code != http.StatusUnauthorized {
		t.Fatal("the session outlived sign-out")
	}
	token = s.token("/api/app/login", credentials{Email: "gone@example.com", Password: "secret"})
	if code, _ := s.call("/api/app/delete", token, nil); code != http.StatusNoContent {
		t.Fatalf("delete = %d", code)
	}
	if _, ok, _ := s.db.UserByEmail("gone@example.com"); ok {
		t.Fatal("the account is still there")
	}
}

// The browser the old Android app used carries its sign-in into the new app.
func TestHandoffFromTheBrowser(t *testing.T) {
	s := newServer(t)
	u, _ := s.db.CreateUser("android@example.com", "", "en", "")
	_ = s.db.CreateSession("browser-cookie", u.ID, time.Hour)
	verifier := strings.Repeat("v", 43)
	sum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])

	open := func(cookie string) url.Values {
		req := httptest.NewRequest(http.MethodGet, "https://morning30.com/app/handoff?challenge="+challenge, nil)
		if cookie != "" {
			req.AddCookie(&http.Cookie{Name: "session", Value: cookie})
		}
		rec := httptest.NewRecorder()
		s.mux.ServeHTTP(rec, req)
		location := rec.Header().Get("Location")
		if rec.Code != http.StatusSeeOther || !strings.HasPrefix(location, "intent://handoff?") ||
			!strings.HasSuffix(location, "#Intent;scheme=morning30-auth;package=com.morning30.app;end") {
			t.Fatalf("handoff = %d %q", rec.Code, location)
		}
		q, _ := url.ParseQuery(strings.TrimPrefix(strings.Split(location, "#")[0], "intent://handoff?"))
		return q
	}
	if q := open(""); q.Get("none") != "1" || q.Get("code") != "" {
		t.Fatalf("a browser without an account gave %v", q)
	}
	code := open("browser-cookie").Get("code")
	if status, _ := s.call("/api/app/handoff", "", map[string]string{"code": code, "verifier": "someone else's"}); status != http.StatusUnauthorized {
		t.Fatalf("wrong verifier = %d", status)
	}
	// The code was spent by the wrong attempt.
	if status, _ := s.call("/api/app/handoff", "", map[string]string{"code": code, "verifier": verifier}); status != http.StatusUnauthorized {
		t.Fatalf("spent code = %d", status)
	}
	code = open("browser-cookie").Get("code")
	token := s.token("/api/app/handoff", map[string]string{"code": code, "verifier": verifier})
	if got, ok, _ := s.db.SessionUser(token); !ok || got.ID != u.ID {
		t.Fatalf("handoff session = %+v", got)
	}
}
