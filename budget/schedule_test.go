package budget

import (
	"slices"
	"testing"

	"go.laravel.com/date"
)

func day(s string) date.Date {
	d, err := date.Parse(s)
	if err != nil {
		panic(err)
	}

	return d
}

func days(list ...string) []date.Date {
	out := []date.Date{}
	for _, s := range list {
		out = append(out, day(s))
	}

	return out
}

func TestPaydays(t *testing.T) {
	tests := []struct {
		name     string
		schedule PaySchedule
		after    string
		through  string
		want     []date.Date
	}{
		{
			name:     "weekly from an anchor in the future",
			schedule: PaySchedule{Frequency: Weekly, Anchor: day("2027-01-29")},
			after:    "2027-01-01", through: "2027-01-22",
			want: days("2027-01-08", "2027-01-15", "2027-01-22"),
		},
		{
			name:     "every two weeks from an anchor in the past",
			schedule: PaySchedule{Frequency: Biweekly, Anchor: day("2026-06-12")},
			after:    "2027-01-01", through: "2027-02-01",
			want: days("2027-01-08", "2027-01-22"),
		},
		{
			name:     "after is exclusive and through is inclusive",
			schedule: PaySchedule{Frequency: Biweekly, Anchor: day("2027-01-08")},
			after:    "2027-01-08", through: "2027-02-05",
			want: days("2027-01-22", "2027-02-05"),
		},
		{
			name:     "twice a month on the 15th and the last day, moved off weekends",
			schedule: PaySchedule{Frequency: Semimonthly, Anchor: day("2027-01-15"), Days: [2]int{15, LastDay}},
			after:    "2027-01-01", through: "2027-03-31",
			// Jan 31 and Feb 28 2027 are Sundays, so they move to the Friday before.
			want: days("2027-01-15", "2027-01-29", "2027-02-15", "2027-02-26", "2027-03-15", "2027-03-31"),
		},
		{
			name:     "twice a month on the 1st and 15th, days in either order",
			schedule: PaySchedule{Frequency: Semimonthly, Anchor: day("2027-04-01"), Days: [2]int{15, 1}},
			after:    "2027-03-31", through: "2027-05-31",
			// May 1 and May 15 2027 are Saturdays.
			want: days("2027-04-01", "2027-04-15", "2027-04-30", "2027-05-14"),
		},
		{
			name:     "monthly takes the anchor's day",
			schedule: PaySchedule{Frequency: Monthly, Anchor: day("2027-03-31")},
			after:    "2027-03-01", through: "2027-05-31",
			// Apr 30 is the last day of April; May 31 2027 is a Monday.
			want: days("2027-03-31", "2027-04-30", "2027-05-31"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.schedule.Paydays(day(tt.after), day(tt.through))
			if !slices.Equal(got, tt.want) {
				t.Errorf("Paydays() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPaydaysPerYear(t *testing.T) {
	tests := []struct {
		schedule PaySchedule
		want     int
	}{
		{PaySchedule{Frequency: Weekly, Anchor: day("2027-01-01")}, 52},
		{PaySchedule{Frequency: Biweekly, Anchor: day("2027-01-08")}, 26},
		{PaySchedule{Frequency: Semimonthly, Anchor: day("2027-01-15"), Days: [2]int{15, LastDay}}, 24},
		{PaySchedule{Frequency: Monthly, Anchor: day("2027-01-01")}, 12},
	}

	for _, tt := range tests {
		t.Run(string(tt.schedule.Frequency), func(t *testing.T) {
			if got := tt.schedule.PerYear(); got != tt.want {
				t.Errorf("PerYear() = %d, want %d", got, tt.want)
			}
			// A calendar year holds PerYear paydays, give or take the odd 53rd week.
			got := len(tt.schedule.Paydays(day("2026-12-31"), day("2027-12-31")))
			if got < tt.want || got > tt.want+1 {
				t.Errorf("a year holds %d paydays, want about %d", got, tt.want)
			}
		})
	}
}

func TestDues(t *testing.T) {
	tests := []struct {
		name    string
		repeat  Repeat
		after   string
		through string
		want    []date.Date
	}{
		{
			name:   "every week",
			repeat: Repeat{Every: 1, Unit: Week, Anchor: day("2027-01-04")},
			after:  "2027-01-10", through: "2027-01-31",
			want: days("2027-01-11", "2027-01-18", "2027-01-25"),
		},
		{
			name:   "every two weeks counted back from a later anchor",
			repeat: Repeat{Every: 2, Unit: Week, Anchor: day("2027-03-01")},
			after:  "2027-01-01", through: "2027-02-15",
			want: days("2027-01-04", "2027-01-18", "2027-02-01", "2027-02-15"),
		},
		{
			name:   "monthly on the 31st stays on the last day",
			repeat: Repeat{Every: 1, Unit: Month, Anchor: day("2027-01-31")},
			after:  "2027-01-01", through: "2027-05-31",
			want: days("2027-01-31", "2027-02-28", "2027-03-31", "2027-04-30", "2027-05-31"),
		},
		{
			name:   "every six months",
			repeat: Repeat{Every: 6, Unit: Month, Anchor: day("2027-03-03")},
			after:  "2027-01-01", through: "2028-06-01",
			want: days("2027-03-03", "2027-09-03", "2028-03-03"),
		},
		{
			name:   "yearly",
			repeat: Repeat{Every: 1, Unit: Year, Anchor: day("2026-12-01")},
			after:  "2027-01-01", through: "2029-01-01",
			want: days("2027-12-01", "2028-12-01"),
		},
		{
			name:   "once, in range",
			repeat: Repeat{Unit: Once, Anchor: day("2027-06-01")},
			after:  "2027-01-01", through: "2027-12-31",
			want: days("2027-06-01"),
		},
		{
			name:   "once, already past",
			repeat: Repeat{Unit: Once, Anchor: day("2026-06-01")},
			after:  "2027-01-01", through: "2027-12-31",
			want: days(),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.repeat.Dues(day(tt.after), day(tt.through))
			if !slices.Equal(got, tt.want) {
				t.Errorf("Dues() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNextAndPrevious(t *testing.T) {
	repeat := Repeat{Every: 6, Unit: Month, Anchor: day("2027-03-03")}

	if next, _ := repeat.Next(day("2027-03-03")); next != day("2027-03-03") {
		t.Errorf("Next on a due date = %v, want that date", next)
	}
	if next, _ := repeat.Next(day("2027-03-04")); next != day("2027-09-03") {
		t.Errorf("Next the day after = %v, want 2027-09-03", next)
	}
	if previous, _ := repeat.Previous(day("2027-09-03")); previous != day("2027-03-03") {
		t.Errorf("Previous = %v, want 2027-03-03", previous)
	}
	if _, ok := (Repeat{Unit: Once, Anchor: day("2027-01-01")}).Next(day("2027-01-02")); ok {
		t.Error("a one-time set-aside has no next date once it has passed")
	}
}

func TestPerYear(t *testing.T) {
	tests := []struct {
		repeat Repeat
		want   float64
	}{
		{Repeat{Every: 1, Unit: Week}, 52},
		{Repeat{Every: 2, Unit: Week}, 26},
		{Repeat{Every: 1, Unit: Month}, 12},
		{Repeat{Every: 3, Unit: Month}, 4},
		{Repeat{Every: 6, Unit: Month}, 2},
		{Repeat{Every: 1, Unit: Year}, 1},
		{Repeat{Unit: Once}, 0},
	}

	for _, tt := range tests {
		if got := tt.repeat.PerYear(); got != tt.want {
			t.Errorf("%+v PerYear() = %v, want %v", tt.repeat, got, tt.want)
		}
	}
}
