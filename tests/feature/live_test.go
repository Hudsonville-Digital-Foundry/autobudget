package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"autobudget/actions"
	"autobudget/live"
	"autobudget/tests"
)

func liveListener(channel string) string {
	return fmt.Sprintf(`{"channel":{"name":%q,"type":"private"},"events":["HouseholdChanged"]}`, channel)
}

func TestPagesFollowTheirHouseholdsChanges(t *testing.T) {
	c := tests.New(t)
	user := tests.Household(t, c)

	for _, path := range []string{"/", "/set-asides", "/forecast", "/debts", "/check-ins", "/settings", "/settings/banks"} {
		c.ActingAs(user).Get(path).AssertOK().
			AssertSee(liveListener(fmt.Sprintf("households.%d", user.HouseholdID))).
			AssertSee(liveListener(fmt.Sprintf("users.%d", user.ID)))
	}
}

func TestAChangeTellsTheOthersWhoMadeIt(t *testing.T) {
	c := tests.New(t)
	user := tests.Household(t, c)
	channel := fmt.Sprintf("private-households.%d", user.HouseholdID)

	c.ActingAs(user).PostJSON("/set-asides", map[string]any{
		"name": "Netflix", "kind": "bill", "amount": "18", "every": 1, "unit": "month", "next_due": date.Today(c.Context()).AddDays(9).String(),
	}).AssertRedirect("/set-asides")
	c.AssertDatabaseHas("live_events", db.Values{"channel": channel, "event": "HouseholdChanged", "by_user_id": user.ID, "by_name": "Sam", "note": "added Netflix"})

	c.ActingAs(user).From("/").PutJSON("/cushion", map[string]any{"automatic": false, "amount": "900"}).AssertRedirectBack()
	c.AssertDatabaseHas("live_events", db.Values{"channel": channel, "note": "changed the cushion"})

	changes, err := live.Since(c.Context(), []string{channel}, 0)
	if err != nil {
		t.Fatal(err)
	}
	if last := changes[len(changes)-1]; last.ByName != "Sam" || last.Note != "changed the cushion" {
		t.Fatalf("last change = %+v", last)
	}
}

func TestBackgroundWorkChangesPagesQuietly(t *testing.T) {
	c := tests.New(t)
	user := tests.Household(t, c)
	b, err := actions.LoadBudget(c.Context(), tests.Budgets(t, c, user)[0])
	if err != nil {
		t.Fatal(err)
	}

	if _, _, err := actions.RecordCheckIn(c.Context(), b, nil, 70000, date.Date{}, nil); err != nil {
		t.Fatal(err)
	}
	c.AssertDatabaseHas("live_events", db.Values{"channel": fmt.Sprintf("private-households.%d", user.HouseholdID), "by_user_id": nil, "note": ""})
}

func TestAPrivateBudgetsChangesReachOnlyItsOwner(t *testing.T) {
	c := tests.New(t)
	user := tests.Household(t, c)
	members := tests.Members(t, c, user)

	c.ActingAs(user).From("/settings").PostJSON("/budgets", map[string]any{
		"name": "Fun money", "private": true, "deposits": []map[string]any{{"member_id": members[0].ID}},
	}).AssertRedirectBack()
	c.AssertDatabaseHas("live_events", db.Values{"channel": fmt.Sprintf("private-users.%d", user.ID), "note": "added the Fun money budget"})
	c.AssertDatabaseMissing("live_events", db.Values{"channel": fmt.Sprintf("private-households.%d", user.HouseholdID), "note": "added the Fun money budget"})
}

func TestOldChangesArePruned(t *testing.T) {
	c := tests.New(t)
	old := date.Now(c.Context()).Add(-2 * time.Hour)
	if err := db.Table("live_events").Insert(c.Context(), db.Values{"channel": "private-households.1", "event": "HouseholdChanged", "created_at": old}); err != nil {
		t.Fatal(err)
	}

	if err := live.Prune(c.Context()); err != nil {
		t.Fatal(err)
	}
	c.AssertDatabaseMissing("live_events", db.Values{"created_at": old})
}

func TestSeeingWhoIsHereAndHighFives(t *testing.T) {
	c := tests.New(t)
	user := tests.Household(t, c)
	hannah, err := actions.CreateLogin(c.Context(), user.HouseholdID, "Hannah McNees", "hannah@autobudget.test", "password")
	if err != nil {
		t.Fatal(err)
	}

	c.ActingAs(user).PostJSON("/high-fives", map[string]any{}).AssertOK().AssertJSONPath("sent", false)

	mine := live.Join("sam-tab-0001", user.HouseholdID, live.Person{UserID: user.ID, Name: "Sam", Page: "/"})
	hers := live.Join("hannah-tab-01", user.HouseholdID, live.Person{UserID: hannah.ID, Name: "Hannah", Page: "/set-asides"})
	elsewhere := live.Join("elsewhere-tab", user.HouseholdID+1000, live.Person{UserID: hannah.ID + 1000, Name: "Pat", Page: "/"})
	defer live.Leave(mine)
	defer live.Leave(hers)
	defer live.Leave(elsewhere)

	if others := live.Others(mine); len(others) != 1 || others[0].Name != "Hannah" || others[0].Page != "/set-asides" {
		t.Fatalf("Sam sees %+v, want Hannah on /set-asides", others)
	}

	c.ActingAs(user).PostJSON("/high-fives", map[string]any{"to": hannah.ID}).AssertOK().AssertJSONPath("sent", true)
	select {
	case signal := <-hers.Signals:
		if signal.Kind != "high_five" || signal.From.Name != "Sam" {
			t.Fatalf("Hannah got %+v", signal)
		}
	default:
		t.Fatal("Hannah's tab got no high five")
	}
	select {
	case signal := <-elsewhere.Signals:
		t.Fatalf("another household got %+v", signal)
	default:
	}
}

func TestChangesFromClaudeShowWhoConnectedIt(t *testing.T) {
	c := tests.New(t)
	user := tests.Household(t, c)
	token := personalToken(t, c, user)

	call(c, token, "setasides_create", map[string]any{"name": "Gym", "amount": "40", "unit": "month", "next_due": date.Today(c.Context()).AddDays(9).String()})
	c.AssertDatabaseHas("live_events", db.Values{"channel": fmt.Sprintf("private-households.%d", user.HouseholdID), "by_name": "Sam", "note": "added Gym"})
}

func TestFollowingAlongSeesWhereSomeoneIs(t *testing.T) {
	c := tests.New(t)
	user := tests.Household(t, c)
	hannah, err := actions.CreateLogin(c.Context(), user.HouseholdID, "Hannah McNees", "hannah@autobudget.test", "password")
	if err != nil {
		t.Fatal(err)
	}

	mine := live.Join("sam-tab-0002", user.HouseholdID, live.Person{UserID: user.ID, Name: "Sam", Page: "/set-asides"})
	hers := live.Join("hannah-tab-02", user.HouseholdID, live.Person{UserID: hannah.ID, Name: "Hannah", Page: "/set-asides"})
	defer live.Leave(mine)
	defer live.Leave(hers)
	<-hers.Moved

	spot := map[string]any{"tab": "sam-tab-0002", "budget_id": 7, "window": "set-aside:12", "anchor": "Goals", "offset": 0.25, "following": 0}
	c.ActingAs(user).PutJSON("/presence", spot).AssertOK().AssertJSONPath("here", true)
	select {
	case <-hers.Moved:
	default:
		t.Fatal("Hannah's stream wasn't woken when Sam moved")
	}
	others := live.Others(hers)
	if len(others) != 1 || others[0].BudgetID != 7 || others[0].Window != "set-aside:12" || others[0].Anchor != "Goals" || others[0].Offset != 0.25 {
		t.Fatalf("Hannah sees %+v, want Sam's spot", others)
	}

	// Someone else's tab can't be moved, and the offset stays on the page.
	c.ActingAs(&hannah).PutJSON("/presence", spot).AssertOK().AssertJSONPath("here", false)
	spot["offset"] = 2
	c.ActingAs(user).PutJSON("/presence", spot).AssertUnprocessable()

	// Opening another page keeps the budget and who they follow, and forgets the rest.
	c.ActingAs(user).PutJSON("/presence", map[string]any{"tab": "sam-tab-0002", "budget_id": 7, "following": hannah.ID}).AssertOK()
	again := live.Join("sam-tab-0002", user.HouseholdID, live.Person{UserID: user.ID, Name: "Sam", Page: "/forecast"})
	defer live.Leave(again)
	others = live.Others(hers)
	if len(others) != 1 || others[0].Page != "/forecast" || others[0].BudgetID != 7 || others[0].Following != hannah.ID || others[0].Window != "" {
		t.Fatalf("Hannah sees %+v after Sam changed pages", others)
	}
}
