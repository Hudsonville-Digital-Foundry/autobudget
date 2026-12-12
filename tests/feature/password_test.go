package feature_test

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"autobudget/models"
	"autobudget/tests"
)

var smtpEnv = map[string]string{"MAIL_MAILER": "smtp", "MAIL_SMTP_HOST": "mail.example.test"}

func passwordOf(t *testing.T, c *laraveltest.Client, id int64) string {
	t.Helper()
	user, err := model.Find[models.User](c.Context(), id)
	if err != nil {
		t.Fatal(err)
	}

	return user.Password
}

func TestChangingYourPasswordNeedsTheCurrentOne(t *testing.T) {
	c := tests.New(t)
	user := tests.Household(t, c)

	c.ActingAs(user).From("/settings").PutJSON("/settings/password", map[string]any{
		"current_password": "wrong", "password": "brand-new-pass", "password_confirmation": "brand-new-pass",
	}).AssertInvalid("current_password")
	c.ActingAs(user).From("/settings").PutJSON("/settings/password", map[string]any{
		"password": "brand-new-pass", "password_confirmation": "brand-new-pass",
	}).AssertInvalid("current_password")
	c.ActingAs(user).From("/settings").PutJSON("/settings/password", map[string]any{
		"current_password": "password", "password": "brand-new-pass", "password_confirmation": "different",
	}).AssertInvalid("password")
	c.ActingAs(user).From("/settings").PutJSON("/settings/password", map[string]any{
		"current_password": "password", "password": "short", "password_confirmation": "short",
	}).AssertInvalid("password")

	c.ActingAs(user).From("/settings").PutJSON("/settings/password", map[string]any{
		"current_password": "password", "password": "brand-new-pass", "password_confirmation": "brand-new-pass",
	}).AssertRedirect("/settings").AssertSessionHas("status", "Password changed. You're signed out on your other devices.")

	if !hash.Check("brand-new-pass", passwordOf(t, c, user.ID)) {
		t.Fatal("the new password wasn't saved")
	}
}

func TestWrongCurrentPasswordsAreLimited(t *testing.T) {
	c := tests.New(t)
	user := tests.Household(t, c)

	for range 5 {
		c.ActingAs(user).From("/settings").PutJSON("/settings/password", map[string]any{
			"current_password": "wrong", "password": "brand-new-pass", "password_confirmation": "brand-new-pass",
		}).AssertInvalid("current_password")
	}
	c.ActingAs(user).From("/settings").PutJSON("/settings/password", map[string]any{
		"current_password": "password", "password": "brand-new-pass", "password_confirmation": "brand-new-pass",
	}).AssertInvalid("current_password")

	if hash.Check("brand-new-pass", passwordOf(t, c, user.ID)) {
		t.Fatal("the password changed past the limit")
	}
}

func TestSingleSignOnStandsInForTheCurrentPassword(t *testing.T) {
	c := tests.New(t, laravelEnv(ssoEnv))
	user := tests.Household(t, c)
	subject := "pocket-1"
	user.OIDCSubject = &subject
	if err := model.Save(c.Context(), user); err != nil {
		t.Fatal(err)
	}
	p := fakeProvider(c, map[string]any{"sub": "pocket-1"})

	c.ActingAs(user).Get("/settings").AssertProp("sso_confirmed", false)
	query := startAndReturn(t, c.ActingAs(user), p, "/settings/sso/confirm")
	c.ActingAs(user).Get("/login/sso/callback?code=abc&state="+query.Get("state")).
		AssertRedirect("/settings").AssertSessionHas("status", "Confirmed with Pocket ID. Set your new password below.")
	c.ActingAs(user).Get("/settings").AssertProp("sso_confirmed", true)

	c.ActingAs(user).From("/settings").PutJSON("/settings/password", map[string]any{
		"password": "brand-new-pass", "password_confirmation": "brand-new-pass",
	}).AssertRedirect("/settings")
	if !hash.Check("brand-new-pass", passwordOf(t, c, user.ID)) {
		t.Fatal("the new password wasn't saved")
	}

	c.Travel(16 * time.Minute)
	c.ActingAs(user).From("/settings").PutJSON("/settings/password", map[string]any{
		"password": "another-pass", "password_confirmation": "another-pass",
	}).AssertInvalid("current_password")
}

func TestConfirmingNeedsTheLinkedAccount(t *testing.T) {
	c := tests.New(t, laravelEnv(ssoEnv))
	user := tests.Household(t, c)
	subject := "pocket-1"
	user.OIDCSubject = &subject
	if err := model.Save(c.Context(), user); err != nil {
		t.Fatal(err)
	}
	p := fakeProvider(c, map[string]any{"sub": "someone-else"})

	query := startAndReturn(t, c.ActingAs(user), p, "/settings/sso/confirm")
	c.ActingAs(user).Get("/login/sso/callback?code=abc&state=" + query.Get("state")).AssertRedirect("/settings")
	c.ActingAs(user).Get("/settings").AssertProp("sso_confirmed", false)
	c.AssertDatabaseHas("users", map[string]any{"id": user.ID, "oidc_subject": "pocket-1"})
}

func TestConfirmingNeedsALinkedLogin(t *testing.T) {
	c := tests.New(t, laravelEnv(ssoEnv))
	user := tests.Household(t, c)

	c.ActingAs(user).Get("/settings/sso/confirm").AssertNotFound()
}

func TestResettingAForgottenPassword(t *testing.T) {
	c := tests.New(t, laravelEnv(smtpEnv))
	emails := mailtest.New(c)
	user := tests.Household(t, c)

	c.Get("/login").AssertProp("can_reset", true)
	c.Post("/forgot-password", url.Values{"email": {"Sam@autobudget.test"}}).AssertRedirect("/login")

	emails.AssertSent(func(_ auth.ResetPasswordEmail, email *mail.Email) bool { return email.HasTo("sam@autobudget.test") })
	link, err := url.Parse(emails.Sent[auth.ResetPasswordEmail]()[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}
	token := strings.TrimPrefix(link.Path, "/reset-password/")

	c.Get("/reset-password/"+token+"?email=sam%40autobudget.test").AssertProp("valid", true)
	c.Get("/reset-password/nope?email=sam%40autobudget.test").AssertProp("valid", false)

	c.Post("/reset-password", url.Values{
		"token": {token}, "email": {"sam@autobudget.test"},
		"password": {"brand-new-pass"}, "password_confirmation": {"brand-new-pass"},
	}).AssertRedirect("/").AssertAuthenticatedAs(user)
	if !hash.Check("brand-new-pass", passwordOf(t, c, user.ID)) {
		t.Fatal("the new password wasn't saved")
	}

	c.Post("/logout", nil)
	c.Post("/reset-password", url.Values{
		"token": {token}, "email": {"sam@autobudget.test"},
		"password": {"again-new-pass"}, "password_confirmation": {"again-new-pass"},
	}).AssertInvalid("email")
}

func TestForgotPasswordSaysTheSameForUnknownAddresses(t *testing.T) {
	c := tests.New(t, laravelEnv(smtpEnv))
	emails := mailtest.New(c)
	tests.Household(t, c)

	c.Post("/forgot-password", url.Values{"email": {"nobody@autobudget.test"}}).
		AssertRedirect("/login").AssertSessionHas("status", "If that email has a login, we've sent it a reset link. It works for an hour.")
	emails.AssertNothingSent()
}

func TestOneAddressGetsAFewResetLinksAnHour(t *testing.T) {
	c := tests.New(t, laravelEnv(smtpEnv))
	emails := mailtest.New(c)
	tests.Household(t, c)

	for range 5 {
		c.Post("/forgot-password", url.Values{"email": {"sam@autobudget.test"}}).AssertRedirect("/login")
		c.Travel(2 * time.Minute)
	}
	emails.AssertSentTimes[auth.ResetPasswordEmail](3)
}

func TestTheLoginPageOffersNoResetWithoutEmail(t *testing.T) {
	c := tests.New(t)
	tests.Household(t, c)

	c.Get("/login").AssertProp("can_reset", false)
	c.Get("/forgot-password").AssertProp("can_email", false)
}
