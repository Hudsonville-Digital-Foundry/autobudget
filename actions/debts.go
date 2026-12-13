package actions

import (
	"context"
	"errors"
	"math"
	"slices"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"autobudget/budget"
	"autobudget/live"
	"autobudget/models"
	"autobudget/rates"
)

// Notice goes with every debt insight, on the page and in the AI tools.
const Notice = "Autobudget isn't a financial advisor. These are rough comparisons with public averages. They aren't offers or advice. " +
	"Check any change with your lender, a banker, or a financial professional before you act on it."

// LoanDetails are what someone enters about a loan. Amounts are in cents and the rate in
// thousandths of a percent.
type LoanDetails struct {
	Name     string
	Kind     string
	Servicer *string
	Rate     int64
	Balance  int64
	Payment  int64
	// Escrow is what the bill that pays the loan carries on top of the payment each month, such
	// as a mortgage's taxes, insurance, and mortgage insurance; nil or 0 for none.
	Escrow     *int64
	DueDay     *int
	TermMonths *int
	StartedOn  *date.Date
	MaturesOn  *date.Date
	// SetAsideID is the bill that pays it; nil or 0 for none.
	SetAsideID *int64
	// MemberID is the member whose paychecks it's taken from before they're deposited, such as a
	// 401(k) loan; Payment is then per paycheck. Nil or 0 when the account pays it.
	MemberID      *int64
	BankAccountID *int64
	Notes         *string
}

func (d LoanDetails) Check(b Budget) error {
	if strings.TrimSpace(d.Name) == "" {
		return &Problem{"name", "Give it a name."}
	}
	if !slices.Contains(budget.DebtKinds, d.Kind) {
		return &Problem{"kind", "Choose what kind of loan it is."}
	}
	if err := checkRate("rate", &d.Rate); err != nil {
		return err
	}
	if d.Balance < 0 {
		return &Problem{"balance", "Enter zero or more."}
	}
	if d.Escrow != nil && *d.Escrow < 0 {
		return &Problem{"escrow", "Enter zero or more."}
	}
	if d.Payment <= 0 {
		if d.fromPaycheck() {
			return &Problem{"payment", "Enter what comes out of each paycheck."}
		}
		return &Problem{"payment", "Enter the monthly payment."}
	}
	if d.fromPaycheck() {
		if !slices.ContainsFunc(b.Members, func(m models.Member) bool { return m.ID == *d.MemberID }) {
			return &Problem{"member_id", "Choose a paycheck that pays into this budget."}
		}
		if d.SetAsideID != nil && *d.SetAsideID != 0 {
			return &Problem{"set_aside_id", "A loan taken out of a paycheck doesn't need a bill."}
		}
	}
	if d.DueDay != nil && (*d.DueDay < 1 || *d.DueDay > budget.LastDay) {
		return &Problem{"due_day", "Pick a day between 1 and 31."}
	}
	if d.TermMonths != nil && (*d.TermMonths < 1 || *d.TermMonths > 600) {
		return &Problem{"term_months", "Enter the term in months, such as 60."}
	}
	if d.SetAsideID != nil && *d.SetAsideID != 0 &&
		!slices.ContainsFunc(b.SetAsides, func(s models.SetAside) bool { return s.ID == *d.SetAsideID && s.Kind == models.Bill }) {
		return &Problem{"set_aside_id", "Choose a bill in this budget, or none."}
	}

	return nil
}

func (d LoanDetails) fromPaycheck() bool { return d.MemberID != nil && *d.MemberID != 0 }

// withBillPayment fills in a missing payment from the bill that pays the loan, less any escrow, so
// a pay-later plan can be added from its bill alone. When a loan is newly linked to a bill that's
// larger than its payment and no escrow was given, the difference is the escrow, so linking a
// mortgage keeps the taxes and insurance its bill carries.
func (d LoanDetails) withBillPayment(b Budget, linkedBefore *int64) LoanDetails {
	if d.SetAsideID == nil || *d.SetAsideID == 0 {
		return d
	}
	for _, s := range b.SetAsides {
		if s.ID != *d.SetAsideID {
			continue
		}
		monthly := s.Unit == string(budget.Month) && s.Every == 1
		if d.Payment <= 0 {
			// A bill that isn't monthly, such as one every other week, pays its yearly total over 12 months.
			perMonth := int64(math.Round(float64(s.Amount) * SetAsideInput(s).Repeat.PerYear() / 12))
			d.Payment = max(perMonth-d.escrow(), 0)
		}
		newlyLinked := linkedBefore == nil || *linkedBefore != s.ID
		if monthly && newlyLinked && d.Escrow == nil && s.Amount > d.Payment {
			extra := s.Amount - d.Payment
			d.Escrow = &extra
		}
	}

	return d
}

func (d LoanDetails) escrow() int64 {
	if d.Escrow == nil {
		return 0
	}

	return *d.Escrow
}

// billAmount is what the bill that pays the loan should be: the payment and the escrow with it.
func (d LoanDetails) billAmount() int64 { return d.Payment + d.escrow() }

func (d LoanDetails) values() db.Values {
	return db.Values{
		"name": strings.TrimSpace(d.Name), "kind": d.Kind, "servicer": blankNil(d.Servicer), "rate": d.Rate, "balance": d.Balance,
		"payment": d.Payment, "escrow": zeroNil(d.Escrow), "due_day": d.DueDay, "term_months": d.TermMonths, "started_on": d.StartedOn, "matures_on": d.MaturesOn,
		"set_aside_id": zeroNil(d.SetAsideID), "member_id": zeroNil(d.MemberID), "bank_account_id": zeroNil(d.BankAccountID), "notes": blankNil(d.Notes),
	}
}

func LoanDetailsOf(l models.Loan) LoanDetails {
	return LoanDetails{
		Name: l.Name, Kind: l.Kind, Servicer: l.Servicer, Rate: l.Rate, Balance: l.Balance, Payment: l.Payment, Escrow: l.Escrow, DueDay: l.DueDay,
		TermMonths: l.TermMonths, StartedOn: l.StartedOn, MaturesOn: l.MaturesOn, SetAsideID: l.SetAsideID, MemberID: l.MemberID,
		BankAccountID: l.BankAccountID, Notes: l.Notes,
	}
}

// CreateLoan adds a loan to a budget. With addBill, it also adds a monthly bill for the payment and
// any escrow, due on the loan's due day and ending when the loan matures, and links the two.
func CreateLoan(ctx context.Context, user *models.User, b Budget, d LoanDetails, addBill bool) (models.Loan, error) {
	d = d.withBillPayment(b, nil)
	if addBill && d.fromPaycheck() {
		addBill = false
	}
	if err := d.Check(b); err != nil {
		return models.Loan{}, err
	}
	if err := checkBankAccount(ctx, user, d.BankAccountID, nil); err != nil {
		return models.Loan{}, err
	}
	if addBill && d.DueDay == nil {
		return models.Loan{}, &Problem{"due_day", "Enter the day the payment is due, so the bill knows when."}
	}

	var id int64
	err := db.Transaction(ctx, func(ctx context.Context) error {
		if addBill {
			bill, err := CreateSetAside(ctx, b, SetAsideDetails{
				Name: d.Name, Kind: models.Bill, Amount: d.billAmount(), Every: 1, Unit: string(budget.Month),
				NextDue: nextDay(b.Today(ctx), *d.DueDay), EndsOn: d.MaturesOn,
			})
			if err != nil {
				return err
			}
			d.SetAsideID = &bill.ID
		}

		values := d.values()
		values["budget_id"] = b.Budget.ID
		now := date.Now(ctx)
		values["created_at"], values["updated_at"] = now, now
		var err error
		id, err = db.Table("loans").InsertGetID(ctx, values)

		return err
	})
	if err != nil {
		return models.Loan{}, err
	}
	live.Changed(ctx, b.Budget, "added "+strings.TrimSpace(d.Name))

	return model.Find[models.Loan](ctx, id)
}

// UpdateLoan changes a loan. When the payment, the escrow, or the date it matures changes and a
// monthly bill pays it, the bill changes with it: its amount is the payment plus the escrow.
func UpdateLoan(ctx context.Context, user *models.User, b Budget, l models.Loan, d LoanDetails) (models.Loan, error) {
	d = d.withBillPayment(b, l.SetAsideID)
	if err := d.Check(b); err != nil {
		return l, err
	}
	if err := checkBankAccount(ctx, user, d.BankAccountID, l.BankAccountID); err != nil {
		return l, err
	}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		values := d.values()
		values["updated_at"] = date.Now(ctx)
		if _, err := db.Table("loans").WhereEq("id", l.ID).Update(ctx, values); err != nil {
			return err
		}
		if l.Kind == budget.DebtPlan && d.Kind != budget.DebtPlan {
			if _, err := db.Table("cards").WhereEq("debt_plan_id", l.ID).Update(ctx, db.Values{"debt_plan_id": nil, "updated_at": date.Now(ctx)}); err != nil {
				return err
			}
		}
		if d.SetAsideID == nil || *d.SetAsideID == 0 {
			return nil
		}
		if d.MaturesOn != nil && !sameDay(d.MaturesOn, l.MaturesOn) {
			_, err := db.Table("set_asides").WhereEq("id", *d.SetAsideID).Where("unit", "!=", string(budget.Once)).
				Update(ctx, db.Values{"ends_on": *d.MaturesOn, "updated_at": date.Now(ctx)})
			if err != nil {
				return err
			}
		}
		if d.billAmount() == LoanDetailsOf(l).billAmount() {
			return nil
		}
		_, err := db.Table("set_asides").WhereEq("id", *d.SetAsideID).WhereEq("unit", string(budget.Month)).WhereEq("every", 1).
			Update(ctx, db.Values{"amount": d.billAmount(), "updated_at": date.Now(ctx)})

		return err
	})
	if err != nil {
		return l, err
	}
	live.Changed(ctx, b.Budget, "updated "+strings.TrimSpace(d.Name))

	return model.Find[models.Loan](ctx, l.ID)
}

func sameDay(a, b *date.Date) bool {
	return (a == nil) == (b == nil) && (a == nil || *a == *b)
}

// ArchiveLoan takes a paid-off or refinanced loan off the list. Its bill stays until someone
// removes it, since the last payment may still be due.
func ArchiveLoan(ctx context.Context, l models.Loan) error {
	now := date.Now(ctx)
	return db.Transaction(ctx, func(ctx context.Context) error {
		// A finished debt management plan's cards stay closed, but their balances no longer belong to it.
		if _, err := db.Table("cards").WhereEq("debt_plan_id", l.ID).Update(ctx, db.Values{"debt_plan_id": nil, "updated_at": now}); err != nil {
			return err
		}
		if _, err := db.Table("loans").WhereEq("id", l.ID).Update(ctx, db.Values{"archived_at": now, "updated_at": now}); err != nil {
			return err
		}
		changedBudget(ctx, l.BudgetID, "put away "+l.Name)

		return nil
	})
}

// FindLoan finds an active loan in a budget this person can see, with that budget.
func FindLoan(ctx context.Context, user *models.User, id int64) (models.Loan, Budget, error) {
	loan, err := model.Query[models.Loan]().WhereEq("id", id).WhereNull("archived_at").First(ctx)
	if db.IsNotFound(err) {
		return loan, Budget{}, ErrNotFound
	}
	if err != nil {
		return loan, Budget{}, err
	}

	account, err := FindBudget(ctx, user, loan.BudgetID)
	if err != nil {
		return loan, Budget{}, err
	}
	b, err := LoadBudget(ctx, account)

	return loan, b, err
}

// nextDay is the next date, today or later, that falls on a day of the month.
func nextDay(today date.Date, day int) date.Date {
	return budget.Card{CloseDay: day}.ClosingOnOrAfter(today)
}

// DebtSettings are a budget's credit band ("" when not given) and what goes toward its debts each
// month beyond their payments, in cents.
type DebtSettings struct {
	CreditBand string
	Extra      int64
}

func UpdateDebtSettings(ctx context.Context, account models.Budget, s DebtSettings) error {
	if s.CreditBand != "" && !slices.Contains(rates.Bands, s.CreditBand) {
		return &Problem{"credit_band", "Choose a band, or leave it blank."}
	}
	if s.Extra < 0 {
		return &Problem{"extra", "Enter zero or more."}
	}

	var band any
	if s.CreditBand != "" {
		band = s.CreditBand
	}
	_, err := db.Table("budgets").WhereEq("id", account.ID).Update(ctx, db.Values{"credit_band": band, "debt_extra": s.Extra, "updated_at": date.Now(ctx)})
	if err == nil {
		live.Changed(ctx, account, "updated the debt plan")
	}

	return err
}

// Debts is a budget's loans and cards with what stands out about them.
type Debts struct {
	Loans  []models.Loan     `json:"loans"`
	Report budget.DebtReport `json:"report"`
	Band   string            `json:"credit_band"`
	Extra  int64             `json:"extra"`
	Cards  *budget.Benchmark `json:"card_average"`
	Notice string            `json:"notice"`
	Bank   map[int64]int64   `json:"bank_balances"`
}

// DebtsFor reports on a budget's loans and the cards that carry a balance.
func DebtsFor(ctx context.Context, b Budget) (Debts, error) {
	loans, err := model.Query[models.Loan]().WhereEq("budget_id", b.Budget.ID).WhereNull("archived_at").OrderBy("id").Get(ctx)
	if err != nil {
		return Debts{}, err
	}
	latest, err := LatestRates(ctx)
	if err != nil {
		return Debts{}, err
	}
	bank, err := linkedBalances(ctx, loans, b.Cards)
	if err != nil {
		return Debts{}, err
	}

	band := ""
	if b.Budget.CreditBand != nil {
		band = *b.Budget.CreditBand
	}
	in := budget.DebtInput{Today: b.Today(ctx), Extra: ptrOr(b.Budget.DebtExtra)}
	for _, m := range b.Members {
		in.Members = append(in.Members, MemberInput(m))
	}
	for _, l := range loans {
		balance := l.Balance
		owed, linked := bank[ptrOr(l.BankAccountID)]
		if linked {
			balance = owed
		}
		term := 0
		if l.TermMonths != nil {
			term = *l.TermMonths
		}
		debt := budget.Debt{
			ID: l.ID, Kind: l.Kind, Name: l.Name, Balance: balance, Rate: budget.Rate(l.Rate), Payment: l.Payment,
			Benchmark: rates.For(l.Kind, band, term, latest), StartedOn: l.StartedOn,
		}
		if l.Kind == budget.DebtPlan {
			debt.Fee = ptrOr(l.Escrow)
			for _, c := range b.Cards {
				if c.DebtPlanID != nil && *c.DebtPlanID == l.ID {
					debt.Enrolled = append(debt.Enrolled, c.Name)
				}
			}
		}
		if bill, ok := billOf(b, l); ok {
			if payments, left, last, ends := SetAsideInput(bill).Remaining(in.Today); ends {
				debt.EndsOn, debt.PaymentsLeft = &last, payments
				// A pay-later plan's payments include its interest, so what's owed today is those
				// payments discounted by its rate; at 0% that's their sum.
				if l.Kind == budget.DebtPayLater && !linked {
					debt.Balance = SetAsideInput(bill).PresentValue(in.Today, budget.Rate(l.Rate))
					debt.ScheduledLeft = left
				}
			}
		}
		if member, ok := paycheckOf(b, l); ok {
			debt.FromPaycheck = true
			debt.Payment = l.Payment * int64(MemberInput(member).Pay.PerYear()) / 12
		}
		in.Debts = append(in.Debts, debt)
	}
	for _, c := range b.Cards {
		// A shared card's balance counts in the budget that pays it.
		if !c.CarriesBalance || c.DebtPlanID != nil || c.BudgetID != b.Budget.ID {
			continue
		}
		balance := ptrOr(c.Balance)
		if owed, ok := bank[ptrOr(c.BankAccountID)]; ok {
			balance = owed
		}
		debt := budget.Debt{ID: c.ID, Kind: budget.DebtCard, Name: c.Name, Balance: balance, Rate: budget.Rate(ptrOr(c.Rate)), Payment: ptrOr(c.Payment)}
		if c.PromoRate != nil && c.PromoEndsOn != nil {
			promo := budget.Rate(*c.PromoRate)
			debt.PromoRate, debt.PromoEnds = &promo, c.PromoEndsOn
		}
		in.Debts = append(in.Debts, debt)
	}

	return Debts{
		Loans: loans, Report: budget.Debts(in), Band: band, Extra: in.Extra, Cards: rates.CardAverage(latest), Notice: Notice, Bank: bank,
	}, nil
}

func billOf(b Budget, l models.Loan) (models.SetAside, bool) {
	for _, s := range b.SetAsides {
		if l.SetAsideID != nil && s.ID == *l.SetAsideID {
			return s, true
		}
	}

	return models.SetAside{}, false
}

func paycheckOf(b Budget, l models.Loan) (models.Member, bool) {
	for _, m := range b.Members {
		if l.MemberID != nil && m.ID == *l.MemberID {
			return m, true
		}
	}

	return models.Member{}, false
}

// linkedBalances are what the linked bank accounts say is owed, by account ID. Banks report what
// is owed on a card or loan as a negative balance.
func linkedBalances(ctx context.Context, loans []models.Loan, cards []models.Card) (map[int64]int64, error) {
	ids := []int64{}
	for _, l := range loans {
		if l.BankAccountID != nil {
			ids = append(ids, *l.BankAccountID)
		}
	}
	for _, c := range cards {
		if c.CarriesBalance && c.BankAccountID != nil {
			ids = append(ids, *c.BankAccountID)
		}
	}
	out := map[int64]int64{}
	if len(ids) == 0 {
		return out, nil
	}

	accounts, err := model.Query[models.BankAccount]().WhereIn("id", ids).Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, a := range accounts {
		out[a.ID] = max(-a.Balance, a.Balance)
	}

	return out, nil
}

func ptrOr[T int64 | int](p *T) T {
	if p == nil {
		return 0
	}

	return *p
}

// LatestRates are the public rates last fetched, by series. Series never fetched are left out,
// and the bundled values stand in for them.
func LatestRates(ctx context.Context) (map[string]rates.Observation, error) {
	rows, err := model.Query[models.RateBenchmark]().Get(ctx)
	if err != nil {
		return nil, err
	}
	out := map[string]rates.Observation{}
	for _, row := range rows {
		out[row.Series] = rates.Observation{Rate: budget.Rate(row.Rate), On: row.ObservedOn}
	}

	return out, nil
}

// RefreshRates fetches the latest public rates. A series that fails keeps its last value.
func RefreshRates(ctx context.Context) error {
	var errs []error
	for _, series := range rates.Series {
		o, err := rates.Fetch(ctx, series)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		now := date.Now(ctx)
		_, err = db.Table("rate_benchmarks").Upsert(ctx, []db.Values{{
			"series": series, "rate": int64(o.Rate), "observed_on": o.On, "created_at": now, "updated_at": now,
		}}, []string{"series"}, []string{"rate", "observed_on", "updated_at"})
		if err != nil {
			errs = append(errs, err)
		}
	}

	return errors.Join(errs...)
}

// RatesDue says whether the public rates are a week old, or were never fetched.
func RatesDue(ctx context.Context) (bool, error) {
	last, err := model.Query[models.RateBenchmark]().OrderByDesc("updated_at").First(ctx)
	if db.IsNotFound(err) {
		return true, nil
	}
	if err != nil {
		return false, err
	}

	return date.Now(ctx).Sub(last.UpdatedAt) > 7*24*time.Hour, nil
}

// AddPayLaterLoan lists a pay-later plan's bill under debts as a 0% pay_later loan, whose balance
// and payments left come from the bill's schedule. A loan that already pays the bill is kept, and
// added reports false.
func AddPayLaterLoan(ctx context.Context, user *models.User, b Budget, bill models.SetAside, servicer string) (models.Loan, bool, error) {
	loan, err := model.Query[models.Loan]().WhereEq("set_aside_id", bill.ID).WhereNull("archived_at").First(ctx)
	if err == nil {
		return loan, false, nil
	}
	if !db.IsNotFound(err) {
		return loan, false, err
	}

	b.SetAsides = append(b.SetAsides, bill)
	_, left, _, _ := SetAsideInput(bill).Remaining(b.Today(ctx))
	d := LoanDetails{Name: bill.Name, Kind: budget.DebtPayLater, Balance: left, Payment: bill.Amount, SetAsideID: &bill.ID, MaturesOn: bill.EndsOn}
	if servicer != "" {
		d.Servicer = &servicer
	}
	loan, err = CreateLoan(ctx, user, b, d, false)

	return loan, err == nil, err
}
