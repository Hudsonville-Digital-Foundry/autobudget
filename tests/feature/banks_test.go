package feature_test

import (
	"encoding/base64"
	"net/url"
	"strconv"
	"strings"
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

const bridge = "https://bridge.example.test/simplefin"

var setupToken = base64.StdEncoding.EncodeToString([]byte(bridge + "/claim/one-time"))

// fakeBridge answers like the SimpleFIN Bridge: a checking account that got a $50 refund
// yesterday and $1,200 of pay this morning, with a $20 charge still pending.
type fakeBridge struct {
	*httpclienttest.Fake
	accounts httpclienttest.Answer
}

func newFakeBridge(c *laraveltest.Client) *fakeBridge {
	now := c.Now()
	yesterday := now.Add(-24 * time.Hour)
	f := &fakeBridge{accounts: httpclienttest.JSON(map[string]any{
		"errlist":     []any{},
		"connections": []any{map[string]any{"conn_id": "c1", "name": "Lakeshore Credit Union", "org_id": "o1", "sfin_url": bridge}},
		"accounts": []any{map[string]any{
			"id": "acct-1", "name": "Checking", "conn_id": "c1", "currency": "USD",
			"balance": "3400.00", "available-balance": "3380.00", "balance-date": now.Unix(),
			"transactions": []any{
				map[string]any{"id": "t1", "posted": yesterday.Unix(), "amount": "50.00", "description": "Refund"},
				map[string]any{"id": "t2", "posted": now.Unix(), "amount": "1200.00", "description": "ACME PAYROLL"},
				map[string]any{"id": "t3", "posted": 0, "amount": "-20.00", "description": "Coffee Shop", "pending": true},
			},
		}},
	})}
	f.Fake = httpclienttest.New(c).
		Respond(bridge+"/claim/*", httpclienttest.Text("https://user:secret@bridge.example.test/simplefin")).
		Respond(bridge+"/accounts*", httpclienttest.AnswerFunc(func(*httpclienttest.Request) httpclienttest.Answer { return f.accounts })).
		PreventStrayRequests()

	return f
}

func connectBank(t *testing.T, c *laraveltest.Client, user *models.User) models.BankAccount {
	t.Helper()
	c.ActingAs(user).PostJSON("/settings/banks", map[string]any{"token": setupToken}).AssertRedirect("/settings/banks")
	account, err := model.Query[models.BankAccount]().WhereEq("remote_id", "acct-1").First(c.Context())
	if err != nil {
		t.Fatal(err)
	}

	return account
}

func TestConnectingABankReadsItsAccounts(t *testing.T) {
	c := tests.New(t)
	bank := newFakeBridge(c)
	user := tests.Household(t, c)

	account := connectBank(t, c, user)
	if account.Balance != 340000 || account.Bank != "Lakeshore Credit Union" || account.Available == nil || *account.Available != 338000 {
		t.Fatalf("saved %+v", account)
	}
	c.AssertDatabaseCount("bank_transactions", 3)
	c.AssertDatabaseHas("bank_transactions", db.Values{"remote_id": "t3", "pending": true, "amount": -2000})
	c.AssertDatabaseMissing("bank_connections", db.Values{"access_url": "https://user:secret@bridge.example.test/simplefin"})

	bank.AssertSent(func(req *httpclienttest.Request) bool {
		return strings.HasPrefix(req.URL, bridge+"/accounts?") && !strings.Contains(req.URL, "secret") &&
			req.HasHeader("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte("user:secret")))
	})
	c.ActingAs(user).Get("/settings/banks").AssertOK().AssertSee("Checking")
}

func TestABadOrUsedSetupTokenSaysWhy(t *testing.T) {
	c := tests.New(t)
	httpclienttest.New(c).Respond(bridge+"/claim/*", httpclienttest.Status(403)).PreventStrayRequests()
	user := tests.Household(t, c)

	c.ActingAs(user).From("/settings/banks").PostJSON("/settings/banks", map[string]any{"token": "not a token"}).AssertInvalid("token")
	c.ActingAs(user).From("/settings/banks").PostJSON("/settings/banks", map[string]any{"token": setupToken}).AssertInvalid("token")
	c.AssertDatabaseCount("bank_connections", 0)
}

func TestALinkedAccountChecksInItsBudget(t *testing.T) {
	c := tests.New(t)
	user := tests.Household(t, c)
	// Two days after the check-in from setup, so the bank's is newer.
	c.TravelTo(c.Now().Add(48 * time.Hour))
	newFakeBridge(c)
	account := connectBank(t, c, user)
	b, err := actions.CurrentBudget(c.Context(), user, 0)
	if err != nil {
		t.Fatal(err)
	}

	c.ActingAs(user).From("/settings/banks").PutJSON("/bank-accounts/"+itoa(account.ID), map[string]any{"budget_ids": []int64{b.ID}}).AssertRedirectBack()

	// The check-in is the end of yesterday: this morning's pay hadn't landed yet.
	yesterday := date.Today(c.Context()).AddDays(-1)
	c.AssertDatabaseHas("check_ins", db.Values{"budget_id": b.ID, "bank_account_id": account.ID, "balance": 220000, "on_date": yesterday})

	// Syncing again replaces its own check-in rather than piling them up.
	c.TravelTo(c.Now().Add(7 * time.Hour))
	if _, err := actions.SyncAllBanks(c.Context()); err != nil {
		t.Fatal(err)
	}
	c.AssertDatabaseCount("check_ins", 2) // the one from setup, and one from the bank
}

func TestAPersonsCheckInWinsOverTheBank(t *testing.T) {
	c := tests.New(t)
	newFakeBridge(c)
	user := tests.Household(t, c)
	account := connectBank(t, c, user)
	b, _ := actions.CurrentBudget(c.Context(), user, 0)

	c.ActingAs(user).From("/").PostJSON("/check-ins", map[string]any{"balance": "3000.00"}).AssertRedirectBack()
	c.ActingAs(user).From("/settings/banks").PutJSON("/bank-accounts/"+itoa(account.ID), map[string]any{"budget_ids": []int64{b.ID}}).AssertRedirectBack()

	c.AssertDatabaseMissing("check_ins", db.Values{"bank_account_id": account.ID})
}

func TestBankAccountsArePrivateToWhoeverConnectedThem(t *testing.T) {
	c := tests.New(t)
	newFakeBridge(c)
	user := tests.Household(t, c)
	account := connectBank(t, c, user)
	partner, err := actions.CreateLogin(c.Context(), user.HouseholdID, "Alex", "alex@autobudget.test", "password")
	if err != nil {
		t.Fatal(err)
	}

	c.ActingAs(&partner).Get("/settings/banks").AssertOK().AssertDontSee("Checking")
	c.ActingAs(&partner).From("/settings/banks").PutJSON("/bank-accounts/"+itoa(account.ID), map[string]any{"budget_ids": []int64{}}).AssertNotFound()

	token := personalToken(t, c, &partner)
	listed := call(c, token, "accounts_list_transactions", nil)["structuredContent"].(map[string]any)["transactions"].([]any)
	if len(listed) != 0 {
		t.Fatalf("Alex sees %d of Sam's transactions", len(listed))
	}
}

func TestSimpleFINProblemsAreKeptForThePerson(t *testing.T) {
	c := tests.New(t)
	bank := newFakeBridge(c)
	user := tests.Household(t, c)
	connectBank(t, c, user)

	bank.accounts = httpclienttest.JSON(map[string]any{
		"errlist":  []any{map[string]any{"code": "con.auth", "msg": "Lakeshore Credit Union needs you to sign in again."}},
		"accounts": []any{},
	})
	c.TravelTo(c.Now().Add(7 * time.Hour))
	if _, err := actions.SyncAllBanks(c.Context()); err != nil {
		t.Fatal(err)
	}
	c.AssertDatabaseHas("bank_connections", db.Values{"user_id": user.ID, "last_error": "Lakeshore Credit Union needs you to sign in again."})

	bank.accounts = httpclienttest.Status(403)
	c.TravelTo(c.Now().Add(7 * time.Hour))
	if _, err := actions.SyncAllBanks(c.Context()); err != nil {
		t.Fatal(err)
	}
	connection, _ := model.Query[models.BankConnection]().First(c.Context())
	if connection.LastError == nil || !strings.Contains(*connection.LastError, "refused access") {
		t.Fatalf("last error %v", connection.LastError)
	}
}

func TestBankSyncWaitsBetweenReads(t *testing.T) {
	c := tests.New(t)
	bank := newFakeBridge(c)
	user := tests.Household(t, c)
	connectBank(t, c, user)
	connection, _ := model.Query[models.BankConnection]().First(c.Context())

	if synced, _ := actions.SyncAllBanks(c.Context()); synced != 0 {
		t.Fatalf("synced %d right after connecting", synced)
	}
	c.ActingAs(user).From("/settings/banks").PostJSON("/bank-syncs", map[string]any{"connection_id": connection.ID}).AssertInvalid("connection")

	c.TravelTo(c.Now().Add(15 * time.Minute))
	c.ActingAs(user).From("/settings/banks").PostJSON("/bank-syncs", map[string]any{"connection_id": connection.ID}).AssertRedirectBack()
	bank.AssertSentCount(3) // claim, the first read, and this one
}

func TestClaudeReadsTransactionsAndLinksAnAccount(t *testing.T) {
	c := tests.New(t)
	newFakeBridge(c)
	user := tests.Household(t, c)
	account := connectBank(t, c, user)
	token := personalToken(t, c, user)
	b, _ := actions.CurrentBudget(c.Context(), user, 0)

	found := call(c, token, "accounts_list_transactions", map[string]any{"search": "payroll"})["structuredContent"].(map[string]any)["transactions"].([]any)
	if len(found) != 1 || found[0].(map[string]any)["amount"] != "1200.00" {
		t.Fatalf("found %v", found)
	}

	linked := call(c, token, "accounts_link", map[string]any{"account_id": account.ID, "budget_ids": []int64{b.ID}})
	if linked["isError"] != false {
		t.Fatalf("accounts_link failed: %v", linked)
	}
	c.AssertDatabaseHas("budget_bank_accounts", db.Values{"bank_account_id": account.ID, "budget_id": b.ID})

	listed := call(c, token, "accounts_list", nil)["structuredContent"].(map[string]any)["accounts"].([]any)
	if len(listed) != 1 || listed[0].(map[string]any)["balance"] != "3400.00" {
		t.Fatalf("listed %v", listed)
	}
}

func TestBankReadsStayInsideTheBridgesNinetyDays(t *testing.T) {
	c := tests.New(t)
	bank := newFakeBridge(c)
	user := tests.Household(t, c)
	connectBank(t, c, user)

	bank.AssertSent(func(req *httpclienttest.Request) bool {
		since := startDate(t, req)
		return c.Now().Sub(since) < 89*24*time.Hour && c.Now().Sub(since) > 80*24*time.Hour
	})
}

func TestAnAccountAddedAtSimpleFINLaterComesInWithItsHistory(t *testing.T) {
	c := tests.New(t)
	bank := newFakeBridge(c)
	user := tests.Household(t, c)
	connectBank(t, c, user)

	now := c.Now().Add(7 * time.Hour)
	savings := map[string]any{
		"id": "acct-2", "name": "Savings", "conn_id": "c1", "currency": "USD",
		"balance": "500.00", "balance-date": now.Unix(), "transactions": []any{},
	}
	checking := map[string]any{
		"id": "acct-1", "name": "Checking", "conn_id": "c1", "currency": "USD",
		"balance": "3400.00", "balance-date": now.Unix(), "transactions": []any{},
	}
	bank.accounts = httpclienttest.AnswerFunc(func(req *httpclienttest.Request) httpclienttest.Answer {
		if !strings.Contains(req.URL, "account=acct-2") {
			return httpclienttest.JSON(map[string]any{
				"errlist":     []any{},
				"connections": []any{map[string]any{"conn_id": "c1", "name": "Lakeshore Credit Union"}},
				"accounts":    []any{checking, savings},
			})
		}
		history := map[string]any{}
		for k, v := range savings {
			history[k] = v
		}
		history["transactions"] = []any{map[string]any{"id": "s1", "posted": now.Add(-60 * 24 * time.Hour).Unix(), "amount": "100.00", "description": "Transfer in"}}
		return httpclienttest.JSON(map[string]any{"errlist": []any{}, "accounts": []any{history}})
	})

	c.TravelTo(now)
	if _, err := actions.SyncAllBanks(c.Context()); err != nil {
		t.Fatal(err)
	}

	c.AssertDatabaseHas("bank_accounts", db.Values{"remote_id": "acct-2", "name": "Savings", "bank": "Lakeshore Credit Union", "balance": 50000})
	c.AssertDatabaseHas("bank_transactions", db.Values{"remote_id": "s1", "amount": 10000})
	bank.AssertSent(func(req *httpclienttest.Request) bool {
		return strings.Contains(req.URL, "account=acct-2") && now.Sub(startDate(t, req)) > 80*24*time.Hour
	})
	// The account already known isn't read again in full.
	bank.AssertNotSent(func(req *httpclienttest.Request) bool { return strings.Contains(req.URL, "account=acct-1") })
}

func startDate(t *testing.T, req *httpclienttest.Request) time.Time {
	t.Helper()
	u, err := url.Parse(req.URL)
	if err != nil {
		t.Fatal(err)
	}
	seconds, err := strconv.ParseInt(u.Query().Get("start-date"), 10, 64)
	if err != nil {
		return time.Time{}
	}

	return time.Unix(seconds, 0)
}

func TestASharedAccountShowsToTheHouseholdButStaysTheConnectorsToManage(t *testing.T) {
	c := tests.New(t)
	newFakeBridge(c)
	user := tests.Household(t, c)
	account := connectBank(t, c, user)
	connection, _ := model.Query[models.BankConnection]().First(c.Context())
	partner, err := actions.CreateLogin(c.Context(), user.HouseholdID, "Alex", "alex@autobudget.test", "password")
	if err != nil {
		t.Fatal(err)
	}

	c.ActingAs(&partner).From("/settings/banks").PutJSON("/bank-accounts/"+itoa(account.ID)+"/sharing", map[string]any{"shared": true}).AssertNotFound()
	c.ActingAs(user).From("/settings/banks").PutJSON("/bank-accounts/"+itoa(account.ID)+"/sharing", map[string]any{"shared": true}).AssertRedirectBack()
	c.AssertDatabaseHas("bank_accounts", db.Values{"id": account.ID, "shared": true})

	c.ActingAs(&partner).Get("/settings/banks").AssertOK().AssertSee("Checking").AssertSee(`"mine":false`)
	token := personalToken(t, c, &partner)
	listed := call(c, token, "accounts_list", nil)["structuredContent"].(map[string]any)["accounts"].([]any)
	if len(listed) != 1 || listed[0].(map[string]any)["mine"] != false {
		t.Fatalf("Alex sees %v", listed)
	}
	transactions := call(c, token, "accounts_list_transactions", nil)["structuredContent"].(map[string]any)["transactions"].([]any)
	if len(transactions) != 3 {
		t.Fatalf("Alex sees %d transactions", len(transactions))
	}

	// Alex can link it to a budget, sync it, but not unshare or disconnect it.
	b, _ := actions.CurrentBudget(c.Context(), &partner, 0)
	c.ActingAs(&partner).From("/settings/banks").PutJSON("/bank-accounts/"+itoa(account.ID), map[string]any{"budget_ids": []int64{b.ID}}).AssertRedirectBack()
	c.AssertDatabaseHas("budget_bank_accounts", db.Values{"bank_account_id": account.ID, "budget_id": b.ID})
	c.ActingAs(&partner).From("/settings/banks").PutJSON("/bank-accounts/"+itoa(account.ID)+"/sharing", map[string]any{"shared": false}).AssertInvalid("shared")
	c.ActingAs(&partner).From("/settings/banks").Delete("/settings/banks/" + itoa(connection.ID)).AssertNotFound()
	c.TravelTo(c.Now().Add(15 * time.Minute))
	c.ActingAs(&partner).From("/settings/banks").PostJSON("/bank-syncs", map[string]any{"connection_id": connection.ID}).AssertRedirectBack()

	// Unshared, it's gone for Alex again.
	c.ActingAs(user).From("/settings/banks").PutJSON("/bank-accounts/"+itoa(account.ID)+"/sharing", map[string]any{"shared": false}).AssertRedirectBack()
	c.ActingAs(&partner).Get("/settings/banks").AssertOK().AssertDontSee("Checking")
	c.ActingAs(&partner).From("/settings/banks").PostJSON("/bank-syncs", map[string]any{"connection_id": connection.ID}).AssertNotFound()
}
