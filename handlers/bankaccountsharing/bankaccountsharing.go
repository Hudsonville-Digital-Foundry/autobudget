// Package bankaccountsharing decides whether a bank account shows to the whole household or only
// to the person who connected it.
package bankaccountsharing

import (
	"go.laravel.com/web"

	"autobudget/actions"
	"autobudget/handlers/problems"
	"autobudget/models"
)

type Form struct {
	Shared bool `json:"shared"`
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("account")
	if err != nil {
		return problems.Response(actions.ErrNotFound)
	}
	user := models.CurrentUser(r)
	account, err := actions.FindBankAccount(r, user, id)
	if err != nil {
		return problems.Response(err)
	}
	if _, err := actions.ShareBankAccount(r, user, account, form.Shared); err != nil {
		return problems.Response(err)
	}
	if form.Shared {
		return web.Back().With("status", account.Name+" now shows to everyone in the household.")
	}

	return web.Back().With("status", "Only you see "+account.Name+" now.")
}
