// Package cushion sets the extra kept in the current budget's account.
package cushion

import (
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"autobudget/actions"
	"autobudget/handlers/currentbudget"
	"autobudget/handlers/problems"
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
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	account, err := currentbudget.Of(r)
	if err != nil {
		return web.Fail(err)
	}

	var cents *int64
	if !form.Automatic && form.Amount != nil {
		c := actions.Cents(*form.Amount)
		cents = &c
	}
	if err := actions.UpdateCushion(r, account, cents); err != nil {
		return problems.Response(err)
	}

	return web.Back().With("status", "Cushion saved.")
}
