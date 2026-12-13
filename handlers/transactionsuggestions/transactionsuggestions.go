// Package transactionsuggestions accepts or dismisses Claude's suggested match for a transaction.
package transactionsuggestions

import (
	"go.laravel.com/web"

	"autobudget/actions"
	"autobudget/handlers/problems"
	"autobudget/models"
)

// Form says whether to also save the rule Claude offered.
type Form struct {
	Remember bool `json:"remember"`
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	s, ok := find(r, user)
	if !ok {
		return problems.Response(actions.ErrNotFound)
	}
	if err := actions.AcceptSuggestion(r, user, s, form.Remember); err != nil {
		return problems.Response(err)
	}

	status := "Matched to " + s.SetAside + "."
	if form.Remember && s.Rule != nil {
		status += " Purchases like it will match on their own."
	}

	return web.Back().With("status", status)
}

func Destroy(r *web.Request) *web.Response {
	s, ok := find(r, models.CurrentUser(r))
	if !ok {
		return problems.Response(actions.ErrNotFound)
	}
	if err := actions.DismissSuggestion(r, s); err != nil {
		return web.Fail(err)
	}

	return web.Back().With("status", "Left it unmatched.")
}

func find(r *web.Request, user *models.User) (actions.SuggestionView, bool) {
	id, err := r.PathInt("transaction")
	if err != nil {
		return actions.SuggestionView{}, false
	}
	s, err := actions.FindSuggestion(r, user, id)

	return s, err == nil
}
