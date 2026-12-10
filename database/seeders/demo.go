package seeders

import (
	"context"

	"go.laravel.com/date"

	"autobudget/actions"
	"autobudget/budget"
	"autobudget/models"
)

// demo is a household of two with the bills from the concept doc's example, for trying the app.
// Sign in as demo@autobudget.test with the password "password".
func demo(ctx context.Context) error {
	today := date.Today(ctx)
	nextFriday := today
	for nextFriday.Weekday() != 5 {
		nextFriday = nextFriday.AddDays(1)
	}
	takeHome := func(dollars int64) *int64 { cents := dollars * 100; return &cents }
	day := func(n int) *int { return &n }

	signup := actions.Signup{
		Name: "Sam Rivera", Email: "demo@autobudget.test", Password: "password", Timezone: "America/Detroit",
		Members: []actions.MemberDetails{
			{Name: "Sam", Frequency: string(budget.Biweekly), NextPayday: nextFriday, TakeHome: takeHome(2400)},
			{Name: "Alex", Frequency: string(budget.Semimonthly), NextPayday: today, FirstDay: day(15), SecondDay: day(budget.LastDay), TakeHome: takeHome(1900)},
		},
		SetAsides: []actions.SetAsideDetails{
			{Name: "Rent", Kind: models.Bill, Amount: 120000, Every: 1, Unit: "month", NextDue: firstOfNextMonth(today)},
			{Name: "Electric", Kind: models.Bill, Amount: 14000, Every: 1, Unit: "month", NextDue: today.AddDays(12), Variable: true},
			{Name: "Internet", Kind: models.Bill, Amount: 7000, Every: 1, Unit: "month", NextDue: today.AddDays(20)},
			{Name: "Car insurance", Kind: models.Bill, Amount: 61200, Every: 6, Unit: "month", NextDue: today.AddDays(70)},
			{Name: "Prime", Kind: models.Bill, Amount: 13900, Every: 1, Unit: "year", NextDue: today.AddMonths(5)},
			{Name: "Groceries", Kind: models.Bill, Amount: 15000, Every: 1, Unit: "week", NextDue: today.AddDays(3)},
			{Name: "Christmas", Kind: models.Goal, Amount: 80000, Every: 1, Unit: "year", NextDue: date.Date{Year: today.Year, Month: 12, Day: 1}.AddYears(yearsUntilDecember(today))},
		},
		Balance: 180000,
	}

	_, err := actions.CreateHousehold(ctx, signup)

	return err
}

func firstOfNextMonth(d date.Date) date.Date {
	return date.Date{Year: d.Year, Month: d.Month, Day: 1}.AddMonths(1)
}

func yearsUntilDecember(d date.Date) int {
	if d.Month == 12 && d.Day > 1 {
		return 1
	}

	return 0
}
