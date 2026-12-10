// Package home is the everyday screen: this payday's transfer, the status, and what's coming.
package home

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"autobudget/actions"
	"autobudget/models"
)

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	b, plan, err := actions.PlanFor(r, user.HouseholdID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Home", inertia.Props{
		"plan":          plan,
		"members":       b.Members,
		"set_asides":    b.SetAsides,
		"last_check_in": b.LastCheckIn,
		"today":         b.Today(r),
	})
}
