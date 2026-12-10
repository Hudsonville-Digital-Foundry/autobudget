// Package currentbudget keeps which of the household's budgets the pages show, and switches it.
package currentbudget

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"autobudget/actions"
	"autobudget/budget"
	"autobudget/handlers/problems"
	"autobudget/models"
)

const sessionKey = "budget_id"

// Of is the budget the pages show: the one last switched to, or the person's first.
func Of(r *web.Request) (models.Budget, error) {
	id, _ := r.Session().Value[int64](sessionKey)

	return actions.CurrentBudget(r, models.CurrentUser(r), id)
}

// Load reads the current budget and works out its plan.
func Load(r *web.Request) (actions.Budget, budget.Plan, error) {
	account, err := Of(r)
	if err != nil {
		return actions.Budget{}, budget.Plan{}, err
	}

	return actions.PlanFor(r, account)
}

// Remember makes this budget the one the pages show.
func Remember(r *web.Request, id int64) {
	r.Session().Put(sessionKey, id)
}

type Form struct {
	BudgetID int64 `json:"budget_id"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.BudgetID, rule.Required))
}

// Update switches the pages to another budget.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	account, err := actions.FindBudget(r, models.CurrentUser(r), form.BudgetID)
	if err != nil {
		return problems.Response(err)
	}
	Remember(r, account.ID)

	return web.Back()
}
