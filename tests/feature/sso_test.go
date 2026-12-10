package feature_test

import (
	"encoding/base64"
	"encoding/json/v2"
	"net/url"
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"autobudget/models"
	"autobudget/tests"
)

const issuer = "https://id.example.test"

var ssoEnv = map[string]string{
	"AUTOBUDGET_OIDC_NAME":          "Pocket ID",
	"AUTOBUDGET_OIDC_ISSUER":        issuer + "/",
	"AUTOBUDGET_OIDC_CLIENT_ID":     "autobudget",
	"AUTOBUDGET_OIDC_CLIENT_SECRET": "shh",
}

// provider fakes Pocket ID. It answers the token request with an ID token for claims, and with the
// nonce the app sent unless the claims set their own.
type provider struct {
	claims map[string]any
	nonce  string
}

func fakeProvider(c *laraveltest.Client, claims map[string]any) *provider {
	p := &provider{claims: claims}
	httpclienttest.New(c).
		Respond(issuer+"/.well-known/openid-configuration", httpclienttest.JSON(map[string]string{
			"issuer":                 issuer,
			"authorization_endpoint": issuer + "/authorize",
			"token_endpoint":         issuer + "/api/oidc/token",
		})).
		Respond(issuer+"/api/oidc/token", httpclienttest.AnswerFunc(func(*httpclienttest.Request) httpclienttest.Answer {
			token := map[string]any{"iss": issuer, "aud": "autobudget", "exp": c.Now().Unix() + 300, "nonce": p.nonce}
			for key, value := range p.claims {
				token[key] = value
			}
			payload, _ := json.Marshal(token)

			return httpclienttest.JSON(map[string]string{
				"id_token": "e30." + base64.RawURLEncoding.EncodeToString(payload) + ".sig",
			})
		}))

	return p
}

func startAndReturn(t *testing.T, c *laraveltest.Client, p *provider, path string) url.Values {
	t.Helper()
	res := c.Get(path).AssertRedirectContains(issuer + "/authorize?")
	to, err := url.Parse(res.Header.Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	query := to.Query()
	if p.nonce == "" {
		p.nonce = query.Get("nonce")
	}
	if query.Get("code_challenge_method") != "S256" || query.Get("client_id") != "autobudget" {
		t.Fatalf("authorize request = %v", query)
	}

	return query
}

func TestSingleSignOnIsOffUntilConfigured(t *testing.T) {
	c := tests.New(t)
	tests.Household(t, c)

	c.Get("/login/sso").AssertNotFound()
	c.Get("/login").AssertProp("sso", nil)
}

func TestSingleSignOnMatchesAVerifiedEmailAndLinksIt(t *testing.T) {
	c := tests.New(t, laravelEnv(ssoEnv))
	user := tests.Household(t, c)
	p := fakeProvider(c, map[string]any{"sub": "pocket-1", "email": "sam@autobudget.test", "email_verified": true})

	c.Get("/login").AssertProp("sso", "Pocket ID")
	query := startAndReturn(t, c, p, "/login/sso")
	c.Get("/login/sso/callback?code=abc&state=" + query.Get("state")).AssertRedirect("/")
	c.Get("/").AssertOK()

	linked, err := model.Find[models.User](c.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if linked.OIDCSubject == nil || *linked.OIDCSubject != "pocket-1" {
		t.Fatalf("subject = %v, want pocket-1", linked.OIDCSubject)
	}
}

func TestSingleSignOnSignsInALinkedLoginByItsSubject(t *testing.T) {
	c := tests.New(t, laravelEnv(ssoEnv))
	user := tests.Household(t, c)
	subject := "pocket-1"
	user.OIDCSubject = &subject
	if err := model.Save(c.Context(), user); err != nil {
		t.Fatal(err)
	}
	p := fakeProvider(c, map[string]any{"sub": "pocket-1", "email": "new@elsewhere.test"})

	query := startAndReturn(t, c, p, "/login/sso")
	c.Get("/login/sso/callback?code=abc&state=" + query.Get("state")).AssertRedirect("/").AssertAuthenticatedAs(user)
}

func TestSingleSignOnRefusesAnUnverifiedEmail(t *testing.T) {
	c := tests.New(t, laravelEnv(ssoEnv))
	tests.Household(t, c)
	p := fakeProvider(c, map[string]any{"sub": "pocket-1", "email": "sam@autobudget.test", "email_verified": false})

	query := startAndReturn(t, c, p, "/login/sso")
	c.Get("/login/sso/callback?code=abc&state=" + query.Get("state")).AssertRedirect("/login").AssertGuest()
}

func TestSingleSignOnRefusesAWrongNonceOrState(t *testing.T) {
	c := tests.New(t, laravelEnv(ssoEnv))
	tests.Household(t, c)
	p := fakeProvider(c, map[string]any{"sub": "pocket-1", "email": "sam@autobudget.test", "email_verified": true})
	p.nonce = "someone-elses"

	query := startAndReturn(t, c, p, "/login/sso")
	c.Get("/login/sso/callback?code=abc&state=" + query.Get("state")).AssertRedirect("/login").AssertGuest()

	startAndReturn(t, c, p, "/login/sso")
	c.Get("/login/sso/callback?code=abc&state=forged").AssertRedirect("/login").AssertGuest()
}

func TestLinkingAndUnlinkingSingleSignOnFromSettings(t *testing.T) {
	c := tests.New(t, laravelEnv(ssoEnv))
	user := tests.Household(t, c)
	p := fakeProvider(c, map[string]any{"sub": "pocket-9", "email": "other@elsewhere.test"})

	query := startAndReturn(t, c.ActingAs(user), p, "/settings/sso")
	c.ActingAs(user).Get("/login/sso/callback?code=abc&state="+query.Get("state")).
		AssertRedirect("/settings").AssertSessionHas("status", "Linked. You can sign in with Pocket ID now.")
	c.AssertDatabaseHas("users", map[string]any{"id": user.ID, "oidc_subject": "pocket-9"})

	c.ActingAs(user).From("/settings").Delete("/settings/sso").AssertRedirect("/settings")
	c.AssertDatabaseHas("users", map[string]any{"id": user.ID, "oidc_subject": nil})
}
