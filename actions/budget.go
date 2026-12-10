// Package actions holds what people do in Autobudget, shared by the pages and the AI tools so both
// do exactly the same thing.
package actions

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"autobudget/budget"
	"autobudget/models"
)

// Budget is a household with everything its plan needs.
type Budget struct {
	Household models.Household
	Members   []models.Member
	SetAsides []models.SetAside
	// LastCheckIn is nil until someone records a balance.
	LastCheckIn *models.CheckIn
}

// LoadBudget reads a household's active members and set-asides and its latest check-in.
func LoadBudget(ctx context.Context, householdID int64) (Budget, error) {
	household, err := model.Find[models.Household](ctx, householdID)
	if err != nil {
		return Budget{}, err
	}

	members, err := model.Query[models.Member]().WhereEq("household_id", householdID).WhereNull("archived_at").OrderBy("id").Get(ctx)
	if err != nil {
		return Budget{}, err
	}

	setAsides, err := model.Query[models.SetAside]().WhereEq("household_id", householdID).WhereNull("archived_at").OrderBy("next_due").OrderBy("id").Get(ctx)
	if err != nil {
		return Budget{}, err
	}

	b := Budget{Household: household, Members: members, SetAsides: setAsides}
	checkIn, err := model.Query[models.CheckIn]().WhereEq("household_id", householdID).OrderByDesc("on_date").OrderByDesc("id").First(ctx)
	if err == nil {
		b.LastCheckIn = &checkIn
	} else if !db.IsNotFound(err) {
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

// Input turns the budget into the math's input. With no check-in yet, the account starts empty
// today.
func (b Budget) Input(today date.Date) budget.Input {
	in := budget.Input{Today: today, Cushion: b.Household.Cushion, BalanceOn: today}
	if b.LastCheckIn != nil {
		in.Balance, in.BalanceOn = b.LastCheckIn.Balance, b.LastCheckIn.On
	}

	for _, member := range b.Members {
		in.Members = append(in.Members, MemberInput(member))
	}
	for _, setAside := range b.SetAsides {
		in.SetAsides = append(in.SetAsides, SetAsideInput(setAside))
	}

	return in
}

// Plan works out the household's plan for today.
func (b Budget) Plan(ctx context.Context) budget.Plan {
	return budget.Calculate(b.Input(b.Today(ctx)))
}

// PlanFor loads a household and works out its plan.
func PlanFor(ctx context.Context, householdID int64) (Budget, budget.Plan, error) {
	b, err := LoadBudget(ctx, householdID)
	if err != nil {
		return b, budget.Plan{}, err
	}

	return b, b.Plan(ctx), nil
}

func MemberInput(m models.Member) budget.Member {
	member := budget.Member{
		ID:   m.ID,
		Name: m.Name,
		Pay:  budget.PaySchedule{Frequency: budget.PayFrequency(m.Frequency), Anchor: m.NextPayday},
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
		ID:     s.ID,
		Name:   s.Name,
		Amount: s.Amount,
		Repeat: budget.Repeat{Every: s.Every, Unit: budget.Unit(s.Unit), Anchor: s.NextDue},
		Since:  date.Of(s.CreatedAt),
	}
	if s.MemberID != nil {
		setAside.MemberID = *s.MemberID
	}

	return setAside
}
