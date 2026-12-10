package actions

import (
	"context"
	"errors"
	"slices"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"autobudget/budget"
	"autobudget/models"
)

var (
	Kinds = []string{models.Bill, models.Goal}
	Units = []string{string(budget.Week), string(budget.Month), string(budget.Year), string(budget.Once)}
)

// SetAsideDetails are what someone enters about a bill or goal.
type SetAsideDetails struct {
	Name     string
	Kind     string
	Amount   int64
	Every    int
	Unit     string
	NextDue  date.Date
	Variable bool
	MemberID *int64
	// CardID is the card it's charged to; nil or 0 when the account pays it directly.
	CardID *int64
	Notes  *string
}

// Problem is a mistake in what someone entered, worded for them, on the field it concerns.
type Problem struct {
	Field   string
	Message string
}

func (p *Problem) Error() string { return p.Message }

// Check finds a problem the form rules can't: a repeat the math can't use, or a paycheck that
// doesn't pay into the budget.
func (d SetAsideDetails) Check(b Budget) error {
	if strings.TrimSpace(d.Name) == "" {
		return &Problem{"name", "Give it a name."}
	}
	if d.Amount <= 0 {
		return &Problem{"amount", "Enter an amount above zero."}
	}
	if !slices.Contains(Kinds, d.Kind) {
		return &Problem{"kind", "Choose bill or goal."}
	}
	if err := d.repeat().Validate(); err != nil {
		return &Problem{"unit", "Choose how often it's due."}
	}
	if d.MemberID != nil && *d.MemberID != 0 && !slices.ContainsFunc(b.Members, func(m models.Member) bool { return m.ID == *d.MemberID }) {
		return &Problem{"member_id", "Choose a paycheck that pays into this budget, or share it."}
	}
	if d.CardID != nil && *d.CardID != 0 && !slices.ContainsFunc(b.Cards, func(c models.Card) bool { return c.ID == *d.CardID }) {
		return &Problem{"card_id", "Choose a card this budget pays, or pay it from the account."}
	}

	return nil
}

func (d SetAsideDetails) repeat() budget.Repeat {
	return budget.Repeat{Every: max(d.Every, 1), Unit: budget.Unit(d.Unit), Anchor: d.NextDue}
}

func (d SetAsideDetails) values() db.Values {
	memberID, cardID := zeroNil(d.MemberID), zeroNil(d.CardID)

	return db.Values{
		"name": strings.TrimSpace(d.Name), "kind": d.Kind, "amount": d.Amount, "every": max(d.Every, 1), "unit": d.Unit,
		"next_due": d.NextDue, "variable": d.Variable, "member_id": memberID, "card_id": cardID, "notes": blankNil(d.Notes),
	}
}

// DetailsOf is a set-aside's details as they stand, for changing a few of them.
func DetailsOf(s models.SetAside) SetAsideDetails {
	return SetAsideDetails{
		Name: s.Name, Kind: s.Kind, Amount: s.Amount, Every: s.Every, Unit: s.Unit, NextDue: s.NextDue,
		Variable: s.Variable, MemberID: s.MemberID, CardID: s.CardID, Notes: s.Notes,
	}
}

func CreateSetAside(ctx context.Context, b Budget, d SetAsideDetails) (models.SetAside, error) {
	if err := d.Check(b); err != nil {
		return models.SetAside{}, err
	}

	values := d.values()
	values["household_id"], values["budget_id"] = b.Household.ID, b.Budget.ID
	now := date.Now(ctx)
	values["created_at"], values["updated_at"] = now, now
	id, err := db.Table("set_asides").InsertGetID(ctx, values)
	if err != nil {
		return models.SetAside{}, err
	}

	return model.Find[models.SetAside](ctx, id)
}

func UpdateSetAside(ctx context.Context, b Budget, s models.SetAside, d SetAsideDetails) (models.SetAside, error) {
	if err := d.Check(b); err != nil {
		return s, err
	}

	values := d.values()
	values["updated_at"] = date.Now(ctx)
	if _, err := db.Table("set_asides").WhereEq("id", s.ID).Update(ctx, values); err != nil {
		return s, err
	}

	return model.Find[models.SetAside](ctx, s.ID)
}

// ArchiveSetAside takes a set-aside out of the plan and keeps it on record.
func ArchiveSetAside(ctx context.Context, s models.SetAside) error {
	_, err := db.Table("set_asides").WhereEq("id", s.ID).Update(ctx, db.Values{"archived_at": date.Now(ctx), "updated_at": date.Now(ctx)})

	return err
}

// FindSetAside finds a set-aside, archived or not, in a budget this person can see, and returns
// that budget with it.
func FindSetAside(ctx context.Context, user *models.User, id int64) (models.SetAside, Budget, error) {
	setAside, err := model.Query[models.SetAside]().WhereEq("household_id", user.HouseholdID).WhereEq("id", id).First(ctx)
	if db.IsNotFound(err) {
		return setAside, Budget{}, ErrNotFound
	}
	if err != nil {
		return setAside, Budget{}, err
	}

	account, err := FindBudget(ctx, user, setAside.BudgetID)
	if err != nil {
		return setAside, Budget{}, err
	}
	b, err := LoadBudget(ctx, account)

	return setAside, b, err
}

// Comparison is what a change to the set-asides does to each paycheck's transfer.
type Comparison struct {
	Before Totals `json:"before"`
	After  Totals `json:"after"`
}

// Totals are the steady transfers per member and the next transfer of each.
type Totals struct {
	Steady     int64             `json:"steady"`
	SteadyByID map[int64]int64   `json:"steady_by_member"`
	Transfers  []budget.Transfer `json:"transfers"`
	Status     budget.Status     `json:"status"`
}

// TryChange works out the plan with a set-aside added or changed (details, and the ID it replaces
// or 0), or removed (remove), without saving anything.
func TryChange(ctx context.Context, b Budget, replaces int64, details *SetAsideDetails, remove int64) (Comparison, error) {
	if details != nil {
		if err := details.Check(b); err != nil {
			return Comparison{}, err
		}
	}

	today := b.Today(ctx)
	before := totals(budget.Calculate(b.Input(today)))

	changed := b
	changed.SetAsides = []models.SetAside{}
	found := replaces == 0 && remove == 0
	for _, s := range b.SetAsides {
		if s.ID == remove || s.ID == replaces {
			found = true
			continue
		}
		changed.SetAsides = append(changed.SetAsides, s)
	}
	if !found {
		return Comparison{}, ErrNotFound
	}
	if details != nil {
		trial := models.SetAside{ID: -1, CreatedAt: date.Now(ctx)}
		if replaces != 0 {
			trial.ID = replaces
		}
		applyDetails(&trial, *details)
		changed.SetAsides = append(changed.SetAsides, trial)
	}

	return Comparison{Before: before, After: totals(budget.Calculate(changed.Input(today)))}, nil
}

// ErrNotFound is a record that isn't the household's.
var ErrNotFound = errors.New("not found")

// Model is the set-aside these details describe, unsaved.
func (d SetAsideDetails) Model() models.SetAside {
	var s models.SetAside
	applyDetails(&s, d)

	return s
}

func applyDetails(s *models.SetAside, d SetAsideDetails) {
	s.Name, s.Kind, s.Amount, s.Every, s.Unit, s.NextDue = d.Name, d.Kind, d.Amount, max(d.Every, 1), d.Unit, d.NextDue
	s.Variable, s.Notes = d.Variable, d.Notes
	s.MemberID, s.CardID = zeroNil(d.MemberID), zeroNil(d.CardID)
}

func totals(plan budget.Plan) Totals {
	t := Totals{Steady: plan.SteadyTotal, SteadyByID: map[int64]int64{}, Transfers: plan.Transfers, Status: plan.Status}
	for _, transfer := range plan.Transfers {
		t.SteadyByID[transfer.MemberID] = transfer.Steady
	}

	return t
}

func zeroNil(id *int64) *int64 {
	if id == nil || *id == 0 {
		return nil
	}

	return id
}

func blankNil(s *string) *string {
	if s == nil || strings.TrimSpace(*s) == "" {
		return nil
	}
	trimmed := strings.TrimSpace(*s)

	return &trimmed
}
