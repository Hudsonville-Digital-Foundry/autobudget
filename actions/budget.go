// Package actions holds what people do in Autobudget, shared by the pages and the AI tools so both
// do exactly the same thing.
package actions

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"autobudget/budget"
	"autobudget/models"
)

// Budget is one of a household's budgets with everything its plan needs.
type Budget struct {
	Household models.Household
	Budget    models.Budget
	// Members are the paychecks that fund this budget.
	Members []models.Member
	// Deposits are the members' fixed direct-deposit splits into this budget, in cents, by member
	// ID. A member without one transfers money by hand.
	Deposits map[int64]int64
	// Fixed are the members' set amounts toward the shared set-asides, in cents, by member ID.
	Fixed     map[int64]int64
	SetAsides []models.SetAside
	// Cards are the credit cards the budget's bills can go on: the ones its account pays off, and
	// ones another budget pays that it shares.
	Cards []models.Card
	// LastCheckIn is nil until someone records a balance.
	LastCheckIn *models.CheckIn
	// Paid is what already left the budget's own bank accounts toward its set-asides' due dates,
	// by set-aside and due date, from matched transactions.
	Paid map[int64]map[date.Date]int64
	// CardBalances are the synced balances of the cards this budget pays in full, by card ID.
	CardBalances map[int64]*budget.CardBalance
}

// VisibleBudgets are the household's budgets this person can see: every shared one, and their own
// private ones, oldest first.
func VisibleBudgets(ctx context.Context, user *models.User) ([]models.Budget, error) {
	return model.Query[models.Budget]().WhereEq("household_id", user.HouseholdID).WhereNull("archived_at").
		WhereGroup(func(q *model.Builder[models.Budget]) *model.Builder[models.Budget] {
			return q.WhereNull("owner_user_id").OrWhereEq("owner_user_id", user.ID)
		}).
		OrderBy("id").Get(ctx)
}

// FindBudget finds a budget this person can see.
func FindBudget(ctx context.Context, user *models.User, id int64) (models.Budget, error) {
	budgets, err := VisibleBudgets(ctx, user)
	if err != nil {
		return models.Budget{}, err
	}
	for _, b := range budgets {
		if b.ID == id {
			return b, nil
		}
	}

	return models.Budget{}, ErrNotFound
}

// FindBudgetNamed finds a budget this person can see by its name, ignoring case.
func FindBudgetNamed(ctx context.Context, user *models.User, name string) (models.Budget, error) {
	budgets, err := VisibleBudgets(ctx, user)
	if err != nil {
		return models.Budget{}, err
	}
	for _, b := range budgets {
		if strings.EqualFold(strings.TrimSpace(name), b.Name) {
			return b, nil
		}
	}

	return models.Budget{}, ErrNotFound
}

// CurrentBudget is the budget with this ID when the person can see it, and otherwise their first.
func CurrentBudget(ctx context.Context, user *models.User, id int64) (models.Budget, error) {
	budgets, err := VisibleBudgets(ctx, user)
	if err != nil {
		return models.Budget{}, err
	}
	if len(budgets) == 0 {
		return models.Budget{}, ErrNotFound
	}
	for _, b := range budgets {
		if b.ID == id {
			return b, nil
		}
	}

	return budgets[0], nil
}

// LoadBudget reads a budget's household, the active members who fund it, its active set-asides,
// and its latest check-in.
func LoadBudget(ctx context.Context, account models.Budget) (Budget, error) {
	household, err := model.Find[models.Household](ctx, account.HouseholdID)
	if err != nil {
		return Budget{}, err
	}

	deposits, err := model.Query[models.Deposit]().WhereEq("budget_id", account.ID).Get(ctx)
	if err != nil {
		return Budget{}, err
	}
	b := Budget{Household: household, Budget: account, Deposits: map[int64]int64{}, Fixed: map[int64]int64{}, Members: []models.Member{}}
	ids := []int64{}
	for _, deposit := range deposits {
		ids = append(ids, deposit.MemberID)
		if deposit.Amount != nil {
			b.Deposits[deposit.MemberID] = *deposit.Amount
		}
		if deposit.Fixed != nil {
			b.Fixed[deposit.MemberID] = *deposit.Fixed
		}
	}
	if len(ids) > 0 {
		b.Members, err = model.Query[models.Member]().WhereIn("id", ids).WhereNull("archived_at").OrderBy("id").Get(ctx)
		if err != nil {
			return Budget{}, err
		}
	}

	b.SetAsides, err = model.Query[models.SetAside]().WhereEq("budget_id", account.ID).WhereNull("archived_at").OrderBy("next_due").OrderBy("id").Get(ctx)
	if err != nil {
		return Budget{}, err
	}

	b.Cards, err = model.Query[models.Card]().WhereNull("archived_at").
		WhereGroup(func(q *model.Builder[models.Card]) *model.Builder[models.Card] {
			return q.WhereEq("budget_id", account.ID).OrWhereGroup(func(q *model.Builder[models.Card]) *model.Builder[models.Card] {
				return q.WhereIn("id", db.Table("budget_cards").WhereEq("budget_id", account.ID).Select("card_id"))
			})
		}).
		OrderBy("id").Get(ctx)
	if err != nil {
		return Budget{}, err
	}
	if err := withSharedWith(ctx, b.Cards); err != nil {
		return Budget{}, err
	}

	checkIn, err := model.Query[models.CheckIn]().WhereEq("budget_id", account.ID).OrderByDesc("on_date").OrderByDesc("id").First(ctx)
	if err == nil {
		b.LastCheckIn = &checkIn
	} else if !db.IsNotFound(err) {
		return Budget{}, err
	}

	b.Paid, err = loadPaid(ctx, b)
	if err != nil {
		return Budget{}, err
	}

	b.CardBalances, err = loadCardBalances(ctx, b)
	if err != nil {
		return Budget{}, err
	}

	return b, nil
}

// Today is the household's date now, in its time zone.
func (b Budget) Today(ctx context.Context) date.Date {
	return date.TodayIn(ctx, b.Location())
}

func (b Budget) Location() *time.Location {
	if loc, err := time.LoadLocation(b.Household.Timezone); err == nil {
		return loc
	}

	return time.UTC
}

// Input turns the budget into the math's input. With no check-in yet, the account was empty at
// the end of yesterday, so a paycheck that lands today still counts as one to transfer.
func (b Budget) Input(today date.Date) budget.Input {
	in := budget.Input{Today: today, Cushion: b.Budget.Cushion, BalanceOn: today.AddDays(-1)}
	if b.LastCheckIn != nil {
		in.Balance, in.BalanceOn = b.LastCheckIn.Balance, b.LastCheckIn.On
	}

	for _, member := range b.Members {
		input := MemberInput(member)
		input.Deposit, input.Fixed = b.Deposits[member.ID], b.Fixed[member.ID]
		in.Members = append(in.Members, input)
	}
	for _, setAside := range b.SetAsides {
		input := SetAsideInput(setAside)
		input.Paid = b.Paid[setAside.ID]
		in.SetAsides = append(in.SetAsides, input)
	}
	for _, card := range b.Cards {
		in.Cards = append(in.Cards, budget.Card{ID: card.ID, Name: card.Name, CloseDay: card.CloseDay, DueDay: card.DueDay, Synced: b.CardBalances[card.ID]})
	}

	return in
}

// Plan works out the budget's plan for today.
func (b Budget) Plan(ctx context.Context) budget.Plan {
	return budget.Calculate(b.Input(b.Today(ctx)))
}

// PlanFor loads a budget and works out its plan.
func PlanFor(ctx context.Context, account models.Budget) (Budget, budget.Plan, error) {
	b, err := LoadBudget(ctx, account)
	if err != nil {
		return b, budget.Plan{}, err
	}

	return b, b.Plan(ctx), nil
}

func MemberInput(m models.Member) budget.Member {
	member := budget.Member{
		ID:       m.ID,
		Name:     m.Name,
		Pay:      budget.PaySchedule{Frequency: budget.PayFrequency(m.Frequency), Anchor: m.NextPayday},
		Variable: m.VariablePay,
	}
	if m.FirstDay != nil {
		member.Pay.Days[0] = *m.FirstDay
	}
	if m.SecondDay != nil {
		member.Pay.Days[1] = *m.SecondDay
	}
	if m.TakeHome != nil {
		member.TakeHome = *m.TakeHome
	}

	return member
}

func SetAsideInput(s models.SetAside) budget.SetAside {
	setAside := budget.SetAside{
		ID:       s.ID,
		Name:     s.Name,
		Amount:   s.Amount,
		Repeat:   budget.Repeat{Every: s.Every, Unit: budget.Unit(s.Unit), Anchor: s.NextDue},
		Since:    date.Of(s.CreatedAt),
		Variable: s.Variable,
	}
	if s.MemberID != nil {
		setAside.MemberID = *s.MemberID
	}
	if s.CardID != nil {
		setAside.CardID = *s.CardID
	}
	if s.EndsOn != nil {
		setAside.Repeat.Until = *s.EndsOn
	}
	if s.FinalAmount != nil {
		setAside.FinalAmount = *s.FinalAmount
	}

	return setAside
}
