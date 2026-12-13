package live

import (
	"slices"
	"sync"
	"time"
)

// linger keeps a tab that just closed its stream counted as here for a moment, since a page that
// moves to another page closes its stream and opens a new one straight away.
const linger = 4 * time.Second

// Person is someone with the app open, as the others in their household see them.
type Person struct {
	UserID int64  `json:"user_id"`
	Name   string `json:"name"`
	Page   string `json:"page"`
}

// Signal is a moment one person sends the others, such as a high five.
type Signal struct {
	Kind string `json:"kind"`
	From Person `json:"from"`
}

// Tab is one open page's stream.
type Tab struct {
	ID          string
	HouseholdID int64
	Person      Person
	Signals     chan Signal
	left        time.Time
}

type hub struct {
	mu   sync.Mutex
	tabs map[string]*Tab
}

var here = &hub{tabs: map[string]*Tab{}}

// Join counts a tab as here, replacing the same tab's earlier stream, and returns it.
func Join(id string, householdID int64, person Person) *Tab {
	here.mu.Lock()
	defer here.mu.Unlock()

	now := time.Now()
	for key, tab := range here.tabs {
		if !tab.left.IsZero() && now.Sub(tab.left) > linger {
			delete(here.tabs, key)
		}
	}

	tab := &Tab{ID: id, HouseholdID: householdID, Person: person, Signals: make(chan Signal, 4)}
	here.tabs[id] = tab

	return tab
}

// Leave stops counting the tab, unless a newer stream from it has joined since.
func Leave(tab *Tab) {
	here.mu.Lock()
	defer here.mu.Unlock()

	if here.tabs[tab.ID] == tab {
		tab.left = time.Now()
	}
}

// Others are the other people in the tab's household with the app open, one entry each, sorted by
// name. Someone with two tabs open shows the page they opened last.
func Others(tab *Tab) []Person {
	here.mu.Lock()
	defer here.mu.Unlock()

	now := time.Now()
	people := map[int64]Person{}
	for _, other := range here.tabs {
		if other.HouseholdID != tab.HouseholdID || other.Person.UserID == tab.Person.UserID {
			continue
		}
		if !other.left.IsZero() && now.Sub(other.left) > linger {
			continue
		}
		people[other.Person.UserID] = other.Person
	}

	others := make([]Person, 0, len(people))
	for _, person := range people {
		others = append(others, person)
	}
	slices.SortFunc(others, func(a, b Person) int {
		if a.Name < b.Name {
			return -1
		}
		if a.Name > b.Name {
			return 1
		}
		return int(a.UserID - b.UserID)
	})

	return others
}

// Send gives a signal to every open tab of the others in from's household, or only to one person's
// when to isn't zero. It reports whether anyone was there to get it.
func Send(householdID int64, signal Signal, to int64) bool {
	here.mu.Lock()
	defer here.mu.Unlock()

	sent := false
	for _, tab := range here.tabs {
		if tab.HouseholdID != householdID || tab.Person.UserID == signal.From.UserID || !tab.left.IsZero() {
			continue
		}
		if to != 0 && tab.Person.UserID != to {
			continue
		}
		select {
		case tab.Signals <- signal:
			sent = true
		default:
		}
	}

	return sent
}
