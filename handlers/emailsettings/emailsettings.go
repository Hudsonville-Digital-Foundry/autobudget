// Package emailsettings turns the signed-in person's own emails on or off.
package emailsettings

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"autobudget/models"
)

type Form struct {
	PaydayEmails bool `json:"payday_emails"`
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	user.PaydayEmails = form.PaydayEmails
	if err := model.Save(r, user); err != nil {
		return web.Fail(err)
	}
	if form.PaydayEmails {
		return web.Back().With("status", "You'll get an email when a payday needs a hand.")
	}
	return web.Back().With("status", "Payday emails are off.")
}
