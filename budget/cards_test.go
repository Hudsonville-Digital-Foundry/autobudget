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
	if state.ClosesOn != day("2027-01-20") || state.Statement != 12000 || state.StatementPaidOn != day("2027-02-15") {
		t.Errorf("card state = %+v, want the statement closing 01-20 at $120, paid 02-15", state)
	}
	if state.PaymentOn != day("2027-01-15") || state.PaymentClosedOn != day("2026-12-20") {
		t.Errorf("card state = %+v, want the next autopay 01-15 paying the statement closed 12-20", state)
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

// A card that closes on the 14th and autopays on the 9th, on a day between the close and its
// autopay: charges made after the close go on the autopay a cycle later.
func TestChargesAfterTheCloseGoOnTheNextAutopay(t *testing.T) {
	card := Card{ID: 2, Name: "Venture", CloseDay: 14, DueDay: 9}
	for charged, paid := range map[string]string{
		"2026-12-02": "2027-01-09",
		"2026-12-14": "2027-01-09",
		"2026-12-15": "2027-02-09",
		"2026-12-23": "2027-02-09",
		"2027-01-02": "2027-02-09",
	} {
		if got := card.PaymentFor(day(charged)); got != day(paid) {
			t.Errorf("charge on %s paid %s, want %s", charged, got, paid)
		}
	}

	hardware := SetAside{ID: 1, Name: "Hardware", Amount: 20000, CardID: 2, Repeat: Repeat{Unit: Once, Anchor: day("2026-12-23")}, Since: day("2026-12-20")}
	dog := monthly(2, "Dog", 10000, "2027-01-02")
	dog.CardID = 2
	plan := Calculate(Input{
		Today:     day("2026-12-23"),
		Members:   []Member{biweekly(1, "2027-01-01")},
		SetAsides: []SetAside{hardware, dog},
		Cards:     []Card{card},
		Balance:   100000,
		BalanceOn: day("2026-12-23"),
	})

	byDate := map[string]Cents{}
	for _, event := range plan.Timeline {
		if event.Card {
			byDate[event.Date.String()] += event.Amount
		}
	}
	// 12-02 dog charge is on the statement closed 12-14; the hardware and the 01-02 dog charge
	// are on the one closing 01-14.
	if byDate["2027-01-09"] != 10000 || byDate["2027-02-09"] != 30000 {
		t.Errorf("card payments = %v, want $100 on 01-09 and $300 on 02-09", byDate)
	}

	state := plan.Cards[0]
	if state.ClosesOn != day("2027-01-14") || state.Statement != 30000 || state.StatementPaidOn != day("2027-02-09") {
		t.Errorf("card state = %+v, want $300 on the statement closing 01-14, paid 02-09", state)
	}
	if state.PaymentOn != day("2027-01-09") || state.Payment != 10000 || state.PaymentClosedOn != day("2026-12-14") {
		t.Errorf("card state = %+v, want $100 on 01-09 for the statement closed 12-14", state)
	}
}

// With the card's balance from bank sync, the closed statement and what's posted since go on their
// own autopays, and only bills charged after the sync are planned on top. A bill charged just
// before the sync that isn't in the card's transactions yet still counts.
func TestSyncedCardBalance(t *testing.T) {
	card := Card{ID: 2, Name: "Venture", CloseDay: 14, DueDay: 9, Synced: &CardBalance{
		Owed: 193672,
		On:   day("2026-12-22"),
		Purchases: []Purchase{
			{On: day("2026-12-14"), Amount: 2000}, // on the close day: closed statement
			{On: day("2026-12-21"), Amount: 500},
		},
		Matched: []Charge{{SetAsideID: 3, On: day("2026-12-20")}},
	}}
	dog := monthly(1, "Dog", 10000, "2027-01-02") // 12-02 charge is in the balance
	dog.CardID = 2
	hardware := SetAside{ID: 2, Name: "Hardware", Amount: 20000, CardID: 2, Repeat: Repeat{Unit: Once, Anchor: day("2026-12-23")}}
	posted := SetAside{ID: 3, Name: "Posted", Amount: 3000, CardID: 2, Repeat: Repeat{Unit: Once, Anchor: day("2026-12-20")}}
	pending := SetAside{ID: 4, Name: "Pending", Amount: 1500, CardID: 2, Repeat: Repeat{Unit: Once, Anchor: day("2026-12-21")}}
	in := Input{
		Today:     day("2026-12-23"),
		Members:   []Member{biweekly(1, "2027-01-01")},
		SetAsides: []SetAside{dog, hardware, posted, pending},
		Cards:     []Card{card},
		Balance:   300000,
		BalanceOn: day("2026-12-21"),
	}
	plan := Calculate(in)

	byDate := map[string]Cents{}
	for _, event := range plan.Timeline {
		if event.Card {
			byDate[event.Date.String()] += event.Amount
		}
	}
	// 01-09: the 12-14 statement, $1,936.72 less the $5 posted since. 02-09: the $5, the pending
	// $15 charge, the hardware and the 01-02 dog charge.
	if byDate["2027-01-09"] != 193172 || byDate["2027-02-09"] != 500+1500+20000+10000 {
		t.Errorf("card payments = %v, want $1,931.72 on 01-09 and $320 on 02-09", byDate)
	}
	state := plan.Cards[0]
	if state.Payment != 193172 || state.Statement != 32000 {
		t.Errorf("card state = %+v, want $1,931.72 next and $320 on the open statement", state)
	}

	// After the 01-09 autopay, a sync no longer counts the closed statement.
	card.Synced = &CardBalance{Owed: 50500, On: day("2027-01-10"), Purchases: []Purchase{{On: day("2026-12-21"), Amount: 500}, {On: day("2027-01-03"), Amount: 50000}}}
	in.Cards, in.Today, in.BalanceOn = []Card{card}, day("2027-01-10"), day("2027-01-10")
	in.SetAsides = []SetAside{dog}
	byDate = map[string]Cents{}
	for _, event := range Calculate(in).Timeline {
		if event.Card {
			byDate[event.Date.String()] += event.Amount
		}
	}
	if byDate["2027-02-09"] != 50500 || byDate["2027-03-09"] != 10000 {
		t.Errorf("card payments = %v, want $505 on 02-09 and $100 on 03-09", byDate)
	}
}
