// Package budget is Autobudget's math: when paychecks land, when set-asides come due, and how much
// each paycheck should move to the bills account so every due date is covered.
//
// It knows nothing about the database or HTTP, so its tests can pin every number the app shows.
package budget

import (
	"fmt"
	"time"

	"go.laravel.com/date"
)

// Cents is an amount of money in cents. Every amount in this package is whole cents.
type Cents = int64

type PayFrequency string

const (
	Weekly      PayFrequency = "weekly"
	Biweekly    PayFrequency = "biweekly"
	Semimonthly PayFrequency = "semimonthly"
	Monthly     PayFrequency = "monthly"
)

// LastDay stands for the last day of the month in a pay schedule's Days.
const LastDay = 31

// PaySchedule is when one person gets paid.
type PaySchedule struct {
	Frequency PayFrequency
	// Anchor is any payday. Weekly and biweekly paychecks repeat from it.
	Anchor date.Date
	// Days are the days of the month for twice-a-month pay (such as 15 and LastDay), and the first
	// one for monthly pay. A zero day falls back to the anchor's day.
	Days [2]int
}

// PerYear is how many paychecks the schedule pays in a normal year.
func (s PaySchedule) PerYear() int {
	switch s.Frequency {
	case Weekly:
		return 52
	case Biweekly:
		return 26
	case Semimonthly:
		return 24
	default:
		return 12
	}
}

// Paydays lists the paydays after `after`, up to and including `through`, in order. Monthly and
// twice-a-month paydays that land on a weekend move to the Friday before, as most payrolls do.
func (s PaySchedule) Paydays(after, through date.Date) []date.Date {
	paydays := []date.Date{}

	switch s.Frequency {
	case Weekly, Biweekly:
		step := 7
		if s.Frequency == Biweekly {
			step = 14
		}
		day := s.Anchor
		for day.After(after) {
			day = day.AddDays(-step)
		}
		for ; !day.After(through); day = day.AddDays(step) {
			if day.After(after) {
				paydays = append(paydays, day)
			}
		}
	default:
		days := s.monthDays()
		for month := firstOfMonth(after).AddMonths(-1); !month.After(through); month = month.AddMonths(1) {
			for _, day := range days {
				payday := weekdayOnOrBefore(dayOfMonth(month, day))
				if payday.After(after) && !payday.After(through) {
					paydays = append(paydays, payday)
				}
			}
		}
	}

	return paydays
}

// Validate reports a schedule the math can't use.
func (s PaySchedule) Validate() error {
	switch s.Frequency {
	case Weekly, Biweekly, Monthly:
	case Semimonthly:
		days := s.monthDays()
		if days[0] == days[1] {
			return fmt.Errorf("twice-a-month pay needs two different days")
		}
	default:
		return fmt.Errorf("unknown pay frequency %q", s.Frequency)
	}
	if s.Anchor.IsZero() {
		return fmt.Errorf("a pay schedule needs a payday")
	}

	return nil
}

func (s PaySchedule) monthDays() []int {
	first := s.Days[0]
	if first <= 0 {
		first = s.Anchor.Day
	}
	if s.Frequency == Monthly {
		return []int{first}
	}

	second := s.Days[1]
	if second <= 0 {
		second = LastDay
	}
	if second < first {
		first, second = second, first
	}

	return []int{first, second}
}

type Unit string

const (
	Week  Unit = "week"
	Month Unit = "month"
	Year  Unit = "year"
	// Once is a set-aside due a single time, such as a goal with a "by" date.
	Once Unit = "once"
)

// Repeat is how often a set-aside comes due: every Every weeks, months, or years, counted from
// Anchor, one of its due dates. A Once set-aside is due on Anchor only.
type Repeat struct {
	Every  int
	Unit   Unit
	Anchor date.Date
	// Until is the last day it can come due, for a payment plan or loan that ends. Zero repeats for
	// good.
	Until date.Date
}

// PerYear is how many times a year the set-aside comes due, as a fraction. Weekly bills count 52
// times a year, the same 52 the projection places on the calendar.
func (r Repeat) PerYear() float64 {
	every := float64(max(r.Every, 1))

	switch r.Unit {
	case Week:
		return 52 / every
	case Month:
		return 12 / every
	case Year:
		return 1 / every
	default:
		return 0
	}
}

// Dues lists the due dates after `after`, up to and including `through`.
func (r Repeat) Dues(after, through date.Date) []date.Date {
	dues := []date.Date{}
	if r.Unit != Once && !r.Until.IsZero() && r.Until.Before(through) {
		through = r.Until
	}
	if r.Unit == Once {
		if r.Anchor.After(after) && !r.Anchor.After(through) {
			dues = append(dues, r.Anchor)
		}
		return dues
	}

	n := r.indexOnOrBefore(after)
	for due := r.nth(n); !due.After(through); due = r.nth(n) {
		if due.After(after) {
			dues = append(dues, due)
		}
		n++
	}

	return dues
}

// Next is the first due date on or after day, and Previous the last one before it. A Once
// set-aside has no previous date, and no next one once its date has passed.
func (r Repeat) Next(day date.Date) (date.Date, bool) {
	dues := r.Dues(day.AddDays(-1), day.AddYears(max(r.Every, 1)+1))
	if len(dues) == 0 {
		return date.Date{}, false
	}

	return dues[0], true
}

func (r Repeat) Previous(day date.Date) (date.Date, bool) {
	if r.Unit == Once {
		return date.Date{}, false
	}

	n := r.indexOnOrBefore(day.AddDays(-1))

	return r.nth(n), true
}

// Last is the final due date of a repeat that ends, and false for one that repeats for good. A
// Once set-aside's last date is its only one.
func (r Repeat) Last() (date.Date, bool) {
	if r.Unit == Once {
		return r.Anchor, true
	}
	if r.Until.IsZero() || r.Until.Before(r.Anchor) {
		return date.Date{}, false
	}

	return r.nth(r.indexOnOrBefore(r.Until)), true
}

// NthDue is the date of the n-th payment counting the anchor as the first, for a plan that ends
// after n payments.
func (r Repeat) NthDue(n int) date.Date {
	if r.Unit == Once {
		return r.Anchor
	}

	return r.nth(max(n, 1) - 1)
}

// Validate reports a repeat the math can't use.
func (r Repeat) Validate() error {
	switch r.Unit {
	case Week, Month, Year, Once:
	default:
		return fmt.Errorf("unknown repeat unit %q", r.Unit)
	}
	if r.Unit != Once && r.Every < 1 {
		return fmt.Errorf("a repeat needs an interval of at least 1")
	}
	if r.Anchor.IsZero() {
		return fmt.Errorf("a set-aside needs a due date")
	}
	if r.Unit != Once && !r.Until.IsZero() && r.Until.Before(r.Anchor) {
		return fmt.Errorf("the last payment can't come before the next one")
	}

	return nil
}

// nth is the n-th due date from the anchor (negative before it). Each one is counted from the
// anchor rather than the date before, so a bill due on the 31st stays on the last day of every
// month instead of drifting to the 28th after February.
func (r Repeat) nth(n int) date.Date {
	every := max(r.Every, 1)

	switch r.Unit {
	case Week:
		return r.Anchor.AddDays(7 * every * n)
	case Year:
		return r.Anchor.AddYears(every * n)
	default:
		return r.Anchor.AddMonths(every * n)
	}
}

// indexOnOrBefore is the largest n whose due date is on or before day.
func (r Repeat) indexOnOrBefore(day date.Date) int {
	n := 0
	for r.nth(n).After(day) {
		n--
	}
	for !r.nth(n + 1).After(day) {
		n++
	}

	return n
}

func firstOfMonth(d date.Date) date.Date {
	return date.Date{Year: d.Year, Month: d.Month, Day: 1}
}

func dayOfMonth(month date.Date, day int) date.Date {
	last := daysIn(month)

	return date.Date{Year: month.Year, Month: month.Month, Day: min(day, last)}
}

func daysIn(month date.Date) int {
	return date.Date{Year: month.Year, Month: month.Month + 1, Day: 0}.In(time.UTC).Day()
}

func weekdayOnOrBefore(d date.Date) date.Date {
	switch d.Weekday() {
	case time.Saturday:
		return d.AddDays(-1)
	case time.Sunday:
		return d.AddDays(-2)
	default:
		return d
	}
}
