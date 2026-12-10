// Package oidc signs people in through an OpenID Connect provider such as Pocket ID, using the
// authorization code flow with PKCE.
package oidc

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/httpclient"

	"autobudget/services"
)

// Request is what the sign-in remembers between leaving for the provider and coming back.
type Request struct {
	State    string `json:"state"`
	Nonce    string `json:"nonce"`
	Verifier string `json:"verifier"`
}

// Claims are what the provider says about the person who signed in.
type Claims struct {
	Subject       string `json:"sub"`
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	Name          string `json:"name"`
}

type discovery struct {
	Issuer                string `json:"issuer"`
	AuthorizationEndpoint string `json:"authorization_endpoint"`
	TokenEndpoint         string `json:"token_endpoint"`
}

type idToken struct {
	Claims
	Issuer   string         `json:"iss"`
	Audience jsontext.Value `json:"aud"`
	Expires  int64          `json:"exp"`
	Nonce    string         `json:"nonce"`
}

// ErrRejected means the provider's answer didn't check out, so nobody is signed in.
var ErrRejected = errors.New("oidc: the sign-in provider's answer didn't check out")

func discover(ctx context.Context, cfg services.OIDC) (discovery, error) {
	res, err := httpclient.Get(ctx, cfg.Issuer+"/.well-known/openid-configuration")
	if err != nil {
		return discovery{}, err
	}
	if err := res.EnsureSuccessful(); err != nil {
		return discovery{}, err
	}
	found, err := res.JSON[discovery]()
	if err != nil {
		return discovery{}, err
	}
	if strings.TrimSuffix(found.Issuer, "/") != cfg.Issuer || found.AuthorizationEndpoint == "" || found.TokenEndpoint == "" {
		return discovery{}, fmt.Errorf("%w: discovery names issuer %q", ErrRejected, found.Issuer)
	}

	return found, nil
}

// Start returns where to send the person and what to remember until they come back.
func Start(ctx context.Context, cfg services.OIDC, redirectURI string, state, nonce, verifier string) (string, Request, error) {
	found, err := discover(ctx, cfg)
	if err != nil {
		return "", Request{}, err
	}
	sum := sha256.Sum256([]byte(verifier))
	query := url.Values{
		"response_type":         {"code"},
		"client_id":             {cfg.ClientID},
		"redirect_uri":          {redirectURI},
		"scope":                 {"openid email profile"},
		"state":                 {state},
		"nonce":                 {nonce},
		"code_challenge":        {base64.RawURLEncoding.EncodeToString(sum[:])},
		"code_challenge_method": {"S256"},
	}
	separator := "?"
	if strings.Contains(found.AuthorizationEndpoint, "?") {
		separator = "&"
	}

	return found.AuthorizationEndpoint + separator + query.Encode(), Request{State: state, Nonce: nonce, Verifier: verifier}, nil
}

// Finish trades the code for an ID token and returns its claims. The token comes straight from
// the provider's token endpoint over TLS, which OpenID Connect Core 3.1.3.7 accepts in place of
// checking its signature; the issuer, audience, expiry, and nonce are still checked.
func Finish(ctx context.Context, cfg services.OIDC, redirectURI string, request Request, code string) (Claims, error) {
	found, err := discover(ctx, cfg)
	if err != nil {
		return Claims{}, err
	}
	form := url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"redirect_uri":  {redirectURI},
		"client_id":     {cfg.ClientID},
		"code_verifier": {request.Verifier},
	}
	if cfg.ClientSecret != "" {
		form.Set("client_secret", cfg.ClientSecret)
	}
	res, err := httpclient.Form(form).Post(ctx, found.TokenEndpoint)
	if err != nil {
		return Claims{}, err
	}
	if err := res.EnsureSuccessful(); err != nil {
		return Claims{}, err
	}
	tokens, err := res.JSON[struct {
		IDToken string `json:"id_token"`
	}]()
	if err != nil {
		return Claims{}, err
	}

	token, err := decode(tokens.IDToken)
	if err != nil {
		return Claims{}, err
	}
	switch {
	case strings.TrimSuffix(token.Issuer, "/") != cfg.Issuer:
		return Claims{}, fmt.Errorf("%w: issuer %q", ErrRejected, token.Issuer)
	case !audienceHas(token.Audience, cfg.ClientID):
		return Claims{}, fmt.Errorf("%w: audience", ErrRejected)
	case time.Unix(token.Expires, 0).Before(date.Now(ctx)):
		return Claims{}, fmt.Errorf("%w: expired", ErrRejected)
	case token.Nonce == "" || token.Nonce != request.Nonce:
		return Claims{}, fmt.Errorf("%w: nonce", ErrRejected)
	case token.Subject == "":
		return Claims{}, fmt.Errorf("%w: no subject", ErrRejected)
	}

	return token.Claims, nil
}

func decode(raw string) (idToken, error) {
	parts := strings.Split(raw, ".")
	if len(parts) != 3 {
		return idToken{}, fmt.Errorf("%w: not a JWT", ErrRejected)
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return idToken{}, fmt.Errorf("%w: %v", ErrRejected, err)
	}
	var token idToken
	if err := json.Unmarshal(payload, &token); err != nil {
		return idToken{}, fmt.Errorf("%w: %v", ErrRejected, err)
	}

	return token, nil
}

// audienceHas reads aud, which may be one string or a list of them.
func audienceHas(raw jsontext.Value, clientID string) bool {
	var one string
	if json.Unmarshal(raw, &one) == nil {
		return one == clientID
	}
	var many []string
	if json.Unmarshal(raw, &many) == nil {
		return slices.Contains(many, clientID)
	}

	return false
}
