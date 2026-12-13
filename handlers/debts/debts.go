// Package debts shows the current budget's loans and cards that carry a balance, with what stands
// out about them and ways to pay them off.
package debts

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"autobudget/actions"
	"autobudget/handlers/currentbudget"
	"autobudget/live"
	"autobudget/models"
	"autobudget/rates"
)

// BankAccount is a bank account the person can see, to link to a loan or card.
type BankAccount struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Bank    string `json:"bank"`
	Balance int64  `json:"balance"`
}

func Index(r *web.Request) *web.Response {
	account, err := currentbudget.Of(r)
	if err != nil {
		return web.Fail(err)
	}
	b, err := actions.LoadBudget(r, account)
	if err != nil {
		return web.Fail(err)
	}
	debts, err := actions.DebtsFor(r, b)
	if err != nil {
		return web.Fail(err)
	}
	connections, err := actions.BankConnections(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	accounts := []BankAccount{}
	for _, c := range connections {
		for _, a := range c.Accounts {
			accounts = append(accounts, BankAccount{ID: a.ID, Name: a.Name, Bank: a.Bank, Balance: a.Balance})
		}
	}
	bills := []models.SetAside{}
	for _, s := range b.SetAsides {
		if s.Kind == models.Bill {
			bills = append(bills, s)
		}
	}
	bands := []map[string]string{}
	for _, band := range rates.Bands {
		bands = append(bands, map[string]string{"value": band, "label": rates.BandLabels[band]})
	}

	return inertia.Render("Debts/Index", live.Page(models.CurrentUser(r), inertia.Props{
		"debts":         debts,
		"cards":         b.Cards,
		"bills":         bills,
		"members":       b.Members,
		"bank_accounts": accounts,
		"bands":         bands,
		"today":         b.Today(r),
	}))
}
