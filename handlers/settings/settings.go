// Package settings is the household page: the current budget, paychecks, the cushion, and who can
// sign in.
package settings

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"autobudget/actions"
	"autobudget/budget"
	"autobudget/handlers/currentbudget"
	"autobudget/handlers/singlesignon"
	"autobudget/models"
	"autobudget/services"
)

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	b, plan, err := currentbudget.Load(r)
	if err != nil {
		return web.Fail(err)
	}

	members, err := actions.HouseholdMembers(r, user.HouseholdID)
	if err != nil {
		return web.Fail(err)
	}
	budgets, err := actions.VisibleBudgets(r, user)
	if err != nil {
		return web.Fail(err)
	}

	logins, err := model.Query[models.User]().WhereEq("household_id", user.HouseholdID).OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	steady := map[int64]int64{}
	for _, transfer := range plan.Transfers {
		steady[transfer.MemberID] = transfer.Steady
	}
	deposits := []map[string]any{}
	for _, member := range b.Members {
		deposit := map[string]any{"member_id": member.ID, "amount": nil}
		if amount, ok := b.Deposits[member.ID]; ok {
			deposit["amount"] = amount
		}
		deposits = append(deposits, deposit)
	}

	return inertia.Render("Settings/Household", inertia.Props{
		"household":       b.Household,
		"budget":          map[string]any{"id": b.Budget.ID, "name": b.Budget.Name, "private": b.Budget.Private(), "cushion": b.Budget.Cushion, "deposits": deposits},
		"budgets":         budgets,
		"members":         members,
		"steady":          steady,
		"cushion":         plan.Cushion,
		"default_cushion": budget.DefaultCushion(b.Input(b.Today(r)).SetAsides, b.Today(r)),
		"logins":          logins,
		"sso":             sso(r, user),
		"payday_emails":   user.PaydayEmails,
		"sso_confirmed":   singlesignon.ConfirmedRecently(r),
	})
}

// sso is the single sign-on provider's name and whether this login is linked, or nil when single
// sign-on is off.
func sso(r *web.Request, user *models.User) any {
	cfg := services.From(r).OIDC
	if !cfg.Enabled() {
		return nil
	}
	return map[string]any{"name": cfg.Name, "linked": user.OIDCSubject != nil}
}
