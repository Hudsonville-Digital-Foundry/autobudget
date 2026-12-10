// Package forecast shows the bills account a year ahead, month by month.
package forecast

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"autobudget/actions"
	"autobudget/models"
)

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	_, plan, err := actions.PlanFor(r, user.HouseholdID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Forecast", inertia.Props{
		"months":    plan.Months,
		"cushion":   plan.Cushion,
		"paychecks": plan.Paychecks,
	})
}
