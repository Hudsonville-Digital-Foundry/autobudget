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
	Spot
}

// Spot is where on the page someone is, so whoever follows them along sees the same thing: the
// budget they have open, the window (such as editing a bill) and the part of the page in view.
type Spot struct {
	BudgetID int64 `json:"budget_id"`
	// Window names what they have open over the page, such as set-aside:12, or is empty.
	Window string `json:"window"`
	// Anchor is the section at the top of their screen and Offset how far down it they are, from 0
	// to 1, so a phone and a laptop line up on the same content.
	Anchor string  `json:"anchor"`
	Offset float64 `json:"offset"`
	// Following is the person they follow, so two people don't follow each other in circles.
	Following int64 `json:"following"`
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
	// Moved wakes the household's streams when someone's spot changes, so a follower keeps up
	// without waiting for the next check.
	Moved chan struct{}
	// active is when the tab last opened a page or moved, so someone with two tabs open is shown
	// where they were last.
	active time.Time
	left   time.Time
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

	// A tab opening another page keeps its budget and who it follows; the page reports the rest...
	if earlier, ok := here.tabs[id]; ok && earlier.Person.UserID == person.UserID {
		person.BudgetID, person.Following = earlier.Person.BudgetID, earlier.Person.Following
	}
	tab := &Tab{ID: id, HouseholdID: householdID, Person: person, Signals: make(chan Signal, 4), Moved: make(chan struct{}, 1), active: now}
	here.tabs[id] = tab
	nudge(householdID)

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
	shown := map[int64]*Tab{}
	for _, other := range here.tabs {
		if other.HouseholdID != tab.HouseholdID || other.Person.UserID == tab.Person.UserID {
			continue
		}
		if !other.left.IsZero() && now.Sub(other.left) > linger {
			continue
		}
		if earlier, ok := shown[other.Person.UserID]; ok && !newer(other, earlier) {
			continue
		}
		shown[other.Person.UserID] = other
	}

	others := make([]Person, 0, len(shown))
	for _, other := range shown {
		others = append(others, other.Person)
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

// newer reports whether a should stand for its person over b: an open tab over one that left, then
// the one used last.
func newer(a, b *Tab) bool {
	if a.left.IsZero() != b.left.IsZero() {
		return a.left.IsZero()
	}

	return a.active.After(b.active)
}

// Move records where on the page someone's tab is. It reports false for a tab that isn't theirs or
// isn't open.
func Move(id string, userID int64, spot Spot) bool {
	here.mu.Lock()
	defer here.mu.Unlock()

	tab, ok := here.tabs[id]
	if !ok || tab.Person.UserID != userID || !tab.left.IsZero() {
		return false
	}
	tab.Person.Spot = spot
	tab.active = time.Now()
	nudge(tab.HouseholdID)

	return true
}

// nudge wakes every open stream in the household. The caller holds the lock.
func nudge(householdID int64) {
	for _, tab := range here.tabs {
		if tab.HouseholdID != householdID {
			continue
		}
		select {
		case tab.Moved <- struct{}{}:
		default:
		}
	}
}
