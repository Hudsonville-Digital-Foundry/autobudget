package actions

import (
	"context"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"autobudget/budget"
	"autobudget/models"
)

// CardDetails are a credit card's name, the days its statement closes and is paid, and what it
// costs. Amounts are in cents and rates in thousandths of a percent; nil leaves one out.
type CardDetails struct {
	Name        string
	CloseDay    int
	DueDay      int
	Rewards     *string
	AnnualFee   *int64
	CreditLimit *int64
	Rate        *int64
	PromoRate   *int64
	PromoEndsOn *date.Date
	// CarriesBalance means it isn't paid in full: Balance is carried and Payment goes to it monthly.
	CarriesBalance bool
	Balance        *int64
	Payment        *int64
	BankAccountID  *int64
}

func (d CardDetails) Check() error {
	if strings.TrimSpace(d.Name) == "" {
		return &Problem{"name", "Give it a name."}
	}
	if d.CloseDay < 1 || d.CloseDay > budget.LastDay {
		return &Problem{"close_day", "Pick a day between 1 and 31."}
	}
	if d.DueDay < 1 || d.DueDay > budget.LastDay {
		return &Problem{"due_day", "Pick a day between 1 and 31."}
	}
	for field, rate := range map[string]*int64{"rate": d.Rate, "promo_rate": d.PromoRate} {
		if err := checkRate(field, rate); err != nil {
			return err
		}
	}
	for field, amount := range map[string]*int64{"annual_fee": d.AnnualFee, "credit_limit": d.CreditLimit, "balance": d.Balance, "payment": d.Payment} {
		if amount != nil && *amount < 0 {
			return &Problem{field, "Enter zero or more."}
		}
	}
	if (d.PromoRate == nil) != (d.PromoEndsOn == nil) {
		if d.PromoRate == nil {
			return &Problem{"promo_rate", "Enter the promo rate too, or clear the end date."}
		}
		return &Problem{"promo_ends_on", "Enter when the promo rate ends."}
	}
	if d.CarriesBalance && d.Rate == nil {
		return &Problem{"rate", "Enter the card's rate so Autobudget can work out the interest."}
	}
	if d.CarriesBalance && (d.Payment == nil || *d.Payment == 0) {
		return &Problem{"payment", "Enter what you pay toward the balance each month."}
	}

	return nil
}

func checkRate(field string, rate *int64) error {
	if rate != nil && (*rate < 0 || *rate > 100_000) {
		return &Problem{field, "Enter a rate between 0 and 100 percent."}
	}

	return nil
}

func (d CardDetails) values() db.Values {
	return db.Values{
		"name": strings.TrimSpace(d.Name), "close_day": d.CloseDay, "due_day": d.DueDay, "rewards": blankNil(d.Rewards),
		"annual_fee": d.AnnualFee, "credit_limit": d.CreditLimit, "rate": d.Rate, "promo_rate": d.PromoRate, "promo_ends_on": d.PromoEndsOn,
		"carries_balance": d.CarriesBalance, "balance": d.Balance, "payment": d.Payment, "bank_account_id": zeroNil(d.BankAccountID),
	}
}

func CardDetailsOf(c models.Card) CardDetails {
	return CardDetails{
		Name: c.Name, CloseDay: c.CloseDay, DueDay: c.DueDay, Rewards: c.Rewards, AnnualFee: c.AnnualFee, CreditLimit: c.CreditLimit,
		Rate: c.Rate, PromoRate: c.PromoRate, PromoEndsOn: c.PromoEndsOn, CarriesBalance: c.CarriesBalance, Balance: c.Balance,
		Payment: c.Payment, BankAccountID: c.BankAccountID,
	}
}

// checkBankAccount makes sure a newly linked bank account is the person's own. One someone else
// linked before stays as it is.
func checkBankAccount(ctx context.Context, user *models.User, id, current *int64) error {
	id = zeroNil(id)
	if id == nil || (current != nil && *current == *id) {
		return nil
	}
	if user == nil {
		return &Problem{"bank_account_id", "Pick one of your own bank accounts."}
	}
	if _, err := FindBankAccount(ctx, user, *id); err != nil {
		return &Problem{"bank_account_id", "Pick one of your own bank accounts."}
	}

	return nil
}

// CreateCard adds a credit card the budget's account pays off. The person adding it can link one
// of their own bank accounts.
func CreateCard(ctx context.Context, user *models.User, b Budget, d CardDetails) (models.Card, error) {
	if err := d.Check(); err != nil {
		return models.Card{}, err
	}
	if err := checkBankAccount(ctx, user, d.BankAccountID, nil); err != nil {
		return models.Card{}, err
	}

	values := d.values()
	values["budget_id"] = b.Budget.ID
	now := date.Now(ctx)
	values["created_at"], values["updated_at"] = now, now
	id, err := db.Table("cards").InsertGetID(ctx, values)
	if err != nil {
		return models.Card{}, err
	}

	return model.Find[models.Card](ctx, id)
}

func UpdateCard(ctx context.Context, user *models.User, c models.Card, d CardDetails) (models.Card, error) {
	if err := d.Check(); err != nil {
		return c, err
	}
	if err := checkBankAccount(ctx, user, d.BankAccountID, c.BankAccountID); err != nil {
		return c, err
	}

	values := d.values()
	values["updated_at"] = date.Now(ctx)
	if _, err := db.Table("cards").WhereEq("id", c.ID).Update(ctx, values); err != nil {
		return c, err
	}

	return model.Find[models.Card](ctx, c.ID)
}

// ArchiveCard stops using a card. What was charged to it is paid from the account directly.
func ArchiveCard(ctx context.Context, c models.Card) error {
	now := date.Now(ctx)
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Table("set_asides").WhereEq("card_id", c.ID).Update(ctx, db.Values{"card_id": nil, "updated_at": now}); err != nil {
			return err
		}
		_, err := db.Table("cards").WhereEq("id", c.ID).Update(ctx, db.Values{"archived_at": now, "updated_at": now})

		return err
	})
}

// FindCard finds an active card in a budget this person can see, with that budget.
func FindCard(ctx context.Context, user *models.User, id int64) (models.Card, Budget, error) {
	card, err := model.Query[models.Card]().WhereEq("id", id).WhereNull("archived_at").First(ctx)
	if db.IsNotFound(err) {
		return card, Budget{}, ErrNotFound
	}
	if err != nil {
		return card, Budget{}, err
	}

	account, err := FindBudget(ctx, user, card.BudgetID)
	if err != nil {
		return card, Budget{}, err
	}
	b, err := LoadBudget(ctx, account)

	return card, b, err
}
