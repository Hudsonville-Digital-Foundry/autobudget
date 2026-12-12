// Package resetpasswords sets a new password from an emailed reset link.
package resetpasswords

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"autobudget/models"
)

type Form struct {
	Token    string `json:"token"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Token, rule.Required),
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required, rule.Min(8), rule.Max(200), hash.Password, rule.Confirmed),
	)
}

type Link struct {
	Email string `json:"email"`
}

func Create(r *web.Request) *web.Response {
	link, err := r.Query[Link]()
	if err != nil {
		return web.Fail(err)
	}

	token := r.PathValue("token")
	user, err := auth.ValidateResetToken[models.User](r, link.Email, token)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Auth/ResetPassword", inertia.Props{"token": token, "email": link.Email, "valid": user != nil})
}

// Store saves the new password, which signs the login out everywhere, then signs it in here.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := rate.Attempt(r, "password-reset-token:"+r.IP(), rate.PerMinute(5), rate.PerHour(30)); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("email", "Too many attempts. Please try again later."))
		}
		return web.Fail(err)
	}

	user, err := auth.ResetPassword[models.User](r, form.Email, form.Token, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Login(r, user, false); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("home").With("status", "Password changed. You're signed in.")
}
