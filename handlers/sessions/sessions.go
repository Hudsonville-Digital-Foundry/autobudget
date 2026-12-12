package sessions

import (
	"errors"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"autobudget/handlers/forgotpasswords"
	"autobudget/handlers/setup"
	"autobudget/models"
	"autobudget/services"
)

type Login struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

func Create(r *web.Request) *web.Response {
	fresh, err := setup.Fresh(r)
	if err != nil {
		return web.Fail(err)
	}
	if fresh {
		return web.RedirectRoute("setup")
	}

	open, err := setup.Open(r)
	if err != nil {
		return web.Fail(err)
	}

	sso := services.From(r).OIDC
	var ssoName *string
	if sso.Enabled() {
		ssoName = &sso.Name
	}
	return inertia.Render("Auth/Login", inertia.Props{"can_sign_up": open, "can_reset": forgotpasswords.CanEmail(r), "sso": ssoName})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	limit := rate.PerMinute(5)
	key := "login:" + strings.ToLower(form.Email) + "|" + r.IP()

	if _, err := rate.Check(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("email", "Too many login attempts. Please try again later."))
		}

		return web.Fail(err)
	}

	user, err := auth.Validate[models.User](r, form.Email, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		if err := rate.Hit(r, key, limit); err != nil {
			return web.Fail(err)
		}

		return web.Invalid("email", "These credentials do not match our records.")
	}

	if err := rate.Clear(r, key); err != nil {
		return web.Fail(err)
	}
	if err := auth.Login(r, user, form.Remember); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntendedRoute("home")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	return web.RedirectRoute("login")
}
