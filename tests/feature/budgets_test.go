package feature_test

import (
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"autobudget/actions"
	"autobudget/tests"
)

func TestABudgetKeepsItsOwnSetAsides(t *testing.T) {
	c := tests.New(t)
	user := tests.Household(t, c)
	sam := tests.Members(t, c, user)[0]
	bills := tests.Budgets(t, c, user)[0]
	if bills.Name != "Bills" {
		t.Fatalf("the first budget is %q, want Bills", bills.Name)
	}

	c.ActingAs(user).From("/settings").PostJSON("/budgets", map[string]any{
		"name": "Escrow", "deposits": []map[string]any{{"member_id": sam.ID, "amount": "150"}},
	}).AssertRedirectBack()
	budgets := tests.Budgets(t, c, user)
	if len(budgets) != 2 {
		t.Fatalf("%d budgets, want 2", len(budgets))
	}
	escrow := budgets[1]
	c.AssertDatabaseHas("deposits", db.Values{"budget_id": escrow.ID, "member_id": sam.ID, "amount": 15000})

	// Adding a budget switches to it, so the next set-aside lands there.
	due := date.Today(c.Context()).AddDays(60).String()
	c.ActingAs(user).From("/set-asides").PostJSON("/set-asides", map[string]any{
		"name": "Property tax", "kind": "bill", "amount": "1800", "every": 6, "unit": "month", "next_due": due,
	}).AssertRedirect("/set-asides")
	c.AssertDatabaseHas("set_asides", db.Values{"name": "Property tax", "budget_id": escrow.ID})
	c.AssertDatabaseHas("set_asides", db.Values{"name": "Rent", "budget_id": bills.ID})

	page := tests.Page(c.ActingAs(user).Get("/set-asides"), "SetAsides/Index")
	if names := page.Prop[[]map[string]any]("set_asides"); len(names) != 1 || names[0]["name"] != "Property tax" {
		t.Fatalf("Escrow's set-asides = %v", names)
	}

	c.ActingAs(user).From("/").PutJSON("/current-budget", map[string]any{"budget_id": bills.ID}).AssertRedirectBack()
	home := tests.Page(c.ActingAs(user).Get("/"), "Home")
	if current := home.Prop[int64]("current_budget"); current != bills.ID {
		t.Fatalf("current budget = %d, want Bills", current)
	}
	if others := home.Prop[[]map[string]any]("others"); len(others) != 1 || others[0]["name"] != "Escrow" {
		t.Fatalf("other budgets = %v", others)
	}
	if steady := home.Prop[int64]("plan.steady_total"); steady != 55385 {
		t.Fatalf("Bills steady = %d, want 55385 (rent only)", steady)
	}

	c.ActingAs(user).From("/settings").PutJSON("/budgets/"+itoa(escrow.ID), map[string]any{
		"name": "House escrow", "deposits": []map[string]any{{"member_id": sam.ID}},
	}).AssertRedirectBack()
	c.AssertDatabaseHas("budgets", db.Values{"id": escrow.ID, "name": "House escrow"})
	c.AssertDatabaseHas("deposits", db.Values{"budget_id": escrow.ID, "member_id": sam.ID, "amount": nil})

	c.ActingAs(user).From("/settings").PutJSON("/budgets/"+itoa(escrow.ID), map[string]any{"name": "Empty", "deposits": []map[string]any{}}).
		AssertInvalid("deposits")

	c.ActingAs(user).From("/settings").Delete("/budgets/" + itoa(escrow.ID)).AssertRedirectBack()
	if len(tests.Budgets(t, c, user)) != 1 {
		t.Fatal("archiving should leave one budget")
	}
	c.ActingAs(user).From("/settings").Delete("/budgets/" + itoa(bills.ID)).AssertInvalid("budget")
}

func TestAPrivateBudgetIsOnlyItsOwners(t *testing.T) {
	c := tests.New(t)
	user := tests.Household(t, c)
	sam := tests.Members(t, c, user)[0]
	bills := tests.Budgets(t, c, user)[0]
	partner, err := actions.CreateLogin(c.Context(), user.HouseholdID, "Alex", "alex@autobudget.test", "password")
	if err != nil {
		t.Fatal(err)
	}

	c.ActingAs(&partner).From("/settings").PostJSON("/budgets", map[string]any{
		"name": "Mine", "private": true, "deposits": []map[string]any{{"member_id": sam.ID}},
	}).AssertRedirectBack()
	mine := tests.Budgets(t, c, user)[1]
	c.AssertDatabaseHas("budgets", db.Values{"id": mine.ID, "owner_user_id": partner.ID})

	c.ActingAs(user).From("/").PutJSON("/current-budget", map[string]any{"budget_id": mine.ID}).AssertNotFound()
	c.ActingAs(user).From("/settings").Delete("/budgets/" + itoa(mine.ID)).AssertNotFound()
	if budgets := tests.Page(c.ActingAs(user).Get("/settings"), "Settings/Household").Prop[[]map[string]any]("budgets"); len(budgets) != 1 {
		t.Fatalf("someone else's private budget shows: %v", budgets)
	}

	c.ActingAs(user).From("/settings").PutJSON("/budgets/"+itoa(bills.ID), map[string]any{
		"name": "Bills", "private": true, "deposits": []map[string]any{{"member_id": sam.ID}},
	}).AssertInvalid("private")

	c.ActingAs(user).From("/settings").Delete("/settings/logins/" + itoa(partner.ID)).AssertRedirectBack()
	c.AssertDatabaseMissing("budgets", db.Values{"id": mine.ID, "archived_at": nil})
}

func TestADepositSplitThatDoesntMatchSaysWhatToChange(t *testing.T) {
	c := tests.New(t)
	user := tests.Household(t, c)
	sam := tests.Members(t, c, user)[0]
	bills := tests.Budgets(t, c, user)[0]

	c.ActingAs(user).From("/settings").PutJSON("/budgets/"+itoa(bills.ID), map[string]any{
		"name": "Bills", "deposits": []map[string]any{{"member_id": sam.ID, "amount": "500"}},
	}).AssertRedirectBack()

	home := tests.Page(c.ActingAs(user).Get("/"), "Home")
	changes := home.Prop[[]map[string]any]("plan.split_changes")
	if len(changes) != 1 || changes[0]["split"] != float64(50000) || changes[0]["steady"] != float64(55385) {
		t.Fatalf("split changes = %v, want $500 raised to $553.85", changes)
	}
	if home.Prop[string]("plan.status") != "short" {
		t.Fatalf("a split below steady should leave the account short")
	}
}

func TestAPaycheckThatAloneFundsABudgetStays(t *testing.T) {
	c := tests.New(t)
	user := tests.Household(t, c)
	today := date.Today(c.Context())

	c.ActingAs(user).From("/settings").PostJSON("/members", map[string]any{"name": "Alex", "frequency": "monthly", "next_payday": today.AddDays(9).String()}).
		AssertRedirectBack()
	alex := tests.Members(t, c, user)[1]
	c.ActingAs(user).From("/settings").PostJSON("/budgets", map[string]any{"name": "Alex's", "deposits": []map[string]any{{"member_id": alex.ID}}}).
		AssertRedirectBack()

	c.ActingAs(user).From("/settings").Delete("/members/" + itoa(alex.ID)).AssertInvalid("member")
}

func TestClaudeWorksSeveralBudgets(t *testing.T) {
	c := tests.New(t)
	user := tests.Household(t, c)
	token := personalToken(t, c, user)
	sam := tests.Members(t, c, user)[0]

	created := call(c, token, "budgets_create", map[string]any{"name": "Escrow", "deposits": []map[string]any{{"member_id": sam.ID, "amount": "100"}}})
	if created["isError"] != false {
		t.Fatalf("budgets_create failed: %v", created)
	}
	escrow := tests.Budgets(t, c, user)[1]

	call(c, token, "setasides_create", map[string]any{"budget": "escrow", "name": "Insurance", "amount": "1200", "unit": "year", "next_due": date.Today(c.Context()).AddDays(90).String()})
	c.AssertDatabaseHas("set_asides", db.Values{"name": "Insurance", "budget_id": escrow.ID})

	status := call(c, token, "budget_status", map[string]any{"budget": escrow.ID})["structuredContent"].(map[string]any)
	if name := status["budget"].(map[string]any)["name"]; name != "Escrow" {
		t.Fatalf("budget_status answered for %v", name)
	}
	main := call(c, token, "budget_status", nil)["structuredContent"].(map[string]any)
	if main["steady_total"] != "553.85" {
		t.Fatalf("without a budget argument, budget_status should be Bills: %v", main["steady_total"])
	}

	listed := call(c, token, "budgets_list", nil)["structuredContent"].(map[string]any)["budgets"].([]any)
	if len(listed) != 2 {
		t.Fatalf("budgets_list = %v", listed)
	}

	if missing := call(c, token, "budget_status", map[string]any{"budget": "Vacation"}); missing["isError"] != true {
		t.Fatalf("an unknown budget should be a tool error: %v", missing)
	}

	call(c, token, "budgets_update", map[string]any{"budget": "Escrow", "name": "Escrow 2"})
	c.AssertDatabaseHas("budgets", db.Values{"id": escrow.ID, "name": "Escrow 2"})
	c.AssertDatabaseHas("deposits", db.Values{"budget_id": escrow.ID, "member_id": sam.ID, "amount": 10000})

	call(c, token, "budgets_archive", map[string]any{"budget": escrow.ID})
	c.AssertDatabaseMissing("budgets", db.Values{"id": escrow.ID, "archived_at": nil})
}
