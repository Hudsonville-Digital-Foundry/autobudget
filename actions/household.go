package actions

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"autobudget/budget"
	"autobudget/live"
	"autobudget/models"
)

var Frequencies = []string{string(budget.Weekly), string(budget.Biweekly), string(budget.Semimonthly), string(budget.Monthly)}

// MemberDetails are a household member's name and pay schedule.
type MemberDetails struct {
	Name       string
	Frequency  string
	NextPayday date.Date
	FirstDay   *int
	SecondDay  *int
	TakeHome   *int64
	// VariablePay marks pay that changes from check to check.
	VariablePay bool
	// PayMatch is text in the bank description of this paycheck's deposits, looked for in
	// MatchedBy's bank transactions. Blank stops matching.
	PayMatch  *string
	MatchedBy *int64
}

func (d MemberDetails) Check() error {
	if strings.TrimSpace(d.Name) == "" {
		return &Problem{"name", "Give them a name."}
	}
	if !slices.Contains(Frequencies, d.Frequency) {
		return &Problem{"frequency", "Choose how often they're paid."}
	}
	if d.NextPayday.IsZero() {
		return &Problem{"next_payday", "Choose their next payday."}
	}
	for _, day := range []*int{d.FirstDay, d.SecondDay} {
		if day != nil && (*day < 1 || *day > budget.LastDay) {
			return &Problem{"first_day", "Pick days between 1 and 31."}
		}
	}
	if d.TakeHome != nil && *d.TakeHome < 0 {
		return &Problem{"take_home", "Take-home pay can't be negative."}
	}

	member := MemberInput(d.Model())
	if err := member.Pay.Validate(); err != nil {
		return &Problem{"second_day", "Twice-a-month pay needs two different days."}
	}

	return nil
}

// Model is the member these details describe, unsaved.
func (d MemberDetails) Model() models.Member {
	m := models.Member{Name: strings.TrimSpace(d.Name), Frequency: d.Frequency, NextPayday: d.NextPayday, TakeHome: d.TakeHome}
	if d.Frequency == string(budget.Semimonthly) {
		m.FirstDay, m.SecondDay = d.FirstDay, d.SecondDay
		if m.FirstDay == nil {
			day := d.NextPayday.Day
			m.FirstDay = &day
		}
	}
	if d.TakeHome != nil && *d.TakeHome == 0 {
		m.TakeHome = nil
	}
	m.VariablePay = d.VariablePay
	if m.PayMatch = blankMatch(d.PayMatch); m.PayMatch != nil {
		m.PayMatchUserID = d.MatchedBy
	}

	return m
}

func (d MemberDetails) values() db.Values {
	m := d.Model()

	return db.Values{
		"name": m.Name, "frequency": m.Frequency, "next_payday": m.NextPayday, "first_day": m.FirstDay,
		"second_day": m.SecondDay, "take_home": m.TakeHome, "variable_pay": m.VariablePay, "pay_match": m.PayMatch,
		"pay_match_user_id": m.PayMatchUserID,
	}
}

func MemberDetailsOf(m models.Member) MemberDetails {
	return MemberDetails{
		Name: m.Name, Frequency: m.Frequency, NextPayday: m.NextPayday, FirstDay: m.FirstDay, SecondDay: m.SecondDay, TakeHome: m.TakeHome,
		VariablePay: m.VariablePay, PayMatch: m.PayMatch, MatchedBy: m.PayMatchUserID,
	}
}

// CreateMember adds a paycheck to the household that pays into this budget.
func CreateMember(ctx context.Context, b Budget, d MemberDetails) (models.Member, error) {
	if err := d.Check(); err != nil {
		return models.Member{}, err
	}

	values := d.values()
	values["household_id"] = b.Budget.HouseholdID
	now := date.Now(ctx)
	values["created_at"], values["updated_at"] = now, now
	var id int64
	err := db.Transaction(ctx, func(ctx context.Context) error {
		var err error
		if id, err = db.Table("members").InsertGetID(ctx, values); err != nil {
			return err
		}

		return saveDeposits(ctx, b.Budget.ID, []DepositDetails{{MemberID: id}})
	})
	if err != nil {
		return models.Member{}, err
	}

	member, err := model.Find[models.Member](ctx, id)
	if err != nil {
		return member, err
	}
	live.HouseholdWide(ctx, member.HouseholdID, "added "+member.Name+"'s paycheck")

	return member, LearnPay(ctx, member)
}

func UpdateMember(ctx context.Context, m models.Member, d MemberDetails) (models.Member, error) {
	if err := d.Check(); err != nil {
		return m, err
	}

	// Changing anything else keeps the deposits matched for whoever matched them.
	match := blankMatch(d.PayMatch)
	sameMatch := (match == nil && m.PayMatch == nil) || (match != nil && m.PayMatch != nil && strings.EqualFold(*match, *m.PayMatch))
	if sameMatch {
		d.MatchedBy = m.PayMatchUserID
	}

	values := d.values()
	values["updated_at"] = date.Now(ctx)
	err := db.Transaction(ctx, func(ctx context.Context) error {
		if !sameMatch {
			if err := forgetBankPay(ctx, m.ID); err != nil {
				return err
			}
		}
		_, err := db.Table("members").WhereEq("id", m.ID).Update(ctx, values)

		return err
	})
	if err != nil {
		return m, err
	}

	member, err := model.Find[models.Member](ctx, m.ID)
	if err == nil {
		live.HouseholdWide(ctx, member.HouseholdID, "updated "+member.Name+"'s paycheck")
	}
	if err != nil || sameMatch {
		return member, err
	}

	return member, LearnPay(ctx, member)
}

// ArchiveMember takes someone's paychecks out of every budget. What they paid alone becomes shared.
// A household keeps at least one paycheck, and every budget keeps one paying into it.
func ArchiveMember(ctx context.Context, m models.Member) error {
	members, err := HouseholdMembers(ctx, m.HouseholdID)
	if err != nil {
		return err
	}
	if len(members) <= 1 {
		return &Problem{"member", "A household needs at least one paycheck."}
	}

	budgets, err := model.Query[models.Budget]().WhereEq("household_id", m.HouseholdID).WhereNull("archived_at").Get(ctx)
	if err != nil {
		return err
	}
	for _, account := range budgets {
		b, err := LoadBudget(ctx, account)
		if err != nil {
			return err
		}
		if len(b.Members) == 1 && b.Members[0].ID == m.ID {
			return &Problem{"member", m.Name + "'s paycheck is the only one paying into " + account.Name + ". Add another paycheck to it first."}
		}
	}

	now := date.Now(ctx)
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Table("set_asides").WhereEq("member_id", m.ID).Update(ctx, db.Values{"member_id": nil, "updated_at": now}); err != nil {
			return err
		}
		if _, err := db.Table("deposits").WhereEq("member_id", m.ID).Delete(ctx); err != nil {
			return err
		}
		if _, err := db.Table("members").WhereEq("id", m.ID).Update(ctx, db.Values{"archived_at": now, "updated_at": now}); err != nil {
			return err
		}
		live.HouseholdWide(ctx, m.HouseholdID, "removed "+m.Name+"'s paycheck")

		return nil
	})
}

func FindMember(ctx context.Context, householdID, id int64) (models.Member, error) {
	return model.Query[models.Member]().WhereEq("household_id", householdID).WhereEq("id", id).WhereNull("archived_at").First(ctx)
}

// RecordCheckIn saves a budget's account balance on a day, along with what the plan says with it,
// so history shows how the account tracked.
func RecordCheckIn(ctx context.Context, b Budget, userID *int64, balance int64, on date.Date, note *string) (models.CheckIn, budget.Plan, error) {
	return recordCheckIn(ctx, b, userID, nil, balance, on, note)
}

func recordCheckIn(ctx context.Context, b Budget, userID, bankAccountID *int64, balance int64, on date.Date, note *string) (models.CheckIn, budget.Plan, error) {
	today := b.Today(ctx)
	if on.IsZero() {
		on = today
	}
	if on.After(today) {
		return models.CheckIn{}, budget.Plan{}, &Problem{"on", "A check-in can't be in the future."}
	}

	checkIn := models.CheckIn{HouseholdID: b.Household.ID, BudgetID: b.Budget.ID, UserID: userID, BankAccountID: bankAccountID, Balance: balance, On: on, Note: blankNil(note)}
	b.LastCheckIn = &checkIn
	plan := budget.Calculate(b.Input(today))
	checkIn.Status, checkIn.ShortBy, checkIn.AheadBy = string(plan.Status), plan.ShortBy, plan.AheadBy
	for _, transfer := range plan.Transfers {
		checkIn.Transfer += transfer.Amount
	}

	if err := model.Create(ctx, &checkIn); err != nil {
		return checkIn, plan, err
	}
	heard := "checked in on " + b.Budget.Name
	if bankAccountID != nil {
		heard = ""
	}
	live.Changed(ctx, b.Budget, heard)

	return checkIn, plan, nil
}

// FirstBudgetName names the budget every household starts with.
const FirstBudgetName = "Bills"

// Signup is everything the first-run screens collect.
type Signup struct {
	Name      string
	Email     string
	Password  string
	Timezone  string
	Members   []MemberDetails
	SetAsides []SetAsideDetails
	Balance   int64
}

// CreateHousehold saves a new household from the first-run screens and returns the person who
// signed up.
func CreateHousehold(ctx context.Context, s Signup) (*models.User, error) {
	if len(s.Members) == 0 {
		return nil, &Problem{"members", "Add at least one paycheck."}
	}
	for _, member := range s.Members {
		if err := member.Check(); err != nil {
			return nil, err
		}
	}
	if _, err := time.LoadLocation(s.Timezone); err != nil || s.Timezone == "" {
		s.Timezone = "UTC"
	}

	password, err := hash.Make(ctx, s.Password)
	if err != nil {
		return nil, err
	}

	var user models.User
	err = db.Transaction(ctx, func(ctx context.Context) error {
		household := models.Household{Name: householdName(s.Name), Timezone: s.Timezone}
		if err := model.Create(ctx, &household); err != nil {
			return err
		}

		user = models.User{HouseholdID: household.ID, Name: strings.TrimSpace(s.Name), Email: strings.ToLower(strings.TrimSpace(s.Email)), Password: password}
		if err := model.Create(ctx, &user); err != nil {
			return err
		}

		account := models.Budget{HouseholdID: household.ID, Name: FirstBudgetName}
		if err := model.Create(ctx, &account); err != nil {
			return err
		}

		b := Budget{Household: household, Budget: account}
		for _, details := range s.Members {
			member, err := CreateMember(ctx, b, details)
			if err != nil {
				return err
			}
			b.Members = append(b.Members, member)
		}
		for _, details := range s.SetAsides {
			setAside, err := CreateSetAside(ctx, b, details)
			if err != nil {
				return err
			}
			b.SetAsides = append(b.SetAsides, setAside)
		}

		_, _, err := RecordCheckIn(ctx, b, &user.ID, s.Balance, date.Date{}, nil)

		return err
	})

	return &user, err
}

// CreateLogin adds someone who can sign in to the household.
func CreateLogin(ctx context.Context, householdID int64, name, email, password string) (models.User, error) {
	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return models.User{}, err
	}

	user := models.User{HouseholdID: householdID, Name: strings.TrimSpace(name), Email: strings.ToLower(strings.TrimSpace(email)), Password: hashed}
	if err := model.Create(ctx, &user); err != nil {
		return user, err
	}
	live.HouseholdWide(ctx, householdID, "added a login for "+live.FirstName(user.Name))

	return user, nil
}

// RemoveLogin stops someone signing in. Nobody can remove themselves, so a household always keeps
// one login. Their private budgets are archived so nobody else sees them.
func RemoveLogin(ctx context.Context, current *models.User, user models.User) error {
	if user.ID == current.ID {
		return &Problem{"user", "You can't remove your own login."}
	}

	now := date.Now(ctx)
	return db.Transaction(ctx, func(ctx context.Context) error {
		_, err := db.Table("budgets").WhereEq("owner_user_id", user.ID).WhereNull("archived_at").Update(ctx, db.Values{"archived_at": now, "updated_at": now})
		if err != nil {
			return err
		}

		if err := model.Delete(ctx, &user); err != nil {
			return err
		}
		live.HouseholdWide(ctx, user.HouseholdID, "")

		return nil
	})
}

func householdName(person string) string {
	first, _, _ := strings.Cut(strings.TrimSpace(person), " ")
	if first == "" {
		return "Our household"
	}

	return first + "'s household"
}

// AsProblem returns the problem behind err, if it is one.
func AsProblem(err error) (*Problem, bool) {
	return errors.AsType[*Problem](err)
}
