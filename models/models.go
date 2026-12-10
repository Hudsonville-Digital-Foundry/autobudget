// Package models holds Autobudget's records. Everything belongs to a household: the people who
// sign in, the members whose paychecks feed its budgets, and each budget's set-asides and check-ins.
package models

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
)

type User struct {
	ID          int64   `json:"id"`
	HouseholdID int64   `json:"household_id"`
	Name        string  `json:"name"`
	Email       string  `json:"email"`
	Password    string  `json:"-"`
	OIDCSubject *string `json:"-" db:"oidc_subject"`
	// PaydayEmails sends this login an email on each payday of the budgets they can see.
	PaydayEmails  bool      `json:"payday_emails"`
	RememberToken *string   `json:"-"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

type Household struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	// Timezone decides what "today" is for the household, such as America/Detroit.
	Timezone  string    `json:"timezone"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Budget is one account the household runs this way, such as the bills account, with its own
// set-asides, cushion, and check-ins. A budget with an owner is that login's alone.
type Budget struct {
	ID          int64  `json:"id"`
	HouseholdID int64  `json:"household_id"`
	Name        string `json:"name"`
	OwnerUserID *int64 `json:"owner_user_id"`
	// Cushion is the extra kept in the account, in cents. Nil keeps one month of bills.
	Cushion *int64 `json:"cushion"`
	// RemindedOn is the last day its payday email went out.
	RemindedOn *date.Date `json:"reminded_on"`
	ArchivedAt *time.Time `json:"archived_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

func (b Budget) Private() bool { return b.OwnerUserID != nil }

// Deposit is a paycheck that funds a budget. Amount is the fixed direct-deposit split it sends
// there each payday, in cents, or nil when the transfer is made by hand.
type Deposit struct {
	ID        int64     `json:"id"`
	BudgetID  int64     `json:"budget_id"`
	MemberID  int64     `json:"member_id"`
	Amount    *int64    `json:"amount"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Card is a credit card a budget's account pays in full by autopay.
type Card struct {
	ID       int64  `json:"id"`
	BudgetID int64  `json:"budget_id"`
	Name     string `json:"name"`
	// CloseDay and DueDay are days of the month, 31 for the last day.
	CloseDay   int        `json:"close_day"`
	DueDay     int        `json:"due_day"`
	ArchivedAt *time.Time `json:"archived_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

// Member is a person whose paychecks feed the bills account. A member needn't sign in.
type Member struct {
	ID          int64     `json:"id"`
	HouseholdID int64     `json:"household_id"`
	Name        string    `json:"name"`
	Frequency   string    `json:"frequency"`
	NextPayday  date.Date `json:"next_payday"`
	FirstDay    *int      `json:"first_day"`
	SecondDay   *int      `json:"second_day"`
	// TakeHome is one paycheck after taxes, in cents.
	TakeHome   *int64     `json:"take_home"`
	ArchivedAt *time.Time `json:"archived_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

const (
	Bill = "bill"
	Goal = "goal"
)

// SetAside is a bill or a goal: money set aside for a date.
type SetAside struct {
	ID          int64  `json:"id"`
	HouseholdID int64  `json:"household_id"`
	BudgetID    int64  `json:"budget_id"`
	Name        string `json:"name"`
	Kind        string `json:"kind"`
	// Amount is in cents. A variable bill's amount is its usual amount.
	Amount   int64     `json:"amount"`
	Every    int       `json:"every"`
	Unit     string    `json:"unit"`
	NextDue  date.Date `json:"next_due"`
	Variable bool      `json:"variable"`
	// MemberID pays for it alone; nil shares it across everyone's paychecks.
	MemberID *int64 `json:"member_id"`
	// CardID is the card it's charged to; nil when the account pays it directly.
	CardID     *int64     `json:"card_id"`
	Notes      *string    `json:"notes"`
	ArchivedAt *time.Time `json:"archived_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

func (SetAside) TableName() string { return "set_asides" }

// CheckIn records the bills account balance on a day, with what the plan said then, for history.
type CheckIn struct {
	ID          int64     `json:"id"`
	HouseholdID int64     `json:"household_id"`
	BudgetID    int64     `json:"budget_id"`
	UserID      *int64    `json:"user_id"`
	Balance     int64     `json:"balance"`
	On          date.Date `json:"on" db:"on_date"`
	Note        *string   `json:"note"`
	Status      string    `json:"status"`
	Transfer    int64     `json:"transfer"`
	ShortBy     int64     `json:"short_by"`
	AheadBy     int64     `json:"ahead_by"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (CheckIn) TableName() string { return "check_ins" }

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	return u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}
