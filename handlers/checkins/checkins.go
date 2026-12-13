// Package checkins records the bills account balance, the habit that keeps the plan honest.
package checkins

import (
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"autobudget/actions"
	"autobudget/budget"
	"autobudget/handlers/currentbudget"
	"autobudget/handlers/problems"
	"autobudget/live"
	"autobudget/models"
)

type Form struct {
	Balance numeric.Decimal `json:"balance"`
	On      *date.Date      `json:"on"`
	Note    *string         `json:"note"`
	// Pay is what paychecks that vary came to, at their latest payday on or before the check-in.
	Pay []PayForm `json:"pay"`
}

type PayForm struct {
	MemberID int64           `json:"member_id"`
	Amount   numeric.Decimal `json:"amount"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Balance, rule.Required, rule.DecimalBetween(0, 2), rule.Min(-100_000_000), rule.Max(100_000_000)),
		rule.Field(&f.Note, rule.Max(1000)),
		rule.Field(&f.Pay, rule.Max(12)),
	)
}

func Index(r *web.Request) *web.Response {
	b, _, err := currentbudget.Load(r)
	if err != nil {
		return web.Fail(err)
	}

	checkIns, err := model.Query[models.CheckIn]().WhereEq("budget_id", b.Budget.ID).
		OrderByDesc("on_date").OrderByDesc("id").Limit(100).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("CheckIns/Index", live.Page(models.CurrentUser(r), inertia.Props{"check_ins": checkIns, "today": b.Today(r), "members": b.Members}))
}

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	account, err := currentbudget.Of(r)
	if err != nil {
		return web.Fail(err)
	}
	b, err := actions.LoadBudget(r, account)
	if err != nil {
		return web.Fail(err)
	}

	var on date.Date
	if form.On != nil {
		on = *form.On
	}
	for _, pay := range form.Pay {
		if err := actions.RecordPay(r, b, &user.ID, on, pay.MemberID, actions.Cents(pay.Amount)); err != nil {
			return problems.Response(err)
		}
	}
	_, plan, err := actions.RecordCheckIn(r, b, &user.ID, actions.Cents(form.Balance), on, form.Note)
	if err != nil {
		return problems.Response(err)
	}

	return web.Back().With("status", savedNote(plan))
}

// savedNote thanks the person and says in a few words what the new balance means.
func savedNote(plan budget.Plan) string {
	switch plan.Status {
	case budget.Short:
		return "Balance saved. The next few paychecks carry a little extra to catch up, and it's all planned."
	case budget.Ahead:
		return "Balance saved. You're ahead, nice work."
	default:
		return "Balance saved. You're on track."
	}
}
