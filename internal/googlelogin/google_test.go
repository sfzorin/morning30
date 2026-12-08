package googlelogin

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"morning30/internal/auth"
	"morning30/internal/db"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

// Exercise the real OAuth client and OIDC verifier with a local token endpoint
// and public key set. Each authorization code works once with its own verifier.
type googleTestServer struct {
	t       *testing.T
	h       *handler
	key     *rsa.PrivateKey
	issued  int
	claimed int
	grants  map[string]*testGrant
}

type testGrant struct {
	challenge string
	claims    map[string]any
}

func newGoogleTestServer(t *testing.T) *googleTestServer {
	t.Helper()
	d, err := db.Open(filepath.Join(t.TempDir(), "google.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	provider := &googleTestServer{t: t, key: key, grants: make(map[string]*testGrant)}
	client := &http.Client{Transport: provider}
	keys := oidc.NewRemoteKeySet(oidc.ClientContext(t.Context(), client), "https://provider.test/keys")
	provider.h = &handler{
		db: d, client: client,
		verifier: oidc.NewVerifier(issuer, keys, &oidc.Config{ClientID: "test-client"}),
		config: oauth2.Config{
			ClientID: "test-client", ClientSecret: "test-secret", RedirectURL: callbackURL,
			Scopes:   []string{"openid", "email", "profile"},
			Endpoint: oauth2.Endpoint{AuthURL: "https://provider.test/auth", TokenURL: "https://provider.test/token", AuthStyle: oauth2.AuthStyleInParams},
		},
	}
	return provider
}

func (s *googleTestServer) RoundTrip(req *http.Request) (*http.Response, error) {
	rec := httptest.NewRecorder()
	rec.Header().Set("Content-Type", "application/json")
	b64 := base64.RawURLEncoding.EncodeToString
	switch req.URL.Path {
	case "/keys":
		pub := s.key.PublicKey
		err := json.NewEncoder(rec).Encode(map[string]any{"keys": []any{map[string]string{
			"kty": "RSA", "kid": "test", "alg": "RS256", "use": "sig",
			"n": b64(pub.N.Bytes()), "e": b64(big.NewInt(int64(pub.E)).Bytes()),
		}}})
		if err != nil {
			return nil, err
		}
	case "/token":
		s.claimed++
		if err := req.ParseForm(); err != nil {
			return nil, err
		}
		form := req.PostForm
		code := form.Get("code")
		grant := s.grants[code]
		delete(s.grants, code)
		challenge := sha256.Sum256([]byte(form.Get("code_verifier")))
		if grant == nil || b64(challenge[:]) != grant.challenge || form.Get("grant_type") != "authorization_code" ||
			form.Get("client_id") != "test-client" || form.Get("client_secret") != "test-secret" || form.Get("redirect_uri") != callbackURL {
			rec.WriteHeader(http.StatusBadRequest)
			fmt.Fprint(rec, `{"error":"invalid_grant"}`)
			return rec.Result(), nil
		}
		body, err := json.Marshal(grant.claims)
		if err != nil {
			return nil, err
		}
		signed := b64([]byte(`{"alg":"RS256","kid":"test","typ":"JWT"}`)) + "." + b64(body)
		digest := sha256.Sum256([]byte(signed))
		sig, err := rsa.SignPKCS1v15(rand.Reader, s.key, crypto.SHA256, digest[:])
		if err != nil {
			return nil, err
		}
		if err := json.NewEncoder(rec).Encode(map[string]string{
			"access_token": "test-access", "token_type": "Bearer", "id_token": signed + "." + b64(sig),
		}); err != nil {
			return nil, err
		}
	default:
		return nil, fmt.Errorf("unrecognized provider endpoint %q", req.URL.Path)
	}
	return rec.Result(), nil
}

type browserFlow struct {
	session string
	cookie  *http.Cookie
	state   string
	code    string
}

func (s *googleTestServer) start(session, email string, link, ios bool) browserFlow {
	s.t.Helper()
	address := "https://morning30.com/auth/google/start"
	if link {
		address += "?link=1"
	}
	req := httptest.NewRequest(http.MethodGet, address, nil)
	if session != "" {
		req.AddCookie(&http.Cookie{Name: "session", Value: session})
	}
	if ios {
		req.Header.Set("User-Agent", "morning30-ios morning30-google-auth/1")
		req.Header.Set("X-Morning30-Auth", "ios")
	}
	rec := httptest.NewRecorder()
	s.h.start(rec, req)
	var authorization string
	if ios {
		var data map[string]string
		if err := json.Unmarshal(rec.Body.Bytes(), &data); err != nil || rec.Code != http.StatusOK {
			s.t.Fatalf("iOS start = %d, %v", rec.Code, err)
		}
		authorization = data["authorization_url"]
	} else {
		if rec.Code != http.StatusSeeOther {
			s.t.Fatalf("start = %d", rec.Code)
		}
		authorization = rec.Header().Get("Location")
	}
	u, err := url.Parse(authorization)
	if err != nil {
		s.t.Fatal(err)
	}
	values := u.Query()
	if values.Get("prompt") != "select_account" || values.Get("code_challenge_method") != "S256" || values.Get("code_challenge") == "" || values.Get("nonce") == "" ||
		values.Get("state") == "" || values.Get("redirect_uri") != callbackURL || values.Get("client_id") != "test-client" {
		s.t.Fatal("incomplete authorization request")
	}
	s.issued++
	code := "test-code-" + strconv.Itoa(s.issued)
	s.grants[code] = &testGrant{
		challenge: values.Get("code_challenge"),
		claims: map[string]any{
			"iss": issuer, "aud": "test-client", "sub": "subject-for-" + email, "exp": time.Now().Add(time.Hour).Unix(),
			"iat": time.Now().Unix(), "nonce": values.Get("nonce"), "email": email, "email_verified": true, "name": "Account Owner",
		},
	}
	c := responseCookie(rec, flowCookie)
	if c == nil || !c.Secure || !c.HttpOnly || c.SameSite != http.SameSiteLaxMode || c.Path != "/" {
		s.t.Fatal("missing or insecure flow cookie")
	}
	return browserFlow{session, c, values.Get("state"), code}
}

func responseCookie(rec *httptest.ResponseRecorder, name string) *http.Cookie {
	for _, c := range rec.Result().Cookies() {
		if c.Name == name {
			return c
		}
	}
	return nil
}

func (f browserFlow) request(native bool, values url.Values) *http.Request {
	if values == nil {
		values = url.Values{"state": {f.state}, "code": {f.code}}
	}
	var r *http.Request
	if native {
		r = httptest.NewRequest(http.MethodPost, "https://morning30.com/auth/google/ios/finish", strings.NewReader(values.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	} else {
		r = httptest.NewRequest(http.MethodGet, callbackURL+"?"+values.Encode(), nil)
	}
	if f.session != "" {
		r.AddCookie(&http.Cookie{Name: "session", Value: f.session})
	}
	if f.cookie != nil {
		r.AddCookie(f.cookie)
	}
	return r
}

func (s *googleTestServer) finishWeb(f browserFlow) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	s.h.callback(rec, f.request(false, nil))
	return rec
}

func (s *googleTestServer) signedIn(rec *httptest.ResponseRecorder, path string, userID int64) {
	s.t.Helper()
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != path {
		s.t.Fatalf("finish = %d %q, want redirect to %s", rec.Code, rec.Header().Get("Location"), path)
	}
	session := responseCookie(rec, "session")
	if session == nil || !session.Secure || !session.HttpOnly || session.MaxAge <= 0 {
		s.t.Fatal("missing or insecure signed-in session cookie")
	}
	if got, ok, err := s.h.db.SessionUser(session.Value); err != nil || !ok || got.IsGuest || got.ID != userID {
		s.t.Fatalf("signed-in session = %+v, %v, %v", got, ok, err)
	}
	for _, name := range []string{flowCookie, "doors"} {
		if c := responseCookie(rec, name); c == nil || c.MaxAge >= 0 {
			s.t.Fatalf("cookie %s did not expire", name)
		}
	}
}

func (s *googleTestServer) guest(session string, position int) db.User {
	s.t.Helper()
	u, err := s.h.db.CreateGuest("guest:"+session, "ru")
	if err != nil {
		s.t.Fatal(err)
	}
	if err := s.h.db.CreateSession(session, u.ID, time.Hour); err != nil {
		s.t.Fatal(err)
	}
	if err := s.h.db.CompleteCycleDay(u.ID, position, 30); err != nil {
		s.t.Fatal(err)
	}
	return u
}

func TestGoogleSignInOnTwoDevices(t *testing.T) {
	s := newGoogleTestServer(t)
	const email = "owner@example.com"
	var ended []int64
	s.h.endSessions = func(current string, guest int64) {
		if current != "doors-session" {
			t.Errorf("ended Doors session %q", current)
		}
		ended = append(ended, guest)
	}
	signIn := func(session string, expectedID int64) *http.Cookie {
		f := s.start(session, email, false, false)
		req := f.request(false, nil)
		req.AddCookie(&http.Cookie{Name: "doors", Value: "doors-session"})
		rec := httptest.NewRecorder()
		s.h.callback(rec, req)
		s.signedIn(rec, "/", expectedID)
		return responseCookie(rec, auth.GuestReturnCookie)
	}
	first := s.guest("first", 7)
	if saved := signIn("first", first.ID); saved != nil {
		t.Fatal("first device saved a return cookie for the upgraded account")
	}
	if _, ok, err := s.h.db.SessionUser("first"); ok || err != nil {
		t.Fatalf("prior guest cookie = %v, %v", ok, err)
	}
	second := s.guest("second", 2)
	saved := signIn("second", first.ID)
	if saved == nil || saved.Value != "second" || saved.Path != "/" || saved.Domain != "" ||
		!saved.Secure || !saved.HttpOnly || saved.SameSite != http.SameSiteLaxMode || saved.MaxAge <= 0 {
		t.Fatal("second device did not retain its original guest token in a protected return cookie")
	}
	if original, ok, err := s.h.db.SessionUser(saved.Value); err != nil || !ok || original != second {
		t.Fatalf("return cookie loaded guest = %+v, %v, %v", original, ok, err)
	}
	if len(ended) != 2 || ended[0] != first.ID || ended[1] != 0 {
		t.Fatalf("expired guest framework sessions = %v", ended)
	}
	for userID, want := range map[int64]int{first.ID: 7, second.ID: 2} {
		if pos, err := s.h.db.Position(userID); err != nil || pos != want {
			t.Fatalf("user %d position = %d, %v, want %d", userID, pos, err, want)
		}
	}
}

func TestGoogleCallbackNeedsOriginalFlowAndVerifiedClaims(t *testing.T) {
	s := newGoogleTestServer(t)
	original := s.guest("original", 4)
	s.guest("second", 1)
	for _, cause := range []string{"session changed", "state changed", "flow expired", "cookie missing", "canceled", "wrong nonce", "unverified email", "wrong audience", "wrong issuer"} {
		t.Run(cause, func(t *testing.T) {
			f := s.start("original", "test@example.com", false, false)
			values := url.Values{"state": {f.state}, "code": {f.code}}
			want := http.StatusBadRequest
			switch cause {
			case "session changed":
				f.session = "second"
			case "state changed":
				values.Set("state", f.state+"x")
			case "flow expired":
				issued := strconv.FormatInt(time.Now().Add(-2*flowTTL).Unix(), 10)
				values.Set("state", s.h.state("web", issued, f.cookie.Value, f.session, original.ID))
			case "cookie missing":
				f.cookie = nil
			case "canceled":
				values.Del("code")
				values.Set("error", "access_denied")
			case "wrong nonce":
				want = http.StatusUnauthorized
				s.grants[f.code].claims["nonce"] = "unrelated"
			case "unverified email":
				want = http.StatusUnauthorized
				s.grants[f.code].claims["email_verified"] = false
			case "wrong audience":
				want = http.StatusUnauthorized
				s.grants[f.code].claims["aud"] = "another-client"
			case "wrong issuer":
				want = http.StatusUnauthorized
				s.grants[f.code].claims["iss"] = "https://other.test"
			}
			before := s.claimed
			rec := httptest.NewRecorder()
			s.h.callback(rec, f.request(false, values))
			if rec.Code != want || responseCookie(rec, "session") != nil {
				t.Fatalf("invalid callback = %d, want %d, with no new session", rec.Code, want)
			}
			if want == http.StatusBadRequest && before != s.claimed {
				t.Fatal("invalid local flow reached token exchange")
			}
			if got, ok, err := s.h.db.SessionUser("original"); got != original || !ok || err != nil {
				t.Fatalf("failed sign-in changed guest = %+v, %v, %v", got, ok, err)
			}
		})
	}
}

func TestGoogleExplicitAccountLink(t *testing.T) {
	s := newGoogleTestServer(t)
	const email = "existing@example.com"
	u, err := s.h.db.CreateUser(email, "existing password hash", "en", "Owner")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.h.db.CreateSession("password-session", u.ID, time.Hour); err != nil {
		t.Fatal(err)
	}
	for _, session := range []string{"", "password-session"} {
		if rec := s.finishWeb(s.start(session, email, false, false)); rec.Code != http.StatusConflict || responseCookie(rec, "session") != nil {
			t.Fatalf("implicit link = %d", rec.Code)
		}
	}
	if rec := s.finishWeb(s.start("password-session", "other@example.com", true, false)); rec.Code != http.StatusConflict {
		t.Fatalf("mismatched email = %d", rec.Code)
	}
	s.signedIn(s.finishWeb(s.start("password-session", email, true, false)), "/settings", u.ID)
	s.signedIn(s.finishWeb(s.start("", email, false, false)), "/", u.ID)
}

func TestGoogleIOSSystemBrowserHandoff(t *testing.T) {
	s := newGoogleTestServer(t)
	u := s.guest("webview-session", 5)
	app := s.start("webview-session", "ios@example.com", false, true)
	systemBrowser := app
	systemBrowser.session, systemBrowser.cookie = "", nil
	relay := s.finishWeb(systemBrowser)
	dest, err := url.Parse(relay.Header().Get("Location"))
	if err != nil || relay.Code != http.StatusSeeOther || dest.Scheme != "morning30-auth" || dest.Host != "callback" ||
		dest.Query().Get("state") != app.state || dest.Query().Get("code") != app.code || s.claimed != 0 || responseCookie(relay, "session") != nil {
		t.Fatalf("system browser handoff = %d, %v", relay.Code, err)
	}
	missingAppCookies := httptest.NewRecorder()
	s.h.iosFinish(missingAppCookies, systemBrowser.request(true, dest.Query()))
	if missingAppCookies.Code != http.StatusBadRequest || s.claimed != 0 {
		t.Fatalf("handoff without initiating web view cookies = %d", missingAppCookies.Code)
	}
	appResult := httptest.NewRecorder()
	s.h.iosFinish(appResult, app.request(true, dest.Query()))
	s.signedIn(appResult, "/", u.ID)
}

// The phone app keeps its session as a bearer token. Its sign-in finishes
// with a token in JSON, and on Android the code goes back to the app by its
// package, so another app claiming the scheme cannot take it.
func TestGoogleInThePhoneApp(t *testing.T) {
	for _, platform := range []string{"app", "app-android"} {
		s := newGoogleTestServer(t)
		start := httptest.NewRequest(http.MethodGet, "https://morning30.com/auth/google/start", nil)
		start.Header.Set("User-Agent", "Dart/3.10 (dart:io)")
		start.Header.Set("X-Morning30-Auth", platform)
		rec := httptest.NewRecorder()
		s.h.start(rec, start)
		var data map[string]string
		if err := json.Unmarshal(rec.Body.Bytes(), &data); err != nil || rec.Code != http.StatusOK {
			t.Fatalf("%s start = %d, %v", platform, rec.Code, err)
		}
		authorization, _ := url.Parse(data["authorization_url"])
		state := authorization.Query().Get("state")
		s.issued++
		code := "test-code-" + strconv.Itoa(s.issued)
		s.grants[code] = &testGrant{
			challenge: authorization.Query().Get("code_challenge"),
			claims: map[string]any{
				"iss": issuer, "aud": "test-client", "sub": "subject-app", "exp": time.Now().Add(time.Hour).Unix(),
				"iat": time.Now().Unix(), "nonce": authorization.Query().Get("nonce"), "email": "app@example.com", "email_verified": true,
			},
		}
		flow := browserFlow{cookie: responseCookie(rec, flowCookie), state: state, code: code}

		relay := s.finishWeb(browserFlow{state: state, code: code})
		location := relay.Header().Get("Location")
		want := "morning30-auth://callback?"
		if platform == "app-android" {
			want = "intent://callback?"
			if !strings.HasSuffix(location, "#Intent;scheme=morning30-auth;package=com.morning30.app;end") {
				t.Fatalf("android relay = %q", location)
			}
		}
		if !strings.HasPrefix(location, want) {
			t.Fatalf("%s relay = %q", platform, location)
		}
		back, _ := url.Parse(strings.Replace(strings.Split(location, "#")[0], "intent://", "morning30-auth://", 1))

		finish := flow.request(true, back.Query())
		finish.Header.Set("X-Morning30-Auth", platform)
		done := httptest.NewRecorder()
		s.h.iosFinish(done, finish)
		var token map[string]string
		if err := json.Unmarshal(done.Body.Bytes(), &token); err != nil || done.Code != http.StatusOK || token["token"] == "" {
			t.Fatalf("%s finish = %d %s", platform, done.Code, done.Body)
		}
		if u, ok, _ := s.h.db.SessionUser(token["token"]); !ok || u.Email != "app@example.com" || u.IsGuest {
			t.Fatalf("%s session = %+v", platform, u)
		}
		if responseCookie(done, "session") != nil {
			t.Fatal("the app was given a browser cookie")
		}

		// A failure reaches the app as a message key, not a page.
		again := httptest.NewRecorder()
		s.h.iosFinish(again, finish)
		if again.Code < 400 || !strings.Contains(again.Body.String(), `"error":"auth.google_retry"`) {
			t.Fatalf("%s repeat = %d %s", platform, again.Code, again.Body)
		}
	}
}
