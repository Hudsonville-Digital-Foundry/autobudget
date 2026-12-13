// Package budgets adds, changes, and archives the household's budgets: each one an account with
// its own bills and goals, funded by some of the household's paychecks.
package budgets

import (
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"autobudget/actions"
	"autobudget/handlers/currentbudget"
	"autobudget/handlers/problems"
	"autobudget/models"
)

// Form is a budget as someone fills it in. A deposit's amount is the paycheck's fixed
// direct-deposit split into this account in dollars, left empty when they transfer money by hand.
// Fixed is a set amount the paycheck puts toward the shared bills, left empty to split by take-home.
type Form struct {
	Name     string        `json:"name"`
	Private  bool          `json:"private"`
	Deposits []DepositForm `json:"deposits"`
}

type DepositForm struct {
	MemberID int64            `json:"member_id"`
	Amount   *numeric.Decimal `json:"amount"`
	Fixed    *numeric.Decimal `json:"fixed"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Deposits, rule.Required, rule.Max(12)),
	)
}

func (f Form) Details() actions.BudgetDetails {
	d := actions.BudgetDetails{Name: f.Name, Private: f.Private}
	for _, deposit := range f.Deposits {
		details := actions.DepositDetails{MemberID: deposit.MemberID}
		if deposit.Amount != nil {
			cents := actions.Cents(*deposit.Amount)
			details.Amount = &cents
		}
		if deposit.Fixed != nil {
			cents := actions.Cents(*deposit.Fixed)
			details.Fixed = &cents
		}
		d.Deposits = append(d.Deposits, details)
	}

	return d
}

// Store adds a budget and switches to it.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	account, err := actions.CreateBudget(r, models.CurrentUser(r), form.Details())
	if err != nil {
		return problems.Response(err)
	}
	currentbudget.Remember(r, account.ID)

	return web.Back().With("status", "Added "+account.Name+".")
}

func Update(r *web.Request) *web.Response {
	b, response := find(r)
	if response != nil {
		return response
	}

	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	account, err := actions.UpdateBudget(r, models.CurrentUser(r), b, form.Details())
	if err != nil {
		return problems.Response(err)
	}

	return web.Back().With("status", "Saved "+account.Name+".")
}

// Destroy archives the budget: it leaves the switcher, and its records stay.
func Destroy(r *web.Request) *web.Response {
	b, response := find(r)
	if response != nil {
		return response
	}

	if err := actions.ArchiveBudget(r, b.Budget); err != nil {
		return problems.Response(err)
	}

	return web.Back().With("status", "Archived "+b.Budget.Name+".")
}

func find(r *web.Request) (actions.Budget, *web.Response) {
	id, err := r.PathInt("budget")
	if err != nil {
		return actions.Budget{}, problems.Response(actions.ErrNotFound)
	}

	account, err := actions.FindBudget(r, models.CurrentUser(r), id)
	if err != nil {
		return actions.Budget{}, problems.Response(err)
	}
	b, err := actions.LoadBudget(r, account)
	if err != nil {
		return b, web.Fail(err)
	}

	return b, nil
}
