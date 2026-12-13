// Package live keeps open pages current and lets the people in a household see each other.
//
// A change to anything a household shares dispatches HouseholdChanged, a broadcast event, and page
// props follow it with inertia's LiveOn, as the framework's broadcasting guide describes. Rather
// than run a Reverb server, Store writes each broadcast to the live_events table and the stream at
// GET /live (handlers/liveupdates) sends them to open pages as server-sent events, so a
// self-hosted Autobudget needs nothing more. resources/js/lib/live.ts is the browser half.
//
// Who has the app open, and high fives, only matter while a page is open, so they stay in memory
// (presence.go). An Autobudget is one process, so every open page streams from the same one.
package live

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/broadcast"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/inertia"

	"autobudget/models"
)

const table = "live_events"

// keep is how long a broadcast stays: long enough for a page whose stream dropped to catch up.
const keep = time.Hour

// HouseholdChanged says something a household's pages show has changed. Note is what happened in a
// few words, such as "added Netflix", for the others to read, or empty to change pages quietly.
type HouseholdChanged struct {
	HouseholdID int64
	// OwnerID is set for a change to a private budget, which only its owner follows.
	OwnerID *int64
	By      int64
	ByName  string
	Note    string
}

func (e HouseholdChanged) BroadcastOn() []broadcast.Channel {
	if e.OwnerID != nil {
		return []broadcast.Channel{UserChannel(*e.OwnerID)}
	}

	return []broadcast.Channel{HouseholdChannel(e.HouseholdID)}
}

func (HouseholdChanged) BroadcastNow() bool { return true }

func HouseholdChannel(householdID int64) broadcast.Channel {
	return broadcast.Private(fmt.Sprintf("households.%d", householdID))
}

func UserChannel(userID int64) broadcast.Channel {
	return broadcast.Private(fmt.Sprintf("users.%d", userID))
}

// Changed tells the household's open pages that a budget changed, with a note for the others when
// a person made the change.
func Changed(ctx context.Context, b models.Budget, note string) {
	announce(ctx, HouseholdChanged{HouseholdID: b.HouseholdID, OwnerID: b.OwnerUserID, Note: note})
}

// HouseholdWide tells every page in the household that something all its budgets share changed,
// such as a paycheck or a login.
func HouseholdWide(ctx context.Context, householdID int64, note string) {
	announce(ctx, HouseholdChanged{HouseholdID: householdID, Note: note})
}

// announce dispatches the change, after the surrounding transaction commits. A page that misses
// one update is no reason to fail the change, so a failure is only logged.
func announce(ctx context.Context, e HouseholdChanged) {
	// Background work, such as a bank sync, has no one signed in and changes pages quietly...
	if auth.ID(ctx) == "" {
		e.Note = ""
	} else if user := models.CurrentUser(ctx); user != nil {
		e.By, e.ByName = user.ID, FirstName(user.Name)
	}
	if err := event.Dispatch(ctx, e); err != nil {
		slog.WarnContext(ctx, "live: couldn't announce a change", "error", err)
	}
}

// FirstName is how the others in the household see someone: by first name.
func FirstName(name string) string {
	first, _, _ := strings.Cut(strings.TrimSpace(name), " ")

	return first
}

// Store records a dispatched change for open pages. bootstrap registers it as a listener.
func Store(ctx context.Context, e HouseholdChanged) error {
	now := date.Now(ctx)
	rows := []db.Values{}
	for _, channel := range e.BroadcastOn() {
		rows = append(rows, db.Values{
			"channel": channel.String(), "event": broadcast.EventName(e), "by_user_id": zeroNil(e.By),
			"by_name": e.ByName, "note": e.Note, "created_at": now,
		})
	}
	if err := db.Table(table).Insert(ctx, rows...); err != nil {
		slog.WarnContext(ctx, "live: couldn't record a change for open pages", "error", err)
	}

	return nil
}

// Prune deletes broadcasts too old for any page to still want.
func Prune(ctx context.Context) error {
	_, err := db.Table(table).Where("created_at", "<", date.Now(ctx).Add(-keep)).Delete(ctx)

	return err
}

// Broadcast is one stored change, as a page receives it.
type Broadcast struct {
	ID       int64  `json:"-" db:"id"`
	Channel  string `json:"channel" db:"channel"`
	Event    string `json:"event" db:"event"`
	ByUserID *int64 `json:"by" db:"by_user_id"`
	ByName   string `json:"by_name" db:"by_name"`
	Note     string `json:"note" db:"note"`
}

// Start is where a page that just loaded starts following: a few seconds back, so a change made
// between rendering the page and opening its stream still reaches it.
func Start(ctx context.Context) (int64, error) {
	ids, err := db.Table(table).Where("created_at", "<", date.Now(ctx).Add(-5*time.Second)).OrderByDesc("id").Limit(1).Pluck[int64](ctx, "id")
	if err != nil || len(ids) == 0 {
		return 0, err
	}

	return ids[0], nil
}

// Since returns the broadcasts on channels after the one with ID after, oldest first.
func Since(ctx context.Context, channels []string, after int64) ([]Broadcast, error) {
	if len(channels) == 0 {
		return nil, nil
	}

	return db.Table(table).Select("id", "channel", "event", "by_user_id", "by_name", "note").
		WhereIn("channel", channels).
		Where("id", ">", after).
		OrderBy("id").
		Limit(200).
		Get[Broadcast](ctx)
}

// Channels are the channels user may follow: their household's and their own.
func Channels(user *models.User) []broadcast.Channel {
	return []broadcast.Channel{HouseholdChannel(user.HouseholdID), UserChannel(user.ID)}
}

// Page makes every prop of a page reload when the household or the person's own budgets change.
func Page(user *models.User, props inertia.Props) inertia.Props {
	followed := inertia.Props{}
	for key, value := range props {
		prop, ok := value.(*inertia.Prop)
		if !ok {
			prop = inertia.Lazy(func(context.Context) (any, error) { return value, nil })
		}
		for _, channel := range Channels(user) {
			prop = prop.LiveOn(channel, HouseholdChanged{})
		}
		followed[key] = prop
	}

	return followed
}

func zeroNil(id int64) *int64 {
	if id == 0 {
		return nil
	}

	return &id
}
