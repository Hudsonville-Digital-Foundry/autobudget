// Package cushion sets the extra kept in the bills account.
package cushion

import (
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"autobudget/actions"
	"autobudget/handlers/problems"
	"autobudget/models"
)

// Form is the cushion in dollars. Automatic keeps one month of bills instead.
type Form struct {
	Automatic bool             `json:"automatic"`
	Amount    *numeric.Decimal `json:"amount"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Amount, rule.When(!f.Automatic, rule.Required), rule.DecimalBetween(0, 2), rule.Min(0), rule.Max(100_000_000)),
	)
}

func Update(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	household, err := model.Find[models.Household](r, user.HouseholdID)
	if err != nil {
		return web.Fail(err)
	}

	var cents *int64
	if !form.Automatic && form.Amount != nil {
		c := actions.Cents(*form.Amount)
		cents = &c
	}
	if err := actions.UpdateCushion(r, household, cents); err != nil {
		return problems.Response(err)
	}

	return web.Back().With("status", "Cushion saved.")
}
