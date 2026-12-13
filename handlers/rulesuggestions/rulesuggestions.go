// Package rulesuggestions accepts or dismisses a rule Claude proposes for a purchase people keep
// matching by hand.
package rulesuggestions

import (
	"go.laravel.com/web"

	"autobudget/actions"
	"autobudget/handlers/problems"
	"autobudget/models"
)

func Update(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	s, ok := find(r, user)
	if !ok {
		return problems.Response(actions.ErrNotFound)
	}
	if _, err := actions.AcceptRuleSuggestion(r, user, s); err != nil {
		return problems.Response(err)
	}

	return web.Back().With("status", "Saved. Purchases with \""+s.Pattern+"\" now match "+s.SetAside+" on their own.")
}

func Destroy(r *web.Request) *web.Response {
	s, ok := find(r, models.CurrentUser(r))
	if !ok {
		return problems.Response(actions.ErrNotFound)
	}
	if err := actions.DismissRuleSuggestion(r, s); err != nil {
		return web.Fail(err)
	}

	return web.Back().With("status", "Dismissed. Claude won't suggest it again.")
}

func find(r *web.Request, user *models.User) (actions.RuleSuggestionView, bool) {
	id, err := r.PathInt("suggestion")
	if err != nil {
		return actions.RuleSuggestionView{}, false
	}
	s, err := actions.FindRuleSuggestion(r, user, id)

	return s, err == nil
}
