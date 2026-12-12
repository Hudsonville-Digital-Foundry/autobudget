package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"autobudget/actions"
	"autobudget/models"
	"autobudget/tests"
)

func oldAccount(t *testing.T, today date.Date) actions.OldApp {
	t.Helper()
	take := int64(250000)
	notes := "Autopay from checking"

	return actions.OldApp{
		Name:    "Jordan Lee",
		Payroll: &actions.OldPayroll{Frequency: "bi-weekly", NextPayDate: today.AddDays(-30), NetPaycheck: &take},
		Bills: []actions.OldBill{
			{Name: "Mortgage", Amount: 180000, Frequency: "monthly", DueDay: 1, StartDate: today, Notes: &notes},
			{Name: "Water", Amount: 9000, Frequency: "quarterly", DueDay: 6, DueMonths: []int{1, 4, 7, 10}, StartDate: today},
			{Name: "Car insurance", Amount: 72000, Frequency: "semi-annual", DueDay: 20, DueMonths: []int{3, 9}, StartDate: today},
			{Name: "Property tax", Amount: 240000, Frequency: "annual", DueDay: 14, DueMonths: []int{2}, StartDate: today},
			{Name: "Daycare", Amount: 30000, Frequency: "weekly", DueDay: 1, StartDate: today.AddDays(-3)},
		},
		Goals: []actions.OldGoal{
			{Name: "Vacation", Target: 300000, Saved: 100000, PerPaycheck: 50000},
			{Name: "Done already", Target: 1000, Saved: 1000, PerPaycheck: 100},
		},
		Cushion:  &actions.OldCushion{Months: false, Value: 2000},
		Inactive: 1,
	}
}

func TestOldAppImportShowsItsPlanBeforeWriting(t *testing.T) {
	c := tests.New(t)
	user := tests.Household(t, c)
	account, _ := actions.CurrentBudget(c.Context(), user, 0)
	today := date.Today(c.Context())

	report, err := actions.ImportOldApp(c.Context(), account, oldAccount(t, today), false)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Lines) != 8 || !strings.Contains(strings.Join(report.Lines, "\n"), "Paycheck Jordan: biweekly") {
		t.Fatalf("report %q", report.Lines)
	}
	c.AssertDatabaseMissing("members", db.Values{"name": "Jordan"})
	c.AssertDatabaseMissing("set_asides", db.Values{"name": "Mortgage"})
}

func TestOldAppImportCopiesBillsGoalsAndTheBuffer(t *testing.T) {
	c := tests.New(t)
	user := tests.Household(t, c)
	account, _ := actions.CurrentBudget(c.Context(), user, 0)
	today := date.Today(c.Context())

	if _, err := actions.ImportOldApp(c.Context(), account, oldAccount(t, today), true); err != nil {
		t.Fatal(err)
	}

	jordan, err := model.Query[models.Member]().WhereEq("name", "Jordan").First(c.Context())
	if err != nil {
		t.Fatal(err)
	}
	if jordan.Frequency != "biweekly" || jordan.NextPayday.Before(today) || *jordan.TakeHome != 250000 {
		t.Fatalf("paycheck %+v", jordan)
	}
	c.AssertDatabaseHas("deposits", db.Values{"budget_id": account.ID, "member_id": jordan.ID})

	c.AssertDatabaseHas("set_asides", db.Values{"name": "Mortgage", "kind": "bill", "amount": 180000, "every": 1, "unit": "month", "notes": "Autopay from checking"})
	c.AssertDatabaseHas("set_asides", db.Values{"name": "Water", "every": 3, "unit": "month"})
	c.AssertDatabaseHas("set_asides", db.Values{"name": "Car insurance", "every": 6, "unit": "month"})
	c.AssertDatabaseHas("set_asides", db.Values{"name": "Property tax", "every": 1, "unit": "year"})
	c.AssertDatabaseHas("set_asides", db.Values{"name": "Daycare", "every": 1, "unit": "week"})
	c.AssertDatabaseHas("set_asides", db.Values{"name": "Vacation", "kind": "goal", "amount": 200000, "unit": "once"})
	c.AssertDatabaseMissing("set_asides", db.Values{"name": "Done already"})
	c.AssertDatabaseHas("budgets", db.Values{"id": account.ID, "cushion": 200000})

	for _, s := range []string{"Mortgage", "Water", "Property tax", "Daycare"} {
		setAside, _ := model.Query[models.SetAside]().WhereEq("name", s).First(c.Context())
		if setAside.NextDue.Before(today) {
			t.Errorf("%s is next due %s, in the past", s, setAside.NextDue)
		}
	}
	water, _ := model.Query[models.SetAside]().WhereEq("name", "Water").First(c.Context())
	if water.NextDue.Day != 6 || int(water.NextDue.Month)%3 != 1 {
		t.Errorf("water is next due %s, want the 6th of Jan, Apr, Jul, or Oct", water.NextDue)
	}

	// Vacation's $2,000 left at the old $500 a paycheck takes four paychecks.
	vacation, _ := model.Query[models.SetAside]().WhereEq("name", "Vacation").First(c.Context())
	if want := jordan.NextPayday.AddDays(42); vacation.NextDue != want {
		t.Errorf("vacation is due %s, want %s", vacation.NextDue, want)
	}

	// A second run adds nothing.
	report, err := actions.ImportOldApp(c.Context(), account, oldAccount(t, today), true)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Lines) != 1 || !strings.HasPrefix(report.Lines[0], "Cushion") {
		t.Fatalf("second run did %q", report.Lines)
	}
}

func TestOldAppImportKeepsAMonthsBufferAsAutomatic(t *testing.T) {
	c := tests.New(t)
	user := tests.Household(t, c)
	account, _ := actions.CurrentBudget(c.Context(), user, 0)
	old := oldAccount(t, date.Today(c.Context()))
	old.Cushion = &actions.OldCushion{Months: true, Value: 1}

	if _, err := actions.ImportOldApp(c.Context(), account, old, true); err != nil {
		t.Fatal(err)
	}
	c.AssertDatabaseHas("budgets", db.Values{"id": account.ID, "cushion": nil})
}

func TestOldAppImportLeavesOutBillsWithNoAmount(t *testing.T) {
	c := tests.New(t)
	user := tests.Household(t, c)
	account, _ := actions.CurrentBudget(c.Context(), user, 0)
	today := date.Today(c.Context())
	old := oldAccount(t, today)
	old.Bills = append(old.Bills, actions.OldBill{Name: "Password manager", Amount: 0, Frequency: "annual", DueDay: 1, DueMonths: []int{1}, StartDate: today})

	report, err := actions.ImportOldApp(c.Context(), account, old, true)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(report.Skipped, "\n"), "Password manager: no amount") {
		t.Fatalf("skipped %q", report.Skipped)
	}
	c.AssertDatabaseHas("set_asides", db.Values{"name": "Mortgage"})
	c.AssertDatabaseMissing("set_asides", db.Values{"name": "Password manager"})
}

func TestOldAppIsReadFromItsPostgresTables(t *testing.T) {
	c := tests.New(t)
	if db.From(c.Context()).Dialect() == db.SQLite {
		t.Skip("the old app ran on PostgreSQL")
	}
	ctx := c.Context()
	for _, statement := range []string{
		`create type bill_frequency as enum ('weekly', 'bi-weekly', 'semi-monthly', 'monthly', 'quarterly', 'semi-annual', 'annual')`,
		`create type payroll_frequency as enum ('weekly', 'bi-weekly', 'semi-monthly', 'monthly')`,
		`create type buffer_goal_type as enum ('flat', 'months')`,
		`create table "user" (id text primary key, name text not null, email text not null)`,
		`create table payroll_settings (id text primary key, user_id text not null, frequency payroll_frequency not null, next_pay_date date not null, net_paycheck numeric(10,2), dd_round_up integer default 0 not null)`,
		`create table bills (id text primary key, user_id text not null, name text not null, amount numeric(10,2) not null, frequency bill_frequency not null, due_day integer not null, due_months integer[], start_date date not null, notes text, is_active boolean default true not null, is_draft boolean default false not null, created_at timestamp default now() not null)`,
		`create table savings_goals (id text primary key, user_id text not null, name text not null, target_amount numeric(10,2) not null, current_balance numeric(10,2) default 0 not null, contribution_per_paycheck numeric(10,2) not null, created_at timestamp default now() not null)`,
		`create table buffer_goals (id text primary key, user_id text not null, goal_type buffer_goal_type not null, goal_value numeric(10,2) not null)`,
		`insert into "user" values ('u1', 'Jordan Lee', 'Jordan@Example.test')`,
		`insert into payroll_settings values ('p1', 'u1', 'semi-monthly', '2026-04-15', 2500.00, 0)`,
		`insert into bills (id, user_id, name, amount, frequency, due_day, due_months, start_date) values ('b1', 'u1', 'Water', 90.00, 'quarterly', 6, '{1,4,7,10}', '2026-01-01')`,
		`insert into bills (id, user_id, name, amount, frequency, due_day, start_date, is_draft) values ('b2', 'u1', 'Draft', 5.00, 'monthly', 1, '2026-01-01', true)`,
		`insert into savings_goals values ('g1', 'u1', 'Vacation', 3000.00, 1000.00, 500.00)`,
		`insert into buffer_goals values ('f1', 'u1', 'months', 2.00)`,
	} {
		if _, err := db.Exec(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}

	old, err := actions.ReadOldApp(ctx, "jordan@example.test")
	if err != nil {
		t.Fatal(err)
	}
	if old.Name != "Jordan Lee" || old.Payroll.Frequency != "semi-monthly" || *old.Payroll.NetPaycheck != 250000 || old.Inactive != 1 {
		t.Fatalf("read %+v", old)
	}
	if len(old.Bills) != 1 || old.Bills[0].Amount != 9000 || len(old.Bills[0].DueMonths) != 4 {
		t.Fatalf("bills %+v", old.Bills)
	}
	if len(old.Goals) != 1 || old.Goals[0].Saved != 100000 || !old.Cushion.Months || old.Cushion.Value != 2 {
		t.Fatalf("goals %+v cushion %+v", old.Goals, old.Cushion)
	}

	if _, err := actions.ReadOldApp(ctx, "nobody@example.test"); err != actions.ErrNoOldAccount {
		t.Fatalf("an unknown email gave %v", err)
	}
}
