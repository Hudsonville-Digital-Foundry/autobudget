package budget

import (
	"testing"

	"go.laravel.com/date"
)

// ebay is the pay-later plan from an Affirm schedule: $209.65 on the 24th, the last of it $89.05
// on Mar 24, 2027.
func ebay() SetAside {
	return SetAside{
		ID: 2, Name: "eBay", Amount: 20965, FinalAmount: 8905,
		Repeat: Repeat{Every: 1, Unit: Month, Anchor: day("2026-12-24"), Until: day("2027-03-24")},
	}
}

func TestRepeatThatEnds(t *testing.T) {
	r := ebay().Repeat
	dues := r.Dues(day("2026-12-01"), day("2027-12-31"))
	want := []string{"2026-12-24", "2027-01-24", "2027-02-24", "2027-03-24"}
	if len(dues) != len(want) {
		t.Fatalf("Dues() = %v, want %v", dues, want)
	}
	for i := range want {
		if dues[i].String() != want[i] {
			t.Errorf("due %d = %s, want %s", i, dues[i], want[i])
		}
	}

	if last, ok := r.Last(); !ok || last.String() != "2027-03-24" {
		t.Errorf("Last() = %s, %v", last, ok)
	}
	if got := r.NthDue(4); got.String() != "2027-03-24" {
		t.Errorf("NthDue(4) = %s, want the fourth payment on 2027-03-24", got)
	}
	if _, ok := r.Next(day("2027-03-25")); ok {
		t.Error("Next() after the last payment should find nothing")
	}

	// An end date between due dates ends on the due date before it.
	r.Until = day("2027-04-10")
	if last, _ := r.Last(); last.String() != "2027-03-24" {
		t.Errorf("Last() with a mid-month end = %s, want 2027-03-24", last)
	}

	if err := (Repeat{Every: 1, Unit: Month, Anchor: day("2027-01-24"), Until: day("2027-01-01")}).Validate(); err == nil {
		t.Error("an end before the next due date should not validate")
	}
}

func TestPlanThatEnds(t *testing.T) {
	plan := Calculate(Input{
		Today:     day("2026-12-12"),
		Members:   []Member{biweekly(1, "2026-12-18")},
		SetAsides: []SetAside{monthly(1, "Rent", 100000, "2027-01-01"), ebay()},
		Balance:   1_000_000,
		BalanceOn: day("2026-12-11"),
		Cushion:   cents(0),
	})

	// $1,209.65 a month over 26 paychecks while eBay is paid, then $1,000.
	if plan.SteadyTotal != 55830 {
		t.Errorf("SteadyTotal = %d, want 55830", plan.SteadyTotal)
	}
	if len(plan.SteadyChanges) != 1 {
		t.Fatalf("SteadyChanges = %+v, want one", plan.SteadyChanges)
	}
	change := plan.SteadyChanges[0]
	if change.On.String() != "2027-03-25" || change.From != 55830 || change.To != 46154 || change.Ending[0] != "eBay" || change.ByMember[1] != 46154 {
		t.Errorf("SteadyChanges[0] = %+v", change)
	}

	for _, paycheck := range plan.Paychecks {
		want := Cents(55830)
		if paycheck.Date.After(day("2027-03-24")) {
			want = 46154
		}
		if paycheck.Steady != want {
			t.Errorf("paycheck on %s steady = %d, want %d", paycheck.Date, paycheck.Steady, want)
		}
	}

	var paid []Cents
	for _, event := range plan.Timeline {
		if event.Kind == DueEvent && event.ID == 2 {
			paid = append(paid, event.Amount)
		}
	}
	if len(paid) != 2 || paid[0] != 20965 {
		t.Errorf("eBay payments in the next 60 days = %v, want two of 20965", paid)
	}

	state := plan.SetAsides[1]
	if state.LastDue == nil || state.LastDue.String() != "2027-03-24" || state.PaymentsLeft != 4 || state.Left != 3*20965+8905 || state.Ended {
		t.Errorf("eBay state = %+v", state)
	}
}

func TestFinalPaymentInProjection(t *testing.T) {
	plan := Calculate(Input{
		Today:     day("2027-03-01"),
		Members:   []Member{biweekly(1, "2027-03-05")},
		SetAsides: []SetAside{ebay()},
		BalanceOn: day("2027-02-28"),
		Cushion:   cents(0),
	})

	var last Event
	for _, event := range plan.Timeline {
		if event.Kind == DueEvent {
			last = event
		}
	}
	if last.Date.String() != "2027-03-24" || last.Amount != 8905 {
		t.Errorf("last eBay payment = %+v, want 8905 on 2027-03-24", last)
	}
}

func TestEndedSetAside(t *testing.T) {
	in := Input{
		Today:     day("2027-04-01"),
		Members:   []Member{biweekly(1, "2027-04-02")},
		SetAsides: []SetAside{monthly(1, "Rent", 100000, "2027-04-01"), ebay()},
		BalanceOn: day("2027-03-31"),
	}
	plan := Calculate(in)

	if plan.SteadyTotal != 46154 {
		t.Errorf("SteadyTotal = %d, want rent alone, 46154", plan.SteadyTotal)
	}
	if got := DefaultCushion(in.SetAsides, in.Today); got != 100000 {
		t.Errorf("DefaultCushion() = %d, want rent alone, 100000", got)
	}
	state := plan.SetAsides[1]
	if !state.Ended || state.PaymentsLeft != 0 || state.Left != 0 || state.Monthly != 0 || state.NextDue != nil {
		t.Errorf("ended eBay state = %+v", state)
	}
	if len(plan.SteadyChanges) != 0 {
		t.Errorf("SteadyChanges = %+v, want none once it has ended", plan.SteadyChanges)
	}
}

func TestPresentValueOfAPlanWithInterest(t *testing.T) {
	plan := ebay()
	today := day("2026-12-12")

	if got := plan.PresentValue(today, 0); got != 3*20965+8905 {
		t.Errorf("PresentValue at 0%% = %d, want the sum of the payments, 71800", got)
	}
	// At 36% APR (3% a month) the four payments are worth about $672 today, as Affirm shows.
	got := plan.PresentValue(today, 36_000)
	if got < 67100 || got > 67300 {
		t.Errorf("PresentValue at 36%% = %d, want about 67200", got)
	}

	report := Debts(DebtInput{Today: today, Debts: []Debt{{
		ID: 1, Kind: DebtPayLater, Name: "eBay", Balance: got, Rate: 36_000, Payment: 20965,
		EndsOn: &[]date.Date{day("2027-03-24")}[0], PaymentsLeft: 4, ScheduledLeft: 71800,
	}}})
	if state := report.Debts[0]; state.InterestLeft != 71800-got || state.Balance != got {
		t.Errorf("pay-later state = %+v, want interest left %d", state, 71800-got)
	}
}
