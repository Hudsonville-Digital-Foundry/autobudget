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

	return m
}

func (d MemberDetails) values() db.Values {
	m := d.Model()

	return db.Values{
		"name": m.Name, "frequency": m.Frequency, "next_payday": m.NextPayday, "first_day": m.FirstDay,
		"second_day": m.SecondDay, "take_home": m.TakeHome,
	}
}

func MemberDetailsOf(m models.Member) MemberDetails {
	return MemberDetails{Name: m.Name, Frequency: m.Frequency, NextPayday: m.NextPayday, FirstDay: m.FirstDay, SecondDay: m.SecondDay, TakeHome: m.TakeHome}
}

func CreateMember(ctx context.Context, householdID int64, d MemberDetails) (models.Member, error) {
	if err := d.Check(); err != nil {
		return models.Member{}, err
	}

	values := d.values()
	values["household_id"] = householdID
	now := date.Now(ctx)
	values["created_at"], values["updated_at"] = now, now
	id, err := db.Table("members").InsertGetID(ctx, values)
	if err != nil {
		return models.Member{}, err
	}

	return model.Find[models.Member](ctx, id)
}

func UpdateMember(ctx context.Context, m models.Member, d MemberDetails) (models.Member, error) {
	if err := d.Check(); err != nil {
		return m, err
	}

	values := d.values()
	values["updated_at"] = date.Now(ctx)
	if _, err := db.Table("members").WhereEq("id", m.ID).Update(ctx, values); err != nil {
		return m, err
	}

	return model.Find[models.Member](ctx, m.ID)
}

// ArchiveMember takes someone's paychecks out of the plan. What they paid alone becomes shared.
func ArchiveMember(ctx context.Context, b Budget, m models.Member) error {
	if len(b.Members) <= 1 {
		return &Problem{"member", "A household needs at least one paycheck."}
	}

	now := date.Now(ctx)
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Table("set_asides").WhereEq("member_id", m.ID).Update(ctx, db.Values{"member_id": nil, "updated_at": now}); err != nil {
			return err
		}
		_, err := db.Table("members").WhereEq("id", m.ID).Update(ctx, db.Values{"archived_at": now, "updated_at": now})

		return err
	})
}

func FindMember(ctx context.Context, householdID, id int64) (models.Member, error) {
	return model.Query[models.Member]().WhereEq("household_id", householdID).WhereEq("id", id).WhereNull("archived_at").First(ctx)
}

// RecordCheckIn saves the bills account balance on a day, along with what the plan says with it,
// so history shows how the account tracked.
func RecordCheckIn(ctx context.Context, b Budget, userID *int64, balance int64, on date.Date, note *string) (models.CheckIn, budget.Plan, error) {
	today := b.Today(ctx)
	if on.IsZero() {
		on = today
	}
	if on.After(today) {
		return models.CheckIn{}, budget.Plan{}, &Problem{"on", "A check-in can't be in the future."}
	}

	checkIn := models.CheckIn{HouseholdID: b.Household.ID, UserID: userID, Balance: balance, On: on, Note: blankNil(note)}
	b.LastCheckIn = &checkIn
	plan := budget.Calculate(b.Input(today))
	checkIn.Status, checkIn.ShortBy, checkIn.AheadBy = string(plan.Status), plan.ShortBy, plan.AheadBy
	for _, transfer := range plan.Transfers {
		checkIn.Transfer += transfer.Amount
	}

	return checkIn, plan, model.Create(ctx, &checkIn)
}

// UpdateCushion sets the cushion in cents, or nil for one month of bills.
func UpdateCushion(ctx context.Context, household models.Household, cushion *int64) error {
	if cushion != nil && *cushion < 0 {
		return &Problem{"cushion", "The cushion can't be negative."}
	}

	_, err := db.Table("households").WhereEq("id", household.ID).Update(ctx, db.Values{"cushion": cushion, "updated_at": date.Now(ctx)})

	return err
}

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

		b := Budget{Household: household}
		for _, details := range s.Members {
			member, err := CreateMember(ctx, household.ID, details)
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

	return user, model.Create(ctx, &user)
}

// RemoveLogin stops someone signing in. Nobody can remove themselves, so a household always keeps
// one login.
func RemoveLogin(ctx context.Context, current *models.User, user models.User) error {
	if user.ID == current.ID {
		return &Problem{"user", "You can't remove your own login."}
	}

	return model.Delete(ctx, &user)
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
