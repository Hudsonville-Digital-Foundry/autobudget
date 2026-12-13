package budget

import (
	"testing"

	"go.laravel.com/date"
)

func TestDueFor(t *testing.T) {
	groceries := SetAside{Amount: 30000, Variable: true, Repeat: Repeat{Every: 2, Unit: Week, Anchor: day("2027-01-15")}}
	phone := monthly(2, "Phone", 8000, "2027-01-15")
	gifts := SetAside{Amount: 30000, Repeat: Repeat{Unit: Once, Anchor: day("2027-12-24")}}

	tests := []struct {
		name     string
		setAside SetAside
		spent    string
		want     string
	}{
		{"variable spending counts toward the next due date", groceries, "2027-01-03", "2027-01-15"},
		{"spending on the due date counts toward it", groceries, "2027-01-15", "2027-01-15"},
		{"the day after starts the next period", groceries, "2027-01-16", "2027-01-29"},
		{"a fixed bill posted a few days late counts for its due date", phone, "2027-01-18", "2027-01-15"},
		{"a fixed bill paid early counts for the next one", phone, "2027-02-10", "2027-02-15"},
		{"a one-time goal counts everything", gifts, "2027-06-01", "2027-12-24"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := tt.setAside.DueFor(day(tt.spent))
			if !ok || got != day(tt.want) {
				t.Fatalf("DueFor(%s) = %s, %v; want %s", tt.spent, got, ok, tt.want)
			}
		})
	}

	start, ok := groceries.PeriodStart(day("2027-01-29"))
	if !ok || start != day("2027-01-16") {
		t.Fatalf("period starts %s", start)
	}
	if _, ok := gifts.PeriodStart(day("2027-12-24")); ok {
		t.Fatal("a one-time goal's period has no start")
	}
}

// Spending already out of the account toward a due date isn't taken again on that date, so buying
// gifts early doesn't make the account look short.
func TestPaidTowardADueDateComesOffIt(t *testing.T) {
	gifts := SetAside{ID: 1, Name: "Gifts", Amount: 30000, Repeat: Repeat{Unit: Once, Anchor: day("2027-01-20")}, Since: day("2027-01-01")}
	in := Input{
		Today: day("2027-01-10"), BalanceOn: day("2027-01-10"), Balance: 30000 - 8479, Cushion: cents(0),
		Members: []Member{biweekly(1, "2027-01-29")}, SetAsides: []SetAside{gifts},
	}

	before := Calculate(in)
	if before.Status != Short || before.ShortBy != 8479 {
		t.Fatalf("without the match the plan is %s by %d", before.Status, before.ShortBy)
	}

	in.SetAsides[0].Paid = map[date.Date]Cents{day("2027-01-20"): 8479}
	after := Calculate(in)
	if after.Status != OnTrack || after.ShortBy != 0 {
		t.Fatalf("with the match the plan is %s by %d", after.Status, after.ShortBy)
	}
	if event := dueEvent(after); event.Amount != 21521 || event.Paid != 8479 {
		t.Fatalf("the due date takes %d with %d paid", event.Amount, event.Paid)
	}

	in.SetAsides[0].Paid = map[date.Date]Cents{day("2027-01-20"): 40000}
	if over := dueEvent(Calculate(in)); over.Amount != 0 || over.Paid != 30000 {
		t.Fatalf("spending past the amount takes %d", over.Amount)
	}
}

func dueEvent(plan Plan) Event {
	for _, event := range plan.Timeline {
		if event.Kind == DueEvent {
			return event
		}
	}

	return Event{}
}
