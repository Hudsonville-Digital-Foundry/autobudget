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
}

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

// cardPayments turns charges to each card into one payment event per autopay that falls after
// the balance date and by end.
func cardPayments(in Input, end date.Date) []Event {
	payments := []Event{}
	for _, card := range in.Cards {
		byDate := map[date.Date]Cents{}
		for _, setAside := range in.SetAsides {
			if setAside.CardID != card.ID {
				continue
			}
			for _, charged := range setAside.Repeat.Dues(in.BalanceOn.AddDays(-statementLookback), end) {
				paid := card.PaymentFor(charged)
				if paid.After(in.BalanceOn) && !paid.After(end) {
					byDate[paid] += setAside.AmountOn(charged)
				}
			}
		}
		for day, amount := range byDate {
			payments = append(payments, Event{Date: day, Kind: DueEvent, Label: card.Name + " payment", Amount: amount, ID: card.ID, Card: true})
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

		for _, setAside := range in.SetAsides {
			if setAside.CardID != card.ID {
				continue
			}
			for _, charged := range setAside.Repeat.Dues(previous.AddDays(-statementLookback), closes) {
				if charged.After(previous) {
					state.Statement += setAside.AmountOn(charged)
				}
				if card.PaymentFor(charged) == state.PaymentOn {
					state.Payment += setAside.AmountOn(charged)
				}
			}
		}
		states = append(states, state)
	}

	return states
}
