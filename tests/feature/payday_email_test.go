package feature_test

import (
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"

	"autobudget/actions"
	"autobudget/mails"
	"autobudget/tests"
)

func TestPaydayEmailGoesOutOnceOnTheMorningOfPayday(t *testing.T) {
	c := tests.New(t)
	emails := mailtest.New(c)
	user := tests.Household(t, c)
	sam := tests.Members(t, c, user)[0]
	optIn(t, c)

	// The household is in UTC, and Sam is paid in 4 days.
	payday := sam.NextPayday.In(time.UTC)
	c.TravelTo(payday.Add(6 * time.Hour))
	if sent, err := actions.SendPaydayReminders(c.Context()); err != nil || sent != 0 {
		t.Fatalf("before 7 a.m. sent %d, %v; want nothing yet", sent, err)
	}

	c.TravelTo(payday.Add(8 * time.Hour))
	if sent, err := actions.SendPaydayReminders(c.Context()); err != nil || sent != 1 {
		t.Fatalf("sent %d, %v; want 1", sent, err)
	}
	emails.AssertSent(func(m mails.Payday, email *mail.Email) bool {
		return email.HasTo("sam@autobudget.test") && len(m.Budgets) == 1 && m.Budgets[0].Name == "Bills" &&
			strings.Contains(email.Text, "Sam: transfer $") && strings.Contains(email.Subject, "to Bills")
	})
	c.AssertDatabaseHas("budgets", db.Values{"household_id": user.HouseholdID, "reminded_on": sam.NextPayday})

	if sent, _ := actions.SendPaydayReminders(c.Context()); sent != 0 {
		t.Fatalf("a second run the same day sent %d", sent)
	}

	// The day after isn't a payday.
	c.TravelTo(payday.Add(32 * time.Hour))
	if sent, _ := actions.SendPaydayReminders(c.Context()); sent != 0 {
		t.Fatalf("the day after payday sent %d", sent)
	}
	emails.AssertSentTimes[mails.Payday](1)
}

func TestPaydayEmailsAreOffUntilSomeoneTurnsThemOn(t *testing.T) {
	c := tests.New(t)
	emails := mailtest.New(c)
	user := tests.Household(t, c)
	sam := tests.Members(t, c, user)[0]
	c.AssertDatabaseHas("users", db.Values{"id": user.ID, "payday_emails": false})

	c.TravelTo(sam.NextPayday.In(time.UTC).Add(9 * time.Hour))
	if sent, err := actions.SendPaydayReminders(c.Context()); err != nil || sent != 0 {
		t.Fatalf("sent %d, %v; want none while off", sent, err)
	}
	emails.AssertNothingSent()

	c.ActingAs(user).From("/settings").PutJSON("/settings/emails", map[string]any{"payday_emails": true}).AssertRedirectBack()
	c.AssertDatabaseHas("users", db.Values{"id": user.ID, "payday_emails": true})
	c.ActingAs(user).From("/settings").PutJSON("/settings/emails", map[string]any{"payday_emails": false}).AssertRedirectBack()
	c.AssertDatabaseHas("users", db.Values{"id": user.ID, "payday_emails": false})
}

func TestNoPaydayEmailWhenTheSplitCoversEverything(t *testing.T) {
	c := tests.New(t)
	emails := mailtest.New(c)
	user := tests.Household(t, c)
	sam := tests.Members(t, c, user)[0]
	optIn(t, c)

	c.TravelTo(sam.NextPayday.In(time.UTC).Add(9 * time.Hour))
	account, err := actions.CurrentBudget(c.Context(), user, 0)
	if err != nil {
		t.Fatal(err)
	}
	b, plan, err := actions.PlanFor(c.Context(), account)
	if err != nil {
		t.Fatal(err)
	}
	// Check in with plenty in the account, then set Sam's split to exactly the steady transfer.
	yesterday := b.Today(c.Context()).AddDays(-1)
	if _, _, err := actions.RecordCheckIn(c.Context(), b, &user.ID, plan.EstimatedBalance+1_000_000, yesterday, nil); err != nil {
		t.Fatal(err)
	}
	b, _, err = actions.PlanFor(c.Context(), account)
	if err != nil {
		t.Fatal(err)
	}
	steady := plan.Transfers[0].Steady
	if _, err := actions.UpdateBudget(c.Context(), user, b, actions.BudgetDetails{
		Name: account.Name, Deposits: []actions.DepositDetails{{MemberID: sam.ID, Amount: &steady}},
	}); err != nil {
		t.Fatal(err)
	}

	if sent, err := actions.SendPaydayReminders(c.Context()); err != nil || sent != 0 {
		t.Fatalf("sent %d, %v; want nothing when the split covers it", sent, err)
	}
	emails.AssertNothingSent()
	c.AssertDatabaseHas("budgets", db.Values{"id": account.ID, "reminded_on": sam.NextPayday})
}

func TestAPrivateBudgetsPaydayEmailGoesOnlyToItsOwner(t *testing.T) {
	c := tests.New(t)
	emails := mailtest.New(c)
	user := tests.Household(t, c)
	sam := tests.Members(t, c, user)[0]
	partner, err := actions.CreateLogin(c.Context(), user.HouseholdID, "Alex", "alex@autobudget.test", "password")
	if err != nil {
		t.Fatal(err)
	}
	optIn(t, c)
	split := int64(10000)
	if _, err := actions.CreateBudget(c.Context(), &partner, actions.BudgetDetails{
		Name: "Mine", Private: true, Deposits: []actions.DepositDetails{{MemberID: sam.ID, Amount: &split}},
	}); err != nil {
		t.Fatal(err)
	}

	c.TravelTo(sam.NextPayday.In(time.UTC).Add(9 * time.Hour))
	if _, err := actions.SendPaydayReminders(c.Context()); err != nil {
		t.Fatal(err)
	}
	for _, sent := range emails.Sent[mails.Payday]() {
		names := []string{}
		for _, b := range sent.Mailable.Budgets {
			names = append(names, b.Name)
		}
		if sent.Email.HasTo("sam@autobudget.test") && strings.Contains(strings.Join(names, ","), "Mine") {
			t.Fatal("someone else's private budget showed up in the email")
		}
		if sent.Email.HasTo("alex@autobudget.test") && strings.Join(names, ",") != "Bills,Mine" {
			t.Fatalf("Alex's email covers %v, want Bills and Mine", names)
		}
	}
	emails.AssertSentTimes[mails.Payday](2)
}

// optIn turns the payday email on for every login so far.
func optIn(t *testing.T, c *laraveltest.Client) {
	t.Helper()
	if _, err := db.Table("users").Update(c.Context(), db.Values{"payday_emails": true}); err != nil {
		t.Fatal(err)
	}
}
