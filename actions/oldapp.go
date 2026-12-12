package actions

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"autobudget/budget"
	"autobudget/mails"
	"autobudget/models"
)

// OldApp is what one account held in the first Autobudget (the Next.js app on Neon). Amounts are
// cents.
type OldApp struct {
	Name     string
	Payroll  *OldPayroll
	Bills    []OldBill
	Goals    []OldGoal
	Cushion  *OldCushion
	Inactive int
}

type OldPayroll struct {
	Frequency   string
	NextPayDate date.Date
	NetPaycheck *int64
}

type OldBill struct {
	Name      string
	Amount    int64
	Frequency string
	DueDay    int
	DueMonths []int
	StartDate date.Date
	Notes     *string
}

type OldGoal struct {
	Name        string
	Target      int64
	Saved       int64
	PerPaycheck int64
}

type OldCushion struct {
	Months bool
	Value  float64
}

// ErrNoOldAccount means nobody in the old app signed in with that email.
var ErrNoOldAccount = errors.New("no account in the old app has that email")

// ReadOldApp reads one account's data from the old app's PostgreSQL database. source is a context
// whose queries go to that database.
func ReadOldApp(source context.Context, email string) (OldApp, error) {
	var old OldApp
	type userRow struct {
		ID   string `db:"id"`
		Name string `db:"name"`
	}
	users, err := db.Select[userRow](source, `select id, name from "user" where lower(email) = lower(?)`, strings.TrimSpace(email))
	if err != nil {
		return old, err
	}
	if len(users) == 0 {
		return old, ErrNoOldAccount
	}
	userID := users[0].ID
	old.Name = users[0].Name

	type payrollRow struct {
		Frequency   string `db:"frequency"`
		NextPayDate string `db:"next_pay_date"`
		NetPaycheck string `db:"net_paycheck"`
	}
	payroll, err := db.Select[payrollRow](source, `select frequency::text as frequency, next_pay_date::text as next_pay_date,
		coalesce(net_paycheck::text, '') as net_paycheck from payroll_settings where user_id = ?`, userID)
	if err != nil {
		return old, err
	}
	if len(payroll) > 0 {
		next, err := date.Parse(payroll[0].NextPayDate)
		if err != nil {
			return old, err
		}
		old.Payroll = &OldPayroll{Frequency: payroll[0].Frequency, NextPayDate: next, NetPaycheck: oldCents(payroll[0].NetPaycheck)}
	}

	type billRow struct {
		Name      string `db:"name"`
		Amount    string `db:"amount"`
		Frequency string `db:"frequency"`
		DueDay    string `db:"due_day"`
		DueMonths string `db:"due_months"`
		StartDate string `db:"start_date"`
		Notes     string `db:"notes"`
		Live      string `db:"live"`
	}
	bills, err := db.Select[billRow](source, `select name, amount::text as amount, frequency::text as frequency, due_day::text as due_day,
		coalesce(array_to_string(due_months, ','), '') as due_months, start_date::text as start_date, coalesce(notes, '') as notes,
		(is_active and not is_draft)::text as live
		from bills where user_id = ? order by created_at`, userID)
	if err != nil {
		return old, err
	}
	for _, row := range bills {
		if row.Live != "true" {
			old.Inactive++
			continue
		}
		start, err := date.Parse(row.StartDate)
		if err != nil {
			return old, err
		}
		bill := OldBill{Name: row.Name, Frequency: row.Frequency, StartDate: start}
		if amount := oldCents(row.Amount); amount != nil {
			bill.Amount = *amount
		}
		bill.DueDay, _ = strconv.Atoi(row.DueDay)
		for _, month := range strings.Split(row.DueMonths, ",") {
			if m, err := strconv.Atoi(strings.TrimSpace(month)); err == nil {
				bill.DueMonths = append(bill.DueMonths, m)
			}
		}
		if row.Notes != "" {
			bill.Notes = &row.Notes
		}
		old.Bills = append(old.Bills, bill)
	}

	type goalRow struct {
		Name        string `db:"name"`
		Target      string `db:"target"`
		Saved       string `db:"saved"`
		PerPaycheck string `db:"per_paycheck"`
	}
	goals, err := db.Select[goalRow](source, `select name, target_amount::text as target, current_balance::text as saved,
		contribution_per_paycheck::text as per_paycheck from savings_goals where user_id = ? order by created_at`, userID)
	if err != nil {
		return old, err
	}
	for _, row := range goals {
		goal := OldGoal{Name: row.Name}
		for field, value := range map[*int64]string{&goal.Target: row.Target, &goal.Saved: row.Saved, &goal.PerPaycheck: row.PerPaycheck} {
			if cents := oldCents(value); cents != nil {
				*field = *cents
			}
		}
		old.Goals = append(old.Goals, goal)
	}

	type bufferRow struct {
		GoalType  string `db:"goal_type"`
		GoalValue string `db:"goal_value"`
	}
	buffers, err := db.Select[bufferRow](source, `select goal_type::text as goal_type, goal_value::text as goal_value from buffer_goals where user_id = ?`, userID)
	if err != nil {
		return old, err
	}
	if len(buffers) > 0 {
		value, _ := strconv.ParseFloat(buffers[0].GoalValue, 64)
		old.Cushion = &OldCushion{Months: buffers[0].GoalType == "months", Value: value}
	}

	return old, nil
}

// OldImport says what an import did, or would do, line by line.
type OldImport struct {
	Lines   []string
	Skipped []string
}

// ImportOldApp copies an old-app account into a budget: the paycheck becomes a member (or reuses
// one with the same name), each active bill a set-aside, each savings goal a goal to reach at the
// old pace, and the buffer the cushion. A bill with no amount is left out, since a set-aside needs
// one. A set-aside whose name the budget already has is left alone, so running it twice adds
// nothing. With write false it only reports what it would do.
func ImportOldApp(ctx context.Context, account models.Budget, old OldApp, write bool) (OldImport, error) {
	var report OldImport
	b, err := LoadBudget(ctx, account)
	if err != nil {
		return report, err
	}
	today := b.Today(ctx)

	err = db.Transaction(ctx, func(ctx context.Context) error {
		member, err := importOldPaycheck(ctx, b, old, today, write, &report)
		if err != nil {
			return err
		}
		if write {
			if b, err = LoadBudget(ctx, account); err != nil {
				return err
			}
		}

		existing := map[string]bool{}
		for _, s := range b.SetAsides {
			existing[strings.ToLower(s.Name)] = true
		}
		add := func(d SetAsideDetails, line string) error {
			if existing[strings.ToLower(d.Name)] {
				report.Skipped = append(report.Skipped, d.Name+": already in "+account.Name)
				return nil
			}
			existing[strings.ToLower(d.Name)] = true
			report.Lines = append(report.Lines, line)
			if !write {
				return nil
			}
			_, err := CreateSetAside(ctx, b, d)
			return err
		}

		for _, bill := range old.Bills {
			if bill.Amount <= 0 {
				report.Skipped = append(report.Skipped, bill.Name+": no amount in the old app")
				continue
			}
			for _, d := range oldBillSetAsides(bill, today) {
				if err := add(d, fmt.Sprintf("Bill %s: %s %s, next due %s", d.Name, mails.Money(d.Amount), repeatText(d), d.NextDue)); err != nil {
					return err
				}
			}
		}
		for _, goal := range old.Goals {
			d, ok := oldGoalSetAside(goal, member, today)
			if !ok {
				report.Skipped = append(report.Skipped, goal.Name+": already reached")
				continue
			}
			if err := add(d, fmt.Sprintf("Goal %s: %s more by %s (the old %s a paycheck)", d.Name, mails.Money(d.Amount), d.NextDue, mails.Money(goal.PerPaycheck))); err != nil {
				return err
			}
		}

		return importOldCushion(ctx, b, old, today, write, &report)
	})
	if err != nil {
		return OldImport{}, err
	}
	if old.Inactive > 0 {
		report.Skipped = append(report.Skipped, fmt.Sprintf("%d paused or draft bills", old.Inactive))
	}

	return report, nil
}

func importOldPaycheck(ctx context.Context, b Budget, old OldApp, today date.Date, write bool, report *OldImport) (budget.PaySchedule, error) {
	if old.Payroll == nil {
		report.Skipped = append(report.Skipped, "No paycheck was set up in the old app")
		return budget.PaySchedule{}, nil
	}
	name := strings.Fields(old.Name + " Paycheck")[0]
	d := MemberDetails{Name: name, Frequency: strings.ReplaceAll(old.Payroll.Frequency, "-", ""), TakeHome: old.Payroll.NetPaycheck}
	if d.Frequency == string(budget.Semimonthly) {
		first, second := 1, 15
		d.FirstDay, d.SecondDay = &first, &second
	}
	schedule := budget.PaySchedule{Frequency: budget.PayFrequency(d.Frequency), Anchor: old.Payroll.NextPayDate}
	if d.FirstDay != nil {
		schedule.Days = [2]int{*d.FirstDay, *d.SecondDay}
	}
	if paydays := schedule.Paydays(today.AddDays(-1), today.AddDays(62)); len(paydays) > 0 {
		d.NextPayday = paydays[0]
	}
	schedule.Anchor = d.NextPayday

	for _, member := range b.Members {
		if strings.EqualFold(member.Name, name) {
			report.Skipped = append(report.Skipped, "Paycheck "+name+": already pays into "+b.Budget.Name)
			return schedule, nil
		}
	}
	report.Lines = append(report.Lines, fmt.Sprintf("Paycheck %s: %s, next payday %s", name, d.Frequency, d.NextPayday))
	if !write {
		return schedule, nil
	}
	_, err := CreateMember(ctx, b, d)

	return schedule, err
}

// oldBillSetAsides turns an old bill into set-asides. The old app placed every bill once a month on
// its due day; this repeats each one as its frequency says. A twice-a-month bill becomes two
// monthly ones, half a month apart.
func oldBillSetAsides(bill OldBill, today date.Date) []SetAsideDetails {
	base := SetAsideDetails{Name: bill.Name, Kind: models.Bill, Amount: bill.Amount, Every: 1, Unit: string(budget.Month), Notes: bill.Notes}
	month := time.January
	if len(bill.DueMonths) > 0 {
		month = time.Month(bill.DueMonths[0])
	} else if !bill.StartDate.IsZero() {
		month = bill.StartDate.Month
	}
	anchor := dayIn(today.Year, month, bill.DueDay)

	switch bill.Frequency {
	case "weekly", "bi-weekly":
		base.Unit, base.Every, anchor = string(budget.Week), 1, bill.StartDate
		if bill.Frequency == "bi-weekly" {
			base.Every = 2
		}
	case "semi-monthly":
		second := base
		second.Name += " (second half)"
		base.Name += " (first half)"
		base.NextDue = nextDue(base, dayIn(today.Year, time.January, bill.DueDay), today)
		second.NextDue = nextDue(second, dayIn(today.Year, time.January, (bill.DueDay+14)%31+1), today)
		return []SetAsideDetails{base, second}
	case "quarterly":
		base.Every = 3
	case "semi-annual":
		base.Every = 6
	case "annual":
		base.Unit = string(budget.Year)
	default:
		anchor = dayIn(today.Year, time.January, bill.DueDay)
	}
	base.NextDue = nextDue(base, anchor, today)

	return []SetAsideDetails{base}
}

// oldGoalSetAside turns a savings goal into a goal for what's left, due when the old per-paycheck
// amount would have reached it.
func oldGoalSetAside(goal OldGoal, pay budget.PaySchedule, today date.Date) (SetAsideDetails, bool) {
	left := goal.Target - goal.Saved
	if left <= 0 {
		return SetAsideDetails{}, false
	}
	due := today.AddYears(1)
	if goal.PerPaycheck > 0 && !pay.Anchor.IsZero() {
		paychecks := int(math.Ceil(float64(left) / float64(goal.PerPaycheck)))
		if paydays := pay.Paydays(today.AddDays(-1), today.AddYears(30)); len(paydays) >= paychecks {
			due = paydays[paychecks-1]
		}
	}

	return SetAsideDetails{Name: goal.Name, Kind: models.Goal, Amount: left, Every: 1, Unit: string(budget.Once), NextDue: due}, true
}

// importOldCushion sets the cushion from the old buffer. A buffer in months counts every bill the
// budget will have, the ones already there and the imported ones.
func importOldCushion(ctx context.Context, b Budget, old OldApp, today date.Date, write bool, report *OldImport) error {
	account := b.Budget
	if old.Cushion == nil {
		return nil
	}
	if old.Cushion.Months && old.Cushion.Value == 1 {
		report.Lines = append(report.Lines, "Cushion: one month of bills")
		if write {
			return UpdateCushion(ctx, account, nil)
		}
		return nil
	}

	cushion := int64(math.Round(old.Cushion.Value * 100))
	if old.Cushion.Months {
		var setAsides []budget.SetAside
		names := map[string]bool{}
		for _, s := range b.SetAsides {
			if s.Kind == models.Bill {
				setAsides = append(setAsides, SetAsideInput(s))
			}
			names[strings.ToLower(s.Name)] = true
		}
		for _, bill := range old.Bills {
			for _, d := range oldBillSetAsides(bill, today) {
				if !names[strings.ToLower(d.Name)] {
					setAsides = append(setAsides, budget.SetAside{Amount: d.Amount, Repeat: d.repeat()})
				}
			}
		}
		cushion = int64(math.Round(float64(budget.DefaultCushion(setAsides, today)) * old.Cushion.Value))
	}
	report.Lines = append(report.Lines, "Cushion: "+mails.Money(cushion))
	if !write {
		return nil
	}

	return UpdateCushion(ctx, account, &cushion)
}

func nextDue(d SetAsideDetails, anchor, today date.Date) date.Date {
	if next, ok := d.repeatFrom(anchor).Next(today); ok {
		return next
	}

	return anchor
}

func (d SetAsideDetails) repeatFrom(anchor date.Date) budget.Repeat {
	d.NextDue = anchor
	return d.repeat()
}

func repeatText(d SetAsideDetails) string {
	if d.Every == 1 {
		return "every " + d.Unit
	}

	return fmt.Sprintf("every %d %ss", d.Every, d.Unit)
}

// dayIn is the day of the month in a month, or the month's last day when it's shorter.
func dayIn(year int, month time.Month, day int) date.Date {
	last := date.Of(time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC)).Day

	return date.Of(time.Date(year, month, min(max(day, 1), last), 0, 0, 0, 0, time.UTC))
}

func oldCents(value string) *int64 {
	d, err := numeric.Parse(strings.TrimSpace(value))
	if value == "" || err != nil {
		return nil
	}
	cents := Cents(d)

	return &cents
}

// FindOldImportTarget is the login and budget an import goes into.
func FindOldImportTarget(ctx context.Context, email, budgetName string) (*models.User, models.Budget, error) {
	user, err := model.Query[models.User]().WhereRaw("lower(email) = lower(?)", strings.TrimSpace(email)).First(ctx)
	if err != nil {
		return nil, models.Budget{}, fmt.Errorf("no login here has the email %s", email)
	}
	if budgetName == "" {
		account, err := CurrentBudget(ctx, &user, 0)
		return &user, account, err
	}
	account, err := FindBudgetNamed(ctx, &user, budgetName)
	if err != nil {
		return nil, models.Budget{}, fmt.Errorf("%s can't see a budget named %s", email, budgetName)
	}

	return &user, account, nil
}
