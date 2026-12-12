// Package forgotpasswords emails a password reset link.
package forgotpasswords

import (
	"context"
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/mail"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"autobudget/models"
)

type Form struct {
	Email string `json:"email" transform:"lowercase"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)))
}

// CanEmail is whether Autobudget sends real email. With the log mailer (the default) a reset link
// would only reach the server's logs, so the login page doesn't offer one.
func CanEmail(ctx context.Context) bool {
	mailer := config.From(ctx).Mail.Mailer
	return mailer != "" && mailer != "log"
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Auth/ForgotPassword", inertia.Props{"can_email": CanEmail(r)})
}

// Store sends a reset link. The answer is the same whether or not the address has a login, and the
// email goes out after the response so its timing doesn't tell either.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := rate.Attempt(r, "password-reset:"+r.IP(), rate.PerMinute(5), rate.PerHour(20)); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("email", "Too many reset requests. Please try again later."))
		}
		return web.Fail(err)
	}
	// Past a few links an hour, one address gets no more, so nobody can flood someone's inbox.
	if _, err := rate.Attempt(r, "password-reset-email:"+form.Email, rate.PerHour(3)); err != nil {
		if _, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return sent()
		}
		return web.Fail(err)
	}

	err = auth.SendResetLinkWith(r, form.Email, func(ctx context.Context, user *models.User, link string) error {
		to := mail.Address{Name: user.Name, Email: user.Email}
		r.Background(func(ctx context.Context) error {
			return mail.To(to).Send(ctx, auth.ResetPasswordEmail{URL: link})
		})
		return nil
	})
	if err != nil {
		return web.Fail(err)
	}

	return sent()
}

func sent() *web.Response {
	return web.Redirect("/login").With("status", "If that email has a login, we've sent it a reset link. It works for an hour.")
}
