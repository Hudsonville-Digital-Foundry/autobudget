package budget

import "testing"

func TestCardPaymentDates(t *testing.T) {
	// Closes on the 20th, paid on the 15th of the next month.
	card := Card{ID: 1, Name: "Visa", CloseDay: 20, DueDay: 15}
	cases := []struct{ charged, closes, paid string }{
		{"2027-01-05", "2027-01-20", "2027-02-15"},
		{"2027-01-20", "2027-01-20", "2027-02-15"},
		{"2027-01-21", "2027-02-20", "2027-03-15"},
	}
	for _, c := range cases {
		if got := card.ClosingOnOrAfter(day(c.charged)); got != day(c.closes) {
			t.Errorf("charge on %s closes %s, want %s", c.charged, got, c.closes)
		}
		if got := card.PaymentFor(day(c.charged)); got != day(c.paid) {
			t.Errorf("charge on %s paid %s, want %s", c.charged, got, c.paid)
		}
	}

	// Closes on the last day, due on the 25th: paid the same month after it closes.
	lastDay := Card{CloseDay: LastDay, DueDay: 25}
	if got := lastDay.PaymentFor(day("2027-02-10")); got != day("2027-03-25") {
		t.Errorf("paid %s, want 2027-03-25", got)
	}
	early := Card{CloseDay: 3, DueDay: 28}
	if got := early.PaymentFor(day("2027-02-02")); got != day("2027-02-28") {
		t.Errorf("paid %s, want 2027-02-28", got)
	}
}

func TestChargesLeaveOnTheAutopayDate(t *testing.T) {
	internet := monthly(1, "Internet", 7000, "2027-01-08")
	internet.CardID = 9
	phone := monthly(2, "Phone", 5000, "2027-01-12")
	phone.CardID = 9
	plan := Calculate(Input{
		Today:     day("2027-01-04"),
		Members:   []Member{biweekly(1, "2027-01-08")},
		SetAsides: []SetAside{internet, phone, monthly(3, "Rent", 120000, "2027-01-15")},
		Cards:     []Card{{ID: 9, Name: "Visa", CloseDay: 20, DueDay: 15}},
		Balance:   300000,
		BalanceOn: day("2027-01-04"),
	})

	var payments []Event
	for _, event := range plan.Timeline {
		if event.Label == "Internet" || event.Label == "Phone" {
			t.Fatalf("%s should leave with the card payment, not on its charge date", event.Label)
		}
		if event.Card {
			payments = append(payments, event)
		}
	}
	// December's statement is still unpaid on 01-04, so it leaves on 01-15; January's on 02-15.
	if len(payments) < 2 || payments[0].Date != day("2027-01-15") || payments[1].Date != day("2027-02-15") ||
		payments[1].Amount != 12000 || payments[1].Label != "Visa payment" {
		t.Fatalf("card payments = %+v, want $120 on 01-15 and 02-15", payments)
	}

	if len(plan.Cards) != 1 {
		t.Fatalf("cards = %+v", plan.Cards)
	}
	state := plan.Cards[0]
	if state.ClosesOn != day("2027-01-20") || state.Statement != 12000 || state.PaymentOn != day("2027-01-15") {
		t.Errorf("card state = %+v, want the statement closing 01-20 at $120, and December's paid 01-15", state)
	}
	// December's statement held the 12-08 and 12-12 charges.
	if state.Payment != 12000 {
		t.Errorf("payment on 01-15 = %d, want 12000", state.Payment)
	}

	// The yearly cost is the same either way.
	direct := Calculate(Input{
		Today: day("2027-01-04"), Members: []Member{biweekly(1, "2027-01-08")}, Balance: 300000, BalanceOn: day("2027-01-04"),
		SetAsides: []SetAside{monthly(1, "Internet", 7000, "2027-01-08"), monthly(2, "Phone", 5000, "2027-01-12"), monthly(3, "Rent", 120000, "2027-01-15")},
	})
	if direct.SteadyTotal != plan.SteadyTotal {
		t.Errorf("steady with a card %d, without %d", plan.SteadyTotal, direct.SteadyTotal)
	}
}
