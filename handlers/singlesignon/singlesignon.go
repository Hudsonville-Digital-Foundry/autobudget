// Package singlesignon signs people in through the OpenID Connect provider set in
// AUTOBUDGET_OIDC_*, such as Pocket ID. It only signs in logins that already exist: a login is
// matched by the provider's subject once linked, or the first time by a verified email address.
package singlesignon

import (
	"crypto/rand"
	"log/slog"
	"net/http"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"autobudget/models"
	"autobudget/oidc"
	"autobudget/services"
)

const (
	requestKey   = "oidc.request"
	linkKey      = "oidc.link"
	confirmKey   = "oidc.confirm"
	confirmedKey = "oidc.confirmed_at"
)

// confirmedFor is how long a sign-in through the provider stands in for the current password, so
// someone who only signs in that way can set one.
const confirmedFor = 15 * time.Minute

// Create sends someone who isn't signed in to the provider.
func Create(r *web.Request) *web.Response {
	return Begin(r, 0)
}

// Begin sends the person to the provider. A user ID links the provider's account to that login
// on the way back instead of signing in.
func Begin(r *web.Request, linkUserID int64) *web.Response {
	cfg := services.From(r).OIDC
	if !cfg.Enabled() {
		return web.Abort(http.StatusNotFound)
	}
	to, request, err := oidc.Start(r, cfg, callbackURL(r), rand.Text(), rand.Text(), rand.Text()+rand.Text())
	if err != nil {
		slog.ErrorContext(r, "single sign-on: couldn't reach the provider", "error", err)
		return back(linkUserID, "We couldn't reach "+cfg.Name+". Try again in a minute, or use your password.")
	}
	r.Session().Put(requestKey, request)
	r.Session().Put(linkKey, linkUserID)
	r.Session().Forget(confirmKey)

	return web.Redirect(to)
}

// BeginConfirm sends the signed-in person to the provider to prove it's them, in place of their
// current password. The provider's account must be the one linked to their login.
func BeginConfirm(r *web.Request, userID int64) *web.Response {
	res := Begin(r, userID)
	if r.Session().Has(requestKey) {
		r.Session().Put(confirmKey, true)
	}

	return res
}

// ConfirmedRecently is whether this session signed in or confirmed through the provider in the
// last few minutes.
func ConfirmedRecently(r *web.Request) bool {
	at, ok := r.Session().Value[int64](confirmedKey)
	return ok && date.Now(r).Sub(time.Unix(at, 0)) < confirmedFor
}

func markConfirmed(r *web.Request) {
	r.Session().Put(confirmedKey, date.Now(r).Unix())
}

func callbackURL(r *web.Request) string {
	return urls.To(r, "/login/sso/callback")
}

// Callback is where the provider sends the person back.
func Callback(r *web.Request) *web.Response {
	cfg := services.From(r).OIDC
	if !cfg.Enabled() {
		return web.Abort(http.StatusNotFound)
	}
	var params struct {
		State string `json:"state"`
		Code  string `json:"code"`
		Error string `json:"error"`
	}
	if err := r.QueryInto(&params); err != nil {
		return web.Fail(err)
	}
	request, _ := r.Session().Pull[oidc.Request](requestKey)
	linkUserID, _ := r.Session().Pull[int64](linkKey)
	confirming, _ := r.Session().Pull[bool](confirmKey)
	if request.State == "" || request.State != params.State {
		return back(linkUserID, "That sign-in link expired. Please try again.")
	}
	if params.Error != "" || params.Code == "" {
		return back(linkUserID, cfg.Name+" didn't sign you in.")
	}

	claims, err := oidc.Finish(r, cfg, callbackURL(r), request, params.Code)
	if err != nil {
		slog.WarnContext(r, "single sign-on: sign-in failed", "error", err)
		return back(linkUserID, cfg.Name+" didn't sign you in. Please try again.")
	}

	if linkUserID != 0 && confirming {
		return confirm(r, cfg, linkUserID, claims)
	}
	if linkUserID != 0 {
		return link(r, cfg, linkUserID, claims)
	}

	return signIn(r, cfg, claims)
}

func signIn(r *web.Request, cfg services.OIDC, claims oidc.Claims) *web.Response {
	user, err := model.Query[models.User]().WhereEq("oidc_subject", claims.Subject).First(r)
	if db.IsNotFound(err) && claims.EmailVerified && claims.Email != "" {
		user, err = model.Query[models.User]().WhereEq("email", claims.Email).WhereNull("oidc_subject").First(r)
		if err == nil {
			user.OIDCSubject = &claims.Subject
			err = model.Save(r, &user)
		}
	}
	if db.IsNotFound(err) {
		return back(0, "No Autobudget login matches your "+cfg.Name+" account. Sign in with your password and link it in Settings, or ask someone in your household to add you.")
	}
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Login(r, &user, true); err != nil {
		return web.Fail(err)
	}
	markConfirmed(r)

	return auth.RedirectIntendedRoute("home")
}

func confirm(r *web.Request, cfg services.OIDC, userID int64, claims oidc.Claims) *web.Response {
	user := models.CurrentUser(r)
	if user == nil || user.ID != userID {
		return web.Redirect("/login")
	}
	if user.OIDCSubject == nil || *user.OIDCSubject != claims.Subject {
		return back(userID, "That "+cfg.Name+" account isn't the one linked to your login.")
	}
	markConfirmed(r)

	return web.Redirect("/settings").With("status", "Confirmed with "+cfg.Name+". Set your new password below.")
}

func link(r *web.Request, cfg services.OIDC, userID int64, claims oidc.Claims) *web.Response {
	user := models.CurrentUser(r)
	if user == nil || user.ID != userID {
		return web.Redirect("/login")
	}
	taken, err := model.Query[models.User]().WhereEq("oidc_subject", claims.Subject).WhereNe("id", user.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if taken {
		return back(userID, "That "+cfg.Name+" account is already linked to another login.")
	}
	user.OIDCSubject = &claims.Subject
	if err := model.Save(r, user); err != nil {
		return web.Fail(err)
	}
	markConfirmed(r)

	return web.Redirect("/settings").With("status", "Linked. You can sign in with "+cfg.Name+" now.")
}

func back(linkUserID int64, message string) *web.Response {
	if linkUserID != 0 {
		return web.Redirect("/settings").With("status", message)
	}

	return web.Redirect("/login").With("status", message)
}
