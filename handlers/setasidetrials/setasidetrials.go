// Package setasidetrials answers "what would this change do to my transfer?" without saving.
package setasidetrials

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"autobudget/actions"
	"autobudget/handlers/problems"
	"autobudget/handlers/setasides"
	"autobudget/models"
)

// Trial is a set-aside to add or change (Replaces is the one it changes, or 0), or one to remove.
type Trial struct {
	SetAside *setasides.Form `json:"set_aside"`
	Replaces int64           `json:"replaces"`
	Remove   int64           `json:"remove"`
}

func (f *Trial) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Replaces, rule.Min(0)),
		rule.Field(&f.Remove, rule.Min(0)),
	)
}

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	trial, err := r.Validate[Trial]()
	if err != nil {
		return web.Fail(err)
	}

	b, err := actions.LoadBudget(r, user.HouseholdID)
	if err != nil {
		return web.Fail(err)
	}

	var details *actions.SetAsideDetails
	if trial.SetAside != nil {
		d := trial.SetAside.Details()
		details = &d
	}

	comparison, err := actions.TryChange(r, b, trial.Replaces, details, trial.Remove)
	if err != nil {
		return problems.Response(err)
	}

	return web.JSON(comparison)
}
