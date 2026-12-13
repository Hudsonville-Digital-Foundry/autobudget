// Package home is the everyday screen: this payday's transfer, the status, and what's coming.
package home

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"autobudget/actions"
	"autobudget/handlers/currentbudget"
	"autobudget/live"
	"autobudget/models"
)

func Show(r *web.Request) *web.Response {
	b, plan, err := currentbudget.Load(r)
	if err != nil {
		return web.Fail(err)
	}

	others, err := otherBudgets(r, b.Budget.ID)
	if err != nil {
		return web.Fail(err)
	}

	todos, err := actions.Todos(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	spending, err := actions.Spending(r, b)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Home", live.Page(models.CurrentUser(r), inertia.Props{
		"todos":         todos,
		"spending":      spending,
		"plan":          plan,
		"members":       b.Members,
		"set_asides":    b.SetAsides,
		"last_check_in": b.LastCheckIn,
		"today":         b.Today(r),
		"deposits":      b.Deposits,
		"others":        others,
	}))
}

// otherBudgets are the status of each of the person's other budgets, so one glance covers them all.
func otherBudgets(r *web.Request, current int64) ([]map[string]any, error) {
	budgets, err := actions.VisibleBudgets(r, models.CurrentUser(r))
	if err != nil {
		return nil, err
	}

	others := []map[string]any{}
	for _, account := range budgets {
		if account.ID == current {
			continue
		}
		_, plan, err := actions.PlanFor(r, account)
		if err != nil {
			return nil, err
		}
		others = append(others, map[string]any{
			"id": account.ID, "name": account.Name, "status": plan.Status, "short_by": plan.ShortBy, "ahead_by": plan.AheadBy,
			"needed_now": plan.NowNeeded,
		})
	}

	return others, nil
}
