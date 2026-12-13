// Package models holds Autobudget's records. Everything belongs to a household: the people who
// sign in, the members whose paychecks feed its budgets, and each budget's set-asides and check-ins.
package models

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/crypt"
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
	// CreditBand is the credit score band its borrowers picked, such as good, or nil.
	CreditBand *string `json:"credit_band"`
	// DebtExtra is what goes toward debts each month beyond their payments, in cents.
	DebtExtra *int64 `json:"debt_extra"`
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
	ID       int64  `json:"id"`
	BudgetID int64  `json:"budget_id"`
	MemberID int64  `json:"member_id"`
	Amount   *int64 `json:"amount"`
	// Fixed is a set amount the paycheck puts toward the budget's shared set-asides each payday,
	// in cents, or nil to split them by take-home.
	Fixed     *int64    `json:"fixed"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Card is a credit card a budget's account pays by autopay, usually in full. Amounts are in cents
// and rates in thousandths of a percent.
type Card struct {
	ID       int64  `json:"id"`
	BudgetID int64  `json:"budget_id"`
	Name     string `json:"name"`
	// CloseDay and DueDay are days of the month, 31 for the last day.
	CloseDay    int     `json:"close_day"`
	DueDay      int     `json:"due_day"`
	Rewards     *string `json:"rewards"`
	AnnualFee   *int64  `json:"annual_fee"`
	CreditLimit *int64  `json:"credit_limit"`
	Rate        *int64  `json:"rate"`
	// PromoRate is an introductory rate that lasts until PromoEndsOn.
	PromoRate   *int64     `json:"promo_rate"`
	PromoEndsOn *date.Date `json:"promo_ends_on"`
	// CarriesBalance means it isn't paid in full each month: Balance is carried and Payment goes
	// toward it monthly. A linked bank account keeps the balance current.
	CarriesBalance bool   `json:"carries_balance"`
	Balance        *int64 `json:"balance"`
	Payment        *int64 `json:"payment"`
	BankAccountID  *int64 `json:"bank_account_id"`
	// DebtPlanID is the debt management plan (a loan) the card is enrolled in. A card in a plan
	// is closed, and its balance is part of the plan's.
	DebtPlanID *int64     `json:"debt_plan_id"`
	ArchivedAt *time.Time `json:"archived_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
	// SharedWith are the other budgets whose bills can go on it, from budget_cards. BudgetID is
	// the budget whose account pays its autopay.
	SharedWith []int64 `json:"shared_with" db:"-"`
}

// Loan is money a budget's account pays back monthly, such as a car loan or mortgage. Amounts are
// in cents and the rate in thousandths of a percent.
type Loan struct {
	ID       int64   `json:"id"`
	BudgetID int64   `json:"budget_id"`
	Name     string  `json:"name"`
	Kind     string  `json:"kind"`
	Servicer *string `json:"servicer"`
	Rate     int64   `json:"rate"`
	// Balance is what's owed, unless a linked bank account says otherwise.
	Balance int64 `json:"balance"`
	Payment int64 `json:"payment"`
	// Escrow is what the loan's bill carries on top of the payment, such as taxes and insurance.
	Escrow     *int64     `json:"escrow"`
	DueDay     *int       `json:"due_day"`
	TermMonths *int       `json:"term_months"`
	StartedOn  *date.Date `json:"started_on"`
	MaturesOn  *date.Date `json:"matures_on"`
	// SetAsideID is the bill that pays it, when there is one.
	SetAsideID *int64 `json:"set_aside_id"`
	// MemberID is the member whose paychecks it's taken from before they're deposited, such as a
	// 401(k) loan; Payment is then per paycheck, and no bill pays it.
	MemberID      *int64     `json:"member_id"`
	BankAccountID *int64     `json:"bank_account_id"`
	Notes         *string    `json:"notes"`
	ArchivedAt    *time.Time `json:"archived_at"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

// RateBenchmark is the latest value of a public rate series, in thousandths of a percent.
type RateBenchmark struct {
	ID         int64     `json:"id"`
	Series     string    `json:"series"`
	Rate       int64     `json:"rate"`
	ObservedOn date.Date `json:"observed_on"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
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
	TakeHome *int64 `json:"take_home"`
	// VariablePay marks pay that changes from check to check, such as hourly pay.
	VariablePay bool `json:"variable_pay"`
	// PayMatch is text in the bank description of this paycheck's deposits, such as the
	// employer's name, looked for in PayMatchUserID's bank transactions.
	PayMatch       *string    `json:"pay_match"`
	PayMatchUserID *int64     `json:"pay_match_user_id"`
	ArchivedAt     *time.Time `json:"archived_at"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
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
	CardID *int64 `json:"card_id"`
	// EndsOn is the last day it can come due, for a payment plan or loan that ends, and
	// FinalAmount a last payment that differs from Amount. Once past, it's archived.
	EndsOn      *date.Date `json:"ends_on"`
	FinalAmount *int64     `json:"final_amount"`
	Notes       *string    `json:"notes"`
	ArchivedAt  *time.Time `json:"archived_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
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
	// BankAccountID is set when bank sync recorded the check-in.
	BankAccountID *int64    `json:"bank_account_id"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (CheckIn) TableName() string { return "check_ins" }

const (
	PayFromBank   = "bank"
	PayFromPerson = "person"
)

// PayRecord is what one of a member's paychecks came to, in cents, from bank sync or from someone
// entering it at a check-in. One a person entered wins over the bank's for the same day.
type PayRecord struct {
	ID        int64     `json:"id"`
	MemberID  int64     `json:"member_id"`
	PaidOn    date.Date `json:"paid_on"`
	Amount    int64     `json:"amount"`
	Source    string    `json:"source"`
	UserID    *int64    `json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// BankConnection is a login's SimpleFIN access. Only that login sees its accounts.
type BankConnection struct {
	ID          int64                    `json:"id"`
	HouseholdID int64                    `json:"household_id"`
	UserID      int64                    `json:"user_id"`
	AccessURL   *crypt.Encrypted[string] `json:"-" db:"access_url"`
	SyncedAt    *time.Time               `json:"synced_at"`
	LastError   *string                  `json:"last_error"`
	CreatedAt   time.Time                `json:"created_at"`
	UpdatedAt   time.Time                `json:"updated_at"`
}

// BankAccount is one account SimpleFIN reads. Linked to a budget, it checks the budget in after
// each sync. Amounts are in cents.
type BankAccount struct {
	ID               int64     `json:"id"`
	BankConnectionID int64     `json:"bank_connection_id"`
	RemoteID         string    `json:"-"`
	Name             string    `json:"name"`
	Bank             string    `json:"bank"`
	Currency         string    `json:"currency"`
	Balance          int64     `json:"balance"`
	Available        *int64    `json:"available"`
	BalanceAt        time.Time `json:"balance_at"`
	// BudgetIDs are the budgets it keeps up to date, from budget_bank_accounts. Several budgets
	// split its balance by what each needs.
	BudgetIDs []int64 `json:"budget_ids" db:"-"`
	// Shared shows the account to everyone in the household, not only the person who connected it.
	Shared    bool      `json:"shared"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type BankTransaction struct {
	ID            int64      `json:"id"`
	BankAccountID int64      `json:"bank_account_id"`
	RemoteID      string     `json:"-"`
	PostedOn      *date.Date `json:"posted_on"`
	Amount        int64      `json:"amount"`
	Description   string     `json:"description"`
	Pending       bool       `json:"pending"`
	// ReviewedAt is when Claude looked at it for a match, so it isn't asked twice.
	ReviewedAt *time.Time `json:"-"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

// Match says a bank transaction, or part of it, paid for a bill or goal. Amount is what it spent
// toward it, in cents: positive for a purchase, negative for a refund. DueOn is the due date the
// spending counts toward, so a set-aside shows spent against planned for each one.
type Match struct {
	ID                int64     `json:"id"`
	BankTransactionID int64     `json:"bank_transaction_id"`
	SetAsideID        int64     `json:"set_aside_id"`
	Amount            int64     `json:"amount"`
	DueOn             date.Date `json:"due_on"`
	// UserID is who matched it, or nil when a rule did.
	UserID    *int64    `json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (Match) TableName() string { return "transaction_matches" }

// MatchRule matches new bank transactions whose description contains Pattern to a bill or goal
// after each sync, in the bank accounts the person who made it can see.
type MatchRule struct {
	ID          int64     `json:"id"`
	HouseholdID int64     `json:"household_id"`
	UserID      int64     `json:"user_id"`
	SetAsideID  int64     `json:"set_aside_id"`
	Pattern     string    `json:"pattern"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Todo is something someone has to do outside Autobudget, such as changing which account a bill is
// paid from after it moved to another budget. A to-do for a private budget is its owner's alone.
type Todo struct {
	ID              int64      `json:"id"`
	HouseholdID     int64      `json:"household_id"`
	BudgetID        *int64     `json:"budget_id"`
	Text            string     `json:"text"`
	CreatedByUserID *int64     `json:"created_by_user_id"`
	DoneAt          *time.Time `json:"done_at"`
	DoneByUserID    *int64     `json:"done_by_user_id"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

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

// ClaudeSetting is a household's own Claude API key, which lets Claude suggest what unmatched bank
// transactions paid for. Claude only sees the bank accounts its saver can see. MonthlyLimit is
// the most it spends on Claude in a calendar month, in cents.
type ClaudeSetting struct {
	ID           int64                    `json:"id"`
	HouseholdID  int64                    `json:"household_id"`
	UserID       int64                    `json:"user_id"`
	APIKey       *crypt.Encrypted[string] `json:"-" db:"api_key"`
	Model        string                   `json:"model"`
	MonthlyLimit int64                    `json:"monthly_limit"`
	// CheckedAt is when Claude last looked for matches, and LastError what went wrong then.
	CheckedAt *time.Time `json:"checked_at"`
	LastError *string    `json:"last_error"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

func (ClaudeSetting) TableName() string { return "claude_settings" }

// ClaudeUsage is one call to the Claude API and what it cost, in millionths of a dollar.
type ClaudeUsage struct {
	ID               int64     `json:"id"`
	HouseholdID      int64     `json:"household_id"`
	Model            string    `json:"model"`
	InputTokens      int       `json:"input_tokens"`
	CacheWriteTokens int       `json:"cache_write_tokens"`
	CacheReadTokens  int       `json:"cache_read_tokens"`
	OutputTokens     int       `json:"output_tokens"`
	CostMicros       int64     `json:"cost_micros"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

func (ClaudeUsage) TableName() string { return "claude_usage" }

// MatchSuggestion is Claude's guess at a bill or goal a transaction paid for, waiting for a person
// to accept or dismiss it. Several make a split. Rule is text Claude thinks later transactions
// will repeat, offered as a rule when it's accepted.
type MatchSuggestion struct {
	ID                int64     `json:"id"`
	BankTransactionID int64     `json:"bank_transaction_id"`
	SetAsideID        int64     `json:"set_aside_id"`
	Amount            int64     `json:"amount"`
	Reason            *string   `json:"reason"`
	Rule              *string   `json:"rule"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// RuleSuggestion is a rule Claude proposes for a purchase people keep matching by hand. A dismissed
// one stays, so Claude doesn't offer it again.
type RuleSuggestion struct {
	ID          int64      `json:"id"`
	HouseholdID int64      `json:"household_id"`
	SetAsideID  int64      `json:"set_aside_id"`
	Pattern     string     `json:"pattern"`
	Reason      *string    `json:"reason"`
	Seen        int        `json:"seen"`
	DismissedAt *time.Time `json:"dismissed_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}
