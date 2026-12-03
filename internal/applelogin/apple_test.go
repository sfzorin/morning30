package applelogin

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	jose "github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
	"morning30/internal/db"
)

const shellUA = "Mozilla/5.0 morning30-ios morning30-apple-auth/1"

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func storeEnv(t *testing.T) *provider {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("APPLE_PRIVATE_KEY", string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})))
	t.Setenv("APPLE_TEAM_ID", "TESTTEAM01")
	t.Setenv("APPLE_KEY_ID", "TESTKEY001")
	t.Setenv("APPLE_TOKEN_ENCRYPTION_KEY", base64.StdEncoding.EncodeToString(make([]byte, 32)))
	p, err := Load()
	if err != nil || p == nil {
		t.Fatalf("load: %v", err)
	}
	return p
}

func TestAppleAvailabilityAndInvalidConfiguration(t *testing.T) {
	for _, k := range []string{"APPLE_PRIVATE_KEY", "APPLE_TEAM_ID", "APPLE_KEY_ID", "APPLE_TOKEN_ENCRYPTION_KEY"} {
		t.Setenv(k, "")
	}
	if p, err := Load(); err != nil || p.Available(shellUA) {
		t.Fatalf("disabled config = %v", err)
	}
	t.Setenv("APPLE_PRIVATE_KEY", "invalid private data")
	if p, err := Load(); err != badConfig || p != nil {
		t.Fatal("partial config enabled")
	}
	p := storeEnv(t)
	for _, ua := range []string{"Safari", "morning30-ios", "morning30-apple-auth/1", "morning30-android"} {
		if p.Available(ua) {
			t.Fatalf("wrong client %q", ua)
		}
	}
	if !p.Available(shellUA) {
		t.Fatal("current native shell disabled")
	}
	t.Setenv("APPLE_TOKEN_ENCRYPTION_KEY", "bad")
	if p, err := Load(); p != nil || err != badConfig {
		t.Fatal("invalid token key accepted")
	}
}

type appleFixture struct {
	provider     *provider
	signer       jose.Signer
	exchanged    string
	refresh      string
	revoked      string
	exchanges    int
	revokeStatus int
}

func appleTestFixture(t *testing.T) *appleFixture {
	t.Helper()
	p := storeEnv(t)
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: key}, nil)
	if err != nil {
		t.Fatal(err)
	}
	p.verify = oidc.NewVerifier(issuer, &oidc.StaticKeySet{PublicKeys: []crypto.PublicKey{&key.PublicKey}}, &oidc.Config{ClientID: bundle, SupportedSigningAlgs: []string{oidc.RS256}})
	f := &appleFixture{provider: p, signer: signer, refresh: "test-only-refresh-token", revokeStatus: http.StatusOK}
	p.client.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
		if r.Method != "POST" || r.URL.Host != "appleid.apple.com" || r.URL.Scheme != "https" || r.URL.RawQuery != "" {
			t.Fatal("unexpected Apple request")
		}
		if err := r.ParseForm(); err != nil {
			t.Fatal(err)
		}
		if r.PostForm.Get("client_id") != bundle {
			t.Fatal("wrong app client ID")
		}
		secret, err := jwt.ParseSigned(r.PostForm.Get("client_secret"), []jose.SignatureAlgorithm{jose.ES256})
		if err != nil {
			t.Fatal(err)
		}
		var claims jwt.Claims
		if err := secret.Claims(&p.key.PublicKey, &claims); err != nil {
			t.Fatal(err)
		}
		if err := claims.Validate(jwt.Expected{Issuer: p.team, Subject: bundle, AnyAudience: jwt.Audience{issuer}, Time: time.Now()}); err != nil {
			t.Fatal(err)
		}
		if len(secret.Headers) != 1 || secret.Headers[0].KeyID != p.kid || claims.Expiry.Time().Sub(claims.IssuedAt.Time()) > 6*time.Minute {
			t.Fatal("client secret settings")
		}
		var body []byte
		status := http.StatusOK
		switch r.URL.Path {
		case "/auth/token":
			if r.PostForm.Get("grant_type") != "authorization_code" || r.PostForm.Get("code") != "native-code" {
				t.Fatal("invalid code exchange")
			}
			f.exchanges++
			body, _ = json.Marshal(map[string]string{"id_token": f.exchanged, "refresh_token": f.refresh})
		case "/auth/revoke":
			if r.PostForm.Get("token_type_hint") != "refresh_token" {
				t.Fatal("wrong revocation hint")
			}
			f.revoked = r.PostForm.Get("token")
			status = f.revokeStatus
		default:
			t.Fatalf("unexpected endpoint %s", r.URL.Path)
		}
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(string(body))), Header: make(http.Header)}, nil
	})
	return f
}

func (f *appleFixture) token(t *testing.T, nonce string, overrides map[string]any) string {
	t.Helper()
	now := time.Now()
	claims := map[string]any{"iss": issuer, "aud": bundle, "sub": "apple-subject", "nonce": nonce, "exp": now.Add(time.Hour).Unix(), "iat": now.Unix()}
	for key, value := range overrides {
		claims[key] = value
	}
	raw, err := jwt.Signed(f.signer).Claims(claims).Serialize()
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestAppleRejectsInvalidCredentials(t *testing.T) {
	f := appleTestFixture(t)
	const nonce = "test-nonce"
	native := f.token(t, nonce, nil)
	for name, overrides := range map[string]map[string]any{
		"issuer": {"iss": "https://other.invalid"}, "audience": {"aud": "other.app"}, "multiple audiences": {"aud": []string{bundle, "other.app"}}, "expired": {"exp": time.Now().Add(-time.Hour).Unix()}, "nonce": {"nonce": "mismatch"}, "subject": {"sub": ""}, "unverified email": {"email": "x@example.com", "email_verified": "false"}, "code hash": {"c_hash": "different"},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := f.provider.identity(t.Context(), f.token(t, nonce, overrides), "native-code", nonce); err == nil {
				t.Fatal("accepted invalid native token")
			}
		})
	}
	if _, err := f.provider.identity(t.Context(), native+"corrupt", "native-code", nonce); err == nil {
		t.Fatal("accepted a changed signature")
	}
	if f.exchanges != 0 {
		t.Fatal("exchanged invalid native credentials")
	}
	for name, overrides := range map[string]map[string]any{"different subject": {"sub": "another"}, "different nonce": {"nonce": "unrelated"}, "wrong audience": {"aud": "other.app"}} {
		t.Run(name, func(t *testing.T) {
			f.exchanged = f.token(t, nonce, overrides)
			if _, err := f.provider.identity(t.Context(), native, "native-code", nonce); err == nil {
				t.Fatal("accepted unrelated code exchange")
			}
		})
	}
}

func TestNativeAppleSessionAndRevocation(t *testing.T) {
	f := appleTestFixture(t)
	database, err := db.Open(filepath.Join(t.TempDir(), "app.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close() })
	g, err := database.CreateGuest("guest:local", "ru")
	if err != nil {
		t.Fatal(err)
	}
	if err := database.CreateSession("guest-session", g.ID, time.Hour); err != nil {
		t.Fatal(err)
	}
	endedGuest := int64(0)
	h := &handler{provider: f.provider, db: database, endSessions: func(_ string, guest int64) { endedGuest = guest }}
	req := func(path string, values url.Values) *http.Request {
		r := httptest.NewRequest(http.MethodPost, "https://morning30.com"+path, strings.NewReader(values.Encode()))
		r.Header.Set("User-Agent", shellUA)
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("X-Morning30-Auth", "ios")
		r.Header.Set("Origin", "https://morning30.com")
		r.AddCookie(&http.Cookie{Name: "session", Value: "guest-session"})
		return r
	}
	start := httptest.NewRecorder()
	h.start(start, req("/auth/apple/start", nil))
	var flow struct{ Nonce string }
	if start.Code != 200 || json.Unmarshal(start.Body.Bytes(), &flow) != nil || len(flow.Nonce) != 64 {
		t.Fatalf("start status %d", start.Code)
	}
	cookies := start.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != flowCookie || !cookies[0].Secure || !cookies[0].HttpOnly || cookies[0].MaxAge != 300 || cookies[0].Path != "/" {
		t.Fatal("missing secure flow cookie")
	}
	digest := sha256.Sum256([]byte("native-code"))
	native := f.token(t, flow.Nonce, map[string]any{"email": "owner@privaterelay.appleid.com", "email_verified": "true", "c_hash": base64.RawURLEncoding.EncodeToString(digest[:16])})
	f.exchanged = f.token(t, "", nil)
	form := url.Values{"code": {"native-code"}, "identity_token": {native}, "email": {"spoofed@example.com"}}
	finish := func(flowCookie *http.Cookie) *httptest.ResponseRecorder {
		r := req("/auth/apple/finish", form)
		if flowCookie != nil {
			r.AddCookie(flowCookie)
		}
		w := httptest.NewRecorder()
		h.finish(w, r)
		return w
	}
	if res := finish(nil); res.Code != 400 {
		t.Fatalf("missing cookie = %d", res.Code)
	}
	res := finish(cookies[0])
	if res.Code != 303 || res.Header().Get("Location") != "/" || endedGuest != g.ID {
		t.Fatalf("finish %d, retired guest %d", res.Code, endedGuest)
	}
	var rotated *http.Cookie
	for _, c := range res.Result().Cookies() {
		if c.Name == "session" {
			rotated = c
		}
	}
	if rotated == nil || rotated.Value == "guest-session" || !rotated.HttpOnly || !rotated.Secure {
		t.Fatal("session not rotated")
	}
	owner, ok, err := database.SessionUser(rotated.Value)
	if err != nil || !ok || owner.IsGuest || owner.ID != g.ID || owner.Email != "owner@privaterelay.appleid.com" {
		t.Fatalf("unexpected owner %+v, %v", owner, err)
	}
	if again := finish(cookies[0]); again.Code != 400 || f.exchanges != 1 {
		t.Fatal("reused original credentials")
	}
	if err := database.DeleteUser(owner.ID); err != nil {
		t.Fatal(err)
	}
	if err := h.revokePending(t.Context()); err != nil || f.revoked != f.refresh {
		t.Fatalf("did not revoke original token: %v", err)
	}
	if job, err := database.NextAppleRevocation(t.Context()); job != nil || err != nil {
		t.Fatalf("finished revocation retained: %v", err)
	}
	blocked := req("/auth/apple/start", nil)
	blocked.Header.Set("Origin", "https://unrelated.example")
	w := httptest.NewRecorder()
	h.start(w, blocked)
	if w.Code != 403 {
		t.Fatalf("cross-origin start = %d", w.Code)
	}
}

func TestRevocationRequiresAppleConfirmation(t *testing.T) {
	f := appleTestFixture(t)
	f.exchanged = f.token(t, "ok", nil)
	id, err := f.provider.identity(t.Context(), f.token(t, "ok", map[string]any{"email": "x@example.com", "email_verified": true}), "native-code", "ok")
	if err != nil || len(id.token) == 0 || strings.Contains(string(id.token), f.refresh) {
		t.Fatalf("token not sealed: %v", err)
	}
	f.revokeStatus = 503
	if err := f.provider.revoke(t.Context(), id.token); err == nil {
		t.Fatal("unavailable Apple treated as confirmed revocation")
	}
	bad := append([]byte(nil), id.token...)
	bad[len(bad)-1] ^= 1
	f.revoked = ""
	if err := f.provider.revoke(t.Context(), bad); err == nil || f.revoked != "" {
		t.Fatal("altered encryption accepted")
	}
}
