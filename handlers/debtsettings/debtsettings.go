// Package debtsettings sets the current budget's credit band and the extra it puts toward debts.
package debtsettings

import (
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"autobudget/actions"
	"autobudget/handlers/currentbudget"
	"autobudget/handlers/problems"
	"autobudget/rates"
)

// Form is the credit band ("" for none) and the extra each month, in dollars.
type Form struct {
	CreditBand string           `json:"credit_band"`
	Extra      *numeric.Decimal `json:"extra"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CreditBand, rule.In(append([]string{""}, rates.Bands...)...)),
		rule.Field(&f.Extra, rule.DecimalBetween(0, 2), rule.Min(0), rule.Max(1_000_000)),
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
	extra := int64(0)
	if form.Extra != nil {
		extra = actions.Cents(*form.Extra)
	}
	if err := actions.UpdateDebtSettings(r, account, actions.DebtSettings{CreditBand: form.CreditBand, Extra: extra}); err != nil {
		return problems.Response(err)
	}

	return web.Back().With("status", "Saved.")
}
