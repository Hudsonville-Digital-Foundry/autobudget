// Package problems turns what actions report into responses.
package problems

import (
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"autobudget/actions"
)

// Response answers a failed action: a mistake in the form goes back to its field, and a record
// that isn't the household's is a 404.
func Response(err error) *web.Response {
	if problem, ok := actions.AsProblem(err); ok {
		return web.Invalid(problem.Field, problem.Message)
	}
	if db.IsNotFound(err) || err == actions.ErrNotFound {
		return web.Abort(http.StatusNotFound)
	}

	return web.Fail(err)
}
