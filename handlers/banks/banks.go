// Package banks connects a login's banks through SimpleFIN, so linked budgets check themselves in.
package banks

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"autobudget/actions"
	"autobudget/claude"
	"autobudget/handlers/problems"
	"autobudget/live"
	"autobudget/models"
)

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	connections, err := actions.BankConnections(r, user)
	if err != nil {
		return web.Fail(err)
	}
	budgets, err := actions.VisibleBudgets(r, user)
	if err != nil {
		return web.Fail(err)
	}

	claudeKey, err := actions.Claude(r, user.HouseholdID)
	if err != nil {
		return web.Fail(err)
	}
	var key any
	if claudeKey != nil {
		key = claudeKey
	}

	return inertia.Render("Settings/Banks", live.Page(models.CurrentUser(r), inertia.Props{
		"connections": connections, "budgets": budgets, "claude": key, "claude_models": claude.Models,
		"claude_default_limit": actions.DefaultClaudeLimit,
	}))
}

// Form is the setup token a person makes at SimpleFIN.
type Form struct {
	Token string `json:"token"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Token, rule.Required, rule.Max(4000)))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	connection, err := actions.ConnectBank(r, models.CurrentUser(r), form.Token)
	if err != nil {
		return problems.Response(err)
	}
	if connection.LastError != nil {
		return web.Redirect("/settings/banks").With("status", "Connected, but SimpleFIN reported a problem. See below.")
	}

	return web.Redirect("/settings/banks").With("status", "Connected. Pick which budget each account keeps up to date.")
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("connection")
	if err != nil {
		return problems.Response(actions.ErrNotFound)
	}
	connection, err := actions.FindBankConnection(r, models.CurrentUser(r), id)
	if err != nil {
		return problems.Response(err)
	}
	if err := actions.DisconnectBank(r, connection); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/settings/banks").With("status", "Disconnected. To stop SimpleFIN for good, turn the connection off there too.")
}
