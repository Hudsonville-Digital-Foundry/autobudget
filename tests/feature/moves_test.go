package feature_test

import (
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"autobudget/actions"
	"autobudget/budget"
	"autobudget/models"
	"autobudget/tests"
)

// twoBudgets is the test household with a second budget, Escrow, that Sam's paycheck also pays.
func twoBudgets(t *testing.T, c *laraveltest.Client) (*models.User, actions.Budget, actions.Budget) {
	t.Helper()
	user := tests.Household(t, c)
	sam := tests.Members(t, c, user)[0]
	escrow, err := actions.CreateBudget(c.Context(), user, actions.BudgetDetails{Name: "Escrow", Deposits: []actions.DepositDetails{{MemberID: sam.ID}}})
	if err != nil {
		t.Fatal(err)
	}

	return user, load(t, c, tests.Budgets(t, c, user)[0]), load(t, c, escrow)
}

func load(t *testing.T, c *laraveltest.Client, account models.Budget) actions.Budget {
	t.Helper()
	b, err := actions.LoadBudget(c.Context(), account)
	if err != nil {
		t.Fatal(err)
	}

	return b
}

func addCard(t *testing.T, c *laraveltest.Client, user *models.User, b actions.Budget, name string) models.Card {
	t.Helper()
	card, err := actions.CreateCard(c.Context(), user, b, actions.CardDetails{Name: name, CloseDay: 5, DueDay: 28})
	if err != nil {
		t.Fatal(err)
	}

	return card
}

func addBill(t *testing.T, c *laraveltest.Client, b actions.Budget, name string, amount int64, card *models.Card) models.SetAside {
	t.Helper()
	d := actions.SetAsideDetails{Name: name, Kind: models.Bill, Amount: amount, Every: 1, Unit: "month", NextDue: date.Today(c.Context()).AddDays(20)}
	if card != nil {
		d.CardID = &card.ID
	}
	s, err := actions.CreateSetAside(c.Context(), b, d)
	if err != nil {
		t.Fatal(err)
	}

	return s
}

func TestMovingABillKeepsEverythingAndLeavesATodo(t *testing.T) {
	c := tests.New(t)
	newFakeBridge(c)
	user, bills, escrow := twoBudgets(t, c)
	account := connectBank(t, c, user)
	if _, err := actions.LinkBankAccount(c.Context(), user, account, []int64{escrow.Budget.ID}); err != nil {
		t.Fatal(err)
	}
	visa := addCard(t, c, user, bills, "Visa")
	bills = load(t, c, bills.Budget)
	water := addBill(t, c, bills, "Water", 6000, nil)
	netflix := addBill(t, c, bills, "Netflix", 1800, &visa)
	bills = load(t, c, bills.Budget)
	loan, err := actions.CreateLoan(c.Context(), user, bills, actions.LoanDetails{
		Name: "Car", Kind: budget.DebtAutoUsed, Rate: 6_000, Balance: 1_000_000, Payment: 30_000, SetAsideID: &water.ID,
	}, false)
	if err != nil {
		t.Fatal(err)
	}

	c.ActingAs(user).From("/set-asides").PostJSON("/moves", map[string]any{"kind": "set_aside", "id": water.ID, "budget_id": escrow.Budget.ID}).
		AssertRedirect("/set-asides")
	c.AssertDatabaseHas("set_asides", db.Values{"id": water.ID, "budget_id": escrow.Budget.ID, "amount": 6000})
	c.AssertDatabaseHas("loans", db.Values{"id": loan.ID, "budget_id": escrow.Budget.ID, "set_aside_id": water.ID})
	c.AssertDatabaseHas("todos", db.Values{"budget_id": escrow.Budget.ID, "text": "Switch Water to pay from Lakeshore Credit Union Checking", "done_at": nil})

	// A bill on a card stays on it, and the card is shared with the new budget, so there's nothing to change at the bank.
	c.ActingAs(user).From("/set-asides").PostJSON("/moves", map[string]any{"kind": "set_aside", "id": netflix.ID, "budget_id": escrow.Budget.ID}).
		AssertRedirect("/set-asides")
	c.AssertDatabaseHas("set_asides", db.Values{"id": netflix.ID, "budget_id": escrow.Budget.ID, "card_id": visa.ID})
	c.AssertDatabaseHas("budget_cards", db.Values{"budget_id": escrow.Budget.ID, "card_id": visa.ID})
	c.AssertDatabaseCount("todos", 1)
	if plan := load(t, c, escrow.Budget).Plan(c.Context()); len(plan.Cards) != 1 {
		t.Fatalf("Escrow plans for %d cards, want the shared Visa", len(plan.Cards))
	}

	c.ActingAs(user).From("/set-asides").PostJSON("/moves", map[string]any{"kind": "set_aside", "id": water.ID, "budget_id": escrow.Budget.ID}).
		AssertInvalid("budget_id")

	home := tests.Page(c.ActingAs(user).Get("/"), "Home")
	todos := home.Prop[[]map[string]any]("todos")
	if len(todos) != 1 {
		t.Fatalf("home shows to-dos %v", todos)
	}
	c.ActingAs(user).From("/").PutJSON("/todos/"+itoa(int64(todos[0]["id"].(float64))), map[string]any{"done": true}).AssertRedirectBack()
	c.AssertDatabaseHas("todos", db.Values{"budget_id": escrow.Budget.ID, "done_by_user_id": user.ID})
	c.AssertDatabaseMissing("todos", db.Values{"done_at": nil})
}

func TestMovingAPaycheckOnlyBillToABudgetThatPaycheckDoesntPay(t *testing.T) {
	c := tests.New(t)
	user, bills, _ := twoBudgets(t, c)
	alex, err := actions.CreateMember(c.Context(), bills, actions.MemberDetails{Name: "Alex", Frequency: string(budget.Weekly), NextPayday: date.Today(c.Context()).AddDays(2)})
	if err != nil {
		t.Fatal(err)
	}
	bills = load(t, c, bills.Budget)
	gym := addBill(t, c, bills, "Gym", 4000, nil)
	d := actions.DetailsOf(gym)
	d.MemberID = &alex.ID
	gym, err = actions.UpdateSetAside(c.Context(), bills, gym, d)
	if err != nil {
		t.Fatal(err)
	}
	private, err := actions.CreateBudget(c.Context(), user, actions.BudgetDetails{Name: "Mine", Private: true, Deposits: []actions.DepositDetails{{MemberID: bills.Members[0].ID}}})
	if err != nil {
		t.Fatal(err)
	}

	_, moved, err := actions.MoveSetAside(c.Context(), user, gym, private)
	if err != nil {
		t.Fatal(err)
	}
	c.AssertDatabaseHas("set_asides", db.Values{"id": gym.ID, "budget_id": private.ID, "member_id": nil})
	if len(moved.Notes) != 1 || !strings.Contains(moved.Notes[0], "Alex's paycheck") {
		t.Fatalf("notes %v", moved.Notes)
	}

	// The to-do for a private budget is its owner's alone.
	partner, err := actions.CreateLogin(c.Context(), user.HouseholdID, "Alex", "alex@autobudget.test", "password")
	if err != nil {
		t.Fatal(err)
	}
	if todos, _ := actions.Todos(c.Context(), &partner); len(todos) != 0 {
		t.Fatalf("Alex sees %v", todos)
	}
	if todos, _ := actions.Todos(c.Context(), user); len(todos) != 1 || todos[0].Text != "Switch Gym to pay from the Mine account" {
		t.Fatalf("Sam sees %v", todos)
	}
}

func TestMovingACardWithOrWithoutItsBills(t *testing.T) {
	c := tests.New(t)
	user, bills, escrow := twoBudgets(t, c)
	visa := addCard(t, c, user, bills, "Visa")
	amex := addCard(t, c, user, bills, "Amex")
	bills = load(t, c, bills.Budget)
	netflix := addBill(t, c, bills, "Netflix", 1800, &visa)
	gym := addBill(t, c, bills, "Gym", 4000, &amex)

	c.ActingAs(user).From("/debts").PostJSON("/moves", map[string]any{"kind": "card", "id": visa.ID, "budget_id": escrow.Budget.ID, "bills": true}).
		AssertRedirect("/debts")
	c.AssertDatabaseHas("cards", db.Values{"id": visa.ID, "budget_id": escrow.Budget.ID, "archived_at": nil})
	c.AssertDatabaseHas("set_asides", db.Values{"id": netflix.ID, "budget_id": escrow.Budget.ID, "card_id": visa.ID})
	c.AssertDatabaseHas("todos", db.Values{"text": "Switch the Visa autopay to pay from the Escrow account"})
	c.AssertDatabaseMissing("budget_cards", db.Values{"card_id": visa.ID})

	// Without its bills, the old budget keeps them on the card through sharing.
	c.ActingAs(user).From("/debts").PostJSON("/moves", map[string]any{"kind": "card", "id": amex.ID, "budget_id": escrow.Budget.ID, "bills": false}).
		AssertRedirect("/debts")
	c.AssertDatabaseHas("cards", db.Values{"id": amex.ID, "budget_id": escrow.Budget.ID})
	c.AssertDatabaseHas("set_asides", db.Values{"id": gym.ID, "budget_id": bills.Budget.ID, "card_id": amex.ID})
	c.AssertDatabaseHas("budget_cards", db.Values{"budget_id": bills.Budget.ID, "card_id": amex.ID})
	if cards := load(t, c, bills.Budget).Cards; len(cards) != 1 || cards[0].ID != amex.ID || cards[0].BudgetID != escrow.Budget.ID {
		t.Fatalf("Bills uses cards %v", cards)
	}
}

func TestACardSharedWithAnotherBudget(t *testing.T) {
	c := tests.New(t)
	user, bills, escrow := twoBudgets(t, c)
	visa := addCard(t, c, user, bills, "Visa")

	d := actions.CardDetailsOf(visa)
	d.SharedWith = []int64{escrow.Budget.ID}
	visa, err := actions.UpdateCard(c.Context(), user, visa, d)
	if err != nil {
		t.Fatal(err)
	}
	if len(visa.SharedWith) != 1 || visa.SharedWith[0] != escrow.Budget.ID {
		t.Fatalf("shared with %v", visa.SharedWith)
	}
	escrow = load(t, c, escrow.Budget)
	tax := addBill(t, c, escrow, "Insurance", 9000, &visa)

	// The card's carried balance counts once, in the budget that pays it.
	d = actions.CardDetailsOf(visa)
	d.CarriesBalance, d.Rate, d.Balance, d.Payment = true, ptr(int64(24_990)), ptr(int64(200_000)), ptr(int64(10_000))
	if visa, err = actions.UpdateCard(c.Context(), user, visa, d); err != nil {
		t.Fatal(err)
	}
	for _, b := range []actions.Budget{load(t, c, bills.Budget), load(t, c, escrow.Budget)} {
		debts, err := actions.DebtsFor(c.Context(), b)
		if err != nil {
			t.Fatal(err)
		}
		want := 0
		if b.Budget.ID == bills.Budget.ID {
			want = 1
		}
		if len(debts.Report.Debts) != want {
			t.Fatalf("%s reports %d debts, want %d", b.Budget.Name, len(debts.Report.Debts), want)
		}
	}

	d = actions.CardDetailsOf(visa)
	d.SharedWith = []int64{}
	if _, err := actions.UpdateCard(c.Context(), user, visa, d); err != nil {
		t.Fatal(err)
	}
	c.AssertDatabaseHas("set_asides", db.Values{"id": tax.ID, "card_id": nil})
	c.AssertDatabaseCount("budget_cards", 0)
}

func TestAnAccountSplitsItsBalanceByWhatEachBudgetNeeds(t *testing.T) {
	c := tests.New(t)
	user, bills, escrow := twoBudgets(t, c)
	c.TravelTo(c.Now().Add(48 * time.Hour))
	newFakeBridge(c)
	checking := connectBank(t, c, user)
	addBill(t, c, escrow, "Property tax", 180000, nil)

	// A savings account only Escrow follows.
	savings := models.BankAccount{BankConnectionID: checking.BankConnectionID, RemoteID: "acct-2", Name: "Savings", Bank: "Lakeshore Credit Union", Currency: "USD", Balance: 10000, BalanceAt: c.Now()}
	if err := model.Create(c.Context(), &savings); err != nil {
		t.Fatal(err)
	}

	c.ActingAs(user).From("/settings/banks").PutJSON("/bank-accounts/"+itoa(checking.ID), map[string]any{"budget_ids": []int64{bills.Budget.ID, escrow.Budget.ID}}).
		AssertRedirectBack()
	c.ActingAs(user).From("/settings/banks").PutJSON("/bank-accounts/"+itoa(savings.ID), map[string]any{"budget_ids": []int64{escrow.Budget.ID}}).
		AssertRedirectBack()

	latest := func(b actions.Budget) models.CheckIn {
		checkIn, err := model.Query[models.CheckIn]().WhereEq("budget_id", b.Budget.ID).WhereNotNull("bank_account_id").OrderByDesc("id").First(c.Context())
		if err != nil {
			t.Fatal(err)
		}
		return checkIn
	}
	fromBills, fromEscrow := latest(bills), latest(escrow)
	// Checking held $2,200 at the end of yesterday, split between the two; savings adds $100 to Escrow.
	if total := fromBills.Balance + fromEscrow.Balance; total < 229_999 || total > 230_001 {
		t.Fatalf("Bills %d + Escrow %d = %d, want 230000", fromBills.Balance, fromEscrow.Balance, total)
	}
	if fromBills.Balance <= 0 || fromEscrow.Balance <= 10000 {
		t.Fatalf("Bills %d, Escrow %d: each should get a share", fromBills.Balance, fromEscrow.Balance)
	}
	if !strings.Contains(*fromEscrow.Note, "part of Lakeshore Credit Union Checking") || !strings.Contains(*fromEscrow.Note, "Savings") {
		t.Fatalf("note %q", *fromEscrow.Note)
	}

	accounts, err := actions.BankConnections(c.Context(), user)
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range accounts[0].Accounts {
		if a.ID == checking.ID && len(a.BudgetIDs) != 2 {
			t.Fatalf("checking keeps %v up to date", a.BudgetIDs)
		}
	}
}

func TestClaudeMovesThingsBetweenBudgets(t *testing.T) {
	c := tests.New(t)
	user, bills, escrow := twoBudgets(t, c)
	token := personalToken(t, c, user)
	visa := addCard(t, c, user, bills, "Visa")
	bills = load(t, c, bills.Budget)
	water := addBill(t, c, bills, "Water", 6000, nil)

	moved := call(c, token, "setasides_move", map[string]any{"set_aside_id": water.ID, "to_budget": "Escrow"})
	if moved["isError"] != false {
		t.Fatalf("setasides_move failed: %v", moved)
	}
	todos := moved["structuredContent"].(map[string]any)["todos"].([]any)
	if len(todos) != 1 {
		t.Fatalf("todos %v", todos)
	}
	c.AssertDatabaseHas("set_asides", db.Values{"id": water.ID, "budget_id": escrow.Budget.ID})

	if moved := call(c, token, "cards_move", map[string]any{"card_id": visa.ID, "to_budget": escrow.Budget.ID}); moved["isError"] != false {
		t.Fatalf("cards_move failed: %v", moved)
	}
	c.AssertDatabaseHas("cards", db.Values{"id": visa.ID, "budget_id": escrow.Budget.ID})

	if shared := call(c, token, "cards_update", map[string]any{"card_id": visa.ID, "shared_with": []int64{bills.Budget.ID}}); shared["isError"] != false {
		t.Fatalf("cards_update failed: %v", shared)
	}
	c.AssertDatabaseHas("budget_cards", db.Values{"budget_id": bills.Budget.ID, "card_id": visa.ID})

	listed := call(c, token, "todos_list", nil)["structuredContent"].(map[string]any)["todos"].([]any)
	if len(listed) != 2 {
		t.Fatalf("todos_list %v", listed)
	}
	id := listed[0].(map[string]any)["id"]
	if done := call(c, token, "todos_update", map[string]any{"todo_id": id, "done": true}); done["structuredContent"].(map[string]any)["done"] != true {
		t.Fatalf("todos_update %v", done)
	}
}

func ptr[T any](v T) *T { return &v }
