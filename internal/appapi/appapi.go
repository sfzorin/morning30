// Package appapi is what the phone app talks to: signing in and out, deleting
// the account, carrying a browser's sign-in into the app, and sync.
//
// The app works without the network and keeps everything itself; an account
// is a copy on the server that the site and other phones share. The app holds
// its session as a bearer token, renewed while it is in use.
package appapi

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"log"
	"mime"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"morning30/internal/app"
	"morning30/internal/auth"
	"morning30/internal/content"
	"morning30/internal/db"
	"morning30/internal/fitness"
	"morning30/internal/googlelogin"
	"morning30/internal/i18n"
	"morning30/internal/weblogin"
)

// AndroidPackage is the app on Android. A browser hands a sign-in only to it.
const AndroidPackage = googlelogin.AndroidPackage

type handler struct {
	db  *db.DB
	now func() time.Time
}

// Register adds the app's addresses to mux.
func Register(mux *http.ServeMux, database *db.DB) {
	h := &handler{db: database, now: time.Now}
	mux.HandleFunc("POST /api/app/login", h.login)
	mux.HandleFunc("POST /api/app/register", h.register)
	mux.HandleFunc("POST /api/app/sync", h.signedIn(h.sync))
	mux.HandleFunc("POST /api/app/logout", h.signedIn(h.logout))
	mux.HandleFunc("POST /api/app/delete", h.signedIn(h.delete))
	mux.HandleFunc("GET /app/handoff", h.startHandoff)
	mux.HandleFunc("POST /api/app/handoff", h.finishHandoff)
}

func problem(w http.ResponseWriter, status int, key string) {
	weblogin.AppProblem(w, status, key)
}

// read decodes a JSON body of at most limit bytes into v.
func read(w http.ResponseWriter, r *http.Request, limit int64, v any) bool {
	w.Header().Set("Cache-Control", "no-store")
	if mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mediaType != "application/json" {
		problem(w, http.StatusUnsupportedMediaType, "json_required")
		return false
	}
	r.Body = http.MaxBytesReader(w, r.Body, limit)
	defer r.Body.Close()
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(v); err != nil || dec.Decode(new(any)) != io.EOF {
		problem(w, http.StatusBadRequest, "invalid_request")
		return false
	}
	return true
}

type signedInHandler func(w http.ResponseWriter, r *http.Request, u db.User, token string)

// signedIn admits requests with a live app session and keeps it alive.
func (h *handler) signedIn(next signedInHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		token := weblogin.Bearer(r)
		if token == "" {
			problem(w, http.StatusUnauthorized, "sign_in_required")
			return
		}
		u, ok, err := h.db.SessionUser(token)
		if err != nil {
			log.Printf("app session: %v", err)
			problem(w, http.StatusServiceUnavailable, "try_again")
			return
		}
		if !ok {
			problem(w, http.StatusUnauthorized, "sign_in_required")
			return
		}
		if err := h.db.RenewSession(token, auth.SessionTTL); err != nil {
			log.Printf("app session renewal: %v", err)
		}
		next(w, r, u, token)
	}
}

type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Name     string `json:"name"`
	Lang     string `json:"lang"`
}

// The same checks and messages as the site's sign-in page.
func (h *handler) login(w http.ResponseWriter, r *http.Request) {
	var c credentials
	if !read(w, r, 4096, &c) {
		return
	}
	email := auth.NormalizeEmail(c.Email)
	if email == "" || c.Password == "" {
		problem(w, http.StatusBadRequest, "auth.err_required")
		return
	}
	hash, ok, err := h.db.PassHash(email)
	if err != nil {
		problem(w, http.StatusServiceUnavailable, "try_again")
		return
	}
	if !ok || !auth.CheckPassword(hash, c.Password) {
		problem(w, http.StatusUnauthorized, "auth.err_invalid")
		return
	}
	u, _, err := h.db.UserByEmail(email)
	if err != nil {
		problem(w, http.StatusServiceUnavailable, "try_again")
		return
	}
	_, old, _ := weblogin.Viewer(h.db, r)
	if err := weblogin.AppSignIn(h.db, w, u, old); err != nil {
		problem(w, http.StatusServiceUnavailable, "try_again")
	}
}

// register opens an account. An app still signed in to a guest account of
// the old site (carried over from the old app) turns that guest into it.
func (h *handler) register(w http.ResponseWriter, r *http.Request) {
	var c credentials
	if !read(w, r, 4096, &c) {
		return
	}
	email := auth.NormalizeEmail(c.Email)
	switch {
	case email == "" || c.Password == "":
		problem(w, http.StatusBadRequest, "auth.err_required")
		return
	case !auth.ValidEmail(email):
		problem(w, http.StatusBadRequest, "auth.err_bad_email")
		return
	case len(c.Password) < 6:
		problem(w, http.StatusBadRequest, "auth.err_short_pass")
		return
	}
	hash, err := auth.HashPassword(c.Password)
	if err != nil {
		problem(w, http.StatusServiceUnavailable, "try_again")
		return
	}
	name := strings.TrimSpace(c.Name)
	if len(name) > 40 {
		name = name[:40]
	}
	lang := string(i18n.Parse(c.Lang))
	viewer, old, err := weblogin.Viewer(h.db, r)
	if err != nil {
		problem(w, http.StatusServiceUnavailable, "try_again")
		return
	}
	var u db.User
	if viewer.IsGuest && viewer.ID != 0 {
		if err := h.db.ConvertGuest(viewer.ID, email, hash, name); err != nil {
			problem(w, http.StatusConflict, "auth.err_exists")
			return
		}
		u, _, err = h.db.UserByEmail(email)
	} else {
		u, err = h.db.CreateUser(email, hash, lang, name)
		if err != nil {
			problem(w, http.StatusConflict, "auth.err_exists")
			return
		}
	}
	if err != nil {
		problem(w, http.StatusServiceUnavailable, "try_again")
		return
	}
	if err := weblogin.AppSignIn(h.db, w, u, old); err != nil {
		problem(w, http.StatusServiceUnavailable, "try_again")
	}
}

func (h *handler) logout(w http.ResponseWriter, _ *http.Request, _ db.User, token string) {
	if err := h.db.DeleteSession(token); err != nil {
		problem(w, http.StatusServiceUnavailable, "try_again")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// delete removes the account with everything in it, as on the site.
func (h *handler) delete(w http.ResponseWriter, _ *http.Request, u db.User, _ string) {
	if err := h.db.DeleteUser(u.ID); err != nil {
		log.Printf("app account deletion %d: %v", u.ID, err)
		problem(w, http.StatusServiceUnavailable, "try_again")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// sync stores what the phone changed and answers with the whole account.
func (h *handler) sync(w http.ResponseWriter, r *http.Request, u db.User, _ string) {
	var c db.AppChanges
	if !read(w, r, 4<<20, &c) {
		return
	}
	if c.Mode != "" && c.Mode != db.SyncAdopt && c.Mode != db.SyncMerge {
		problem(w, http.StatusBadRequest, "invalid_request")
		return
	}
	clean(&c, u.ID, h.now())
	if err := h.db.ApplyAppChanges(r.Context(), u.ID, c, content.DefaultStandardKey()); err != nil {
		log.Printf("app sync %d: %v", u.ID, err)
		problem(w, http.StatusServiceUnavailable, "try_again")
		return
	}
	state, err := h.db.AppState(r.Context(), u.ID)
	if err != nil {
		log.Printf("app sync state %d: %v", u.ID, err)
		problem(w, http.StatusServiceUnavailable, "try_again")
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(state)
}

var eventID = regexp.MustCompile(`^[A-Za-z0-9_-]{32,128}$`)

// clean drops what the server cannot keep. A phone may have been offline for
// long, so old workouts are welcome; nothing it sends stops the rest from
// being stored, or the phone would send the same thing forever.
func clean(c *db.AppChanges, userID int64, now time.Time) {
	completions := c.Completions[:0]
	for _, e := range c.Completions {
		e.UserID = userID
		if validCompletion(&e, now) {
			completions = append(completions, e)
		}
	}
	c.Completions = completions

	activity := c.Activity[:0]
	for _, day := range c.Activity {
		if on, err := time.Parse(time.DateOnly, day); err == nil && !on.After(now.AddDate(0, 0, 1)) {
			activity = append(activity, day)
		}
	}
	c.Activity = activity

	tests := c.Tests[:0]
	for _, t := range c.Tests {
		if validTest(&t, now) {
			tests = append(tests, t)
		}
	}
	c.Tests = tests

	weights := c.Weights[:0]
	for _, e := range c.Weights {
		if on, err := time.Parse(time.DateOnly, e.On); err == nil && !on.After(now.AddDate(0, 0, 1)) && e.Kg >= 15 && e.Kg <= 300 {
			weights = append(weights, e)
		}
	}
	c.Weights = weights

	if c.Name != nil {
		c.Name.Value = strings.TrimSpace(c.Name.Value)
		if len(c.Name.Value) > 40 {
			c.Name.Value = c.Name.Value[:40]
		}
	}
	if c.Lang != nil && !i18n.Valid(c.Lang.Value) {
		c.Lang = nil
	}
	if c.VoiceMode != nil {
		switch c.VoiceMode.Value {
		case "off", "min", "normal", "detailed":
		default:
			c.VoiceMode = nil
		}
	}
	if c.Profile != nil && !cleanProfile(&c.Profile.Value, now) {
		c.Profile = nil
	}
	if c.Programs != nil && !cleanPrograms(&c.Programs.Value) {
		c.Programs = nil
	}
}

func validCompletion(e *db.WorkoutCompletion, now time.Time) bool {
	if !eventID.MatchString(e.EventID) || e.Day < 1 || e.Day > 30 || e.Position < 0 || e.Position > 1<<30 {
		return false
	}
	at, err := time.Parse(time.RFC3339Nano, e.CompletedAt)
	if err != nil || at.After(now.Add(24*time.Hour)) || at.Before(now.AddDate(-5, 0, 0)) {
		return false
	}
	on, err := time.Parse(time.DateOnly, e.CompletedOn)
	day := time.Date(at.UTC().Year(), at.UTC().Month(), at.UTC().Day(), 0, 0, 0, 0, time.UTC)
	if err != nil || on.Before(day.AddDate(0, 0, -1)) || on.After(day.AddDate(0, 0, 1)) {
		return false
	}
	e.CompletedAt = at.UTC().Format(time.RFC3339Nano)
	return true
}

func validTest(t *db.AppTest, now time.Time) bool {
	in := func(v, lo, hi int) bool { return v >= lo && v <= hi }
	at, err := time.Parse(time.RFC3339Nano, t.TakenAt)
	if err != nil || at.After(now.Add(24*time.Hour)) || t.ID == "" || len(t.ID) > 64 ||
		!in(t.PushUps, -1, 1000) || !in(t.Squats, -1, 1000) || !in(t.PlankSec, -1, 36000) || !in(t.PullUps, -1, 1000) ||
		!in(t.Score, -1, 100) || !in(t.WeightPoints, 0, 100) {
		return false
	}
	t.TakenAt = at.UTC().Format(time.RFC3339)
	return true
}

// cleanProfile keeps the answers the site would keep.
func cleanProfile(p *db.AppProfile, now time.Time) bool {
	switch p.Figure {
	case "m", "f", "b", "g":
	default:
		return false
	}
	within := func(v, lo, hi int) int {
		if v < lo || v > hi {
			return 0
		}
		return v
	}
	if !fitness.ValidBirth(p.BirthYear, p.BirthMonth, now) {
		p.BirthYear, p.BirthMonth = 0, 0
	}
	p.Height, p.Weight = within(p.Height, 80, 250), within(p.Weight, 15, 300)
	p.Concerns = strings.Join(fitness.ParseConcerns(p.Concerns), ",")
	return true
}

// cleanPrograms refuses programs the site could not open. Their text is kept
// as the phone wrote it: the phone compares it to notice a changed program.
func cleanPrograms(p *db.AppPrograms) bool {
	valid := func(raw string) bool {
		r, err := content.ParseResolved(raw)
		return err == nil && len(r.Days) > 0
	}
	if p.Program != "" && !valid(p.Program) {
		return false
	}
	rows := p.Rows[:0]
	current := p.Current == 0
	for _, row := range p.Rows {
		if !valid(row.Program) {
			continue
		}
		row.Name = app.CleanProgramName(row.Name)
		row.Level = within(row.Level, -3, 3)
		row.Rounds = content.ClampRounds(row.Rounds)
		for _, rest := range []*int{row.RestWarmup, row.RestMain, row.RestCooldown} {
			if rest != nil {
				*rest = within(*rest, 0, 600)
			}
		}
		current = current || row.ID == p.Current
		rows = append(rows, row)
	}
	p.Rows = rows
	if !current {
		return false
	}
	p.Level = within(p.Level, -3, 3)
	p.Rounds = content.ClampRounds(p.Rounds)
	p.RestWarmup, p.RestMain, p.RestCooldown = within(p.RestWarmup, 0, 600), within(p.RestMain, 0, 600), within(p.RestCooldown, 0, 600)
	return true
}

func within(v, lo, hi int) int {
	return max(lo, min(v, hi))
}

// startHandoff runs in the browser the old Android app used. It hands the
// browser's account to the app that asked, by a one-time code that only the
// holder of the challenge's verifier can redeem. The code goes to the app by
// its package, so no other app can catch it.
func (h *handler) startHandoff(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	challenge := r.URL.Query().Get("challenge")
	back := url.Values{}
	if len(challenge) == 43 {
		if c, err := r.Cookie("session"); err == nil {
			if u, ok, err := h.db.SessionUser(c.Value); err == nil && ok {
				if code, err := auth.NewToken(); err == nil && h.db.StartHandoff(digest(code), challenge, u.ID) == nil {
					back.Set("code", code)
				}
			}
		}
	}
	if back.Get("code") == "" {
		back.Set("none", "1")
	}
	http.Redirect(w, r, "intent://handoff?"+back.Encode()+"#Intent;scheme=morning30-auth;package="+AndroidPackage+";end", http.StatusSeeOther)
}

func digest(s string) []byte {
	sum := sha256.Sum256([]byte(s))
	return sum[:]
}

func (h *handler) finishHandoff(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Code     string `json:"code"`
		Verifier string `json:"verifier"`
	}
	if !read(w, r, 1024, &req) {
		return
	}
	userID, challenge, ok, err := h.db.TakeHandoff(digest(req.Code))
	if err != nil {
		problem(w, http.StatusServiceUnavailable, "try_again")
		return
	}
	if !ok || base64.RawURLEncoding.EncodeToString(digest(req.Verifier)) != challenge {
		problem(w, http.StatusUnauthorized, "sign_in_required")
		return
	}
	u, err := h.db.UserByID(userID)
	if err == nil {
		err = weblogin.AppSignIn(h.db, w, u, "")
	}
	if err != nil {
		problem(w, http.StatusServiceUnavailable, "try_again")
	}
}
