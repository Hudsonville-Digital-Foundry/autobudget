package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"autobudget/actions"
	"autobudget/models"
	"autobudget/tests"
)

// bankWith makes the fake bridge answer with these transactions in the checking account, each as
// id, description, amount, and days ago posted (-1 for pending).
func bankWith(c *laraveltest.Client, bank *fakeBridge, transactions ...[4]any) {
	now := c.Now()
	list := []any{}
	for _, t := range transactions {
		posted := int64(0)
		if days := t[3].(int); days >= 0 {
			posted = now.Add(-time.Duration(days) * 24 * time.Hour).Unix()
		}
		list = append(list, map[string]any{"id": t[0], "description": t[1], "amount": t[2], "posted": posted, "pending": posted == 0})
	}
	bank.accounts = httpclienttest.JSON(map[string]any{
		"errlist": []any{},
		"accounts": []any{map[string]any{
			"id": "acct-1", "name": "Checking", "conn_id": "c1", "currency": "USD",
			"balance": "3400.00", "balance-date": now.Unix(), "transactions": list,
		}},
	})
}

func resync(t *testing.T, c *laraveltest.Client) {
	t.Helper()
	c.TravelTo(c.Now().Add(7 * time.Hour))
	if _, err := actions.SyncAllBanks(c.Context()); err != nil {
		t.Fatal(err)
	}
}

func transactionNamed(t *testing.T, c *laraveltest.Client, remoteID string) models.BankTransaction {
	t.Helper()
	transaction, err := model.Query[models.BankTransaction]().WhereEq("remote_id", remoteID).First(c.Context())
	if err != nil {
		t.Fatal(err)
	}

	return transaction
}

type spendingSetup struct {
	user      *models.User
	b         actions.Budget
	account   models.BankAccount
	groceries models.SetAside
	gifts     models.SetAside
}

// withSpending is the test household with a Costco receipt in its checking account, which keeps
// the bills budget up to date, $300 of groceries every two weeks, and a $300 gift goal.
func withSpending(t *testing.T, c *laraveltest.Client) (*fakeBridge, spendingSetup) {
	t.Helper()
	bank := newFakeBridge(c)
	bankWith(c, bank, [4]any{"r1", "COSTCO WHSE #1234 WYOMING MI", "-150.00", 0})
	user := tests.Household(t, c)
	account := connectBank(t, c, user)
	bills := load(t, c, tests.Budgets(t, c, user)[0])
	if _, err := actions.LinkBankAccount(c.Context(), user, account, []int64{bills.Budget.ID}); err != nil {
		t.Fatal(err)
	}
	today := date.Today(c.Context())
	groceries, err := actions.CreateSetAside(c.Context(), bills, actions.SetAsideDetails{Name: "Groceries", Kind: models.Bill, Amount: 30000, Every: 2, Unit: "week", NextDue: today.AddDays(5), Variable: true})
	if err != nil {
		t.Fatal(err)
	}
	gifts, err := actions.CreateSetAside(c.Context(), bills, actions.SetAsideDetails{Name: "Christmas gifts", Kind: models.Goal, Amount: 30000, Every: 1, Unit: "once", NextDue: today.AddDays(11)})
	if err != nil {
		t.Fatal(err)
	}

	return bank, spendingSetup{user: user, b: load(t, c, bills.Budget), account: account, groceries: groceries, gifts: gifts}
}

func spendingOf(t *testing.T, c *laraveltest.Client, b models.Budget, id int64) actions.SetAsideSpending {
	t.Helper()
	list, err := actions.Spending(c.Context(), load(t, c, b))
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range list {
		if row.ID == id {
			return row
		}
	}
	t.Fatalf("no spending row for %d in %+v", id, list)

	return actions.SetAsideSpending{}
}

func TestOneReceiptSplitsAcrossABillAndAGoal(t *testing.T) {
	c := tests.New(t)
	_, s := withSpending(t, c)
	receipt := transactionNamed(t, c, "r1")

	c.ActingAs(s.user).From("/spending").PutJSON("/transactions/"+itoa(receipt.ID)+"/matches", map[string]any{
		"splits": []map[string]any{{"set_aside_id": s.groceries.ID, "amount": "65.21"}, {"set_aside_id": s.gifts.ID, "amount": "84.79"}},
	}).AssertRedirect("/spending")

	c.AssertDatabaseHas("transaction_matches", db.Values{"bank_transaction_id": receipt.ID, "set_aside_id": s.gifts.ID, "amount": 8479})
	c.AssertDatabaseHas("transaction_matches", db.Values{"bank_transaction_id": receipt.ID, "set_aside_id": s.groceries.ID, "amount": 6521})

	gifts := spendingOf(t, c, s.b.Budget, s.gifts.ID)
	if gifts.Spent != 8479 || gifts.Left != 21521 || gifts.Planned != 30000 || gifts.From != nil || gifts.Level != "" {
		t.Fatalf("gifts spending %+v", gifts)
	}
	groceries := spendingOf(t, c, s.b.Budget, s.groceries.ID)
	if groceries.Spent != 6521 || groceries.From == nil {
		t.Fatalf("groceries spending %+v", groceries)
	}

	// The receipt already left the account, so the plan doesn't set it aside a second time.
	after := load(t, c, s.b.Budget).Plan(c.Context())
	for _, event := range after.Timeline {
		if event.ID == s.gifts.ID && (event.Amount != 21521 || event.Paid != 8479) {
			t.Fatalf("gifts due takes %d with %d paid", event.Amount, event.Paid)
		}
	}

	c.ActingAs(s.user).Get("/spending").AssertOK()
	tests.Page(c.ActingAs(s.user).Get("/"), "Home")
}

func TestASplitCantBeMoreThanTheTransaction(t *testing.T) {
	c := tests.New(t)
	_, s := withSpending(t, c)
	receipt := transactionNamed(t, c, "r1")

	c.ActingAs(s.user).From("/spending").PutJSON("/transactions/"+itoa(receipt.ID)+"/matches", map[string]any{
		"splits": []map[string]any{{"set_aside_id": s.groceries.ID, "amount": "100"}, {"set_aside_id": s.gifts.ID, "amount": "60"}},
	}).AssertInvalid("splits")
	c.AssertDatabaseCount("transaction_matches", 0)
}

func TestMatchingAgainReplacesAndNoneUnmatches(t *testing.T) {
	c := tests.New(t)
	_, s := withSpending(t, c)
	receipt := transactionNamed(t, c, "r1")
	path := "/transactions/" + itoa(receipt.ID) + "/matches"

	c.ActingAs(s.user).From("/spending").PutJSON(path, map[string]any{"splits": []map[string]any{{"set_aside_id": s.groceries.ID, "amount": "150"}}}).AssertRedirectBack()
	c.ActingAs(s.user).From("/spending").PutJSON(path, map[string]any{"splits": []map[string]any{{"set_aside_id": s.gifts.ID, "amount": "150"}}}).AssertRedirectBack()
	c.AssertDatabaseCount("transaction_matches", 1)
	if gifts := spendingOf(t, c, s.b.Budget, s.gifts.ID); gifts.Spent != 15000 {
		t.Fatalf("gifts spent %d", gifts.Spent)
	}

	c.ActingAs(s.user).From("/spending").PutJSON(path, map[string]any{"splits": []map[string]any{}}).AssertRedirectBack()
	c.AssertDatabaseCount("transaction_matches", 0)
}

func TestMostOfAGoalSpentReadsAsClose(t *testing.T) {
	c := tests.New(t)
	_, s := withSpending(t, c)
	receipt := transactionNamed(t, c, "r1")
	path := "/transactions/" + itoa(receipt.ID) + "/matches"

	c.ActingAs(s.user).From("/spending").PutJSON(path, map[string]any{"splits": []map[string]any{{"set_aside_id": s.groceries.ID, "amount": "150"}}}).AssertRedirectBack()
	if groceries := spendingOf(t, c, s.b.Budget, s.groceries.ID); groceries.Level != "" {
		t.Fatalf("half spent reads as %q", groceries.Level)
	}

	bills := s.b
	if _, err := actions.UpdateSetAside(c.Context(), bills, s.groceries, func() actions.SetAsideDetails {
		d := actions.DetailsOf(s.groceries)
		d.Amount = 18000
		return d
	}()); err != nil {
		t.Fatal(err)
	}
	if groceries := spendingOf(t, c, s.b.Budget, s.groceries.ID); groceries.Level != actions.SpendingClose || groceries.Left != 3000 {
		t.Fatalf("$150 of $180 reads as %+v", groceries)
	}

	c.ActingAs(s.user).From("/spending").PutJSON(path, map[string]any{"splits": []map[string]any{{"set_aside_id": s.gifts.ID, "amount": "150"}}}).AssertRedirectBack()
	if gifts := spendingOf(t, c, s.b.Budget, s.gifts.ID); gifts.Level != "" || gifts.Left != 15000 {
		t.Fatalf("half the gifts reads as %+v", gifts)
	}
}

func TestARefundTakesSpendingBack(t *testing.T) {
	c := tests.New(t)
	bank, s := withSpending(t, c)
	bankWith(c, bank, [4]any{"r1", "COSTCO WHSE #1234 WYOMING MI", "-150.00", 0}, [4]any{"r2", "COSTCO WHSE RETURN", "40.00", 0})
	resync(t, c)

	for remote, amount := range map[string]string{"r1": "150", "r2": "40"} {
		c.ActingAs(s.user).From("/spending").PutJSON("/transactions/"+itoa(transactionNamed(t, c, remote).ID)+"/matches", map[string]any{
			"splits": []map[string]any{{"set_aside_id": s.gifts.ID, "amount": amount}},
		}).AssertRedirectBack()
	}
	if gifts := spendingOf(t, c, s.b.Budget, s.gifts.ID); gifts.Spent != 11000 || gifts.Matches != 2 {
		t.Fatalf("after the refund %+v", gifts)
	}
}

func TestARuleMatchesTransactionsLikeIt(t *testing.T) {
	c := tests.New(t)
	bank, s := withSpending(t, c)
	receipt := transactionNamed(t, c, "r1")

	c.ActingAs(s.user).From("/spending").PutJSON("/transactions/"+itoa(receipt.ID)+"/matches", map[string]any{
		"splits": []map[string]any{{"set_aside_id": s.groceries.ID}}, "remember": "costco whse",
	}).AssertInvalid("splits")
	c.ActingAs(s.user).From("/spending").PutJSON("/transactions/"+itoa(receipt.ID)+"/matches", map[string]any{
		"splits": []map[string]any{{"set_aside_id": s.groceries.ID, "amount": "150"}}, "remember": "  Costco   WHSE ",
	}).AssertRedirectBack()
	c.AssertDatabaseHas("match_rules", db.Values{"pattern": "costco whse", "set_aside_id": s.groceries.ID})

	bankWith(c, bank,
		[4]any{"r1", "COSTCO WHSE #1234 WYOMING MI", "-150.00", 0},
		[4]any{"r2", "COSTCO WHSE #1234 WYOMING MI", "-42.10", 0},
		[4]any{"r3", "COSTCO GAS #1234", "-38.00", 0},
	)
	resync(t, c)

	c.AssertDatabaseHas("transaction_matches", db.Values{"bank_transaction_id": transactionNamed(t, c, "r2").ID, "set_aside_id": s.groceries.ID, "amount": 4210, "user_id": nil})
	c.AssertDatabaseMissing("transaction_matches", db.Values{"bank_transaction_id": transactionNamed(t, c, "r3").ID})

	rules, err := actions.MatchRules(c.Context(), s.user)
	if err != nil || len(rules) != 1 {
		t.Fatalf("rules %v %v", rules, err)
	}
	c.ActingAs(s.user).From("/spending").Delete("/match-rules/" + itoa(rules[0].ID)).AssertRedirectBack()
	c.AssertDatabaseCount("match_rules", 0)
	c.AssertDatabaseCount("transaction_matches", 2)
}

func TestAMatchedPendingChargeKeepsItsMatchOncePosted(t *testing.T) {
	c := tests.New(t)
	bank, s := withSpending(t, c)
	bankWith(c, bank, [4]any{"p1", "TARGET 00012345", "-84.79", -1})
	resync(t, c)
	pending := transactionNamed(t, c, "p1")

	c.ActingAs(s.user).From("/spending").PutJSON("/transactions/"+itoa(pending.ID)+"/matches", map[string]any{
		"splits": []map[string]any{{"set_aside_id": s.gifts.ID, "amount": "84.79"}},
	}).AssertRedirectBack()

	bankWith(c, bank, [4]any{"t9", "TARGET 00012345 GRANDVILLE MI", "-84.79", 0})
	resync(t, c)
	c.AssertDatabaseMissing("bank_transactions", db.Values{"remote_id": "p1"})
	c.AssertDatabaseHas("transaction_matches", db.Values{"bank_transaction_id": transactionNamed(t, c, "t9").ID, "set_aside_id": s.gifts.ID, "amount": 8479})
}

func TestOnlyTransactionsSomeoneCanSeeCanBeMatched(t *testing.T) {
	c := tests.New(t)
	_, s := withSpending(t, c)
	receipt := transactionNamed(t, c, "r1")
	partner, err := actions.CreateLogin(c.Context(), s.user.HouseholdID, "Alex", "alex@autobudget.test", "password")
	if err != nil {
		t.Fatal(err)
	}

	c.ActingAs(&partner).From("/spending").PutJSON("/transactions/"+itoa(receipt.ID)+"/matches", map[string]any{
		"splits": []map[string]any{{"set_aside_id": s.gifts.ID, "amount": "10"}},
	}).AssertNotFound()

	if _, err := actions.ShareBankAccount(c.Context(), s.user, s.account, true); err != nil {
		t.Fatal(err)
	}
	c.ActingAs(&partner).From("/spending").PutJSON("/transactions/"+itoa(receipt.ID)+"/matches", map[string]any{
		"splits": []map[string]any{{"set_aside_id": s.gifts.ID, "amount": "10"}},
	}).AssertRedirectBack()
}

func TestClaudeSplitsAReceiptOverMCP(t *testing.T) {
	c := tests.New(t)
	_, s := withSpending(t, c)
	token := personalToken(t, c, s.user)
	receipt := transactionNamed(t, c, "r1")

	matched := call(c, token, "spending_match", map[string]any{
		"transaction_id": receipt.ID,
		"splits":         []map[string]any{{"set_aside_id": s.groceries.ID, "amount": "65.21"}, {"set_aside_id": s.gifts.ID, "amount": "84.79"}},
	})
	if matched["isError"] != false {
		t.Fatalf("spending_match failed: %v", matched)
	}
	if got := matched["structuredContent"].(map[string]any)["matches"].([]any); len(got) != 2 {
		t.Fatalf("matches %v", got)
	}

	status := call(c, token, "spending_status", nil)["structuredContent"].(map[string]any)["spending"].([]any)
	found := false
	for _, row := range status {
		row := row.(map[string]any)
		if row["name"] == "Christmas gifts" {
			found = true
			if row["left"] != "215.21" || row["spent"] != "84.79" {
				t.Fatalf("gifts row %v", row)
			}
		}
	}
	if !found {
		t.Fatalf("spending_status %v", status)
	}

	whole := call(c, token, "spending_match", map[string]any{"transaction_id": receipt.ID, "splits": []map[string]any{{"set_aside_id": s.groceries.ID}}})
	if whole["isError"] != false {
		t.Fatalf("whole match failed: %v", whole)
	}
	c.AssertDatabaseHas("transaction_matches", db.Values{"bank_transaction_id": receipt.ID, "set_aside_id": s.groceries.ID, "amount": 15000})

	rule := call(c, token, "spending_add_rule", map[string]any{"pattern": "COSTCO", "set_aside_id": s.groceries.ID})
	if rule["isError"] != false {
		t.Fatalf("spending_add_rule failed: %v", rule)
	}
	listed := call(c, token, "spending_list_rules", nil)["structuredContent"].(map[string]any)["rules"].([]any)
	if len(listed) != 1 {
		t.Fatalf("rules %v", listed)
	}
	id := listed[0].(map[string]any)["id"]
	if deleted := call(c, token, "spending_delete_rule", map[string]any{"rule_id": id}); deleted["isError"] != false {
		t.Fatalf("spending_delete_rule failed: %v", deleted)
	}
}
