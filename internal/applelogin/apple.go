package applelogin

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"html/template"
	"log"
	"net/http"
	"strings"
	"time"

	"morning30/internal/db"
	"morning30/internal/i18n"
	"morning30/internal/weblogin"
)

const flowCookie = "__Host-morning30-apple"

func (p *provider) Available(ua string) bool {
	return p != nil && strings.Contains(ua, "morning30-ios") && strings.Contains(ua, "morning30-apple-auth/1")
}

type handler struct {
	provider    *provider
	db          *db.DB
	endSessions func(string, int64)
}

func (p *provider) Register(ctx context.Context, mux *http.ServeMux, database *db.DB, endSessions func(string, int64)) {
	h := &handler{provider: p, db: database, endSessions: endSessions}
	mux.HandleFunc("POST /auth/apple/start", h.start)
	mux.HandleFunc("POST /auth/apple/finish", h.finish)
	if p != nil {
		go h.revocations(ctx)
	}
}

func (h *handler) allowed(w http.ResponseWriter, r *http.Request) bool {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if weblogin.App(r) {
		// The app on the iPhone; its requests carry no Origin.
		if h.provider == nil {
			problem(w, r, http.StatusServiceUnavailable, "auth.apple_retry")
			return false
		}
		return true
	}
	if !h.provider.Available(r.UserAgent()) || r.Header.Get("X-Morning30-Auth") != "ios" {
		problem(w, r, http.StatusServiceUnavailable, "auth.apple_retry")
		return false
	}
	if origin := r.Header.Get("Origin"); origin != "" && origin != "https://morning30.com" {
		problem(w, r, http.StatusForbidden, "auth.apple_retry")
		return false
	}
	return true
}

func hash(s string) []byte { digest := sha256.Sum256([]byte(s)); return digest[:] }

func (h *handler) start(w http.ResponseWriter, r *http.Request) {
	if !h.allowed(w, r) {
		return
	}
	viewer, session, err := weblogin.Viewer(h.db, r)
	if err != nil {
		problem(w, r, http.StatusServiceUnavailable, "auth.apple_retry")
		return
	}
	nonce, cookie := newNonce(), newNonce()
	if err = h.db.StartAppleChallenge(r.Context(), hash(cookie), hash(session), viewer.ID, nonce); err != nil {
		problem(w, r, http.StatusServiceUnavailable, "auth.apple_retry")
		return
	}
	http.SetCookie(w, weblogin.Cookie(flowCookie, cookie, 300))
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"nonce": nonce})
}

func (h *handler) finish(w http.ResponseWriter, r *http.Request) {
	if !h.allowed(w, r) {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 32<<10)
	if err := r.ParseForm(); err != nil {
		problem(w, r, http.StatusBadRequest, "auth.apple_retry")
		return
	}
	viewer, session, err := weblogin.Viewer(h.db, r)
	if err != nil {
		problem(w, r, http.StatusServiceUnavailable, "auth.apple_retry")
		return
	}
	c, err := r.Cookie(flowCookie)
	if err != nil || len(c.Value) != 64 {
		problem(w, r, http.StatusBadRequest, "auth.apple_retry")
		return
	}
	nonce, err := h.db.TakeAppleChallenge(r.Context(), hash(c.Value), hash(session), viewer.ID)
	http.SetCookie(w, weblogin.Cookie(flowCookie, "", -1))
	if err != nil {
		problem(w, r, http.StatusBadRequest, "auth.apple_retry")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	identity, err := h.provider.identity(ctx, r.PostForm.Get("identity_token"), r.PostForm.Get("code"), nonce)
	if err != nil {
		problem(w, r, http.StatusUnauthorized, "auth.apple_retry")
		return
	}
	lang := string(i18n.FromAcceptLanguage(r.Header.Get("Accept-Language")))
	u, err := h.db.SignInApple(ctx, identity.sub, identity.email, lang, viewer.ID, identity.token)
	switch {
	case errors.Is(err, db.ErrEmailTaken), errors.Is(err, db.ErrIdentityConflict):
		problem(w, r, http.StatusConflict, "auth.apple_conflict")
		return
	case err != nil:
		problem(w, r, http.StatusServiceUnavailable, "auth.apple_retry")
		return
	}
	if weblogin.App(r) {
		if err := weblogin.AppSignIn(h.db, w, u, session); err != nil {
			problem(w, r, http.StatusServiceUnavailable, "auth.apple_retry")
		}
		return
	}
	if err := weblogin.Complete(h.db, w, r, viewer, u, session, h.endSessions); err != nil {
		problem(w, r, http.StatusServiceUnavailable, "auth.apple_retry")
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

var errorPage = template.Must(template.New("apple-sign-in").Parse(`<!doctype html><html lang="{{.Lang}}"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>morning30</title></head><body><main><h1>morning30</h1><p>{{.Message}}</p><a href="/login">{{.Back}}</a></main></body></html>`))

func problem(w http.ResponseWriter, r *http.Request, status int, key string) {
	if weblogin.App(r) {
		weblogin.AppProblem(w, status, key)
		return
	}
	lang := i18n.FromAcceptLanguage(r.Header.Get("Accept-Language"))
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_ = errorPage.Execute(w, struct{ Lang, Message, Back string }{string(lang), i18n.T(lang, key), i18n.T(lang, "auth.google_back")})
}

func (h *handler) revocations(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		if err := h.revokePending(ctx); err != nil && ctx.Err() == nil {
			log.Print("Apple token revocation pending; will retry")
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (h *handler) revokePending(ctx context.Context) error {
	for range 32 {
		job, err := h.db.NextAppleRevocation(ctx)
		if err != nil || job == nil {
			return err
		}
		if err = h.provider.revoke(ctx, job.Token); err != nil {
			return err
		}
		if err = h.db.FinishAppleRevocation(ctx, job.ID); err != nil {
			return err
		}
	}
	return nil
}
