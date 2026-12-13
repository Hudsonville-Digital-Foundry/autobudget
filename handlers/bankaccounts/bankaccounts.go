// Package bankaccounts links a bank account to the budgets it keeps up to date.
package bankaccounts

import (
	"go.laravel.com/web"

	"autobudget/actions"
	"autobudget/handlers/problems"
	"autobudget/models"
)

// Form is the budgets to check in after each sync, or none.
type Form struct {
	BudgetIDs []int64 `json:"budget_ids"`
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
	account, err = actions.LinkBankAccount(r, user, account, form.BudgetIDs)
	if err != nil {
		return problems.Response(err)
	}
	switch len(account.BudgetIDs) {
	case 0:
		return web.Back().With("status", account.Name+" no longer keeps a budget up to date.")
	case 1:
		return web.Back().With("status", account.Name+" keeps its budget up to date after each sync.")
	default:
		return web.Back().With("status", account.Name+" keeps its budgets up to date, split by what each needs.")
	}
}
