// Package singlesignonconfirmations lets a signed-in person prove it's them through single sign-on,
// in place of a current password they may never have used.
package singlesignonconfirmations

import (
	"net/http"

	"go.laravel.com/web"

	"autobudget/handlers/singlesignon"
	"autobudget/models"
)

func Create(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.OIDCSubject == nil {
		return web.Abort(http.StatusNotFound)
	}

	return singlesignon.BeginConfirm(r, user.ID)
}
