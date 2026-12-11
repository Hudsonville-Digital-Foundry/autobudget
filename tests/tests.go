// Package tests builds an Autobudget application for feature tests, with helpers for the household
// most tests start from.
package tests

import (
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"autobudget/actions"
	"autobudget/bootstrap"
	"autobudget/budget"
	"autobudget/models"
)

var testEnv = map[string]string{
	"APP_NAME":                   "Autobudget",
	"APP_ENV":                    "testing",
	"APP_DEBUG":                  "true",
	"BCRYPT_ROUNDS":              "4",
	"BROADCAST_CONNECTION":       "discard",
	"CACHE_STORE":                "memory",
	"FEATURE_STORE":              "memory",
	"INERTIA_SSR":                "false",
	"MAIL_MAILER":                "log",
	"OTEL_SDK_DISABLED":          "true",
	"QUEUE_CONNECTION":           "sync",
	"SESSION_DRIVER":             "memory",
	"WORKFLOW_STORE":             "memory",
	"AUTOBUDGET_OPEN_SIGNUPS":    "false",
	"AUTOBUDGET_RATE_BENCHMARKS": "false",
}

func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	return laraveltest.New(t, bootstrap.Options(), append([]laraveltest.Option{laraveltest.Env(testEnv), laraveltest.RefreshDatabase}, with...)...)
}

// NewOnFile is an application on its own SQLite file, migrated, with no test transaction around
// it, for code that can't run inside one (such as VACUUM).
func NewOnFile(t testing.TB, path string) *laraveltest.Client {
	env := map[string]string{"DATABASE_URL": "sqlite:" + path}
	c := laraveltest.New(t, bootstrap.Options(), laraveltest.Env(testEnv), laraveltest.Env(env))
	c.Command("migrate --force").AssertSuccessful()

	return c
}

// Page checks a response is the Inertia page component.
func Page(res *webtest.Response, component string) *webtest.Response {
	return res.AssertInertia(component)
}

// Household is a household of one, paid every two weeks with the next payday in 4 days, paying
// $1,200 rent due in 10 days, with $500 in the bills account. It returns the person who signs in.
func Household(t testing.TB, c *laraveltest.Client) *models.User {
	t.Helper()

	today := date.Today(c.Context())
	user, err := actions.CreateHousehold(c.Context(), actions.Signup{
		Name: "Sam Rivera", Email: "sam@autobudget.test", Password: "password", Timezone: "UTC",
		Members:   []actions.MemberDetails{{Name: "Sam", Frequency: string(budget.Biweekly), NextPayday: today.AddDays(4)}},
		SetAsides: []actions.SetAsideDetails{{Name: "Rent", Kind: models.Bill, Amount: 120000, Every: 1, Unit: "month", NextDue: today.AddDays(10)}},
		Balance:   50000,
	})
	if err != nil {
		t.Fatal(err)
	}

	return user
}

// Members are the household's active members, in order.
func Members(t testing.TB, c *laraveltest.Client, user *models.User) []models.Member {
	t.Helper()

	members, err := model.Query[models.Member]().WhereEq("household_id", user.HouseholdID).WhereNull("archived_at").OrderBy("id").Get(c.Context())
	if err != nil {
		t.Fatal(err)
	}

	return members
}

// SetAsides are the household's active set-asides, in order.
func SetAsides(t testing.TB, c *laraveltest.Client, user *models.User) []models.SetAside {
	t.Helper()

	setAsides, err := model.Query[models.SetAside]().WhereEq("household_id", user.HouseholdID).WhereNull("archived_at").OrderBy("id").Get(c.Context())
	if err != nil {
		t.Fatal(err)
	}

	return setAsides
}

// Budgets are the household's budgets that aren't archived, oldest first.
func Budgets(t testing.TB, c *laraveltest.Client, user *models.User) []models.Budget {
	t.Helper()

	budgets, err := model.Query[models.Budget]().WhereEq("household_id", user.HouseholdID).WhereNull("archived_at").OrderBy("id").Get(c.Context())
	if err != nil {
		t.Fatal(err)
	}

	return budgets
}
