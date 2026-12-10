// Package setuppreviews works out the number on the last setup screen, saving nothing.
package setuppreviews

import (
	"go.laravel.com/web"

	"autobudget/budget"
	"autobudget/handlers/setup"
)

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[setup.Budget]()
	if err != nil {
		return web.Fail(err)
	}
	if response := setup.Check(form); response != nil {
		return response
	}

	return web.JSON(budget.Calculate(setup.Input(r, form)))
}
