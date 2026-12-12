// Package passwords changes the signed-in person's password.
package passwords

import (
	"errors"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"autobudget/handlers/singlesignon"
	"autobudget/models"
)

type Form struct {
	CurrentPassword string `json:"current_password"`
	Password        string `json:"password"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CurrentPassword, rule.Max(200)),
		rule.Field(&f.Password, rule.Required, rule.Min(8), rule.Max(200), hash.Password, rule.Confirmed),
	)
}

// Update changes the password, which signs this login out everywhere else. It asks for the current
// password, unless the person signed in or confirmed through single sign-on a few minutes ago, so
// someone who only ever signs in that way can still set one.
func Update(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	if !singlesignon.ConfirmedRecently(r) {
		limit := rate.PerMinute(5)
		key := "password-change:" + strconv.FormatInt(user.ID, 10)
		if _, err := rate.Check(r, key, limit); err != nil {
			if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
				return web.Fail(tooMany.On("current_password", "Too many tries. Please try again later."))
			}
			return web.Fail(err)
		}

		if form.CurrentPassword == "" {
			return web.Invalid("current_password", "Enter your current password.")
		}
		if !hash.Check(form.CurrentPassword, user.Password) {
			if err := rate.Hit(r, key, limit); err != nil {
				return web.Fail(err)
			}
			return web.Invalid("current_password", "That isn't your current password.")
		}
		if err := rate.Clear(r, key); err != nil {
			return web.Fail(err)
		}
	}

	if err := auth.UpdatePassword(r, form.Password); err != nil {
		return web.Fail(err)
	}

	return web.Back().With("status", "Password changed. You're signed out on your other devices.")
}
