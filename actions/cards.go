package actions

import (
	"context"
	"slices"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"autobudget/budget"
	"autobudget/live"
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
	// DebtPlanID is the debt management plan (a debt_plan loan) the card is enrolled in.
	DebtPlanID *int64
	// SharedWith are other budgets whose bills can go on it. Nil leaves them as they are.
	SharedWith []int64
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
		"debt_plan_id": zeroNil(d.DebtPlanID),
	}
}

func CardDetailsOf(c models.Card) CardDetails {
	return CardDetails{
		Name: c.Name, CloseDay: c.CloseDay, DueDay: c.DueDay, Rewards: c.Rewards, AnnualFee: c.AnnualFee, CreditLimit: c.CreditLimit,
		Rate: c.Rate, PromoRate: c.PromoRate, PromoEndsOn: c.PromoEndsOn, CarriesBalance: c.CarriesBalance, Balance: c.Balance,
		Payment: c.Payment, BankAccountID: c.BankAccountID, DebtPlanID: c.DebtPlanID, SharedWith: c.SharedWith,
	}
}

// checkBankAccount makes sure a newly linked bank account is one the person can see: their own or
// one shared with the household. One someone else linked before stays as it is.
func checkBankAccount(ctx context.Context, user *models.User, id, current *int64) error {
	id = zeroNil(id)
	if id == nil || (current != nil && *current == *id) {
		return nil
	}
	if user == nil {
		return &Problem{"bank_account_id", "Pick one of your bank accounts or one shared with you."}
	}
	if _, err := FindBankAccount(ctx, user, *id); err != nil {
		return &Problem{"bank_account_id", "Pick one of your bank accounts or one shared with you."}
	}

	return nil
}

// CreateCard adds a credit card the budget's account pays off. The person adding it can link one
// of the bank accounts they can see.
func CreateCard(ctx context.Context, user *models.User, b Budget, d CardDetails) (models.Card, error) {
	if err := d.Check(); err != nil {
		return models.Card{}, err
	}
	if err := checkBankAccount(ctx, user, d.BankAccountID, nil); err != nil {
		return models.Card{}, err
	}
	if err := checkDebtPlan(ctx, b.Budget.ID, 0, d.DebtPlanID); err != nil {
		return models.Card{}, err
	}

	shared, err := sharedBudgets(ctx, user, b.Budget.ID, d.SharedWith)
	if err != nil {
		return models.Card{}, err
	}

	values := d.values()
	values["budget_id"] = b.Budget.ID
	now := date.Now(ctx)
	values["created_at"], values["updated_at"] = now, now
	var id int64
	err = db.Transaction(ctx, func(ctx context.Context) error {
		id, err = db.Table("cards").InsertGetID(ctx, values)
		if err != nil {
			return err
		}

		return shareCard(ctx, user, id, shared)
	})
	if err != nil {
		return models.Card{}, err
	}
	live.Changed(ctx, b.Budget, "added a card")

	return FindCardByID(ctx, id)
}

func UpdateCard(ctx context.Context, user *models.User, c models.Card, d CardDetails) (models.Card, error) {
	if err := d.Check(); err != nil {
		return c, err
	}
	if err := checkBankAccount(ctx, user, d.BankAccountID, c.BankAccountID); err != nil {
		return c, err
	}
	if err := checkDebtPlan(ctx, c.BudgetID, c.ID, d.DebtPlanID); err != nil {
		return c, err
	}

	var shared []int64
	if d.SharedWith != nil {
		var err error
		if shared, err = sharedBudgets(ctx, user, c.BudgetID, d.SharedWith); err != nil {
			return c, err
		}
	}

	values := d.values()
	values["updated_at"] = date.Now(ctx)
	err := db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Table("cards").WhereEq("id", c.ID).Update(ctx, values); err != nil {
			return err
		}
		if d.SharedWith == nil {
			return nil
		}

		return shareCard(ctx, user, c.ID, shared)
	})
	if err != nil {
		return c, err
	}
	// Sharing changes other budgets too, so every page hears of it.
	if home, err := model.Find[models.Budget](ctx, c.BudgetID); err == nil && home.OwnerUserID == nil {
		live.HouseholdWide(ctx, home.HouseholdID, "updated a card")
	} else {
		changedBudget(ctx, c.BudgetID, "updated a card")
	}

	return FindCardByID(ctx, c.ID)
}

// sharedBudgets checks the other budgets a card is shared with: ones this person can see, apart
// from the budget that pays it.
func sharedBudgets(ctx context.Context, user *models.User, home int64, ids []int64) ([]int64, error) {
	visible := []int64{}
	if user != nil {
		var err error
		if visible, err = visibleBudgetIDs(ctx, user); err != nil {
			return nil, err
		}
	}
	shared := []int64{}
	for _, id := range ids {
		if id == home || slices.Contains(shared, id) {
			continue
		}
		if !slices.Contains(visible, id) {
			return nil, &Problem{"shared_with", "Pick budgets you can see."}
		}
		shared = append(shared, id)
	}

	return shared, nil
}

// shareCard sets the other budgets whose bills can go on a card, among the ones this person can
// see; sharing with someone's private budget stays as it is. Bills in a budget it's no longer
// shared with are paid from that budget's account directly.
func shareCard(ctx context.Context, user *models.User, cardID int64, budgetIDs []int64) error {
	visible := []int64{}
	if user != nil {
		var err error
		if visible, err = visibleBudgetIDs(ctx, user); err != nil {
			return err
		}
	}
	card, err := model.Find[models.Card](ctx, cardID)
	if err != nil {
		return err
	}
	now := date.Now(ctx)
	leaving := []int64{}
	for _, id := range visible {
		if id != card.BudgetID && !slices.Contains(budgetIDs, id) {
			leaving = append(leaving, id)
		}
	}
	if len(leaving) > 0 {
		_, err := db.Table("set_asides").WhereEq("card_id", cardID).WhereIn("budget_id", leaving).Update(ctx, db.Values{"card_id": nil, "updated_at": now})
		if err != nil {
			return err
		}
	}
	if _, err := db.Table("budget_cards").WhereEq("card_id", cardID).WhereIn("budget_id", visible).Delete(ctx); err != nil {
		return err
	}
	for _, id := range budgetIDs {
		row := db.Values{"budget_id": id, "card_id": cardID, "created_at": now, "updated_at": now}
		if err := db.Table("budget_cards").Insert(ctx, row); err != nil {
			return err
		}
	}

	return nil
}

// withSharedWith fills in the other budgets each card is shared with.
func withSharedWith(ctx context.Context, cards []models.Card) error {
	type link struct {
		BudgetID int64 `db:"budget_id"`
		CardID   int64 `db:"card_id"`
	}
	ids := []int64{}
	for _, c := range cards {
		ids = append(ids, c.ID)
	}
	byCard := map[int64][]int64{}
	if len(ids) > 0 {
		rows, err := db.Table("budget_cards").Select("budget_id", "card_id").WhereIn("card_id", ids).
			WhereIn("budget_id", db.Table("budgets").WhereNull("archived_at").Select("id")).OrderBy("budget_id").Get[link](ctx)
		if err != nil {
			return err
		}
		for _, row := range rows {
			byCard[row.CardID] = append(byCard[row.CardID], row.BudgetID)
		}
	}
	for i := range cards {
		cards[i].SharedWith = byCard[cards[i].ID]
		if cards[i].SharedWith == nil {
			cards[i].SharedWith = []int64{}
		}
	}

	return nil
}

// FindCardByID reads a card with the budgets it's shared with.
func FindCardByID(ctx context.Context, id int64) (models.Card, error) {
	card, err := model.Find[models.Card](ctx, id)
	if err != nil {
		return card, err
	}
	cards := []models.Card{card}
	err = withSharedWith(ctx, cards)

	return cards[0], err
}

// checkDebtPlan makes sure a card goes into a debt management plan of its own budget, and that no
// bill is still charged to it, since a card in a plan is closed.
func checkDebtPlan(ctx context.Context, budgetID, cardID int64, planID *int64) error {
	planID = zeroNil(planID)
	if planID == nil {
		return nil
	}
	plans, err := db.Table("loans").WhereEq("id", *planID).WhereEq("budget_id", budgetID).WhereEq("kind", budget.DebtPlan).
		WhereNull("archived_at").Count(ctx)
	if err != nil {
		return err
	}
	if plans == 0 {
		return &Problem{"debt_plan_id", "Pick a debt management plan this budget pays."}
	}
	if cardID == 0 {
		return nil
	}
	charged, err := db.Table("set_asides").WhereEq("card_id", cardID).WhereNull("archived_at").Count(ctx)
	if err != nil {
		return err
	}
	if charged > 0 {
		return &Problem{"debt_plan_id", "Cards in a plan are closed, so move the bills charged to this card to another card or the account first."}
	}

	return nil
}

// ArchiveCard stops using a card. What was charged to it is paid from the account directly.
func ArchiveCard(ctx context.Context, c models.Card) error {
	now := date.Now(ctx)
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Table("set_asides").WhereEq("card_id", c.ID).Update(ctx, db.Values{"card_id": nil, "updated_at": now}); err != nil {
			return err
		}
		if _, err := db.Table("cards").WhereEq("id", c.ID).Update(ctx, db.Values{"archived_at": now, "updated_at": now}); err != nil {
			return err
		}
		changedBudget(ctx, c.BudgetID, "removed a card")

		return nil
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
	cards := []models.Card{card}
	if err := withSharedWith(ctx, cards); err != nil {
		return card, Budget{}, err
	}
	b, err := LoadBudget(ctx, account)

	return cards[0], b, err
}

// loadCardBalances reads the synced balance of each card the budget pays in full by itself, with
// the purchases posted since its last statement closed and the bill charges already matched to
// its transactions. A card that carries a balance is paid down by the debts plan instead, and a
// card shared with other budgets holds their bills too, so neither is planned from its balance.
func loadCardBalances(ctx context.Context, b Budget) (map[int64]*budget.CardBalance, error) {
	balances := map[int64]*budget.CardBalance{}
	for _, card := range b.Cards {
		if card.BankAccountID == nil || card.CarriesBalance || card.DebtPlanID != nil ||
			card.BudgetID != b.Budget.ID || len(card.SharedWith) > 0 {
			continue
		}
		account, err := model.Find[models.BankAccount](ctx, *card.BankAccountID)
		if db.IsNotFound(err) || (err == nil && account.BalanceAt.IsZero()) {
			continue
		}
		if err != nil {
			return nil, err
		}

		on := date.Of(account.BalanceAt.In(b.Location()))
		synced := &budget.CardBalance{Owed: budget.Cents(-account.Balance), On: on}
		closed := budget.Card{CloseDay: card.CloseDay, DueDay: card.DueDay}.ClosingOnOrBefore(on)
		transactions, err := model.Query[models.BankTransaction]().WhereEq("bank_account_id", account.ID).
			WhereEq("pending", false).Where("posted_on", ">", closed).Where("posted_on", "<=", on).Get(ctx)
		if err != nil {
			return nil, err
		}
		for _, t := range transactions {
			synced.Purchases = append(synced.Purchases, budget.Purchase{On: *t.PostedOn, Amount: budget.Cents(-t.Amount)})
		}

		matches, err := model.Query[models.Match]().Where("due_on", ">", on.AddDays(-statementDays)).
			WhereIn("bank_transaction_id", db.Table("bank_transactions").WhereEq("bank_account_id", account.ID).Select("id")).Get(ctx)
		if err != nil {
			return nil, err
		}
		for _, m := range matches {
			synced.Matched = append(synced.Matched, budget.Charge{SetAsideID: m.SetAsideID, On: m.DueOn})
		}
		balances[card.ID] = synced
	}

	return balances, nil
}

// statementDays reaches back past a statement's open charges.
const statementDays = 70
