package feature_test

import (
	"encoding/json"
	"strings"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"autobudget/mcp"
	"autobudget/models"
	"autobudget/tests"
)

func call(c *laraveltest.Client, token, name string, arguments map[string]any) map[string]any {
	res := c.WithToken(token).PostJSON("/mcp", map[string]any{
		"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": map[string]any{"name": name, "arguments": arguments},
	}).AssertOK()

	return res.JSON[map[string]any]()["result"].(map[string]any)
}

func personalToken(t *testing.T, c *laraveltest.Client, user *models.User) string {
	t.Helper()
	_, secret, err := mcp.Personal(c.Context(), user, "Claude Code")
	if err != nil {
		t.Fatal(err)
	}

	return secret
}

func TestClaudeWorksTheBudgetOverMCP(t *testing.T) {
	c := tests.New(t)
	user := tests.Household(t, c)
	token := personalToken(t, c, user)
	today := date.Today(c.Context())

	c.PostJSON("/mcp", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/list"}).AssertUnauthorized()
	listed := c.WithToken(token).PostJSON("/mcp", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/list"}).AssertOK()
	if !strings.Contains(listed.Body, "budget_status") || !strings.Contains(listed.Body, "setasides_create") {
		t.Fatalf("tools/list = %s", listed.Body)
	}

	status := call(c, token, "budget_status", nil)
	if status["isError"] != false {
		t.Fatalf("budget_status failed: %v", status)
	}
	structured := status["structuredContent"].(map[string]any)
	if structured["steady_total"] != "553.85" {
		t.Fatalf("steady_total = %v, want 553.85", structured["steady_total"])
	}

	tried := call(c, token, "budget_try_change", map[string]any{"set_aside": map[string]any{"name": "Gym", "amount": "40", "next_due": today.AddDays(5).String()}})
	if after := tried["structuredContent"].(map[string]any)["steady_after"]; after != "572.31" {
		t.Fatalf("steady_after = %v", after)
	}
	c.AssertDatabaseMissing("set_asides", db.Values{"name": "Gym"})

	created := call(c, token, "setasides_create", map[string]any{"name": "Gym", "amount": 40, "next_due": today.AddDays(5).String()})
	id := created["structuredContent"].(map[string]any)["id"]
	c.AssertDatabaseHas("set_asides", db.Values{"name": "Gym", "amount": 4000, "unit": "month", "every": 1})

	call(c, token, "setasides_update", map[string]any{"set_aside_id": id, "amount": "45.50"})
	c.AssertDatabaseHas("set_asides", db.Values{"name": "Gym", "amount": 4550})

	call(c, token, "checkins_record", map[string]any{"balance": "900", "note": "Checked the app"})
	c.AssertDatabaseHas("check_ins", db.Values{"balance": 90000, "note": "Checked the app"})

	history := call(c, token, "budget_history", nil)
	rows := history["structuredContent"].(map[string]any)["check_ins"].([]any)
	if len(rows) != 2 {
		t.Fatalf("history has %d check-ins, want 2", len(rows))
	}

	call(c, token, "setasides_archive", map[string]any{"set_aside_id": id})
	if failed := call(c, token, "setasides_archive", map[string]any{"set_aside_id": id}); failed["isError"] != true {
		t.Fatal("archiving twice should fail")
	}

	sam := tests.Members(t, c, user)[0]
	call(c, token, "members_update", map[string]any{"member_id": sam.ID, "take_home": "2500"})
	c.AssertDatabaseHas("members", db.Values{"id": sam.ID, "take_home": 250000, "frequency": "biweekly"})
	call(c, token, "members_create", map[string]any{"name": "Alex", "frequency": "monthly", "next_payday": today.AddDays(9).String()})
	c.AssertDatabaseHas("members", db.Values{"name": "Alex", "frequency": "monthly"})

	call(c, token, "cushion_update", map[string]any{"amount": "300"})
	c.AssertDatabaseHas("budgets", db.Values{"household_id": user.HouseholdID, "cushion": 30000})

	bad := call(c, token, "setasides_create", map[string]any{"name": "Nope", "amount": "10", "unit": "fortnight", "next_due": "2027-01-01"})
	if bad["isError"] != true {
		t.Fatalf("a bad unit should come back as a tool error: %v", bad)
	}
}

func TestPersonalTokensAreManagedInSettings(t *testing.T) {
	c := tests.New(t)
	user := tests.Household(t, c)

	c.ActingAs(user).Post("/settings/connections", form("name", "Claude Code")).AssertRedirect("/settings/connections")
	tests.Page(c.ActingAs(user).Get("/settings/connections"), "Mcp/Connections")

	var meta map[string]any
	res := c.Get("/.well-known/oauth-authorization-server").AssertOK()
	if err := json.Unmarshal([]byte(res.Body), &meta); err != nil || meta["token_endpoint"] == nil {
		t.Fatalf("authorization server metadata = %s", res.Body)
	}
}

func TestTheMCPAddressServesOnlyTheMachineEndpoints(t *testing.T) {
	c := tests.New(t, laraveltest.Env(map[string]string{
		"APP_URL":            "https://autobudget.home.test",
		"AUTOBUDGET_MCP_URL": "https://autobudget-mcp.example.com",
	}))
	user := tests.Household(t, c)
	token := personalToken(t, c, user)
	public := "https://autobudget-mcp.example.com"

	var meta map[string]any
	res := c.Get(public + "/.well-known/oauth-authorization-server").AssertOK()
	if err := json.Unmarshal([]byte(res.Body), &meta); err != nil {
		t.Fatalf("authorization server metadata = %s", res.Body)
	}
	want := map[string]string{
		"issuer":                 public,
		"token_endpoint":         public + "/oauth/token",
		"registration_endpoint":  public + "/oauth/register",
		"authorization_endpoint": "https://autobudget.home.test/oauth/authorize",
	}
	for key, value := range want {
		if meta[key] != value {
			t.Errorf("%s = %v, want %s", key, meta[key], value)
		}
	}

	unauthorized := c.PostJSON(public+"/mcp", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/list"}).AssertUnauthorized()
	if header := unauthorized.Header.Get("WWW-Authenticate"); !strings.Contains(header, public+"/.well-known/oauth-protected-resource") {
		t.Errorf("WWW-Authenticate = %q", header)
	}
	c.Get(public + "/.well-known/oauth-protected-resource/mcp").AssertOK()
	c.WithToken(token).PostJSON(public+"/mcp", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/list"}).AssertOK()

	for _, path := range []string{"/", "/login", "/oauth/authorize", "/settings/connections"} {
		c.Get(public + path).AssertNotFound()
	}

	page := tests.Page(c.ActingAs(user).Get("https://autobudget.home.test/settings/connections"), "Mcp/Connections")
	if !strings.Contains(page.Body, public+"/mcp") {
		t.Error("the connections page doesn't show the MCP address")
	}

	inside := c.Get("https://autobudget.home.test/.well-known/oauth-authorization-server").AssertOK()
	if !strings.Contains(inside.Body, `"token_endpoint":"https://autobudget.home.test/oauth/token"`) {
		t.Errorf("metadata at APP_URL = %s", inside.Body)
	}
}
