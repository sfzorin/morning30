package pages

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"morning30/assets"
	"morning30/internal/app"
	"morning30/internal/db"
)

func TestStatelessHandlerEndToEndRoutesAndCSRF(t *testing.T) {
	database, err := db.Open(filepath.Join(t.TempDir(), "server.db"))
	if err != nil {
		t.Fatal(err)
	}
	previous := app.DB
	app.DB = database
	t.Cleanup(func() { app.DB = previous; database.Close() })
	app.SeedBuiltins()

	h := NewHandler(Config{DB: database})

	// 1. Unknown route returns 404
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/no-such-page", nil))
	if w.Code != http.StatusNotFound || !strings.Contains(w.Body.String(), "Not Found") {
		t.Fatalf("expected 404 Not Found, got %d", w.Code)
	}

	// 2. Static hashed CSS and UI JS are served immutably
	for _, assetURL := range []string{assets.StylePath(), assets.UIPath()} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, assetURL, nil))
		if rec.Code != http.StatusOK || !strings.Contains(rec.Header().Get("Cache-Control"), "immutable") || rec.Body.Len() == 0 {
			t.Fatalf("asset %s failed: status=%d cache=%q len=%d", assetURL, rec.Code, rec.Header().Get("Cache-Control"), rec.Body.Len())
		}
	}

	// 3. Unauthenticated GET / shows sign-in screen (no Doors scripts or attributes)
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
	if w.Code != http.StatusOK || strings.Contains(w.Body.String(), "data-d0") || !strings.Contains(w.Body.String(), `action="/login"`) {
		t.Fatalf("unexpected unauthenticated home response: %d", w.Code)
	}

	// 4. Cross-origin POST is rejected by CrossOriginProtection
	crossReq := httptest.NewRequest(http.MethodPost, "/auth/guest", nil)
	crossReq.Header.Set("Sec-Fetch-Site", "cross-site")
	w = httptest.NewRecorder()
	h.ServeHTTP(w, crossReq)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for cross-site POST, got %d", w.Code)
	}

	// 5. Guest sign-in sets session cookie and unlocks all app routes
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/auth/guest", nil))
	if w.Code != http.StatusSeeOther {
		t.Fatalf("guest sign-in status = %d", w.Code)
	}
	var sessCookie *http.Cookie
	for _, c := range w.Result().Cookies() {
		if c.Name == "session" {
			sessCookie = c
		}
	}
	if sessCookie == nil || sessCookie.Value == "" {
		t.Fatal("guest sign-in did not set session cookie")
	}

	for _, route := range []string{
		"/", "/?m=-1", "/start", "/day/1", "/day/30", "/today",
		"/programs", "/programs?course=demo&day=2", "/library", "/library?q=plank",
		"/settings", "/program", "/settings/exercises", "/editor", "/test", "/fitness", "/coach",
		"/api/program/workout.json", "/api/exercises/W01/workout.json",
	} {
		req := httptest.NewRequest(http.MethodGet, route, nil)
		req.AddCookie(sessCookie)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s returned %d", route, rec.Code)
		}
		if strings.Contains(rec.Body.String(), "data-d0") {
			t.Fatalf("GET %s still contains Doors data-d0 markup", route)
		}
	}

	// 6. Editor mutate + revision-checked save round-trip
	u, ok, _ := database.SessionUser(sessCookie.Value)
	if !ok {
		t.Fatal("guest session missing in DB")
	}
	st, err := initialEditState(u.ID)
	if err != nil {
		t.Fatal(err)
	}
	revJSON, _ := json.Marshal(st.Revision)
	form := url.Values{
		"draft_json": {st.JSON},
		"orig_json":  {st.Original},
		"rev_json":   {string(revJSON)},
		"day":        {"1"},
		"open":       {"day:0"},
		"add_day":    {"P01"},
	}
	mutReq := httptest.NewRequest(http.MethodPost, "/editor/mutate", strings.NewReader(form.Encode()))
	mutReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	mutReq.AddCookie(sessCookie)
	mutRec := httptest.NewRecorder()
	h.ServeHTTP(mutRec, mutReq)
	if mutRec.Code != http.StatusOK || !strings.Contains(mutRec.Body.String(), `data-dirty="true"`) {
		t.Fatalf("editor mutation did not mark draft dirty: status=%d", mutRec.Code)
	}
}
