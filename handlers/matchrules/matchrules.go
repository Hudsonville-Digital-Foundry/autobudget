// Package matchrules stops a rule that matches new transactions to a bill or goal.
package matchrules

import (
	"go.laravel.com/web"

	"autobudget/actions"
	"autobudget/handlers/problems"
	"autobudget/models"
)

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("rule")
	if err != nil {
		return problems.Response(actions.ErrNotFound)
	}
	rule, err := actions.FindMatchRule(r, models.CurrentUser(r), id)
	if err != nil {
		return problems.Response(err)
	}
	if err := actions.DeleteMatchRule(r, rule); err != nil {
		return web.Fail(err)
	}

	return web.Back().With("status", "Stopped matching \""+rule.Pattern+"\". What it already matched stays.")
}
