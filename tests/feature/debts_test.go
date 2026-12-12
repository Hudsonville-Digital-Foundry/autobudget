package feature_test

import (
	"fmt"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/model"

	"autobudget/actions"
	"autobudget/commands"
	"autobudget/models"
	"autobudget/tests"
)

func insightKinds(insights []map[string]any) []string {
	kinds := []string{}
	for _, insight := range insights {
		kinds = append(kinds, insight["kind"].(string))
	}

	return kinds
}

func TestLoansShowInsightsAndPayTheirBill(t *testing.T) {
	c := tests.New(t)
	user := tests.Household(t, c)

	c.ActingAs(user).From("/debts").PutJSON("/debt-settings", map[string]any{"credit_band": "good", "extra": "100"}).AssertRedirectBack()
	c.AssertDatabaseHas("budgets", db.Values{"household_id": user.HouseholdID, "credit_band": "good", "debt_extra": 10000})

	c.ActingAs(user).From("/debts").PostJSON("/loans", map[string]any{
		"name": "Car loan", "kind": "auto_used", "servicer": "Big Auto Finance", "rate": "14.9", "balance": "18000",
		"payment": "450", "due_day": 12, "term_months": 60, "add_bill": true,
	}).AssertRedirectBack()
	loan, err := model.Query[models.Loan]().WhereEq("name", "Car loan").First(c.Context())
	if err != nil {
		t.Fatal(err)
	}
	if loan.Rate != 14_900 || loan.Balance != 18_000_00 || loan.SetAsideID == nil {
		t.Fatalf("loan = %+v", loan)
	}
	c.AssertDatabaseHas("set_asides", db.Values{"id": *loan.SetAsideID, "name": "Car loan", "kind": "bill", "amount": 45000, "unit": "month"})

	page := tests.Page(c.ActingAs(user).Get("/debts"), "Debts/Index")
	insights := page.Prop[[]map[string]any]("debts.report.insights")
	if kinds := insightKinds(insights); len(kinds) != 1 || kinds[0] != "rate_high" {
		t.Fatalf("insights = %v", insights)
	}
	detail := insights[0]["detail"].(string)
	if !strings.Contains(detail, "over the 8.81% typical for good credit (Experian") || strings.Contains(detail, "—") {
		t.Errorf("detail = %s", detail)
	}
	if !strings.Contains(page.Prop[string]("debts.notice"), "isn't a financial advisor") {
		t.Error("the page needs the notice")
	}

	// Changing the payment changes the bill that pays it.
	c.ActingAs(user).From("/debts").PutJSON("/loans/"+itoa(loan.ID), map[string]any{
		"name": "Car loan", "kind": "auto_used", "rate": "14.9", "balance": "17600", "payment": "500", "due_day": 12, "set_aside_id": *loan.SetAsideID,
	}).AssertRedirectBack()
	c.AssertDatabaseHas("set_asides", db.Values{"id": *loan.SetAsideID, "amount": 50000})

	// A card that carries a balance joins the payoff plan.
	c.ActingAs(user).From("/debts").PostJSON("/cards", map[string]any{
		"name": "Visa", "close_day": 20, "due_day": 15, "rewards": "2% cash back", "rate": "27.24",
		"carries_balance": true, "balance": "3000", "payment": "150",
	}).AssertRedirectBack()
	page = tests.Page(c.ActingAs(user).Get("/debts"), "Debts/Index")
	kinds := insightKinds(page.Prop[[]map[string]any]("debts.report.insights"))
	for _, want := range []string{"rate_high", "card_interest", "payoff_order"} {
		if !strings.Contains(strings.Join(kinds, ","), want) {
			t.Errorf("insights %v lack %s", kinds, want)
		}
	}
	if payoffs := page.Prop[[]map[string]any]("debts.report.payoffs"); len(payoffs) != 3 {
		t.Errorf("payoffs = %v", payoffs)
	}

	c.ActingAs(user).From("/debts").PostJSON("/cards", map[string]any{"name": "Amex", "close_day": 20, "due_day": 15, "carries_balance": true}).
		AssertInvalid("rate")
	c.ActingAs(user).From("/debts").PostJSON("/loans", map[string]any{"name": "Boat", "kind": "boat", "rate": "5", "balance": "1", "payment": "1"}).
		AssertInvalid("kind")
	c.ActingAs(user).From("/debts").PutJSON("/debt-settings", map[string]any{"credit_band": "perfect"}).AssertInvalid("credit_band")

	c.ActingAs(user).From("/debts").Delete("/loans/" + itoa(loan.ID)).AssertRedirectBack()
	c.AssertDatabaseMissing("loans", db.Values{"id": loan.ID, "archived_at": nil})

	// Someone in another household can't see or change it.
	other, err := createLogin(c)
	if err != nil {
		t.Fatal(err)
	}
	c.ActingAs(other).PutJSON("/loans/"+itoa(loan.ID), map[string]any{"name": "Mine", "kind": "other", "rate": "1", "balance": "1", "payment": "1"}).AssertNotFound()
}

func TestALinkedBankAccountKeepsALoanBalanceCurrent(t *testing.T) {
	c := tests.New(t)
	user := tests.Household(t, c)
	bank := newFakeBridge(c)
	_ = bank
	account := connectBank(t, c, user)
	if _, err := db.Table("bank_accounts").WhereEq("id", account.ID).Update(c.Context(), db.Values{"balance": -12_345_00}); err != nil {
		t.Fatal(err)
	}

	c.ActingAs(user).From("/debts").PostJSON("/loans", map[string]any{
		"name": "Mortgage", "kind": "mortgage", "rate": "6.5", "balance": "200000", "payment": "1400", "bank_account_id": account.ID,
	}).AssertRedirectBack()
	page := tests.Page(c.ActingAs(user).Get("/debts"), "Debts/Index")
	if got := page.Prop[float64]("debts.report.debts.0.balance"); got != 12_345_00 {
		t.Errorf("balance = %v, want the bank's 1234500", got)
	}

	// Only the login that connected the bank can link its accounts.
	spouse, err := actions.CreateLogin(c.Context(), user.HouseholdID, "Alex", "alex@autobudget.test", "password")
	if err != nil {
		t.Fatal(err)
	}
	c.ActingAs(&spouse).From("/debts").PostJSON("/loans", map[string]any{
		"name": "Car", "kind": "auto_new", "rate": "5", "balance": "100", "payment": "10", "bank_account_id": account.ID,
	}).AssertInvalid("bank_account_id")
}

func TestClaudeReportsOnDebts(t *testing.T) {
	c := tests.New(t)
	user := tests.Household(t, c)
	token := personalToken(t, c, user)

	created := call(c, token, "loans_create", map[string]any{
		"name": "Truck", "kind": "auto_new", "rate": 11.5, "balance": "32000", "payment": "700", "term_months": 72,
	})
	if created["isError"] != false {
		t.Fatalf("loans_create failed: %v", created)
	}
	loanID := created["structuredContent"].(map[string]any)["id"]

	call(c, token, "debts_update_settings", map[string]any{"credit_band": "excellent"})
	call(c, token, "loans_update", map[string]any{"loan_id": loanID, "servicer": "First Bank", "balance": "31500"})
	c.AssertDatabaseHas("loans", db.Values{"id": loanID, "servicer": "First Bank", "balance": 3150000, "rate": 11500})

	card := call(c, token, "cards_create", map[string]any{"name": "Discover", "close_day": 3, "due_day": 28})["structuredContent"].(map[string]any)
	updated := call(c, token, "cards_update", map[string]any{
		"card_id": card["id"], "carries_balance": true, "rate": "25.99", "balance": "1800", "payment": "120",
		"promo_rate": "0", "promo_ends_on": c.Now().AddDate(0, 2, 0).Format("2006-01-02"),
	})
	if updated["isError"] != false {
		t.Fatalf("cards_update failed: %v", updated)
	}

	report := call(c, token, "debts_report", nil)["structuredContent"].(map[string]any)
	if !strings.Contains(report["notice"].(string), "financial advisor") || report["credit_band"] != "excellent" {
		t.Fatalf("report = %v", report)
	}
	kinds := []string{}
	for _, insight := range report["insights"].([]any) {
		kinds = append(kinds, insight.(map[string]any)["kind"].(string))
	}
	for _, want := range []string{"rate_high", "promo_ending", "payoff_order"} {
		if !strings.Contains(strings.Join(kinds, ","), want) {
			t.Errorf("insights %v lack %s", kinds, want)
		}
	}

	listed := call(c, token, "loans_list", nil)["structuredContent"].(map[string]any)["loans"].([]any)
	if len(listed) != 1 || listed[0].(map[string]any)["months_left"] == float64(0) {
		t.Fatalf("loans_list = %v", listed)
	}

	call(c, token, "cards_update", map[string]any{"card_id": card["id"], "promo_rate": nil, "promo_ends_on": nil})
	c.AssertDatabaseHas("cards", db.Values{"id": card["id"], "promo_rate": nil, "rate": 25990})
	call(c, token, "loans_archive", map[string]any{"loan_id": loanID})
	c.AssertDatabaseMissing("loans", db.Values{"id": loanID, "archived_at": nil})
}

func TestRatesRefreshFromFRED(t *testing.T) {
	c := tests.New(t)
	fred := httpclienttest.New(c).
		Respond("https://fred.stlouisfed.org/graph/fredgraph.csv?id=MORTGAGE30US", httpclienttest.Text("observation_date,MORTGAGE30US\n2027-01-07,6.91\n")).
		Respond("https://fred.stlouisfed.org/*", httpclienttest.Text("observation_date,X\n2027-01-01,9.5\n2027-02-01,\n")).
		PreventStrayRequests()

	c.Command("rates:refresh").AssertSuccessful()
	fred.AssertSentCount(4)
	c.AssertDatabaseHas("rate_benchmarks", db.Values{"series": "MORTGAGE30US", "rate": 6910})
	c.AssertDatabaseHas("rate_benchmarks", db.Values{"series": "TERMCBCCINTNS", "rate": 9500})

	// Fetched this week, so the tick waits; and with benchmarks off it never fetches.
	if err := commands.RefreshDueRates(c.Context()); err != nil {
		t.Fatal(err)
	}
	fred.AssertSentCount(4)
}

func TestLinkingAMortgageKeepsItsEscrowInTheBill(t *testing.T) {
	c := tests.New(t)
	user := tests.Household(t, c)
	token := personalToken(t, c, user)

	bill := call(c, token, "setasides_create", map[string]any{
		"name": "Mortgage", "kind": "bill", "amount": "3173.89", "every": 1, "unit": "month",
		"next_due": c.Now().AddDate(0, 0, 10).Format("2006-01-02"),
	})["structuredContent"].(map[string]any)
	billID := bill["id"]

	created := call(c, token, "loans_create", map[string]any{
		"name": "Mortgage", "kind": "mortgage", "rate": "6.125", "balance": "354971.18", "payment": "2256.59", "set_aside_id": billID,
	})
	if created["isError"] != false {
		t.Fatalf("loans_create failed: %v", created)
	}
	loanID := created["structuredContent"].(map[string]any)["id"]
	c.AssertDatabaseHas("loans", db.Values{"id": loanID, "payment": 225659, "escrow": 91730})
	c.AssertDatabaseHas("set_asides", db.Values{"id": billID, "amount": 317389})

	// A new payment keeps the escrow in the bill, and so does a new escrow amount.
	call(c, token, "loans_update", map[string]any{"loan_id": loanID, "payment": "2300"})
	c.AssertDatabaseHas("set_asides", db.Values{"id": billID, "amount": 321730})
	call(c, token, "loans_update", map[string]any{"loan_id": loanID, "escrow": "950"})
	c.AssertDatabaseHas("set_asides", db.Values{"id": billID, "amount": 325000})

	listed := call(c, token, "loans_list", nil)["structuredContent"].(map[string]any)["loans"].([]any)
	if loan := listed[0].(map[string]any); loan["escrow"] != "950.00" || loan["payment"] != "2300.00" {
		t.Fatalf("loans_list = %v", loan)
	}

	// Adding a bill from the loan page puts the payment and escrow in it.
	c.ActingAs(user).From("/debts").PostJSON("/loans", map[string]any{
		"name": "Second home", "kind": "mortgage", "rate": "6.5", "balance": "200000", "payment": "1400", "escrow": "350.50",
		"due_day": 1, "add_bill": true,
	}).AssertRedirectBack()
	second, err := model.Query[models.Loan]().WhereEq("name", "Second home").First(c.Context())
	if err != nil {
		t.Fatal(err)
	}
	c.AssertDatabaseHas("set_asides", db.Values{"id": *second.SetAsideID, "amount": 175050})
	c.ActingAs(user).From("/debts").PostJSON("/loans", map[string]any{
		"name": "Bad", "kind": "mortgage", "rate": "6.5", "balance": "1", "payment": "1", "escrow": "-5",
	}).AssertInvalid("escrow")
}

func TestADebtManagementPlanHoldsItsCards(t *testing.T) {
	c := tests.New(t)
	user := tests.Household(t, c)
	token := personalToken(t, c, user)
	today := c.Now()

	bill := call(c, token, "setasides_create", map[string]any{
		"name": "Card plan", "kind": "bill", "amount": "300", "every": 2, "unit": "week", "next_due": today.AddDate(0, 0, 5).Format("2006-01-02"),
	})["structuredContent"].(map[string]any)
	created := call(c, token, "loans_create", map[string]any{
		"name": "Card plan", "kind": "debt_plan", "rate": "8", "balance": "9000", "escrow": "25", "set_aside_id": bill["id"],
		"started_on": today.AddDate(0, -3, 0).Format("2006-01-02"), "matures_on": today.AddDate(4, 0, 0).Format("2006-01-02"),
	})
	if created["isError"] != false {
		t.Fatalf("loans_create failed: %v", created)
	}
	planID := created["structuredContent"].(map[string]any)["id"]
	// $300 every other week is $650 a month, less the $25 fee.
	c.AssertDatabaseHas("loans", db.Values{"id": planID, "payment": 62500, "escrow": 2500})
	c.AssertDatabaseHas("set_asides", db.Values{"id": bill["id"], "amount": 30000})

	card := call(c, token, "cards_create", map[string]any{
		"name": "Store card", "close_day": 3, "due_day": 28, "carries_balance": true, "rate": "29.99", "balance": "2000", "payment": "80",
	})["structuredContent"].(map[string]any)
	gym := call(c, token, "setasides_create", map[string]any{
		"name": "Gym", "amount": "40", "next_due": today.AddDate(0, 0, 9).Format("2006-01-02"), "card_id": card["id"],
	})["structuredContent"].(map[string]any)

	refused := call(c, token, "cards_update", map[string]any{"card_id": card["id"], "debt_plan_id": planID})
	if refused["isError"] != true || !strings.Contains(refused["content"].([]any)[0].(map[string]any)["text"].(string), "move the bills") {
		t.Fatalf("enrolling a card with bills on it = %v", refused)
	}
	call(c, token, "setasides_update", map[string]any{"set_aside_id": gym["id"], "card_id": 0})
	enrolled := call(c, token, "cards_update", map[string]any{"card_id": card["id"], "debt_plan_id": planID})
	if enrolled["isError"] != false {
		t.Fatalf("cards_update failed: %v", enrolled)
	}

	report := call(c, token, "debts_report", nil)["structuredContent"].(map[string]any)
	debts := report["debts"].([]any)
	if len(debts) != 1 {
		t.Fatalf("the enrolled card's balance counts once, in the plan: %v", debts)
	}
	plan := debts[0].(map[string]any)
	if plan["fee"] != "25.00" || len(plan["enrolled_cards"].([]any)) != 1 {
		t.Fatalf("plan = %v", plan)
	}
	if !strings.Contains(fmt.Sprint(report["insights"]), "Keep Card plan on its own payments") {
		t.Errorf("insights = %v", report["insights"])
	}

	charged := call(c, token, "setasides_update", map[string]any{"set_aside_id": gym["id"], "card_id": card["id"]})
	if charged["isError"] != true {
		t.Errorf("a bill was charged to a closed card: %v", charged)
	}

	c.ActingAs(user).From("/debts").Delete("/loans/" + fmt.Sprint(planID)).AssertRedirectBack()
	c.AssertDatabaseHas("cards", db.Values{"id": card["id"], "debt_plan_id": nil})
}
