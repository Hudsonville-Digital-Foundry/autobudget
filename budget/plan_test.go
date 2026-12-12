package budget

import (
	"testing"
)

func biweekly(id int64, anchor string) Member {
	return Member{ID: id, Name: "Member", Pay: PaySchedule{Frequency: Biweekly, Anchor: day(anchor)}}
}

func monthly(id int64, name string, amount Cents, anchor string) SetAside {
	return SetAside{ID: id, Name: name, Amount: amount, Repeat: Repeat{Every: 1, Unit: Month, Anchor: day(anchor)}}
}

func cents(c Cents) *Cents { return &c }

func TestSteadyTransfer(t *testing.T) {
	tests := []struct {
		name      string
		members   []Member
		setAsides []SetAside
		want      map[int64]Cents
	}{
		{
			// The concept doc's example: rent, car insurance every 6 months, Prime, and Christmas,
			// paid every two weeks, is $16,563 a year, or $637.04 a paycheck.
			name:    "one paycheck every two weeks",
			members: []Member{biweekly(1, "2027-01-08")},
			setAsides: []SetAside{
				monthly(1, "Rent", 120000, "2027-02-01"),
				{ID: 2, Name: "Car insurance", Amount: 61200, Repeat: Repeat{Every: 6, Unit: Month, Anchor: day("2027-03-03")}},
				{ID: 3, Name: "Prime", Amount: 13900, Repeat: Repeat{Every: 1, Unit: Year, Anchor: day("2027-06-01")}},
				{ID: 4, Name: "Christmas", Amount: 80000, Repeat: Repeat{Every: 1, Unit: Year, Anchor: day("2027-12-01")}},
			},
			want: map[int64]Cents{1: 63704},
		},
		{
			// The old app's bug: a weekly bill counts 52 times a year, so $50 a week is $100 a paycheck.
			name:      "weekly bill on biweekly pay",
			members:   []Member{biweekly(1, "2027-01-08")},
			setAsides: []SetAside{{ID: 1, Amount: 5000, Repeat: Repeat{Every: 1, Unit: Week, Anchor: day("2027-01-04")}}},
			want:      map[int64]Cents{1: 10000},
		},
		{
			name: "shared by take-home pay",
			members: []Member{
				{ID: 1, Pay: PaySchedule{Frequency: Biweekly, Anchor: day("2027-01-08")}, TakeHome: 300000},
				{ID: 2, Pay: PaySchedule{Frequency: Semimonthly, Anchor: day("2027-01-15"), Days: [2]int{15, LastDay}}, TakeHome: 200000},
			},
			setAsides: []SetAside{monthly(1, "Rent", 120000, "2027-02-01")},
			// $78,000 and $48,000 a year: 78/126 of $14,400 over 26 paychecks, 48/126 over 24.
			want: map[int64]Cents{1: 34286, 2: 22858},
		},
		{
			name:      "split evenly when a take-home is unknown",
			members:   []Member{biweekly(1, "2027-01-08"), {ID: 2, Pay: PaySchedule{Frequency: Biweekly, Anchor: day("2027-01-15")}, TakeHome: 250000}},
			setAsides: []SetAside{monthly(1, "Rent", 120000, "2027-02-01")},
			want:      map[int64]Cents{1: 27693, 2: 27693},
		},
		{
			name:    "a set-aside one person pays alone",
			members: []Member{biweekly(1, "2027-01-08"), biweekly(2, "2027-01-15")},
			setAsides: []SetAside{
				{ID: 1, Amount: 13000, Repeat: Repeat{Every: 1, Unit: Month, Anchor: day("2027-01-20")}, MemberID: 2},
			},
			want: map[int64]Cents{1: 0, 2: 6000},
		},
		{
			name:      "a one-time goal adds nothing steady",
			members:   []Member{biweekly(1, "2027-01-08")},
			setAsides: []SetAside{{ID: 1, Amount: 80000, Repeat: Repeat{Unit: Once, Anchor: day("2027-06-01")}}},
			want:      map[int64]Cents{1: 0},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Steady(Input{Members: tt.members, SetAsides: tt.setAsides})
			for id, want := range tt.want {
				if got[id] != want {
					t.Errorf("member %d steady = %d, want %d", id, got[id], want)
				}
			}
		})
	}
}

func TestCatchUpSpreadsOverThePaydaysBeforeTheDueDate(t *testing.T) {
	// Starting at $0 with $612 car insurance due Mar 12 and five paydays before it: the steady $47.08
	// covers $235.40, so the other $376.60 is $75.32 more on each of those five paydays.
	plan := Calculate(Input{
		Today:     day("2027-01-04"),
		Members:   []Member{biweekly(1, "2027-01-08")},
		SetAsides: []SetAside{{ID: 1, Name: "Car insurance", Amount: 61200, Repeat: Repeat{Every: 6, Unit: Month, Anchor: day("2027-03-12")}}},
		BalanceOn: day("2027-01-04"),
		Cushion:   cents(0),
	})

	for i, paycheck := range plan.Paychecks[:5] {
		if paycheck.Steady != 4708 || paycheck.CatchUp != 7532 || paycheck.Amount != 12240 {
			t.Errorf("paycheck %d = %+v, want 4708 + 7532 = 12240", i, paycheck)
		}
	}
	if plan.Paychecks[5].Amount != 4708 {
		t.Errorf("sixth paycheck = %d, want the steady 4708", plan.Paychecks[5].Amount)
	}
	if transfer := plan.Transfers[0]; transfer.Amount != 12240 || transfer.Steady != 4708 || transfer.CatchUpPaydays != 5 {
		t.Errorf("transfer = %+v, want 12240 for 5 paydays, then 4708", transfer)
	}
	if plan.Status != Short || plan.ShortBy != 37660 {
		t.Errorf("status = %s short by %d, want short by 37660", plan.Status, plan.ShortBy)
	}
	for _, event := range plan.Timeline {
		if event.Balance < 0 {
			t.Errorf("balance goes negative on %s: %d", event.Date, event.Balance)
		}
	}
}

func TestWeeklyBillsProjectEveryWeek(t *testing.T) {
	// $50 every Monday, paid every other Friday: $100 a paycheck covers two bills, so a year on the
	// balance is back where it started. The old app put one bill a month in its projection, so the
	// balance it showed grew by about $2,000 a year.
	plan := Calculate(Input{
		Today:     day("2027-01-03"),
		Members:   []Member{biweekly(1, "2027-01-08")},
		SetAsides: []SetAside{{ID: 1, Name: "Groceries", Amount: 5000, Repeat: Repeat{Every: 1, Unit: Week, Anchor: day("2027-01-04")}}},
		Balance:   5000,
		BalanceOn: day("2027-01-03"),
		Cushion:   cents(0),
	})

	dues := 0
	for _, event := range plan.Timeline {
		if event.Kind == DueEvent {
			dues++
		}
		if event.Balance < 0 {
			t.Errorf("balance goes negative on %s: %d", event.Date, event.Balance)
		}
	}
	if dues != 9 {
		t.Errorf("the next 60 days hold %d weekly bills, want 9", dues)
	}
	if plan.NowNeeded != 0 || plan.ShortBy != 0 {
		t.Errorf("now needed %d, short by %d, want neither", plan.NowNeeded, plan.ShortBy)
	}
	if end := plan.Months[11].End; end < 0 || end > 15000 {
		t.Errorf("balance after a year = %d, want about the $50 it started with", end)
	}
}

func TestNowNeededWhenABillComesBeforeThePayday(t *testing.T) {
	plan := Calculate(Input{
		Today:     day("2027-01-04"),
		Members:   []Member{biweekly(1, "2027-01-08")},
		SetAsides: []SetAside{monthly(1, "Phone", 10000, "2027-01-05")},
		BalanceOn: day("2027-01-04"),
		Cushion:   cents(0),
	})

	if plan.NowNeeded != 10000 {
		t.Errorf("now needed = %d, want 10000", plan.NowNeeded)
	}
	if plan.Status != Short {
		t.Errorf("status = %s, want short", plan.Status)
	}
	if plan.Timeline[0].Kind != DueEvent || plan.Timeline[0].Balance != 0 {
		t.Errorf("after the phone bill = %+v, want a balance of 0", plan.Timeline[0])
	}
}

func TestOneTimeGoal(t *testing.T) {
	plan := Calculate(Input{
		Today:     day("2027-01-04"),
		Members:   []Member{biweekly(1, "2027-01-08")},
		SetAsides: []SetAside{{ID: 1, Name: "Trip", Amount: 80000, Repeat: Repeat{Unit: Once, Anchor: day("2027-02-19")}, Since: day("2027-01-04")}},
		BalanceOn: day("2027-01-04"),
		Cushion:   cents(0),
	})

	// Four paydays (Jan 8, Jan 22, Feb 5, Feb 19) before the trip, counting the one on its day.
	for i, paycheck := range plan.Paychecks[:4] {
		if paycheck.Amount != 20000 {
			t.Errorf("paycheck %d = %d, want 20000", i, paycheck.Amount)
		}
	}
	if plan.Paychecks[4].Amount != 0 {
		t.Errorf("after the trip = %d, want 0", plan.Paychecks[4].Amount)
	}
}

func TestCushion(t *testing.T) {
	setAsides := []SetAside{
		monthly(1, "Rent", 120000, "2027-02-01"),
		{ID: 2, Name: "Car insurance", Amount: 61200, Repeat: Repeat{Every: 6, Unit: Month, Anchor: day("2027-03-03")}},
		{ID: 3, Name: "Trip", Amount: 50000, Repeat: Repeat{Unit: Once, Anchor: day("2027-06-01")}},
	}
	if got := DefaultCushion(setAsides, day("2027-01-04")); got != 130200 {
		t.Errorf("DefaultCushion() = %d, want one month of recurring set-asides, 130200", got)
	}

	// With nothing else to save for, a $600 cushion builds over six paychecks.
	plan := Calculate(Input{
		Today:     day("2027-01-04"),
		Members:   []Member{biweekly(1, "2027-01-08")},
		BalanceOn: day("2027-01-04"),
		Cushion:   cents(60000),
	})
	for i, paycheck := range plan.Paychecks[:6] {
		if paycheck.Amount != 10000 {
			t.Errorf("paycheck %d = %d, want 10000", i, paycheck.Amount)
		}
	}
	if plan.Paychecks[6].Amount != 0 {
		t.Errorf("seventh paycheck = %d, want 0 once the cushion is full", plan.Paychecks[6].Amount)
	}
}

func TestStatus(t *testing.T) {
	tests := []struct {
		name    string
		balance Cents
		want    Status
	}{
		{"more than enough", 1000000, Ahead},
		{"nothing saved", 0, Short},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			plan := Calculate(Input{
				Today:     day("2027-01-04"),
				Members:   []Member{biweekly(1, "2027-01-08")},
				SetAsides: []SetAside{monthly(1, "Rent", 120000, "2027-01-15")},
				Balance:   tt.balance,
				BalanceOn: day("2027-01-04"),
			})
			if plan.Status != tt.want {
				t.Errorf("status = %s, want %s", plan.Status, tt.want)
			}
			if tt.want == Ahead && plan.AheadBy <= 0 {
				t.Errorf("ahead by %d, want a positive amount", plan.AheadBy)
			}
		})
	}
}

func TestEstimatedBalanceFromAnOlderCheckIn(t *testing.T) {
	// $1,000 on Jan 1, then the Jan 8 paycheck's steady $230.77 and $500 rent on Jan 15.
	plan := Calculate(Input{
		Today:     day("2027-01-20"),
		Members:   []Member{biweekly(1, "2027-01-08")},
		SetAsides: []SetAside{monthly(1, "Rent", 50000, "2027-01-15")},
		Balance:   100000,
		BalanceOn: day("2027-01-01"),
	})

	if plan.EstimatedBalance != 73077 {
		t.Errorf("estimated balance = %d, want 73077", plan.EstimatedBalance)
	}
	if plan.Timeline[0].Date != day("2027-01-22") {
		t.Errorf("first upcoming event = %s, want the Jan 22 payday", plan.Timeline[0].Date)
	}
}

func TestCoveredThrough(t *testing.T) {
	plan := Calculate(Input{
		Today:     day("2027-01-04"),
		Members:   []Member{biweekly(1, "2027-01-08")},
		SetAsides: []SetAside{monthly(1, "Rent", 50000, "2027-01-15")},
		Balance:   70000,
		BalanceOn: day("2027-01-04"),
	})

	if plan.CoveredThrough == nil || *plan.CoveredThrough != day("2027-01-15") {
		t.Errorf("covered through = %v, want 2027-01-15", plan.CoveredThrough)
	}
}

func TestShouldHave(t *testing.T) {
	plan := Calculate(Input{
		Today:     day("2027-06-02"),
		Members:   []Member{biweekly(1, "2027-01-08")},
		SetAsides: []SetAside{{ID: 1, Amount: 61200, Repeat: Repeat{Every: 6, Unit: Month, Anchor: day("2027-03-03")}}},
		BalanceOn: day("2027-06-02"),
	})

	state := plan.SetAsides[0]
	// 91 of the 184 days between Mar 3 and Sep 3.
	if state.ShouldHave != 30267 {
		t.Errorf("should have = %d, want 30267", state.ShouldHave)
	}
	if state.NextDue == nil || *state.NextDue != day("2027-09-03") {
		t.Errorf("next due = %v, want 2027-09-03", state.NextDue)
	}
	if state.Monthly != 10200 {
		t.Errorf("monthly = %d, want 10200", state.Monthly)
	}
}

func TestDepositSplits(t *testing.T) {
	// Rent of $1,200 a month is $553.85 every two weeks.
	run := func(deposit, balance Cents) Plan {
		member := biweekly(1, "2027-01-08")
		member.Deposit = deposit
		return Calculate(Input{
			Today:     day("2027-01-04"),
			Members:   []Member{member},
			SetAsides: []SetAside{monthly(1, "Rent", 120000, "2027-01-15")},
			Balance:   balance,
			BalanceOn: day("2027-01-04"),
		})
	}

	t.Run("a split equal to the steady amount changes nothing", func(t *testing.T) {
		without, with := run(0, 300000), run(55385, 300000)
		if with.Status != without.Status || with.ShortBy != without.ShortBy || with.Transfers[0].Amount != without.Transfers[0].Amount {
			t.Errorf("with split %+v, without %+v", with.Transfers, without.Transfers)
		}
		if with.Transfers[0].Deposit != 55385 || with.DepositTotal != 55385 {
			t.Errorf("deposit = %d, total %d, want 55385", with.Transfers[0].Deposit, with.DepositTotal)
		}
		if len(with.SplitChanges) != 0 {
			t.Errorf("a matching split needs no change: %+v", with.SplitChanges)
		}
	})

	t.Run("a split that doesn't match says what it should be", func(t *testing.T) {
		changes := run(70000, 240000).SplitChanges
		if len(changes) != 1 || changes[0].Split != 70000 || changes[0].Steady != 55385 {
			t.Errorf("split changes = %+v, want 700.00 to 553.85", changes)
		}
	})

	t.Run("a split above the steady amount puts the account ahead", func(t *testing.T) {
		plan := run(70000, 240000)
		if plan.Status != Ahead || plan.ShortBy != 0 {
			t.Errorf("status = %s short by %d, want ahead", plan.Status, plan.ShortBy)
		}
		if plan.Transfers[0].Amount != 70000 {
			t.Errorf("next deposit = %d, want the split, 70000", plan.Transfers[0].Amount)
		}
	})

	t.Run("a split below the steady amount needs more on top", func(t *testing.T) {
		plan := run(30000, 240000)
		if plan.Status != Short {
			t.Errorf("status = %s, want short", plan.Status)
		}
		if next := plan.Transfers[0]; next.Amount <= next.Deposit {
			t.Errorf("the next payday carries %d on a %d split, want catch-up on top", next.Amount, next.Deposit)
		}
	})

	t.Run("the estimate since a check-in counts the split", func(t *testing.T) {
		member := biweekly(1, "2027-01-08")
		member.Deposit = 40000
		plan := Calculate(Input{
			Today:     day("2027-01-20"),
			Members:   []Member{member},
			SetAsides: []SetAside{monthly(1, "Rent", 50000, "2027-01-15")},
			Balance:   100000,
			BalanceOn: day("2027-01-01"),
		})
		if plan.EstimatedBalance != 90000 {
			t.Errorf("estimated balance = %d, want 90000", plan.EstimatedBalance)
		}
	})
}
