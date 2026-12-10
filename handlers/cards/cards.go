// Package cards adds, changes, and archives the credit cards a budget's account pays off.
package cards

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"autobudget/actions"
	"autobudget/handlers/currentbudget"
	"autobudget/handlers/problems"
	"autobudget/models"
)

// Form is a card's name and the days of the month its statement closes and its autopay runs.
type Form struct {
	Name     string `json:"name"`
	CloseDay int    `json:"close_day"`
	DueDay   int    `json:"due_day"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.CloseDay, rule.Required, rule.Between(1, 31)),
		rule.Field(&f.DueDay, rule.Required, rule.Between(1, 31)),
	)
}

func (f Form) Details() actions.CardDetails {
	return actions.CardDetails{Name: f.Name, CloseDay: f.CloseDay, DueDay: f.DueDay}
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
	if _, err := actions.CreateCard(r, b, form.Details()); err != nil {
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
	if _, err := actions.UpdateCard(r, card, form.Details()); err != nil {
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
