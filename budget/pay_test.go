package budget

import "testing"

func TestRangeOf(t *testing.T) {
	tests := []struct {
		name    string
		amounts []Cents
		want    PayRange
	}{
		{name: "no checks", want: PayRange{}},
		{
			name:    "too few to suggest",
			amounts: []Cents{90000, 110000},
			want:    PayRange{Count: 2, Low: 90000, Typical: 100000, High: 110000},
		},
		{
			// The 20th percentile of six checks is the second lowest, so one lean week doesn't set it.
			name:    "hourly pay",
			amounts: []Cents{121055, 98012, 134500, 62000, 117890, 125000},
			want:    PayRange{Count: 6, Low: 62000, Typical: 119472, High: 134500, Safe: 98000},
		},
		{
			name:    "skips zero and refunds",
			amounts: []Cents{0, -500, 100000, 100000, 100000},
			want:    PayRange{Count: 3, Low: 100000, Typical: 100000, High: 100000, Safe: 100000},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := RangeOf(tt.amounts); got != tt.want {
				t.Fatalf("RangeOf = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestFixedShare(t *testing.T) {
	rent := monthly(1, "Rent", 120000, "2027-02-01")
	steady := func(members ...Member) map[int64]Cents {
		return Steady(Input{Today: day("2027-01-01"), Members: members, SetAsides: []SetAside{rent, {ID: 2, Name: "Gym", Amount: 2600, MemberID: 2, Repeat: Repeat{Every: 1, Unit: Month, Anchor: day("2027-02-01")}}}})
	}
	pay := func(id int64, takeHome, fixed Cents) Member {
		m := biweekly(id, "2027-01-08")
		m.TakeHome, m.Fixed = takeHome, fixed

		return m
	}

	// $14,400 of rent a year. A fixed $200 a check is $5,200; the other paycheck covers $9,200,
	// $353.85 a check. The gym, assigned to the fixed paycheck, adds $12 a check on top.
	got := steady(pay(1, 300000, 0), pay(2, 100000, 20000))
	if got[1] != 35385 || got[2] != 21200 {
		t.Fatalf("steady = %v, want 35385 and 21200", got)
	}

	// Take-home no longer moves the split.
	if again := steady(pay(1, 300000, 0), pay(2, 40000, 20000)); again[1] != got[1] || again[2] != got[2] {
		t.Fatalf("steady moved with take-home: %v", again)
	}

	// A fixed amount above the whole cost stops at it.
	if capped := steady(pay(1, 300000, 0), pay(2, 100000, 90000)); capped[1] != 0 || capped[2] != 55385+1200 {
		t.Fatalf("capped steady = %v", capped)
	}
}

func TestCushionHintForVariablePay(t *testing.T) {
	hourly := biweekly(2, "2027-01-08")
	hourly.Variable = true
	in := Input{
		Today: day("2027-01-01"), BalanceOn: day("2026-12-31"), Balance: 500000, Cushion: cents(0),
		Members:   []Member{biweekly(1, "2027-01-08"), hourly},
		SetAsides: []SetAside{monthly(1, "Rent", 120000, "2027-02-01")},
	}

	// Rent splits evenly, $276.93 a check; the hint rounds one transfer up to $300.
	if hint := Calculate(in).CushionHint; hint != 30000 {
		t.Fatalf("hint = %d, want 30000", hint)
	}

	in.Cushion = cents(30000)
	if hint := Calculate(in).CushionHint; hint != 0 {
		t.Fatalf("hint with a cushion = %d, want 0", hint)
	}
}
