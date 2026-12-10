// Package logins lets a household add or remove the people who can sign in.
package logins

import (
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"autobudget/actions"
	"autobudget/handlers/problems"
	"autobudget/models"
)

type Form struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), rule.Unique("users", "email")),
		rule.Field(&f.Password, rule.Required, rule.Min(8), rule.Max(200)),
	)
}

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := actions.CreateLogin(r, user.HouseholdID, form.Name, form.Email, form.Password); err != nil {
		return web.Fail(err)
	}

	return web.Back().With("status", form.Name+" can sign in now.")
}

func Destroy(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	id, err := r.PathInt("user")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	login, err := model.Query[models.User]().WhereEq("household_id", user.HouseholdID).WhereEq("id", id).First(r)
	if err != nil {
		return problems.Response(err)
	}
	if err := actions.RemoveLogin(r, user, login); err != nil {
		return problems.Response(err)
	}

	return web.Back().With("status", login.Name+" can't sign in any more.")
}
