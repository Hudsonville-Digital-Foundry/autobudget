// Package moves moves a bill, goal, card, or loan to another budget, keeping everything about it.
package moves

import (
	"strings"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"autobudget/actions"
	"autobudget/handlers/problems"
	"autobudget/models"
)

const (
	SetAside = "set_aside"
	Card     = "card"
	Loan     = "loan"
)

// Form names what moves and where. Bills, for a card, brings the bills charged to it along.
type Form struct {
	Kind     string `json:"kind"`
	ID       int64  `json:"id"`
	BudgetID int64  `json:"budget_id"`
	Bills    bool   `json:"bills"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Kind, rule.Required, rule.In(SetAside, Card, Loan)),
		rule.Field(&f.ID, rule.Required),
		rule.Field(&f.BudgetID, rule.Required),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	to, err := actions.FindBudget(r, user, form.BudgetID)
	if err != nil {
		return problems.Response(&actions.Problem{Field: "budget_id", Message: "Pick a budget you can see."})
	}

	var name string
	var moved actions.Moved
	switch form.Kind {
	case SetAside:
		s, _, err := actions.FindSetAside(r, user, form.ID)
		if err != nil {
			return problems.Response(err)
		}
		name = s.Name
		_, moved, err = actions.MoveSetAside(r, user, s, to)
		if err != nil {
			return problems.Response(err)
		}
	case Card:
		c, _, err := actions.FindCard(r, user, form.ID)
		if err != nil {
			return problems.Response(err)
		}
		name = "the " + c.Name + " card"
		_, moved, err = actions.MoveCard(r, user, c, to, form.Bills)
		if err != nil {
			return problems.Response(err)
		}
	case Loan:
		l, _, err := actions.FindLoan(r, user, form.ID)
		if err != nil {
			return problems.Response(err)
		}
		name = l.Name
		_, moved, err = actions.MoveLoan(r, user, l, to)
		if err != nil {
			return problems.Response(err)
		}
	}

	status := []string{"Moved " + name + " to " + to.Name + "."}
	status = append(status, moved.Notes...)
	if len(moved.Todos) > 0 {
		status = append(status, "There's a to-do on the home page for the bank side.")
	}

	return web.Back().With("status", strings.Join(status, " "))
}
