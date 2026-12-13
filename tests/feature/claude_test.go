package feature_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"autobudget/actions"
	"autobudget/claude"
	"autobudget/models"
	"autobudget/tests"
)

const claudeKey = "sk-ant-test-key-1234"

// fakeClaude answers like the Claude API: it accepts claudeKey, and each question gets the next
// answer, as the JSON the request's schema asked for.
type fakeClaude struct {
	answers []map[string]any
	asked   []map[string]any
}

func withClaude(c *laraveltest.Client, bank *fakeBridge) *fakeClaude {
	f := &fakeClaude{}
	bank.Respond(claude.ModelsURL, httpclienttest.AnswerFunc(func(r *httpclienttest.Request) httpclienttest.Answer {
		if !r.HasHeader("x-api-key", claudeKey) {
			return httpclienttest.JSON(map[string]any{"error": map[string]any{"message": "invalid x-api-key"}}).WithStatus(http.StatusUnauthorized)
		}
		return httpclienttest.JSON(map[string]any{"data": []any{}})
	})).Respond(claude.MessagesURL, httpclienttest.AnswerFunc(func(r *httpclienttest.Request) httpclienttest.Answer {
		body, _ := r.JSON[map[string]any]()
		f.asked = append(f.asked, body)
		answer := map[string]any{"matches": []any{}, "rules": []any{}}
		if len(f.answers) > 0 {
			answer, f.answers = f.answers[0], f.answers[1:]
		}
		text, _ := json.Marshal(answer)
		return httpclienttest.JSON(map[string]any{
			"model": "claude-haiku-5-5", "stop_reason": "end_turn",
			"content": []any{map[string]any{"type": "text", "text": string(text)}},
			"usage":   map[string]any{"input_tokens": 2000, "output_tokens": 400},
		})
	}))

	return f
}

// prompt is what Autobudget told Claude in its i-th question.
func (f *fakeClaude) prompt(t *testing.T, i int) map[string]any {
	t.Helper()
	var prompt map[string]any
	messages := f.asked[i]["messages"].([]any)
	if err := json.Unmarshal([]byte(messages[0].(map[string]any)["content"].(string)), &prompt); err != nil {
		t.Fatal(err)
	}

	return prompt
}

func saveClaudeKey(t *testing.T, c *laraveltest.Client, user *models.User) {
	t.Helper()
	c.ActingAs(user).From("/settings/banks").PutJSON("/settings/claude", map[string]any{
		"key": claudeKey, "model": "claude-haiku-5-5", "monthly_limit": "5",
	}).AssertRedirect("/settings/banks")
}

func TestSavingAClaudeKeyChecksItAndKeepsItSecret(t *testing.T) {
	c := tests.New(t)
	bank, s := withSpending(t, c)
	withClaude(c, bank)

	c.ActingAs(s.user).From("/settings/banks").PutJSON("/settings/claude", map[string]any{
		"key": "sk-ant-wrong", "model": "claude-haiku-5-5", "monthly_limit": "5",
	}).AssertInvalid("key")
	c.AssertDatabaseCount("claude_settings", 0)

	saveClaudeKey(t, c, s.user)
	c.AssertDatabaseHas("claude_settings", db.Values{"household_id": s.user.HouseholdID, "model": "claude-haiku-5-5", "monthly_limit": 500})
	c.AssertDatabaseMissing("claude_settings", db.Values{"api_key": claudeKey})

	page := c.ActingAs(s.user).Get("/settings/banks").AssertOK()
	if strings.Contains(page.Body, claudeKey) || !strings.Contains(page.Body, "…1234") {
		t.Fatal("the page should show only the key's last four characters")
	}

	// Changing the model keeps the saved key.
	c.ActingAs(s.user).From("/settings/banks").PutJSON("/settings/claude", map[string]any{"model": "claude-opus-5-5", "monthly_limit": "10"}).
		AssertRedirect("/settings/banks").AssertValid()
	setting, err := model.Query[models.ClaudeSetting]().First(c.Context())
	if err != nil || setting.APIKey.Value != claudeKey || setting.Model != "claude-opus-5-5" {
		t.Fatalf("setting %+v, %v", setting, err)
	}

	c.ActingAs(s.user).From("/settings/banks").Delete("/settings/claude").AssertRedirect("/settings/banks")
	c.AssertDatabaseCount("claude_settings", 0)
}

func TestClaudeSuggestsMatchesAndARuleToAccept(t *testing.T) {
	c := tests.New(t)
	bank, s := withSpending(t, c)
	bankWith(c, bank,
		[4]any{"r1", "COSTCO WHSE #1234 WYOMING MI", "-150.00", 0},
		[4]any{"k1", "KROGER #812 GRANDVILLE MI", "-64.10", 1},
		[4]any{"p1", "SHELL OIL 5741", "-41.00", 2},
	)
	resync(t, c)
	fake := withClaude(c, bank)
	saveClaudeKey(t, c, s.user)
	kroger := transactionNamed(t, c, "k1")
	fake.answers = []map[string]any{{
		"matches": []any{
			map[string]any{"transaction_id": kroger.ID, "set_aside_id": s.groceries.ID, "reason": "Kroger is a grocery store.", "rule": "KROGER"},
			// An id Claude wasn't given is ignored.
			map[string]any{"transaction_id": 999999, "set_aside_id": s.groceries.ID, "reason": "", "rule": ""},
		},
		"rules": []any{},
	}}

	if err := actions.SuggestEverywhere(c.Context()); err != nil {
		t.Fatal(err)
	}
	if format := fake.asked[0]["output_config"].(map[string]any)["format"].(map[string]any); format["type"] != "json_schema" || fake.asked[0]["model"] != "claude-haiku-5-5" {
		t.Fatalf("asked %v", fake.asked[0])
	}
	prompt := fake.prompt(t, 0)
	if got := len(prompt["unmatched_purchases"].([]any)); got != 3 {
		t.Fatalf("asked about %d purchases: %v", got, prompt)
	}
	c.AssertDatabaseCount("match_suggestions", 1)
	c.AssertDatabaseHas("match_suggestions", db.Values{"bank_transaction_id": kroger.ID, "set_aside_id": s.groceries.ID, "amount": 6410, "rule": "kroger"})
	c.AssertDatabaseCount("claude_usage", 1)

	// Each purchase is asked about once.
	if err := actions.SuggestEverywhere(c.Context()); err != nil {
		t.Fatal(err)
	}
	if len(fake.asked) != 1 {
		t.Fatalf("asked Claude %d times", len(fake.asked))
	}

	c.ActingAs(s.user).Get("/spending").AssertOK()
	c.ActingAs(s.user).From("/spending").PutJSON("/transactions/"+itoa(kroger.ID)+"/suggestion", map[string]any{"remember": true}).
		AssertRedirect("/spending").AssertValid()
	c.AssertDatabaseHas("transaction_matches", db.Values{"bank_transaction_id": kroger.ID, "set_aside_id": s.groceries.ID, "amount": 6410})
	c.AssertDatabaseHas("match_rules", db.Values{"pattern": "kroger", "set_aside_id": s.groceries.ID})
	c.AssertDatabaseCount("match_suggestions", 0)

	// The next Kroger trip matches by the rule, so Claude never sees it.
	bankWith(c, bank, [4]any{"k2", "KROGER #812 GRANDVILLE MI", "-30.00", 0})
	resync(t, c)
	c.AssertDatabaseHas("transaction_matches", db.Values{"bank_transaction_id": transactionNamed(t, c, "k2").ID, "set_aside_id": s.groceries.ID})
	if err := actions.SuggestEverywhere(c.Context()); err != nil {
		t.Fatal(err)
	}
	if len(fake.asked) != 1 {
		t.Fatalf("asked Claude %d times", len(fake.asked))
	}
}

func TestADismissedSuggestionLeavesThePurchaseAlone(t *testing.T) {
	c := tests.New(t)
	bank, s := withSpending(t, c)
	fake := withClaude(c, bank)
	saveClaudeKey(t, c, s.user)
	receipt := transactionNamed(t, c, "r1")
	fake.answers = []map[string]any{{
		"matches": []any{map[string]any{"transaction_id": receipt.ID, "set_aside_id": s.gifts.ID, "reason": "", "rule": "not in the description"}},
		"rules":   []any{},
	}}
	if _, err := actions.SuggestNow(c.Context(), s.user); err != nil {
		t.Fatal(err)
	}
	// A rule that isn't part of the description is dropped.
	c.AssertDatabaseHas("match_suggestions", db.Values{"bank_transaction_id": receipt.ID, "rule": nil})

	c.ActingAs(s.user).From("/spending").Delete("/transactions/" + itoa(receipt.ID) + "/suggestion").AssertRedirect("/spending")
	c.AssertDatabaseCount("match_suggestions", 0)
	c.AssertDatabaseCount("transaction_matches", 0)
}

func TestClaudeProposesRulesForPurchasesMatchedByHand(t *testing.T) {
	c := tests.New(t)
	bank, s := withSpending(t, c)
	bankWith(c, bank,
		[4]any{"r1", "COSTCO WHSE #1234 WYOMING MI", "-150.00", 0},
		[4]any{"r2", "COSTCO WHSE #1234 WYOMING MI 11/30", "-88.00", 9},
		[4]any{"r3", "COSTCO GAS #1234", "-40.00", 3},
	)
	resync(t, c)
	for _, id := range []string{"r1", "r2"} {
		c.ActingAs(s.user).From("/spending").PutJSON("/transactions/"+itoa(transactionNamed(t, c, id).ID)+"/matches", map[string]any{
			"splits": []map[string]any{{"set_aside_id": s.groceries.ID, "amount": "10"}},
		}).AssertValid()
	}
	c.ActingAs(s.user).From("/spending").PutJSON("/transactions/"+itoa(transactionNamed(t, c, "r3").ID)+"/matches", map[string]any{
		"splits": []map[string]any{{"set_aside_id": s.gifts.ID, "amount": "40"}},
	}).AssertValid()

	fake := withClaude(c, bank)
	saveClaudeKey(t, c, s.user)
	fake.answers = []map[string]any{{
		"matches": []any{},
		"rules": []any{
			map[string]any{"set_aside_id": s.groceries.ID, "pattern": "COSTCO WHSE", "reason": "You match Costco runs to Groceries."},
			// Too broad: it would also catch the gas station matched to gifts.
			map[string]any{"set_aside_id": s.groceries.ID, "pattern": "costco", "reason": ""},
		},
	}}
	got, err := actions.SuggestNow(c.Context(), s.user)
	if err != nil || got.Rules != 1 {
		t.Fatalf("suggested %+v, %v", got, err)
	}
	groups := fake.prompt(t, 0)["matched_by_hand"].([]any)
	if len(groups) != 1 {
		t.Fatalf("matched by hand %v", groups)
	}
	suggestion, err := model.Query[models.RuleSuggestion]().First(c.Context())
	if err != nil || suggestion.Pattern != "costco whse" || suggestion.Seen != 2 {
		t.Fatalf("rule suggestion %+v, %v", suggestion, err)
	}

	// Nothing new was matched by hand since, so the next look doesn't ask Claude.
	if _, err := actions.SuggestNow(c.Context(), s.user); err != nil {
		t.Fatal(err)
	}
	if len(fake.asked) != 1 {
		t.Fatalf("asked Claude %d times", len(fake.asked))
	}

	c.ActingAs(s.user).From("/spending").Put("/rule-suggestions/"+itoa(suggestion.ID), nil).AssertRedirect("/spending").AssertValid()
	c.AssertDatabaseHas("match_rules", db.Values{"pattern": "costco whse", "set_aside_id": s.groceries.ID})
	c.AssertDatabaseCount("rule_suggestions", 0)
}

func TestClaudeStopsAtTheMonthlyLimit(t *testing.T) {
	c := tests.New(t)
	bank, s := withSpending(t, c)
	fake := withClaude(c, bank)
	saveClaudeKey(t, c, s.user)
	if err := model.Create(c.Context(), &models.ClaudeUsage{HouseholdID: s.user.HouseholdID, Model: "claude-haiku-5-5", CostMicros: 5_000_000}); err != nil {
		t.Fatal(err)
	}

	if _, err := actions.SuggestNow(c.Context(), s.user); err == nil {
		t.Fatal("expected the limit to stop it")
	}
	if len(fake.asked) != 0 {
		t.Fatal("asked Claude past the limit")
	}
	setting, _ := model.Query[models.ClaudeSetting]().First(c.Context())
	if setting.LastError == nil || !strings.Contains(*setting.LastError, "$5.00 limit is used up") {
		t.Fatalf("last error %v", setting.LastError)
	}
}

func TestClaudesSuggestionsOverMCP(t *testing.T) {
	c := tests.New(t)
	bank, s := withSpending(t, c)
	fake := withClaude(c, bank)
	token := personalToken(t, c, s.user)
	receipt := transactionNamed(t, c, "r1")

	notSetUp := call(c, token, "spending_suggest_matches", nil)
	if notSetUp["isError"] != true {
		t.Fatalf("suggesting without a key %v", notSetUp)
	}

	saveClaudeKey(t, c, s.user)
	fake.answers = []map[string]any{{
		"matches": []any{map[string]any{"transaction_id": receipt.ID, "set_aside_id": s.groceries.ID, "reason": "Costco runs go to groceries.", "rule": "costco whse"}},
		"rules":   []any{},
	}}
	if ran := call(c, token, "spending_suggest_matches", nil); ran["isError"] != false {
		t.Fatalf("spending_suggest_matches failed: %v", ran)
	}
	listed := call(c, token, "spending_list_suggestions", nil)["structuredContent"].(map[string]any)
	matches := listed["matches"].([]any)
	if len(matches) != 1 || matches[0].(map[string]any)["set_aside"] != "Groceries" || listed["claude"].(map[string]any)["set_up"] != true {
		t.Fatalf("listed %v", listed)
	}
	if accepted := call(c, token, "spending_accept_suggestion", map[string]any{"transaction_id": receipt.ID}); accepted["isError"] != false {
		t.Fatalf("spending_accept_suggestion failed: %v", accepted)
	}
	c.AssertDatabaseHas("transaction_matches", db.Values{"bank_transaction_id": receipt.ID, "set_aside_id": s.groceries.ID})
	c.AssertDatabaseCount("match_rules", 0)
}
