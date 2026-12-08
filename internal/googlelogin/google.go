// Package googlelogin signs users in using Google's authorization-code flow.
package googlelogin

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"morning30/internal/auth"
	"morning30/internal/db"
	"morning30/internal/i18n"
	"morning30/internal/weblogin"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

// AndroidPackage is the app on Android.
const AndroidPackage = "com.morning30.app"

const (
	callbackURL = "https://morning30.com/auth/google/callback"
	issuer      = "https://accounts.google.com"
	flowCookie  = "__Host-morning30-google"
	flowTTL     = 10 * time.Minute
)

type handler struct {
	db          *db.DB
	config      oauth2.Config
	verifier    *oidc.IDTokenVerifier
	client      *http.Client
	endSessions func(string, int64)
}

func Register(mux *http.ServeMux, database *db.DB, endSessions func(string, int64)) {
	client := &http.Client{Timeout: 12 * time.Second}
	id := strings.TrimSpace(os.Getenv("GOOGLE_CLIENT_ID"))
	keys := oidc.NewRemoteKeySet(oidc.ClientContext(context.Background(), client), "https://www.googleapis.com/oauth2/v3/certs")
	h := &handler{
		db: database, client: client, endSessions: endSessions,
		verifier: oidc.NewVerifier(issuer, keys, &oidc.Config{ClientID: id}),
		config: oauth2.Config{
			ClientID: id, ClientSecret: strings.TrimSpace(os.Getenv("GOOGLE_CLIENT_SECRET")),
			RedirectURL: callbackURL, Scopes: []string{"openid", "email", "profile"},
			Endpoint: oauth2.Endpoint{
				AuthURL: issuer + "/o/oauth2/v2/auth", TokenURL: "https://oauth2.googleapis.com/token",
				AuthStyle: oauth2.AuthStyleInParams,
			},
		},
	}
	mux.HandleFunc("GET /auth/google/start", h.start)
	mux.HandleFunc("GET /auth/google/callback", h.callback)
	mux.HandleFunc("POST /auth/google/ios/finish", h.iosFinish)
}

// Older WKWebView shells do not support the system authentication session.
func SupportedBrowser(ua string) bool {
	return !strings.Contains(ua, "morning30-ios") || strings.Contains(ua, "morning30-google-auth/1")
}

func headers(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("X-Content-Type-Options", "nosniff")
}

// Bind the time, browser, intent and original morning30 session. The verifier
// stays in an HttpOnly cookie. Only its S256 challenge is sent to Google.
func (h *handler) state(intent, issued, verifier, session string, viewerID int64) string {
	mac := hmac.New(sha256.New, []byte(h.config.ClientSecret))
	fmt.Fprintf(mac, "%s\x00%s\x00%s\x00%s\x00%d", intent, issued, verifier, session, viewerID)
	return intent + "." + issued + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func nonce(verifier string) string {
	sum := sha256.Sum256([]byte("morning30 OIDC nonce\x00" + verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func (h *handler) start(w http.ResponseWriter, r *http.Request) {
	headers(w)
	mode := authMode(r)
	native := mode != "web"
	if h.config.ClientID == "" || h.config.ClientSecret == "" || !SupportedBrowser(r.UserAgent()) ||
		(strings.Contains(r.UserAgent(), "morning30-ios") && !native) {
		problem(w, r, http.StatusServiceUnavailable, "auth.google_retry")
		return
	}
	viewer, session, err := weblogin.Viewer(h.db, r)
	if err != nil {
		problem(w, r, http.StatusServiceUnavailable, "auth.google_retry")
		return
	}
	intent := mode
	if r.URL.Query().Get("link") == "1" {
		if viewer.ID == 0 || viewer.IsGuest {
			problem(w, r, http.StatusConflict, "auth.google_conflict")
			return
		}
		intent += "-link"
	}
	verifier := oauth2.GenerateVerifier()
	state := h.state(intent, strconv.FormatInt(time.Now().Unix(), 10), verifier, session, viewer.ID)
	address := h.config.AuthCodeURL(state, oidc.Nonce(nonce(verifier)), oauth2.S256ChallengeOption(verifier), oauth2.SetAuthURLParam("prompt", "select_account"))
	http.SetCookie(w, weblogin.Cookie(flowCookie, verifier, int(flowTTL.Seconds())))
	if native {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"authorization_url": address})
		return
	}
	http.Redirect(w, r, address, http.StatusSeeOther)
}

func (h *handler) callback(w http.ResponseWriter, r *http.Request) {
	headers(w)
	values := r.URL.Query()
	state := values.Get("state")
	intent, _, _ := strings.Cut(state, ".")
	if mode, _, _ := strings.Cut(intent, "-"); mode == "ios" || mode == "app" || mode == "android" {
		// The system browser cannot access the app's WKWebView cookies.
		// Return the single-use code to the initiating app. It is redeemable
		// only on our server with that web view's original verifier and session.
		if len(state) > 128 || len(values.Get("code")) > 2048 {
			problem(w, r, http.StatusBadRequest, "auth.google_retry")
			return
		}
		back := url.Values{"state": {state}}
		if values.Get("error") != "" {
			back.Set("error", "access_denied")
		} else {
			back.Set("code", values.Get("code"))
		}
		if mode == "android" {
			// Addressed to the app by its package: another app that claims
			// the scheme cannot catch the code.
			http.Redirect(w, r, "intent://callback?"+back.Encode()+"#Intent;scheme=morning30-auth;package="+AndroidPackage+";end", http.StatusSeeOther)
			return
		}
		http.Redirect(w, r, "morning30-auth://callback?"+back.Encode(), http.StatusSeeOther)
		return
	}
	h.finish(w, r, values, false)
}

func (h *handler) iosFinish(w http.ResponseWriter, r *http.Request) {
	headers(w)
	r.Body = http.MaxBytesReader(w, r.Body, 8192)
	if err := r.ParseForm(); err != nil {
		problem(w, r, http.StatusBadRequest, "auth.google_retry")
		return
	}
	h.finish(w, r, r.PostForm, true)
}

// authMode is who started the sign-in: the site, the old iPhone shell or the
// phone app on the iPhone or on Android.
func authMode(r *http.Request) string {
	switch {
	case r.Header.Get("X-Morning30-Auth") == "app-android":
		return "android"
	case weblogin.App(r):
		return "app"
	case r.Header.Get("X-Morning30-Auth") == "ios":
		return "ios"
	}
	return "web"
}

func (h *handler) finish(w http.ResponseWriter, r *http.Request, values url.Values, native bool) {
	state := strings.Split(values.Get("state"), ".")
	c, err := r.Cookie(flowCookie)
	if h.config.ClientSecret == "" || len(state) != 3 || err != nil || len(c.Value) != 43 {
		problem(w, r, http.StatusBadRequest, "auth.google_retry")
		return
	}
	expectedMode := "web"
	if native {
		// The old iPhone shell finishes without saying who it is.
		expectedMode = "ios"
		if weblogin.App(r) {
			expectedMode = authMode(r)
		}
	}
	link := state[0] == expectedMode+"-link"
	if !link && state[0] != expectedMode {
		problem(w, r, http.StatusBadRequest, "auth.google_retry")
		return
	}
	viewer, session, err := weblogin.Viewer(h.db, r)
	if err != nil {
		problem(w, r, http.StatusServiceUnavailable, "auth.google_retry")
		return
	}
	issued, err := strconv.ParseInt(state[1], 10, 64)
	elapsed := time.Since(time.Unix(issued, 0))
	expected := h.state(state[0], state[1], c.Value, session, viewer.ID)
	if err != nil || elapsed < 0 || elapsed > flowTTL || !hmac.Equal([]byte(expected), []byte(values.Get("state"))) {
		problem(w, r, http.StatusBadRequest, "auth.google_retry")
		return
	}
	http.SetCookie(w, weblogin.Cookie(flowCookie, "", -1))
	if values.Get("error") != "" || values.Get("code") == "" {
		problem(w, r, http.StatusBadRequest, "auth.google_retry")
		return
	}
	ctx, cancel := context.WithTimeout(oidc.ClientContext(r.Context(), h.client), 20*time.Second)
	defer cancel()
	identity, err := h.identity(ctx, values.Get("code"), c.Value)
	if err != nil {
		problem(w, r, http.StatusUnauthorized, "auth.google_retry")
		return
	}
	var u db.User
	if link {
		u, err = h.db.LinkGoogle(ctx, identity, viewer.ID)
	} else {
		lang := string(i18n.FromAcceptLanguage(r.Header.Get("Accept-Language")))
		u, err = h.db.SignInGoogle(ctx, identity, viewer.ID, lang)
	}
	switch {
	case errors.Is(err, db.ErrEmailTaken):
		problem(w, r, http.StatusConflict, "auth.google_exists")
		return
	case errors.Is(err, db.ErrGoogleAccountConflict):
		problem(w, r, http.StatusConflict, "auth.google_conflict")
		return
	case err != nil:
		problem(w, r, http.StatusServiceUnavailable, "auth.google_retry")
		return
	}
	if expectedMode == "app" || expectedMode == "android" {
		if err := weblogin.AppSignIn(h.db, w, u, session); err != nil {
			problem(w, r, http.StatusServiceUnavailable, "auth.google_retry")
		}
		return
	}
	if err := weblogin.Complete(h.db, w, r, viewer, u, session, h.endSessions); err != nil {
		problem(w, r, http.StatusServiceUnavailable, "auth.google_retry")
		return
	}
	dest := "/"
	if link {
		dest = "/settings"
	}
	http.Redirect(w, r, dest, http.StatusSeeOther)
}

func (h *handler) identity(ctx context.Context, code, verifier string) (db.GoogleIdentity, error) {
	token, err := h.config.Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		return db.GoogleIdentity{}, err
	}
	raw, _ := token.Extra("id_token").(string)
	id, err := h.verifier.Verify(ctx, raw)
	if err != nil {
		return db.GoogleIdentity{}, err
	}
	var claims struct {
		Email         string `json:"email"`
		EmailVerified bool   `json:"email_verified"`
		Name          string `json:"name"`
		Authorized    string `json:"azp"`
	}
	if err = id.Claims(&claims); err != nil {
		return db.GoogleIdentity{}, err
	}
	if subtle.ConstantTimeCompare([]byte(id.Nonce), []byte(nonce(verifier))) != 1 ||
		id.Subject == "" || !claims.EmailVerified || !auth.ValidEmail(claims.Email) ||
		(claims.Authorized != "" && claims.Authorized != h.config.ClientID) {
		return db.GoogleIdentity{}, errors.New("incomplete or mismatched Google identity")
	}
	return db.GoogleIdentity{Subject: id.Subject, Email: claims.Email, Name: claims.Name}, nil
}

var errorPage = template.Must(template.New("google-login").Parse(`<!doctype html><html lang="{{.Lang}}"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>morning30</title></head><body><main><h1>morning30</h1><p>{{.Message}}</p><a href="/settings">{{.Back}}</a></main></body></html>`))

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
