package feature_test

import (
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"autobudget/actions"
	"autobudget/tests"
)

// payroll adds a posted deposit to a bank account, as bank sync would.
func payroll(t *testing.T, c *laraveltest.Client, accountID int64, id string, on date.Date, amount int64) {
	t.Helper()
	now := date.Now(c.Context())
	err := db.Table("bank_transactions").Insert(c.Context(), db.Values{
		"bank_account_id": accountID, "remote_id": id, "posted_on": on, "amount": amount, "description": "ACME PAYROLL PPD",
		"pending": false, "created_at": now, "updated_at": now,
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestAVariablePaycheckLearnsItsRangeFromTheBank(t *testing.T) {
	c := tests.New(t)
	newFakeBridge(c)
	user := tests.Household(t, c)
	account := connectBank(t, c, user)
	sam := tests.Members(t, c, user)[0]
	today := date.Today(c.Context())

	// Earlier checks, one of them split across two deposits on the same day.
	payroll(t, c, account.ID, "p1", today.AddDays(-14), 98000)
	payroll(t, c, account.ID, "p2", today.AddDays(-28), 60000)
	payroll(t, c, account.ID, "p2b", today.AddDays(-28), 50000)
	payroll(t, c, account.ID, "p3", today.AddDays(-42), 62000)
	payroll(t, c, account.ID, "p4", today.AddDays(-56), 125000)
	payroll(t, c, account.ID, "p6", today.AddDays(-70), 115000)

	c.ActingAs(user).From("/settings").PutJSON("/members/"+itoa(sam.ID), map[string]any{
		"name": "Sam", "frequency": "biweekly", "next_payday": sam.NextPayday.String(), "variable_pay": true, "pay_match": "acme payroll",
	}).AssertRedirectBack()
	c.AssertDatabaseHas("members", db.Values{"id": sam.ID, "variable_pay": true, "pay_match": "acme payroll", "pay_match_user_id": user.ID})
	c.AssertDatabaseHas("pay_records", db.Values{"member_id": sam.ID, "paid_on": today.AddDays(-28), "amount": 110000, "source": "bank"})
	c.AssertDatabaseCount("pay_records", 6)

	// Six checks, with today's $1,200 from the bank: the second lowest, $980, is the safe take-home.
	page := tests.Page(c.ActingAs(user).Get("/settings"), "Settings/Household")
	if safe := page.Prop[float64]("pay_ranges." + itoa(sam.ID) + ".safe"); safe != 98000 {
		t.Fatalf("safe = %v, want 98000", safe)
	}
	if low := page.Prop[float64]("pay_ranges." + itoa(sam.ID) + ".low"); low != 62000 {
		t.Fatalf("low = %v, want 62000", low)
	}

	// A check someone enters wins over what the bank says for that payday.
	lastPayday := sam.NextPayday.AddDays(-14)
	c.ActingAs(user).From("/").PostJSON("/check-ins", map[string]any{
		"balance": "800", "pay": []map[string]any{{"member_id": sam.ID, "amount": "1012.34"}},
	}).AssertRedirectBack()
	c.AssertDatabaseHas("pay_records", db.Values{"member_id": sam.ID, "paid_on": lastPayday, "amount": 101234, "source": "person", "user_id": user.ID})

	payroll(t, c, account.ID, "p5", lastPayday, 99900)
	conn, err := actions.FindBankConnection(c.Context(), user, account.BankConnectionID)
	if err != nil {
		t.Fatal(err)
	}
	if err := actions.SyncBank(c.Context(), &conn); err != nil {
		t.Fatal(err)
	}
	c.AssertDatabaseHas("pay_records", db.Values{"member_id": sam.ID, "paid_on": lastPayday, "amount": 101234, "source": "person"})

	// Changing what to match forgets what the old match found, and keeps what people entered.
	c.ActingAs(user).From("/settings").PutJSON("/members/"+itoa(sam.ID), map[string]any{
		"name": "Sam", "frequency": "biweekly", "next_payday": sam.NextPayday.String(), "variable_pay": true, "pay_match": "nothing like it",
	}).AssertRedirectBack()
	c.AssertDatabaseCount("pay_records", 1)
}

func TestAPaycheckCheckInNeedsAPaycheckInTheBudget(t *testing.T) {
	c := tests.New(t)
	user := tests.Household(t, c)

	c.ActingAs(user).From("/").PostJSON("/check-ins", map[string]any{
		"balance": "800", "pay": []map[string]any{{"member_id": 999999, "amount": "1000"}},
	}).AssertInvalid("pay")
	c.AssertDatabaseCount("pay_records", 0)
}

func TestAFixedBillsAmountKeepsTheSplitSteady(t *testing.T) {
	c := tests.New(t)
	user := tests.Household(t, c)
	today := date.Today(c.Context())
	sam := tests.Members(t, c, user)[0]
	b, _ := actions.CurrentBudget(c.Context(), user, 0)

	c.ActingAs(user).From("/settings").PostJSON("/members", map[string]any{
		"name": "Alex", "frequency": "biweekly", "next_payday": today.AddDays(2).String(), "variable_pay": true,
	}).AssertRedirectBack()
	alex := tests.Members(t, c, user)[1]

	// $14,400 of rent a year. Alex puts a fixed $200 a check ($5,200 a year) toward it, and Sam's
	// paycheck covers the other $9,200, $353.85 a check.
	c.ActingAs(user).From("/settings").PutJSON("/budgets/"+itoa(b.ID), map[string]any{
		"name": b.Name, "deposits": []map[string]any{{"member_id": sam.ID}, {"member_id": alex.ID, "fixed": "200"}},
	}).AssertRedirectBack()
	c.AssertDatabaseHas("deposits", db.Values{"budget_id": b.ID, "member_id": alex.ID, "fixed": 20000})

	page := tests.Page(c.ActingAs(user).Get("/settings"), "Settings/Household")
	if steady := page.Prop[float64]("steady." + itoa(alex.ID)); steady != 20000 {
		t.Fatalf("Alex's steady = %v, want 20000", steady)
	}
	if steady := page.Prop[float64]("steady." + itoa(sam.ID)); steady != 35385 {
		t.Fatalf("Sam's steady = %v, want 35385", steady)
	}

	// With no cushion, Alex's varying pay suggests one of Sam's larger transfers, rounded up.
	c.ActingAs(user).From("/settings").PutJSON("/cushion", map[string]any{"automatic": false, "amount": "0"}).AssertRedirectBack()
	home := tests.Page(c.ActingAs(user).Get("/"), "Home")
	if hint := home.Prop[float64]("plan.cushion_hint"); hint != 20000 {
		t.Fatalf("cushion hint = %v, want 20000", hint)
	}
}

func TestClaudeSeesAVariablePaychecksRange(t *testing.T) {
	c := tests.New(t)
	user := tests.Household(t, c)
	token := personalToken(t, c, user)
	sam := tests.Members(t, c, user)[0]

	updated := call(c, token, "members_update", map[string]any{"member_id": sam.ID, "variable_pay": true})
	if updated["isError"] != false {
		t.Fatalf("members_update failed: %v", updated)
	}
	today := date.Today(c.Context())
	for i, amount := range []string{"900", "1100", "1000"} {
		on := today.AddDays(-14 * i)
		recorded := call(c, token, "checkins_record", map[string]any{
			"balance": "800", "on": on.String(), "paychecks": []map[string]any{{"member_id": sam.ID, "amount": amount}},
		})
		if recorded["isError"] != false {
			t.Fatalf("checkins_record failed: %v", recorded)
		}
	}

	history := call(c, token, "members_pay_history", map[string]any{"member_id": sam.ID})["structuredContent"].(map[string]any)
	r := history["range"].(map[string]any)
	if r["checks"] != float64(3) || r["typical"] != "1000.00" || r["safe_take_home"] != "900.00" {
		t.Fatalf("range = %v", r)
	}

	listed := call(c, token, "members_list", nil)["structuredContent"].(map[string]any)["members"].([]any)
	if listed[0].(map[string]any)["pay_range"] == nil {
		t.Fatalf("members_list has no pay_range: %v", listed[0])
	}
}
