// Package spending shows what was spent against each bill and goal, and the bank transactions to
// match to them.
package spending

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"autobudget/actions"
	"autobudget/handlers/currentbudget"
	"autobudget/live"
	"autobudget/models"
)

// transactionDays is how far back the page lists transactions.
const transactionDays = 45

// Option is a bill or goal a transaction can be matched to, with its budget.
type Option struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	BudgetID int64  `json:"budget_id"`
	Budget   string `json:"budget"`
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	b, _, err := currentbudget.Load(r)
	if err != nil {
		return web.Fail(err)
	}
	spending, err := actions.Spending(r, b)
	if err != nil {
		return web.Fail(err)
	}
	transactions, err := actions.BankTransactions(r, user, actions.TransactionFilter{Days: transactionDays, Limit: 300})
	if err != nil {
		return web.Fail(err)
	}
	connections, err := actions.BankConnections(r, user)
	if err != nil {
		return web.Fail(err)
	}
	options, err := optionsFor(r, user)
	if err != nil {
		return web.Fail(err)
	}
	rules, err := actions.MatchRules(r, user)
	if err != nil {
		return web.Fail(err)
	}
	suggestions, err := actions.MatchSuggestions(r, user)
	if err != nil {
		return web.Fail(err)
	}
	ruleSuggestions, err := actions.RuleSuggestions(r, user)
	if err != nil {
		return web.Fail(err)
	}
	claudeKey, err := actions.Claude(r, user.HouseholdID)
	if err != nil {
		return web.Fail(err)
	}
	var claude any
	if claudeKey != nil {
		claude = map[string]any{"checked_at": claudeKey.CheckedAt, "last_error": claudeKey.LastError}
	}

	return inertia.Render("Spending/Index", live.Page(user, inertia.Props{
		"spending":         spending,
		"transactions":     transactions,
		"options":          options,
		"rules":            rules,
		"suggestions":      suggestions,
		"rule_suggestions": ruleSuggestions,
		"claude":           claude,
		"connected":        len(connections) > 0,
		"today":            b.Today(r),
	}))
}

// optionsFor lists the bills and goals in every budget the person can see, the current one's
// first, since a purchase from a shared account can belong to any of them.
func optionsFor(r *web.Request, user *models.User) ([]Option, error) {
	budgets, err := actions.VisibleBudgets(r, user)
	if err != nil {
		return nil, err
	}
	current, err := currentbudget.Of(r)
	if err != nil {
		return nil, err
	}
	names, ids := map[int64]string{}, []int64{}
	for _, b := range budgets {
		names[b.ID] = b.Name
		ids = append(ids, b.ID)
	}
	setAsides, err := model.Query[models.SetAside]().WhereIn("budget_id", ids).WhereNull("archived_at").OrderBy("name").Get(r)
	if err != nil {
		return nil, err
	}

	options := []Option{}
	for _, first := range []bool{true, false} {
		for _, s := range setAsides {
			if (s.BudgetID == current.ID) == first {
				options = append(options, Option{ID: s.ID, Name: s.Name, Kind: s.Kind, BudgetID: s.BudgetID, Budget: names[s.BudgetID]})
			}
		}
	}

	return options, nil
}
