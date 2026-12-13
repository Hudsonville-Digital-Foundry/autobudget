// Package todos ticks off the to-dos moving things between budgets leaves, such as switching
// which account pays a bill.
package todos

import (
	"go.laravel.com/web"

	"autobudget/actions"
	"autobudget/handlers/problems"
	"autobudget/models"
)

type Form struct {
	Done bool `json:"done"`
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("todo")
	if err != nil {
		return problems.Response(actions.ErrNotFound)
	}
	user := models.CurrentUser(r)
	todo, err := actions.FindTodo(r, user, id)
	if err != nil {
		return problems.Response(err)
	}
	if _, err := actions.UpdateTodo(r, user, todo, form.Done); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
