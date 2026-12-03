// Package applelogin authenticates the native iOS client with Sign in with Apple.
package applelogin

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	jose "github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
)

const (
	issuer = "https://appleid.apple.com"
	bundle = "com.morning30.app"
)

var (
	badCredentials = errors.New("Apple credentials could not be verified")
	badConfig      = errors.New("incomplete or invalid Sign in with Apple settings")
	appleKeyID     = regexp.MustCompile("^[A-Z0-9]{10}$")
)

type provider struct {
	team, kid string
	key       *ecdsa.PrivateKey
	vault     cipher.AEAD
	client    *http.Client
	verify    *oidc.IDTokenVerifier
	base      string
}

// Load disables only Apple sign-in if settings have not been provisioned.
func Load() (*provider, error) {
	team := strings.TrimSpace(os.Getenv("APPLE_TEAM_ID"))
	kid := strings.TrimSpace(os.Getenv("APPLE_KEY_ID"))
	p8 := strings.TrimSpace(os.Getenv("APPLE_PRIVATE_KEY"))
	wrap := strings.TrimSpace(os.Getenv("APPLE_TOKEN_ENCRYPTION_KEY"))
	if team == "" && kid == "" && p8 == "" && wrap == "" {
		return nil, nil
	}
	block, rest := pem.Decode([]byte(strings.ReplaceAll(p8, `\n`, "\n")))
	raw, err := base64.StdEncoding.DecodeString(wrap)
	if !appleKeyID.MatchString(team) || !appleKeyID.MatchString(kid) || block == nil || block.Type != "PRIVATE KEY" || len(strings.TrimSpace(string(rest))) != 0 || err != nil || len(raw) != 32 {
		return nil, badConfig
	}
	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, badConfig
	}
	ec, ok := key.(*ecdsa.PrivateKey)
	if !ok || ec.Curve != elliptic.P256() {
		return nil, badConfig
	}
	blockCipher, err := aes.NewCipher(raw)
	if err != nil {
		return nil, badConfig
	}
	vault, err := cipher.NewGCMWithRandomNonce(blockCipher)
	if err != nil {
		return nil, badConfig
	}
	client := &http.Client{Timeout: 12 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	keys := oidc.NewRemoteKeySet(oidc.ClientContext(context.Background(), client), issuer+"/auth/keys")
	return &provider{team: team, kid: kid, key: ec, vault: vault, client: client, base: issuer, verify: oidc.NewVerifier(issuer, keys, &oidc.Config{ClientID: bundle, SupportedSigningAlgs: []string{oidc.RS256}})}, nil
}

// Apple's secret is a short-lived ES256 JWT, not the private key itself.
func (p *provider) clientSecret() (string, error) {
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.ES256, Key: p.key}, new(jose.SignerOptions).WithHeader("kid", p.kid))
	if err != nil {
		return "", badConfig
	}
	now := time.Now()
	return jwt.Signed(signer).Claims(jwt.Claims{Issuer: p.team, Subject: bundle, Audience: jwt.Audience{issuer}, IssuedAt: jwt.NewNumericDate(now), Expiry: jwt.NewNumericDate(now.Add(5 * time.Minute))}).Serialize()
}

func (p *provider) post(ctx context.Context, path string, form url.Values, result any) error {
	secret, err := p.clientSecret()
	if err != nil {
		return err
	}
	form.Set("client_id", bundle)
	form.Set("client_secret", secret)
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, p.base+path, strings.NewReader(form.Encode()))
	if err != nil {
		return badCredentials
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := p.client.Do(request)
	if err != nil {
		return badCredentials
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return badCredentials
	}
	if result != nil && json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(result) != nil {
		return badCredentials
	}
	return nil
}

type identity struct {
	sub, email string
	token      []byte
}

func (p *provider) identity(ctx context.Context, nativeToken, code, nonce string) (identity, error) {
	if code == "" || nativeToken == "" {
		return identity{}, badCredentials
	}
	ctx = oidc.ClientContext(ctx, p.client)
	id, err := p.verify.Verify(ctx, nativeToken)
	if err != nil || id.Subject == "" || id.Nonce != nonce || len(id.Audience) != 1 {
		return identity{}, badCredentials
	}
	var claims struct {
		CodeHash string          `json:"c_hash"`
		Email    string          `json:"email"`
		Verified json.RawMessage `json:"email_verified"`
	}
	if id.Claims(&claims) != nil || (claims.Email != "" && string(claims.Verified) != "true" && string(claims.Verified) != `"true"`) {
		return identity{}, badCredentials
	}
	if claims.CodeHash != "" {
		digest := sha256.Sum256([]byte(code))
		if claims.CodeHash != base64.RawURLEncoding.EncodeToString(digest[:len(digest)/2]) {
			return identity{}, badCredentials
		}
	}
	var tokens struct {
		ID      string `json:"id_token"`
		Refresh string `json:"refresh_token"`
	}
	err = p.post(ctx, "/auth/token", url.Values{"grant_type": {"authorization_code"}, "code": {code}}, &tokens)
	if err != nil {
		return identity{}, err
	}
	signed, err := p.verify.Verify(ctx, tokens.ID)
	if err != nil || len(signed.Audience) != 1 || signed.Subject != id.Subject || (signed.Nonce != "" && signed.Nonce != nonce) {
		return identity{}, badCredentials
	}
	var sealed []byte
	if tokens.Refresh != "" {
		sealed = p.vault.Seal(nil, nil, []byte(tokens.Refresh), []byte("morning30/apple/refresh/v1"))
	}
	return identity{sub: id.Subject, email: claims.Email, token: sealed}, nil
}

func (p *provider) revoke(ctx context.Context, sealed []byte) error {
	t, err := p.vault.Open(nil, nil, sealed, []byte("morning30/apple/refresh/v1"))
	if err != nil {
		return badCredentials
	}
	return p.post(ctx, "/auth/revoke", url.Values{"token": {string(t)}, "token_type_hint": {"refresh_token"}}, nil)
}

func newNonce() string {
	var bytes [32]byte
	rand.Read(bytes[:])
	return hex.EncodeToString(bytes[:])
}
