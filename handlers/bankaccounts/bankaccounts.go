// Package bankaccounts links a bank account to the budget it keeps up to date.
package bankaccounts

import (
	"go.laravel.com/web"

	"autobudget/actions"
	"autobudget/handlers/problems"
	"autobudget/models"
)

// Form is the budget to check in after each sync, or null for none.
type Form struct {
	BudgetID *int64 `json:"budget_id"`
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
	if _, err := actions.LinkBankAccount(r, user, account, form.BudgetID); err != nil {
		return problems.Response(err)
	}
	if form.BudgetID == nil {
		return web.Back().With("status", account.Name+" no longer checks in a budget.")
	}

	return web.Back().With("status", account.Name+" now checks in its budget after each sync.")
}
