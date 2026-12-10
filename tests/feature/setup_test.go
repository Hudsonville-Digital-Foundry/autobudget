package feature_test

import (
	"strconv"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"autobudget/tests"
)

func itoa(id int64) string { return strconv.FormatInt(id, 10) }

// firstRun is what the four setup screens send: one paycheck every two weeks, car insurance, and
// an empty bills account.
func firstRun(c interface{ Today() date.Date }) map[string]any {
	today := c.Today()

	return map[string]any{
		"timezone": "America/Detroit",
		"members": []map[string]any{
			{"name": "Sam", "frequency": "biweekly", "next_payday": today.AddDays(3).String(), "take_home": "2400"},
		},
		"set_asides": []map[string]any{
			{"name": "Car insurance", "kind": "bill", "amount": "612", "every": 6, "unit": "month", "next_due": today.AddDays(70).String()},
			{"name": "Rent", "kind": "bill", "amount": "1200", "every": 1, "unit": "month", "next_due": today.AddDays(20).String()},
		},
		"balance": "0",
	}
}

type clock struct{ today date.Date }

func (k clock) Today() date.Date { return k.today }

func TestTheFirstVisitGoesStraightToSetup(t *testing.T) {
	c := tests.New(t)

	c.Get("/login").AssertRedirect("/start")
	tests.Page(c.Get("/start"), "Setup/Start")
}

func TestSetupShowsTheNumberBeforeSigningUp(t *testing.T) {
	c := tests.New(t)
	form := firstRun(clock{date.Today(c.Context())})

	res := c.PostJSON("/start/preview", form).AssertOK()
	res.AssertJSONPath("status", "short")
	// $14,400 rent and $1,224 insurance a year over 26 paychecks is $600.93 steady.
	res.AssertJSONPath("transfers.0.steady", float64(60093))
	c.AssertDatabaseCount("households", 0)

	form["set_asides"] = []map[string]any{{"name": "Rent", "kind": "bill", "amount": "1200", "every": 1, "unit": "fortnight", "next_due": "2027-01-01"}}
	c.PostJSON("/start/preview", form).AssertUnprocessable()
}

func TestSignUpCreatesTheHouseholdAndSignsIn(t *testing.T) {
	c := tests.New(t)
	form := firstRun(clock{date.Today(c.Context())})
	form["name"], form["email"], form["password"] = "Sam Rivera", "Sam@Example.test", "correct horse"

	c.PostJSON("/start", form).AssertRedirect("/").AssertAuthenticated()

	c.AssertDatabaseHas("households", db.Values{"name": "Sam's household", "timezone": "America/Detroit"})
	c.AssertDatabaseHas("users", db.Values{"email": "sam@example.test"})
	c.AssertDatabaseHas("members", db.Values{"name": "Sam", "frequency": "biweekly", "take_home": 240000})
	c.AssertDatabaseHas("set_asides", db.Values{"name": "Car insurance", "amount": 61200, "every": 6, "unit": "month"})
	c.AssertDatabaseHas("check_ins", db.Values{"balance": 0, "status": "short"})

	// Once a household exists, nobody else can sign up unless signups are open.
	other := tests.New(t)
	tests.Household(t, other)
	other.Get("/start").AssertRedirect("/login")
	other.PostJSON("/start", form).AssertRedirect("/login")
	tests.Page(other.Get("/login"), "Auth/Login")
}

func TestOpenSignupsLetAnotherHouseholdIn(t *testing.T) {
	c := tests.New(t, laravelEnv(map[string]string{"AUTOBUDGET_OPEN_SIGNUPS": "true"}))
	tests.Household(t, c)

	form := firstRun(clock{date.Today(c.Context())})
	form["name"], form["email"], form["password"] = "Jo", "jo@example.test", "correct horse"
	c.PostJSON("/start", form).AssertRedirect("/")
	c.AssertDatabaseCount("households", 2)
}

func TestSigningIn(t *testing.T) {
	c := tests.New(t)
	user := tests.Household(t, c)

	c.Post("/login", form("email", "sam@autobudget.test", "password", "nope")).AssertInvalid("email")
	c.Post("/login", form("email", "sam@autobudget.test", "password", "password")).AssertRedirect("/").AssertAuthenticatedAs(user)
}
