// Package transactionmatches says which bills and goals a bank transaction paid for.
package transactionmatches

import (
	"strings"

	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"autobudget/actions"
	"autobudget/handlers/problems"
	"autobudget/models"
)

// Form lists the parts of the transaction, in dollars, one per bill or goal; none unmatches it.
// Remember matches later transactions containing that text the same way.
type Form struct {
	Splits   []Split `json:"splits"`
	Remember string  `json:"remember"`
}

type Split struct {
	SetAsideID int64           `json:"set_aside_id"`
	Amount     numeric.Decimal `json:"amount"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Remember, rule.Max(100)))
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("transaction")
	if err != nil {
		return problems.Response(actions.ErrNotFound)
	}
	user := models.CurrentUser(r)
	t, err := actions.FindBankTransaction(r, user, id)
	if err != nil {
		return problems.Response(err)
	}

	splits := []actions.Split{}
	for _, split := range form.Splits {
		splits = append(splits, actions.Split{SetAsideID: split.SetAsideID, Amount: actions.Cents(split.Amount)})
	}
	matches, err := actions.MatchTransaction(r, user, t, splits, form.Remember)
	if err != nil {
		return problems.Response(err)
	}

	status := "Unmatched it."
	if len(matches) > 0 {
		status = "Matched."
	}
	if strings.TrimSpace(form.Remember) != "" {
		status += " Transactions like it will match the same way."
	}

	return web.Back().With("status", status)
}
