package feature_test

import (
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"autobudget/tests"
)

func TestKeepingBillsAndGoals(t *testing.T) {
	c := tests.New(t)
	user := tests.Household(t, c)
	today := date.Today(c.Context())

	page := tests.Page(c.ActingAs(user).Get("/set-asides"), "SetAsides/Index")
	if steady := page.Prop[float64]("steady"); steady != 55385 {
		t.Fatalf("steady = %v, want $1,200 rent over 26 paychecks, 55385", steady)
	}

	c.ActingAs(user).PostJSON("/set-asides", map[string]any{
		"name": "Christmas", "kind": "goal", "amount": "800", "every": 1, "unit": "year", "next_due": today.AddDays(200).String(),
	}).AssertRedirect("/set-asides")
	c.AssertDatabaseHas("set_asides", db.Values{"name": "Christmas", "kind": "goal", "amount": 80000, "unit": "year"})

	christmas := tests.SetAsides(t, c, user)[1]
	c.ActingAs(user).PutJSON("/set-asides/"+itoa(christmas.ID), map[string]any{
		"name": "Christmas", "kind": "goal", "amount": "900", "every": 1, "unit": "year", "next_due": today.AddDays(200).String(),
	}).AssertRedirect("/set-asides")
	c.AssertDatabaseHas("set_asides", db.Values{"id": christmas.ID, "amount": 90000})

	c.ActingAs(user).Delete("/set-asides/" + itoa(christmas.ID)).AssertRedirect("/set-asides")
	if len(tests.SetAsides(t, c, user)) != 1 {
		t.Fatal("the archived goal is still in the plan")
	}
	c.ActingAs(user).Delete("/set-asides/" + itoa(christmas.ID)).AssertNotFound()
}

func TestASetAsideNeedsAUsableSchedule(t *testing.T) {
	c := tests.New(t)
	user := tests.Household(t, c)

	c.ActingAs(user).PostJSON("/set-asides", map[string]any{"name": "Gym", "kind": "bill", "amount": "40", "unit": "fortnight", "next_due": "2027-01-01"}).
		AssertInvalid("unit")
	c.ActingAs(user).PostJSON("/set-asides", map[string]any{"name": "Gym", "kind": "bill", "amount": "0", "unit": "month", "every": 1, "next_due": "2027-01-01"}).
		AssertInvalid("amount")
	c.ActingAs(user).PostJSON("/set-asides", map[string]any{"name": "Gym", "kind": "bill", "amount": "40", "unit": "month", "every": 1, "next_due": "2027-01-01", "member_id": 999}).
		AssertInvalid("member_id")
}

func TestAnotherHouseholdsSetAsidesAreOutOfReach(t *testing.T) {
	c := tests.New(t)
	user := tests.Household(t, c)
	rent := tests.SetAsides(t, c, user)[0]

	intruder, err := createLogin(c)
	if err != nil {
		t.Fatal(err)
	}
	c.ActingAs(intruder).PutJSON("/set-asides/"+itoa(rent.ID), map[string]any{"name": "Mine", "kind": "bill", "amount": "1", "every": 1, "unit": "month", "next_due": "2027-01-01"}).
		AssertNotFound()
	c.ActingAs(intruder).Delete("/set-asides/" + itoa(rent.ID)).AssertNotFound()
}

func TestTryingAChangeSavesNothing(t *testing.T) {
	c := tests.New(t)
	user := tests.Household(t, c)
	today := date.Today(c.Context())

	res := c.ActingAs(user).PostJSON("/set-aside-trials", map[string]any{
		"set_aside": map[string]any{"name": "Gym", "kind": "bill", "amount": "40", "every": 1, "unit": "month", "next_due": today.AddDays(5).String()},
	}).AssertOK()
	res.AssertJSONPath("before.steady", float64(55385))
	// $480 more a year is $18.46 more a paycheck.
	res.AssertJSONPath("after.steady", float64(57231))
	c.AssertDatabaseMissing("set_asides", db.Values{"name": "Gym"})

	rent := tests.SetAsides(t, c, user)[0]
	c.ActingAs(user).PostJSON("/set-aside-trials", map[string]any{"remove": rent.ID}).AssertOK().AssertJSONPath("after.steady", float64(0))
	c.ActingAs(user).PostJSON("/set-aside-trials", map[string]any{"remove": rent.ID + 100}).AssertNotFound()
}
