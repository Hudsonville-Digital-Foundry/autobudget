// Package cards adds, changes, and archives the credit cards a budget's account pays off.
package cards

import (
	"go.laravel.com/date"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"autobudget/actions"
	"autobudget/handlers/currentbudget"
	"autobudget/handlers/problems"
	"autobudget/models"
)

// Form is a card's name, the days of the month its statement closes and its autopay runs, and what
// it costs. Amounts are dollars and rates are percents, as people type them.
type Form struct {
	Name           string           `json:"name"`
	CloseDay       int              `json:"close_day"`
	DueDay         int              `json:"due_day"`
	Rewards        *string          `json:"rewards"`
	AnnualFee      *numeric.Decimal `json:"annual_fee"`
	CreditLimit    *numeric.Decimal `json:"credit_limit"`
	Rate           *numeric.Decimal `json:"rate"`
	PromoRate      *numeric.Decimal `json:"promo_rate"`
	PromoEndsOn    *date.Date       `json:"promo_ends_on"`
	CarriesBalance bool             `json:"carries_balance"`
	Balance        *numeric.Decimal `json:"balance"`
	Payment        *numeric.Decimal `json:"payment"`
	BankAccountID  *int64           `json:"bank_account_id"`
	DebtPlanID     *int64           `json:"debt_plan_id"`
	// SharedWith are other budgets whose bills can go on it; left out, they stay as they are.
	SharedWith []int64 `json:"shared_with"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.CloseDay, rule.Required, rule.Between(1, 31)),
		rule.Field(&f.DueDay, rule.Required, rule.Between(1, 31)),
		rule.Field(&f.Rewards, rule.Max(255)),
		rule.Field(&f.AnnualFee, rule.DecimalBetween(0, 2), rule.Min(0), rule.Max(100_000)),
		rule.Field(&f.CreditLimit, rule.DecimalBetween(0, 2), rule.Min(0), rule.Max(10_000_000)),
		rule.Field(&f.Rate, rule.DecimalBetween(0, 3), rule.Min(0), rule.Max(100)),
		rule.Field(&f.PromoRate, rule.DecimalBetween(0, 3), rule.Min(0), rule.Max(100)),
		rule.Field(&f.Balance, rule.DecimalBetween(0, 2), rule.Min(0), rule.Max(10_000_000)),
		rule.Field(&f.Payment, rule.DecimalBetween(0, 2), rule.Min(0), rule.Max(10_000_000)),
	)
}

func (f Form) Details() actions.CardDetails {
	return actions.CardDetails{
		Name: f.Name, CloseDay: f.CloseDay, DueDay: f.DueDay, Rewards: f.Rewards, AnnualFee: actions.CentsOf(f.AnnualFee),
		CreditLimit: actions.CentsOf(f.CreditLimit), Rate: actions.RateOf(f.Rate), PromoRate: actions.RateOf(f.PromoRate),
		PromoEndsOn: f.PromoEndsOn, CarriesBalance: f.CarriesBalance, Balance: actions.CentsOf(f.Balance),
		Payment: actions.CentsOf(f.Payment), BankAccountID: f.BankAccountID, DebtPlanID: f.DebtPlanID, SharedWith: f.SharedWith,
	}
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	account, err := currentbudget.Of(r)
	if err != nil {
		return web.Fail(err)
	}
	b, err := actions.LoadBudget(r, account)
	if err != nil {
		return web.Fail(err)
	}
	if _, err := actions.CreateCard(r, models.CurrentUser(r), b, form.Details()); err != nil {
		return problems.Response(err)
	}

	return web.Back().With("status", "Added "+form.Name+".")
}

func Update(r *web.Request) *web.Response {
	card, response := find(r)
	if response != nil {
		return response
	}

	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := actions.UpdateCard(r, models.CurrentUser(r), card, form.Details()); err != nil {
		return problems.Response(err)
	}

	return web.Back().With("status", "Saved "+form.Name+".")
}

// Destroy archives the card. What was charged to it is paid from the account directly.
func Destroy(r *web.Request) *web.Response {
	card, response := find(r)
	if response != nil {
		return response
	}

	if err := actions.ArchiveCard(r, card); err != nil {
		return web.Fail(err)
	}

	return web.Back().With("status", "Removed "+card.Name+".")
}

func find(r *web.Request) (models.Card, *web.Response) {
	id, err := r.PathInt("card")
	if err != nil {
		return models.Card{}, problems.Response(actions.ErrNotFound)
	}

	card, _, err := actions.FindCard(r, models.CurrentUser(r), id)
	if err != nil {
		return card, problems.Response(err)
	}

	return card, nil
}
