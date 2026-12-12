package actions

import (
	"cmp"
	"slices"

	"go.laravel.com/date"

	"autobudget/budget"
)

// Payment is one payment on a schedule, such as a line of a pay-later plan: a date and an amount in
// cents.
type Payment struct {
	On     date.Date
	Amount int64
}

// FromSchedule fills in a bill's amount, repeat, and end from a list of payments, such as the
// schedule a pay-later app shows. Payments before today are left out, since they're paid. Every
// payment but the last must be the same, and the dates must repeat evenly, every so many weeks or
// months; the last payment may differ. It returns how many past payments it left out.
func (d *SetAsideDetails) FromSchedule(today date.Date, payments []Payment) (int, error) {
	upcoming := []Payment{}
	for _, p := range payments {
		if !p.On.Before(today) {
			upcoming = append(upcoming, p)
		}
	}
	past := len(payments) - len(upcoming)
	if len(upcoming) == 0 {
		return past, &Problem{"payments", "Every payment on that schedule has already passed."}
	}
	slices.SortFunc(upcoming, func(a, b Payment) int { return cmp.Compare(a.On.String(), b.On.String()) })

	first, last := upcoming[0], upcoming[len(upcoming)-1]
	for _, p := range upcoming {
		if p.Amount <= 0 {
			return past, &Problem{"payments", "Every payment needs an amount above zero."}
		}
	}
	for _, p := range upcoming[:max(len(upcoming)-1, 1)] {
		if p.Amount != first.Amount {
			return past, &Problem{"payments", "Only the last payment can differ from the others. Enter this one as separate bills."}
		}
	}

	d.Kind, d.Amount, d.NextDue = "bill", first.Amount, first.On
	if len(upcoming) == 1 {
		d.Every, d.Unit, d.EndsOn, d.FinalAmount = 1, string(budget.Once), nil, nil
		return past, nil
	}

	repeat, ok := repeatOf(upcoming)
	if !ok {
		return past, &Problem{"payments", "The dates don't repeat evenly, every so many weeks or months."}
	}
	d.Every, d.Unit, d.EndsOn = repeat.Every, string(repeat.Unit), &last.On
	d.FinalAmount = nil
	if last.Amount != first.Amount {
		d.FinalAmount = &last.Amount
	}

	return past, nil
}

// repeatOf finds the weekly or monthly repeat whose due dates are exactly these payments' dates.
func repeatOf(payments []Payment) (budget.Repeat, bool) {
	first, second, last := payments[0].On, payments[1].On, payments[len(payments)-1].On
	candidates := []budget.Repeat{}
	if days := first.DaysUntil(second); days > 0 && days%7 == 0 {
		candidates = append(candidates, budget.Repeat{Every: days / 7, Unit: budget.Week, Anchor: first, Until: last})
	}
	if months := (second.Year-first.Year)*12 + int(second.Month-first.Month); months > 0 {
		candidates = append(candidates, budget.Repeat{Every: months, Unit: budget.Month, Anchor: first, Until: last})
	}

	for _, r := range candidates {
		dues := r.Dues(first.AddDays(-1), last)
		if len(dues) != len(payments) {
			continue
		}
		match := true
		for i, due := range dues {
			if due != payments[i].On {
				match = false
			}
		}
		if match {
			return r, true
		}
	}

	return budget.Repeat{}, false
}
