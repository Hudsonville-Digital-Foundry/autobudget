package feature_test

import (
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"autobudget/tests"
)

func TestHomeShowsThePlan(t *testing.T) {
	c := tests.New(t)
	user := tests.Household(t, c)

	c.Get("/").AssertRedirect("/login")
	page := tests.Page(c.ActingAs(user).Get("/"), "Home")
	if status := page.Prop[string]("plan.status"); status == "" {
		t.Fatal("home has no status")
	}
	if steady := page.Prop[float64]("plan.transfers.0.steady"); steady != 55385 {
		t.Fatalf("steady = %v, want 55385", steady)
	}
	tests.Page(c.ActingAs(user).Get("/forecast"), "Forecast")
}

func TestTwoPaychecksShareTheBills(t *testing.T) {
	c := tests.New(t)
	user := tests.Household(t, c)
	today := date.Today(c.Context())
	sam := tests.Members(t, c, user)[0]

	c.ActingAs(user).From("/settings").PutJSON("/members/"+itoa(sam.ID), map[string]any{
		"name": "Sam", "frequency": "biweekly", "next_payday": today.AddDays(4).String(), "take_home": "3000",
	}).AssertRedirectBack()
	c.ActingAs(user).From("/settings").PostJSON("/members", map[string]any{
		"name": "Alex", "frequency": "semimonthly", "next_payday": today.AddDays(2).String(), "first_day": 15, "second_day": 31, "take_home": "2000",
	}).AssertRedirectBack()
	c.AssertDatabaseHas("members", db.Values{"name": "Alex", "frequency": "semimonthly", "first_day": 15, "second_day": 31, "take_home": 200000})

	// $78,000 and $48,000 a year: Sam pays 78/126 of rent over 26 paychecks, Alex 48/126 over 24.
	page := tests.Page(c.ActingAs(user).Get("/settings"), "Settings/Household")
	if sam := page.Prop[float64]("steady." + itoa(sam.ID)); sam != 34286 {
		t.Fatalf("Sam's steady = %v, want 34286", sam)
	}

	alex := tests.Members(t, c, user)[1]
	c.ActingAs(user).From("/settings").Delete("/members/" + itoa(alex.ID)).AssertRedirectBack()
	c.ActingAs(user).From("/settings").Delete("/members/" + itoa(sam.ID)).AssertInvalid("member")

	c.ActingAs(user).From("/settings").PostJSON("/members", map[string]any{
		"name": "Jo", "frequency": "semimonthly", "next_payday": today.String(), "first_day": 15, "second_day": 15,
	}).AssertInvalid("second_day")
}

func TestCheckInsKeepTheStatusHonest(t *testing.T) {
	c := tests.New(t)
	user := tests.Household(t, c)

	c.ActingAs(user).From("/settings").PostJSON("/check-ins", map[string]any{"balance": "5000", "note": "Bonus landed"}).AssertRedirectBack()
	c.AssertDatabaseHas("check_ins", db.Values{"balance": 500000, "status": "ahead", "note": "Bonus landed"})

	page := tests.Page(c.ActingAs(user).Get("/"), "Home")
	if status := page.Prop[string]("plan.status"); status != "ahead" {
		t.Fatalf("status = %s, want ahead after a $5,000 balance", status)
	}
	tests.Page(c.ActingAs(user).Get("/check-ins"), "CheckIns/Index")

	future := date.Today(c.Context()).AddDays(3).String()
	c.ActingAs(user).From("/settings").PostJSON("/check-ins", map[string]any{"balance": "1", "on": future}).AssertInvalid("on")
}

func TestTheCushion(t *testing.T) {
	c := tests.New(t)
	user := tests.Household(t, c)

	c.ActingAs(user).From("/settings").PutJSON("/cushion", map[string]any{"automatic": false, "amount": "250"}).AssertRedirectBack()
	c.AssertDatabaseHas("budgets", db.Values{"household_id": user.HouseholdID, "cushion": 25000})

	c.ActingAs(user).From("/settings").PutJSON("/cushion", map[string]any{"automatic": true}).AssertRedirectBack()
	c.AssertDatabaseHas("budgets", db.Values{"household_id": user.HouseholdID, "cushion": nil})

	c.ActingAs(user).From("/settings").PutJSON("/cushion", map[string]any{"automatic": false}).AssertInvalid("amount")
}

func TestLogins(t *testing.T) {
	c := tests.New(t)
	user := tests.Household(t, c)

	c.ActingAs(user).From("/settings").PostJSON("/settings/logins", map[string]any{"name": "Alex", "email": "alex@autobudget.test", "password": "correct horse"}).
		AssertRedirectBack()
	c.AssertDatabaseHas("users", db.Values{"email": "alex@autobudget.test", "household_id": user.HouseholdID})

	c.ActingAs(user).From("/settings").Delete("/settings/logins/" + itoa(user.ID)).AssertInvalid("user")

	// Without single sign-on set up, Settings offers none.
	tests.Page(c.ActingAs(user).Get("/settings"), "Settings/Household").AssertProp("sso", nil)
}
