package feature_test

import (
	"math"
	"strconv"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"autobudget/actions"
	"autobudget/models"
	"autobudget/tests"
)

func TestClaudeSetsUpAPayLaterPlanFromItsSchedule(t *testing.T) {
	c := tests.New(t)
	user := tests.Household(t, c)
	token := personalToken(t, c, user)

	today := date.Today(c.Context())
	first := today.AddDays(5)
	payments := []map[string]any{{"date": today.AddDays(-26).String(), "amount": "209.65"}}
	for i := range 3 {
		payments = append(payments, map[string]any{"date": first.AddMonths(i).String(), "amount": "209.65"})
	}
	last := first.AddMonths(3)
	payments = append(payments, map[string]any{"date": last.String(), "amount": "89.05"})

	preview := call(c, token, "setasides_from_schedule", map[string]any{"name": "eBay (Affirm)", "payments": payments})
	if preview["isError"] != false {
		t.Fatalf("preview failed: %v", preview)
	}
	out := preview["structuredContent"].(map[string]any)
	bill := out["bill"].(map[string]any)
	if out["saved"] != false || out["already_paid_left_out"] != float64(1) || bill["amount"] != "209.65" || bill["final_amount"] != "89.05" ||
		bill["ends_on"] != last.String() || bill["next_due"] != first.String() || bill["unit"] != "month" {
		t.Fatalf("preview = %v", out)
	}
	c.AssertDatabaseMissing("set_asides", db.Values{"name": "eBay (Affirm)"})

	saved := call(c, token, "setasides_from_schedule", map[string]any{
		"name": "eBay (Affirm)", "payments": payments, "save": true, "add_to_debts": true, "servicer": "Affirm",
	})["structuredContent"].(map[string]any)
	if saved["saved"] != true || saved["loan_added"] != true {
		t.Fatalf("save = %v", saved)
	}
	c.AssertDatabaseHas("set_asides", db.Values{"name": "eBay (Affirm)", "amount": 20965, "final_amount": 8905, "ends_on": last})
	c.AssertDatabaseHas("loans", db.Values{"name": "eBay (Affirm)", "kind": "pay_later", "rate": 0, "payment": 20965})

	report := call(c, token, "debts_report", map[string]any{})["structuredContent"].(map[string]any)
	debt := report["debts"].([]any)[0].(map[string]any)
	if debt["balance"] != "718.00" || debt["payments_left"] != float64(4) || debt["paid_off_on"] != last.String() {
		t.Errorf("pay-later debt = %v", debt)
	}

	// With an APR, the balance is the payments discounted by it, and the interest is what's left over.
	call(c, token, "loans_update", map[string]any{"loan_id": debt["id"], "rate": "36"})
	report = call(c, token, "debts_report", map[string]any{})["structuredContent"].(map[string]any)
	debt = report["debts"].([]any)[0].(map[string]any)
	if debt["balance"] == "718.00" || debt["balance"].(string) < "660" || debt["balance"].(string) > "690" {
		t.Errorf("pay-later balance at 36%% = %v, want about $675", debt["balance"])
	}
	balance, _ := strconv.ParseFloat(debt["balance"].(string), 64)
	interest, _ := strconv.ParseFloat(debt["interest_left"].(string), 64)
	if math.Abs(balance+interest-718) > 0.005 {
		t.Errorf("balance %v plus interest left %v should be the $718 of payments", balance, interest)
	}

	forecast := call(c, token, "budget_forecast", map[string]any{})["structuredContent"].(map[string]any)
	drops := forecast["steady_drops"].([]any)
	if len(drops) != 1 || drops[0].(map[string]any)["from_day"] != last.AddDays(1).String() {
		t.Errorf("steady_drops = %v", drops)
	}

	uneven := append(payments[1:3:3], map[string]any{"date": first.AddMonths(2).AddDays(3).String(), "amount": "209.65"})
	if result := call(c, token, "setasides_from_schedule", map[string]any{"name": "Odd", "payments": uneven}); result["isError"] != true {
		t.Errorf("a schedule that doesn't repeat evenly should fail: %v", result)
	}
}

func TestABillCanEndAfterSomePayments(t *testing.T) {
	c := tests.New(t)
	user := tests.Household(t, c)
	today := date.Today(c.Context())
	next := today.AddDays(3)

	c.ActingAs(user).From("/set-asides").PostJSON("/set-asides", map[string]any{
		"name": "Sweetwater", "kind": "bill", "amount": "50", "every": 1, "unit": "month", "next_due": next.String(),
		"payments_left": 4, "final_amount": "20",
	}).AssertRedirect("/set-asides")
	c.AssertDatabaseHas("set_asides", db.Values{"name": "Sweetwater", "ends_on": next.AddMonths(3), "final_amount": 2000})

	c.ActingAs(user).From("/set-asides").PostJSON("/set-asides", map[string]any{
		"name": "Backwards", "kind": "bill", "amount": "50", "every": 1, "unit": "month", "next_due": next.String(),
		"ends_on": today.String(),
	}).AssertInvalid("ends_on")
}

func TestFinishedPlansArchiveThemselves(t *testing.T) {
	c := tests.New(t)
	user := tests.Household(t, c)
	account, err := actions.CurrentBudget(c.Context(), user, 0)
	if err != nil {
		t.Fatal(err)
	}
	b, err := actions.LoadBudget(c.Context(), account)
	if err != nil {
		t.Fatal(err)
	}

	today := date.Today(c.Context())
	ended := today.AddDays(-2)
	done, err := actions.CreateSetAside(c.Context(), b, actions.SetAsideDetails{
		Name: "Staples", Kind: models.Bill, Amount: 3000, Every: 1, Unit: "month", NextDue: ended.AddMonths(-2), EndsOn: &ended,
	})
	if err != nil {
		t.Fatal(err)
	}
	later := today.AddMonths(2)
	going, err := actions.CreateSetAside(c.Context(), b, actions.SetAsideDetails{
		Name: "Great Wolf", Kind: models.Bill, Amount: 9000, Every: 1, Unit: "month", NextDue: today.AddDays(1), EndsOn: &later,
	})
	if err != nil {
		t.Fatal(err)
	}
	b.SetAsides = append(b.SetAsides, done, going)
	loan, _, err := actions.AddPayLaterLoan(c.Context(), user, b, done, "Affirm")
	if err != nil {
		t.Fatal(err)
	}

	archived, err := actions.ArchiveEndedSetAsides(c.Context())
	if err != nil || archived != 1 {
		t.Fatalf("ArchiveEndedSetAsides() = %d, %v; want 1", archived, err)
	}
	c.AssertDatabaseMissing("set_asides", db.Values{"id": done.ID, "archived_at": nil})
	c.AssertDatabaseMissing("loans", db.Values{"id": loan.ID, "archived_at": nil})
	c.AssertDatabaseHas("set_asides", db.Values{"id": going.ID, "archived_at": nil})
}

func TestA401kLoanComesOutOfThePaycheck(t *testing.T) {
	c := tests.New(t)
	user := tests.Household(t, c)
	member := tests.Members(t, c, user)[0]

	c.ActingAs(user).From("/debts").PostJSON("/loans", map[string]any{
		"name": "401(k) loan", "kind": "retirement", "rate": "8.5", "balance": "6000", "payment": "100", "member_id": member.ID, "add_bill": true, "due_day": 1,
	}).AssertRedirectBack()
	loan, err := model.Query[models.Loan]().WhereEq("name", "401(k) loan").First(c.Context())
	if err != nil {
		t.Fatal(err)
	}
	if loan.MemberID == nil || loan.SetAsideID != nil {
		t.Fatalf("loan = %+v, want it on the paycheck with no bill", loan)
	}
	c.AssertDatabaseMissing("set_asides", db.Values{"name": "401(k) loan"})

	page := tests.Page(c.ActingAs(user).Get("/debts"), "Debts/Index")
	// $100 every two weeks is $216.66 a month.
	if got := page.Prop[float64]("debts.report.debts.0.payment"); got != 21666 {
		t.Errorf("monthly payment = %v, want 21666", got)
	}
	if page.Prop[bool]("debts.report.debts.0.from_paycheck") != true {
		t.Error("the debt should say it comes out of the paycheck")
	}

	c.ActingAs(user).From("/debts").PostJSON("/loans", map[string]any{
		"name": "Both", "kind": "retirement", "rate": "8.5", "balance": "6000", "payment": "100", "member_id": member.ID,
		"set_aside_id": tests.SetAsides(t, c, user)[0].ID,
	}).AssertInvalid("set_aside_id")
}
