package bootstrap

import (
	"errors"

	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"autobudget/actions"
	"autobudget/handlers/currentbudget"
	"autobudget/models"
)

type sharedUser struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Email       string `json:"email"`
	HouseholdID int64  `json:"household_id"`
}

func share(r *web.Request) (inertia.Props, error) {
	props := inertia.Props{
		"name":      config.From(r).App.Name,
		"auth.user": nil,
		"status":    r.Session().Get("status"),
	}

	if user := models.CurrentUser(r); user != nil {
		props["auth.user"] = sharedUser{ID: user.ID, Name: user.Name, Email: user.Email, HouseholdID: user.HouseholdID}

		budgets, err := actions.VisibleBudgets(r, user)
		if err != nil {
			return nil, err
		}
		current, err := currentbudget.Of(r)
		if err != nil && !errors.Is(err, actions.ErrNotFound) {
			return nil, err
		}
		props["budgets"] = budgets
		props["current_budget"] = current.ID
	}

	return props, nil
}
