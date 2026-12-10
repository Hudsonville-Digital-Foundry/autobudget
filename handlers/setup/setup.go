// Package setup is the first run: four short screens that end on the number, with the account
// created on the last one.
package setup

import (
	"context"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"autobudget/actions"
	"autobudget/budget"
	"autobudget/handlers/members"
	"autobudget/handlers/setasides"
	"autobudget/services"
)

// Open says whether someone may create a household: always on a fresh install, and afterwards
// only when AUTOBUDGET_OPEN_SIGNUPS is set.
func Open(ctx context.Context) (bool, error) {
	if services.From(ctx).OpenSignups {
		return true, nil
	}

	return Fresh(ctx)
}

// Fresh says no household exists yet, so the first visit goes straight to setup.
func Fresh(ctx context.Context) (bool, error) {
	count, err := db.Table("households").Count(ctx)

	return count == 0, err
}

// Budget is what screens 1 to 3 collect: paychecks, bills and goals, and the balance today.
type Budget struct {
	Timezone  string           `json:"timezone"`
	Members   []members.Form   `json:"members"`
	SetAsides []setasides.Form `json:"set_asides"`
	Balance   numeric.Decimal  `json:"balance"`
}

func (f *Budget) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Members, rule.Required, rule.Max(6)),
		rule.Field(&f.SetAsides, rule.Max(100)),
		rule.Field(&f.Balance, rule.DecimalBetween(0, 2), rule.Max(100_000_000)),
	)
}

// Signup is the budget plus the account made on screen 4.
type Signup struct {
	Timezone  string           `json:"timezone"`
	Members   []members.Form   `json:"members"`
	SetAsides []setasides.Form `json:"set_asides"`
	Balance   numeric.Decimal  `json:"balance"`
	Name      string           `json:"name"`
	Email     string           `json:"email" transform:"lowercase"`
	Password  string           `json:"password"`
}

func (f *Signup) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Members, rule.Required, rule.Max(6)),
		rule.Field(&f.SetAsides, rule.Max(100)),
		rule.Field(&f.Balance, rule.DecimalBetween(0, 2), rule.Max(100_000_000)),
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), rule.Unique("users", "email")),
		rule.Field(&f.Password, rule.Required, rule.Min(8), rule.Max(200)),
	)
}

func (f Signup) Budget() Budget {
	return Budget{Timezone: f.Timezone, Members: f.Members, SetAsides: f.SetAsides, Balance: f.Balance}
}

func Create(r *web.Request) *web.Response {
	open, err := Open(r)
	if err != nil {
		return web.Fail(err)
	}
	if !open {
		return web.RedirectRoute("login")
	}

	return inertia.Render("Setup/Start", inertia.Props{"today": date.Today(r)})
}

func Store(r *web.Request) *web.Response {
	open, err := Open(r)
	if err != nil {
		return web.Fail(err)
	}
	if !open {
		return web.RedirectRoute("login")
	}

	form, err := r.Validate[Signup]()
	if err != nil {
		return web.Fail(err)
	}
	if response := Check(form.Budget()); response != nil {
		return response
	}

	signup := actions.Signup{
		Name: form.Name, Email: form.Email, Password: form.Password, Timezone: form.Timezone,
		Balance: actions.Cents(form.Balance),
	}
	for _, member := range form.Members {
		signup.Members = append(signup.Members, member.Details())
	}
	for _, setAside := range form.SetAsides {
		signup.SetAsides = append(signup.SetAsides, setAside.Details())
	}

	user, err := actions.CreateHousehold(r, signup)
	if err != nil {
		return fieldProblem(err, "")
	}
	if err := auth.Login(r, user, true); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("home").With("status", "You're set up. Here's your plan.")
}

// Input is the math's input for a budget nobody has saved yet. Members and set-asides are
// numbered from 1 in the order they came.
func Input(ctx context.Context, form Budget) budget.Input {
	b := actions.Budget{}
	b.Household.Timezone = form.Timezone
	today := b.Today(ctx)

	in := budget.Input{Today: today, BalanceOn: today, Balance: actions.Cents(form.Balance)}
	for i, member := range form.Members {
		m := member.Details()
		input := actions.MemberInput(m.Model())
		input.ID = int64(i + 1)
		in.Members = append(in.Members, input)
	}
	for i, setAside := range form.SetAsides {
		s := setAside.Details()
		input := actions.SetAsideInput(s.Model())
		input.ID, input.Since = int64(i+1), today
		in.SetAsides = append(in.SetAsides, input)
	}

	return in
}

// Check finds a mistake in a paycheck or set-aside the form rules can't.
func Check(form Budget) *web.Response {
	for i, member := range form.Members {
		if err := member.Details().Check(); err != nil {
			return fieldProblem(err, "members."+strconv.Itoa(i)+".")
		}
	}
	for i, setAside := range form.SetAsides {
		if err := setAside.Details().Check(actions.Budget{}); err != nil {
			return fieldProblem(err, "set_asides."+strconv.Itoa(i)+".")
		}
	}

	return nil
}

func fieldProblem(err error, prefix string) *web.Response {
	if problem, ok := actions.AsProblem(err); ok {
		return web.Invalid(prefix+problem.Field, problem.Message)
	}

	return web.Fail(err)
}
