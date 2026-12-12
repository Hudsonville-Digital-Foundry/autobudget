package members

import (
	"go.laravel.com/date"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"autobudget/actions"
	"autobudget/handlers/currentbudget"
	"autobudget/handlers/problems"
	"autobudget/models"
)

// Form is a household member's name and pay schedule. Take-home pay is dollars per paycheck.
type Form struct {
	Name       string           `json:"name"`
	Frequency  string           `json:"frequency"`
	NextPayday date.Date        `json:"next_payday"`
	FirstDay   *int             `json:"first_day"`
	SecondDay  *int             `json:"second_day"`
	TakeHome   *numeric.Decimal `json:"take_home"`
	// VariablePay marks pay that changes from check to check; PayMatch is how its deposits read in
	// the bank, looked for in this login's bank sync.
	VariablePay bool    `json:"variable_pay"`
	PayMatch    *string `json:"pay_match"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Frequency, rule.Required, rule.In(actions.Frequencies...)),
		rule.Field(&f.NextPayday, rule.Required),
		rule.Field(&f.FirstDay, rule.Between(1, 31)),
		rule.Field(&f.SecondDay, rule.Between(1, 31)),
		rule.Field(&f.TakeHome, rule.DecimalBetween(0, 2), rule.Min(0), rule.Max(10_000_000)),
		rule.Field(&f.PayMatch, rule.Max(100)),
	)
}

func (f Form) Details() actions.MemberDetails {
	details := actions.MemberDetails{
		Name: f.Name, Frequency: f.Frequency, NextPayday: f.NextPayday, FirstDay: f.FirstDay, SecondDay: f.SecondDay,
		VariablePay: f.VariablePay, PayMatch: f.PayMatch,
	}
	if f.TakeHome != nil {
		cents := actions.Cents(*f.TakeHome)
		details.TakeHome = &cents
	}

	return details
}

func Store(r *web.Request) *web.Response {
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
	details := form.Details()
	details.MatchedBy = &models.CurrentUser(r).ID
	if _, err := actions.CreateMember(r, b, details); err != nil {
		return problems.Response(err)
	}

	return web.Back().With("status", "Added "+form.Name+"'s paycheck.")
}

func Update(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	member, response := find(r, user)
	if response != nil {
		return response
	}

	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	details := form.Details()
	details.MatchedBy = &user.ID
	if _, err := actions.UpdateMember(r, member, details); err != nil {
		return problems.Response(err)
	}

	return web.Back().With("status", "Saved "+form.Name+"'s pay schedule.")
}

func Destroy(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	member, response := find(r, user)
	if response != nil {
		return response
	}

	if err := actions.ArchiveMember(r, member); err != nil {
		return problems.Response(err)
	}

	return web.Back().With("status", "Removed "+member.Name+"'s paycheck.")
}

func find(r *web.Request, user *models.User) (models.Member, *web.Response) {
	id, err := r.PathInt("member")
	if err != nil {
		return models.Member{}, problems.Response(actions.ErrNotFound)
	}

	member, err := actions.FindMember(r, user.HouseholdID, id)
	if err != nil {
		return member, problems.Response(err)
	}

	return member, nil
}
