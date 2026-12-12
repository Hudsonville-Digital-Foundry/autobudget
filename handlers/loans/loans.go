// Package loans adds, changes, and archives the loans a budget's account pays.
package loans

import (
	"go.laravel.com/date"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"autobudget/actions"
	"autobudget/budget"
	"autobudget/handlers/currentbudget"
	"autobudget/handlers/problems"
	"autobudget/models"
)

// Form is a loan as someone types it: dollars for amounts and a percent for the rate. AddBill
// adds a monthly bill for the payment when the loan is added.
type Form struct {
	Name          string           `json:"name"`
	Kind          string           `json:"kind"`
	Servicer      *string          `json:"servicer"`
	Rate          numeric.Decimal  `json:"rate"`
	Balance       numeric.Decimal  `json:"balance"`
	Payment       numeric.Decimal  `json:"payment"`
	Escrow        *numeric.Decimal `json:"escrow"`
	DueDay        *int             `json:"due_day"`
	TermMonths    *int             `json:"term_months"`
	StartedOn     *date.Date       `json:"started_on"`
	MaturesOn     *date.Date       `json:"matures_on"`
	SetAsideID    *int64           `json:"set_aside_id"`
	MemberID      *int64           `json:"member_id"`
	BankAccountID *int64           `json:"bank_account_id"`
	Notes         *string          `json:"notes"`
	AddBill       bool             `json:"add_bill"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Kind, rule.Required, rule.In(budget.DebtKinds...)),
		rule.Field(&f.Servicer, rule.Max(100)),
		rule.Field(&f.Rate, rule.Required, rule.DecimalBetween(0, 3), rule.Min(0), rule.Max(100)),
		rule.Field(&f.Balance, rule.Required, rule.DecimalBetween(0, 2), rule.Min(0), rule.Max(100_000_000)),
		rule.Field(&f.Payment, rule.Required, rule.DecimalBetween(0, 2), rule.Min(0), rule.Max(10_000_000)),
		rule.Field(&f.Escrow, rule.DecimalBetween(0, 2), rule.Min(0), rule.Max(10_000_000)),
		rule.Field(&f.DueDay, rule.Between(1, 31)),
		rule.Field(&f.TermMonths, rule.Between(1, 600)),
		rule.Field(&f.Notes, rule.Max(5000)),
	)
}

func (f Form) Details() actions.LoanDetails {
	d := actions.LoanDetails{
		Name: f.Name, Kind: f.Kind, Servicer: f.Servicer, Rate: actions.Rate(f.Rate), Balance: actions.Cents(f.Balance),
		Payment: actions.Cents(f.Payment), DueDay: f.DueDay, TermMonths: f.TermMonths, StartedOn: f.StartedOn, MaturesOn: f.MaturesOn,
		SetAsideID: f.SetAsideID, MemberID: f.MemberID, BankAccountID: f.BankAccountID, Notes: f.Notes,
	}
	if f.Escrow != nil {
		escrow := actions.Cents(*f.Escrow)
		d.Escrow = &escrow
	}

	return d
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
	if _, err := actions.CreateLoan(r, models.CurrentUser(r), b, form.Details(), form.AddBill); err != nil {
		return problems.Response(err)
	}

	return web.Back().With("status", "Added "+form.Name+".")
}

func Update(r *web.Request) *web.Response {
	loan, b, response := find(r)
	if response != nil {
		return response
	}

	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := actions.UpdateLoan(r, models.CurrentUser(r), b, loan, form.Details()); err != nil {
		return problems.Response(err)
	}

	return web.Back().With("status", "Saved "+form.Name+".")
}

// Destroy takes a paid-off or refinanced loan off the list.
func Destroy(r *web.Request) *web.Response {
	loan, _, response := find(r)
	if response != nil {
		return response
	}

	if err := actions.ArchiveLoan(r, loan); err != nil {
		return web.Fail(err)
	}

	return web.Back().With("status", "Removed "+loan.Name+".")
}

func find(r *web.Request) (models.Loan, actions.Budget, *web.Response) {
	id, err := r.PathInt("loan")
	if err != nil {
		return models.Loan{}, actions.Budget{}, problems.Response(actions.ErrNotFound)
	}

	loan, b, err := actions.FindLoan(r, models.CurrentUser(r), id)
	if err != nil {
		return loan, b, problems.Response(err)
	}

	return loan, b, nil
}
