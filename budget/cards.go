package budget

import (
	"cmp"
	"slices"

	"go.laravel.com/date"
)

// Card is a credit card the account pays in full by autopay. Set-asides charged to it leave the
// account on the card's due date after the statement they land on, not the day they're charged.
type Card struct {
	ID   int64
	Name string
	// CloseDay and DueDay are days of the month, LastDay for the last day. A statement closes on
	// CloseDay and is paid on the next DueDay after it.
	CloseDay int
	DueDay   int
	// Synced is what the card's bank last said it owes, when a synced account keeps it current.
	// The plan pays that balance on the autopays it belongs to, and plans only the bills charged
	// after it. Without it, every bill charged to the card is planned from its due dates.
	Synced *CardBalance
}

// CardBalance is a card's balance from bank sync.
type CardBalance struct {
	// Owed is what the card owes at the end of On, positive.
	Owed Cents
	On   date.Date
	// Purchases are the charges posted after the last statement closed, by the day they posted.
	// They're on the open statement; the rest of Owed is on the one that closed.
	Purchases []Purchase
	// Matched are the bill charges already found in the card's transactions, so a charge just
	// before On is known to be in Owed.
	Matched []Charge
}

type Purchase struct {
	On     date.Date
	Amount Cents
}

// Charge is one due date of a set-aside.
type Charge struct {
	SetAsideID int64
	On         date.Date
}

// postingDays is how long a card charge can take to post. A bill charged this close before the
// balance that isn't matched to a transaction yet is planned on top of it.
const postingDays = 5

// CardState is a card's next statement and payment. Between a close and its autopay these are two
// different statements: the next autopay pays the one that already closed, and the open statement
// is paid an autopay later.
type CardState struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	// ClosesOn is when the open statement closes, Statement what's expected on it from set-asides
	// charged to the card, and StatementPaidOn the autopay that pays it.
	ClosesOn        date.Date `json:"closes_on"`
	Statement       Cents     `json:"statement"`
	StatementPaidOn date.Date `json:"statement_paid_on"`
	// PaymentOn is the next autopay, Payment what it takes out of the account, and PaymentClosedOn
	// the close of the statement it pays.
	PaymentOn       date.Date `json:"payment_on"`
	Payment         Cents     `json:"payment"`
	PaymentClosedOn date.Date `json:"payment_closed_on"`
}

// ClosingOnOrAfter is the statement close on or after a day.
func (c Card) ClosingOnOrAfter(day date.Date) date.Date {
	close := dayOfMonth(firstOfMonth(day), c.CloseDay)
	if close.Before(day) {
		close = dayOfMonth(firstOfMonth(day).AddMonths(1), c.CloseDay)
	}

	return close
}

// PaymentFor is the autopay that pays a charge made on a day.
func (c Card) PaymentFor(charged date.Date) date.Date {
	close := c.ClosingOnOrAfter(charged)
	due := dayOfMonth(firstOfMonth(close), c.DueDay)
	if !due.After(close) {
		due = dayOfMonth(firstOfMonth(close).AddMonths(1), c.DueDay)
	}

	return due
}

// statementLookback reaches far enough back to find charges on a statement that isn't paid yet.
const statementLookback = 70

// ClosingOnOrBefore is the statement close on or before a day.
func (c Card) ClosingOnOrBefore(day date.Date) date.Date {
	close := c.ClosingOnOrAfter(day)
	if close != day {
		close = dayOfMonth(firstOfMonth(close).AddMonths(-1), c.CloseDay)
	}

	return close
}

// autopays is what each autopay takes out of the account, for charges and balance through end.
func (c Card) autopays(in Input, end date.Date) map[date.Date]Cents {
	byDate := map[date.Date]Cents{}
	matched := map[Charge]bool{}
	if c.Synced != nil {
		synced := *c.Synced
		closed := c.ClosingOnOrBefore(synced.On)
		var open Cents
		for _, purchase := range synced.Purchases {
			if purchase.On.After(closed) && purchase.Amount > 0 {
				open += purchase.Amount
			}
		}
		open = max(min(open, synced.Owed), 0)
		byDate[c.PaymentFor(synced.On)] += open
		// The closed statement is still owed only until its autopay; after that the bank shows the
		// payment, or will once it posts.
		if paid := c.PaymentFor(closed); paid.After(synced.On) {
			byDate[paid] += max(synced.Owed-open, 0)
		}
		for _, charge := range synced.Matched {
			matched[charge] = true
		}
	}

	for _, setAside := range in.SetAsides {
		if setAside.CardID != c.ID {
			continue
		}
		for _, charged := range setAside.Repeat.Dues(in.BalanceOn.AddDays(-statementLookback), end) {
			if c.Synced != nil && !charged.After(c.Synced.On) {
				inBalance := !charged.After(c.Synced.On.AddDays(-postingDays)) || matched[Charge{setAside.ID, charged}]
				if inBalance {
					continue
				}
			}
			byDate[c.PaymentFor(charged)] += setAside.AmountOn(charged)
		}
	}

	return byDate
}

// cardPayments turns each card's charges and synced balance into one payment event per autopay
// that falls after the balance date and by end.
func cardPayments(in Input, end date.Date) []Event {
	payments := []Event{}
	for _, card := range in.Cards {
		for day, amount := range card.autopays(in, end) {
			if day.After(in.BalanceOn) && !day.After(end) && amount != 0 {
				payments = append(payments, Event{Date: day, Kind: DueEvent, Label: card.Name + " payment", Amount: amount, ID: card.ID, Card: true})
			}
		}
	}
	slices.SortFunc(payments, func(a, b Event) int {
		if c := cmp.Compare(a.Date.String(), b.Date.String()); c != 0 {
			return c
		}
		return cmp.Compare(a.ID, b.ID)
	})

	return payments
}

func cardStates(in Input) []CardState {
	states := []CardState{}
	for _, card := range in.Cards {
		closes := card.ClosingOnOrAfter(in.Today)
		previous := dayOfMonth(firstOfMonth(closes).AddMonths(-1), card.CloseDay)
		paidOn := card.PaymentFor(closes)
		state := CardState{
			ID: card.ID, Name: card.Name,
			ClosesOn: closes, StatementPaidOn: paidOn,
			PaymentOn: paidOn, PaymentClosedOn: closes,
		}
		if paid := card.PaymentFor(previous); !paid.Before(in.Today) {
			state.PaymentOn, state.PaymentClosedOn = paid, previous
		}

		autopays := card.autopays(in, closes)
		state.Statement, state.Payment = autopays[state.StatementPaidOn], autopays[state.PaymentOn]
		states = append(states, state)
	}

	return states
}
