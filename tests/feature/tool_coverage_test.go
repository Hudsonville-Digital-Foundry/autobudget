package feature_test

import (
	"encoding/json"
	"regexp"
	"slices"
	"strings"
	"testing"

	"autobudget/tests"
	"autobudget/tools"
)

// toolsFor says which AI tool does what each route does, so Claude can do anything a person can in
// the app. Every signed-in route that changes something needs an entry here, or one in
// withoutTools saying why it has none. A new route that has neither fails
// TestEveryActionHasATool: write its tool in package tools and add it here.
var toolsFor = map[string][]string{
	"POST /set-asides":                              {"setasides_create", "setasides_from_schedule"},
	"PUT /set-asides/{setAside}":                    {"setasides_update", "setasides_from_schedule"},
	"DELETE /set-asides/{setAside}":                 {"setasides_archive"},
	"POST /set-aside-trials":                        {"budget_try_change"},
	"POST /moves":                                   {"setasides_move", "cards_move", "loans_move"},
	"PUT /todos/{todo}":                             {"todos_update"},
	"POST /check-ins":                               {"checkins_record"},
	"POST /members":                                 {"members_create"},
	"PUT /members/{member}":                         {"members_update"},
	"DELETE /members/{member}":                      {"members_archive"},
	"PUT /cushion":                                  {"cushion_update"},
	"POST /budgets":                                 {"budgets_create"},
	"PUT /budgets/{budget}":                         {"budgets_update"},
	"DELETE /budgets/{budget}":                      {"budgets_archive"},
	"POST /cards":                                   {"cards_create"},
	"PUT /cards/{card}":                             {"cards_update"},
	"DELETE /cards/{card}":                          {"cards_archive"},
	"POST /loans":                                   {"loans_create"},
	"PUT /loans/{loan}":                             {"loans_update"},
	"DELETE /loans/{loan}":                          {"loans_archive"},
	"PUT /debt-settings":                            {"debts_update_settings"},
	"PUT /bank-accounts/{account}":                  {"accounts_link"},
	"PUT /bank-accounts/{account}/sharing":          {"accounts_share"},
	"POST /bank-syncs":                              {"accounts_sync"},
	"PUT /transactions/{transaction}/matches":       {"spending_match"},
	"DELETE /match-rules/{rule}":                    {"spending_delete_rule"},
	"PUT /transactions/{transaction}/suggestion":    {"spending_accept_suggestion"},
	"DELETE /transactions/{transaction}/suggestion": {"spending_dismiss_suggestion"},
	"PUT /rule-suggestions/{suggestion}":            {"spending_accept_rule_suggestion"},
	"DELETE /rule-suggestions/{suggestion}":         {"spending_dismiss_rule_suggestion"},
	"POST /suggestion-runs":                         {"spending_suggest_matches"},
}

var withoutTools = map[string]string{
	"POST /logout":                         "Signs the person out of the browser.",
	"POST /settings/logins":                "Sets someone's password, which a person does themselves.",
	"DELETE /settings/logins/{user}":       "Decides who can sign in, which a person does themselves.",
	"DELETE /settings/sso":                 "Unlinks single sign-on from the browser, which a person does themselves.",
	"POST /settings/connections":           "Makes an MCP token, which an MCP client can't use to make more.",
	"DELETE /settings/connections/{token}": "Disconnects an MCP client, which a person does themselves.",
	"POST /oauth/authorize":                "The person's own consent to an MCP client.",
	"POST /settings/banks":                 "Claims a SimpleFIN setup token, a secret the person pastes in themselves.",
	"DELETE /settings/banks/{connection}":  "Disconnects a bank, which a person does themselves.",
	"PUT /settings/claude":                 "Saves a Claude API key, a secret the person pastes in themselves, and the limit on what it may spend.",
	"DELETE /settings/claude":              "Removes the household's Claude API key, which a person does themselves.",
	"PUT /settings/password":               "Changes the person's own password, a secret an MCP client shouldn't hold or set.",
	"PUT /settings/emails":                 "Turns the person's own emails on or off, which they do themselves.",
	"PUT /presence":                        "Where on the page someone is, for following along; it changes nothing and an MCP client has no screen.",
	"POST /high-fives":                     "A moment between people with the app open; it changes nothing and an MCP client has no screen to send it from.",
	"PUT /current-budget":                  "Picks the budget the pages show; every tool takes a budget argument instead.",
}

// action is a signed-in route that changes something.
func action(method string, middleware []string) bool {
	return method != "GET" && method != "HEAD" && slices.ContainsFunc(middleware, func(m string) bool { return strings.HasSuffix(m, "auth.Authenticate") })
}

func TestEveryActionHasATool(t *testing.T) {
	c := tests.New(t)
	res := c.Command("route:list --json").AssertSuccessful()
	var routes []struct {
		Methods    []string `json:"methods"`
		URI        string   `json:"uri"`
		Middleware []string `json:"middleware"`
	}
	if err := json.Unmarshal([]byte(res.Stdout), &routes); err != nil {
		t.Fatal(err)
	}

	seen := map[string]bool{}
	for _, route := range routes {
		for _, method := range route.Methods {
			if !action(method, route.Middleware) {
				continue
			}
			key := method + " " + route.URI
			seen[key] = true
			names, covered := toolsFor[key]
			if _, exempt := withoutTools[key]; !covered && !exempt {
				t.Errorf("%s has no AI tool. Add one in package tools, then list it in toolsFor in tests/feature/tool_coverage_test.go "+
					"(or say why it has none in withoutTools).", key)
			}
			for _, name := range names {
				if _, ok := tools.Find(name); !ok {
					t.Errorf("toolsFor lists %s for %s, and there's no such tool.", name, key)
				}
			}
		}
	}
	for key := range toolsFor {
		if !seen[key] {
			t.Errorf("toolsFor lists %s, which isn't a route any more.", key)
		}
	}
	for key := range withoutTools {
		if !seen[key] {
			t.Errorf("withoutTools lists %s, which isn't a route any more.", key)
		}
	}
}

func TestToolsFollowTheNamingRule(t *testing.T) {
	snake := regexp.MustCompile(`^[a-z][a-z0-9]*(_[a-z0-9]+)+$`)
	areas := []string{"budget", "budgets", "cards", "accounts", "setasides", "checkins", "members", "cushion", "loans", "debts", "todos", "spending"}
	names := map[string]bool{}
	for _, tool := range tools.All() {
		if names[tool.Name] {
			t.Errorf("two tools are named %s", tool.Name)
		}
		names[tool.Name] = true

		if !snake.MatchString(tool.Name) || len(tool.Name) > 64 {
			t.Errorf("%s isn't snake_case of 64 characters at most", tool.Name)
		}
		if !slices.ContainsFunc(areas, func(area string) bool { return strings.HasPrefix(tool.Name, area+"_") }) {
			t.Errorf("%s doesn't start with one of the areas %s", tool.Name, strings.Join(areas, ", "))
		}
		if tool.Title == "" || tool.Description == "" || tool.Schema == nil || tool.Run == nil {
			t.Errorf("%s needs a title, a description, a schema, and Run", tool.Name)
		}
		if tool.Effect != tools.Read && tool.Effect != tools.Write {
			t.Errorf("%s has effect %q; use tools.Read or tools.Write", tool.Name, tool.Effect)
		}
	}
}
