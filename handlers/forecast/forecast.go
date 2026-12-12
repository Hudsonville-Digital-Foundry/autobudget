// Package forecast shows the bills account a year ahead, month by month.
package forecast

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"autobudget/handlers/currentbudget"
)

func Show(r *web.Request) *web.Response {
	_, plan, err := currentbudget.Load(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Forecast", inertia.Props{
		"months":    plan.Months,
		"cushion":   plan.Cushion,
		"paychecks": plan.Paychecks,
		"steady":    plan.SteadyTotal,
		"changes":   plan.SteadyChanges,
	})
}
