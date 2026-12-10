// Package singlesignonlinks links and unlinks the signed-in login's single sign-on account.
package singlesignonlinks

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"autobudget/handlers/singlesignon"
	"autobudget/models"
	"autobudget/services"
)

func Create(r *web.Request) *web.Response {
	return singlesignon.Begin(r, models.CurrentUser(r).ID)
}

func Destroy(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	user.OIDCSubject = nil
	if err := model.Save(r, user); err != nil {
		return web.Fail(err)
	}

	return web.Back().With("status", "Unlinked "+services.From(r).OIDC.Name+".")
}
