package feature_test

import (
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"autobudget/models"
	"autobudget/tests"
)

func TestBillsChargedToACardLeaveOnItsAutopay(t *testing.T) {
	c := tests.New(t)
	user := tests.Household(t, c)
	sam := tests.Members(t, c, user)[0]
	rent := tests.SetAsides(t, c, user)[0]

	c.ActingAs(user).From("/set-asides").PostJSON("/cards", map[string]any{"name": "Visa", "close_day": 20, "due_day": 15}).AssertRedirectBack()
	card, err := model.Query[models.Card]().WhereEq("name", "Visa").First(c.Context())
	if err != nil {
		t.Fatal(err)
	}

	c.ActingAs(user).From("/set-asides").PutJSON("/set-asides/"+itoa(rent.ID), map[string]any{
		"name": "Rent", "kind": "bill", "amount": "1200", "every": 1, "unit": "month", "next_due": rent.NextDue.String(), "card_id": card.ID,
	}).AssertRedirect("/set-asides")
	c.AssertDatabaseHas("set_asides", db.Values{"id": rent.ID, "card_id": card.ID})

	home := tests.Page(c.ActingAs(user).Get("/"), "Home")
	for _, event := range home.Prop[[]map[string]any]("plan.timeline") {
		if event["label"] == "Rent" {
			t.Fatal("rent should leave with the card payment, not on its due date")
		}
	}
	cards := home.Prop[[]map[string]any]("plan.cards")
	if len(cards) != 1 || cards[0]["name"] != "Visa" {
		t.Fatalf("plan cards = %v", cards)
	}

	// A card from another budget can't be used.
	c.ActingAs(user).From("/settings").PostJSON("/budgets", map[string]any{"name": "Escrow", "deposits": []map[string]any{{"member_id": sam.ID}}}).
		AssertRedirectBack()
	due := date.Today(c.Context()).AddDays(30).String()
	c.ActingAs(user).From("/set-asides").PostJSON("/set-asides", map[string]any{
		"name": "Tax", "kind": "bill", "amount": "100", "every": 1, "unit": "year", "next_due": due, "card_id": card.ID,
	}).AssertInvalid("card_id")

	c.ActingAs(user).From("/set-asides").Delete("/cards/" + itoa(card.ID)).AssertRedirectBack()
	c.AssertDatabaseHas("set_asides", db.Values{"id": rent.ID, "card_id": nil})
	c.AssertDatabaseMissing("cards", db.Values{"id": card.ID, "archived_at": nil})

	c.ActingAs(user).From("/set-asides").PostJSON("/cards", map[string]any{"name": "Bad", "close_day": 40, "due_day": 15}).AssertInvalid("close_day")
}

func TestClaudeChargesBillsToACard(t *testing.T) {
	c := tests.New(t)
	user := tests.Household(t, c)
	token := personalToken(t, c, user)
	rent := tests.SetAsides(t, c, user)[0]

	created := call(c, token, "cards_create", map[string]any{"name": "Visa", "close_day": 20, "due_day": 15})
	if created["isError"] != false {
		t.Fatalf("cards_create failed: %v", created)
	}
	cardID := created["structuredContent"].(map[string]any)["id"]

	call(c, token, "setasides_update", map[string]any{"set_aside_id": rent.ID, "card_id": cardID})
	c.AssertDatabaseHas("set_asides", db.Values{"id": rent.ID, "card_id": cardID})

	listed := call(c, token, "cards_list", nil)["structuredContent"].(map[string]any)["cards"].([]any)
	if len(listed) != 1 || listed[0].(map[string]any)["charged"].([]any)[0] != "Rent" {
		t.Fatalf("cards_list = %v", listed)
	}

	call(c, token, "cards_update", map[string]any{"card_id": cardID, "due_day": 10})
	c.AssertDatabaseHas("cards", db.Values{"id": cardID, "due_day": 10})
	call(c, token, "cards_archive", map[string]any{"card_id": cardID})
	c.AssertDatabaseHas("set_asides", db.Values{"id": rent.ID, "card_id": nil})
}
