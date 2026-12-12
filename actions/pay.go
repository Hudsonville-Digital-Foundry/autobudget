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

// payRangeDays is how far back a paycheck's range looks: about six months of checks.
const payRangeDays = 183

// PayRange is how a member's recent paychecks have run, with each check.
type PayRange struct {
	budget.PayRange
	Records []models.PayRecord `json:"records"`
}

// PayRangeOf is the range of a member's paychecks over the last six months.
func PayRangeOf(ctx context.Context, m models.Member, today date.Date) (PayRange, error) {
	records, err := model.Query[models.PayRecord]().WhereEq("member_id", m.ID).Where("paid_on", ">", today.AddDays(-payRangeDays)).
		OrderByDesc("paid_on").Get(ctx)
	if err != nil {
		return PayRange{}, err
	}

	amounts := []budget.Cents{}
	for _, record := range records {
		amounts = append(amounts, record.Amount)
	}

	return PayRange{PayRange: budget.RangeOf(amounts), Records: records}, nil
}

// LearnPay finds a member's paychecks in the bank transactions of the login who matched them: money
// in whose description contains the match. A paycheck split across accounts lands as several
// deposits on one day, so each day's deposits add up to one check. A check someone entered for
// that day stays as they entered it.
func LearnPay(ctx context.Context, m models.Member) error {
	if m.PayMatch == nil || m.PayMatchUserID == nil {
		return nil
	}

	connections, err := db.Table("bank_connections").WhereEq("user_id", *m.PayMatchUserID).WhereEq("household_id", m.HouseholdID).Pluck[int64](ctx, "id")
	if err != nil || len(connections) == 0 {
		return err
	}
	accounts, err := db.Table("bank_accounts").WhereIn("bank_connection_id", connections).Pluck[int64](ctx, "id")
	if err != nil || len(accounts) == 0 {
		return err
	}

	deposits, err := model.Query[models.BankTransaction]().WhereIn("bank_account_id", accounts).WhereEq("pending", false).
		WhereNotNull("posted_on").Where("amount", ">", 0).WhereLike("description", "%"+*m.PayMatch+"%", false).Get(ctx)
	if err != nil {
		return err
	}
	byDay := map[date.Date]int64{}
	for _, deposit := range deposits {
		byDay[*deposit.PostedOn] += deposit.Amount
	}

	for day, amount := range byDay {
		if err := savePay(ctx, m, day, amount, models.PayFromBank, nil); err != nil {
			return err
		}
	}

	return nil
}

// learnPayFromBank learns the pay of every member matched to this login's bank transactions.
func learnPayFromBank(ctx context.Context, connection *models.BankConnection) error {
	members, err := model.Query[models.Member]().WhereEq("household_id", connection.HouseholdID).WhereEq("pay_match_user_id", connection.UserID).
		WhereNull("archived_at").Get(ctx)
	if err != nil {
		return err
	}
	for _, member := range members {
		if err := LearnPay(ctx, member); err != nil {
			return err
		}
	}

	return nil
}

// RecordPay saves what a member's latest paycheck on or before a check-in day came to, as someone
// entered it.
func RecordPay(ctx context.Context, b Budget, userID *int64, on date.Date, memberID, amount int64) error {
	var member *models.Member
	for _, m := range b.Members {
		if m.ID == memberID {
			member = &m
		}
	}
	if member == nil {
		return &Problem{"pay", "Choose a paycheck that pays into " + b.Budget.Name + "."}
	}
	if amount <= 0 {
		return &Problem{"pay", "A paycheck has to be more than $0."}
	}
	if on.IsZero() {
		on = b.Today(ctx)
	}

	paydays := MemberInput(*member).Pay.Paydays(on.AddDays(-35), on)
	if len(paydays) == 0 {
		return &Problem{"pay", member.Name + " hasn't had a payday in the last month."}
	}

	return savePay(ctx, *member, paydays[len(paydays)-1], amount, models.PayFromPerson, userID)
}

func savePay(ctx context.Context, m models.Member, day date.Date, amount int64, source string, userID *int64) error {
	record, err := model.Query[models.PayRecord]().WhereEq("member_id", m.ID).WhereEq("paid_on", day).First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return err
	}
	if record.ID != 0 && record.Source == models.PayFromPerson && source == models.PayFromBank {
		return nil
	}

	record.MemberID, record.PaidOn, record.Amount, record.Source, record.UserID = m.ID, day, amount, source, userID

	return saveModel(ctx, &record, record.ID)
}

// forgetBankPay drops what bank sync learned for a member, when what it matches on changes.
func forgetBankPay(ctx context.Context, memberID int64) error {
	_, err := db.Table("pay_records").WhereEq("member_id", memberID).WhereEq("source", models.PayFromBank).Delete(ctx)

	return err
}

func blankMatch(match *string) *string {
	if match == nil || strings.TrimSpace(*match) == "" {
		return nil
	}
	trimmed := strings.TrimSpace(*match)

	return &trimmed
}

// HouseholdToday is today's date in the household's time zone.
func HouseholdToday(ctx context.Context, householdID int64) (date.Date, error) {
	household, err := model.Find[models.Household](ctx, householdID)
	if err != nil {
		return date.Date{}, err
	}

	return Budget{Household: household}.Today(ctx), nil
}
