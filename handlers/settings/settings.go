// Package settings is the household page: paychecks, the cushion, and who can sign in.
package settings

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"autobudget/actions"
	"autobudget/budget"
	"autobudget/models"
	"autobudget/services"
)

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	b, plan, err := actions.PlanFor(r, user.HouseholdID)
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

	return inertia.Render("Settings/Household", inertia.Props{
		"household":       b.Household,
		"members":         b.Members,
		"steady":          steady,
		"cushion":         plan.Cushion,
		"default_cushion": budget.DefaultCushion(b.Input(b.Today(r)).SetAsides),
		"logins":          logins,
		"sso":             sso(r, user),
	})
}

// sso is the single sign-on provider's name and whether this login is linked, or nil when single
// sign-on is off.
func sso(r *web.Request, user *models.User) map[string]any {
	cfg := services.From(r).OIDC
	if !cfg.Enabled() {
		return nil
	}
	return map[string]any{"name": cfg.Name, "linked": user.OIDCSubject != nil}
}
