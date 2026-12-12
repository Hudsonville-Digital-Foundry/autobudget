package seeders

import (
	"context"

	"go.laravel.com/date"

	"autobudget/actions"
	"autobudget/budget"
	"autobudget/models"
)

// demo is a household of two with the bills from the concept doc's example, plus a house escrow
// budget, for trying the app.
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

	user, err := actions.CreateHousehold(ctx, signup)
	if err != nil {
		return err
	}
	if err := rewardsCard(ctx, user); err != nil {
		return err
	}
	if err := debts(ctx, user, today); err != nil {
		return err
	}

	return escrow(ctx, user, today)
}

// rewardsCard charges the internet and Prime to a card the bills account pays off.
func rewardsCard(ctx context.Context, user *models.User) error {
	account, err := actions.CurrentBudget(ctx, user, 0)
	if err != nil {
		return err
	}
	b, err := actions.LoadBudget(ctx, account)
	if err != nil {
		return err
	}
	rewards, rate := "2% cash back", int64(24_990)
	card, err := actions.CreateCard(ctx, nil, b, actions.CardDetails{Name: "Rewards Visa", CloseDay: 20, DueDay: 15, Rewards: &rewards, Rate: &rate})
	if err != nil {
		return err
	}

	b.Cards = append(b.Cards, card)
	for _, setAside := range b.SetAsides {
		if setAside.Name != "Internet" && setAside.Name != "Prime" {
			continue
		}
		details := actions.DetailsOf(setAside)
		details.CardID = &card.ID
		if _, err := actions.UpdateSetAside(ctx, b, setAside, details); err != nil {
			return err
		}
	}

	return nil
}

// debts are a used car loan at a high rate, paid by a monthly bill, and a store card carrying a
// balance whose 0% promo ends soon.
func debts(ctx context.Context, user *models.User, today date.Date) error {
	account, err := actions.CurrentBudget(ctx, user, 0)
	if err != nil {
		return err
	}
	if err := actions.UpdateDebtSettings(ctx, account, actions.DebtSettings{CreditBand: "good", Extra: 10000}); err != nil {
		return err
	}
	b, err := actions.LoadBudget(ctx, account)
	if err != nil {
		return err
	}
	dueDay, term, servicer := 12, 60, "Lakeshore Auto Finance"
	if _, err := actions.CreateLoan(ctx, nil, b, actions.LoanDetails{
		Name: "Car loan", Kind: "auto_used", Servicer: &servicer, Rate: 13_900, Balance: 1_640_000, Payment: 42_500, DueDay: &dueDay, TermMonths: &term,
	}, true); err != nil {
		return err
	}

	b, err = actions.LoadBudget(ctx, account)
	if err != nil {
		return err
	}
	rate, promo, balance, payment := int64(29_990), int64(0), int64(180_000), int64(15_000)
	ends := today.AddDays(75)
	_, err = actions.CreateCard(ctx, nil, b, actions.CardDetails{
		Name: "Store card", CloseDay: 5, DueDay: 1, Rate: &rate, PromoRate: &promo, PromoEndsOn: &ends,
		CarriesBalance: true, Balance: &balance, Payment: &payment,
	})
	if err != nil {
		return err
	}

	// A pay-later plan with a smaller last payment, and a 401(k) loan taken out of Sam's pay.
	b, err = actions.LoadBudget(ctx, account)
	if err != nil {
		return err
	}
	plan := actions.SetAsideDetails{Name: "Couch (Affirm)", Kind: "bill", Every: 1, Unit: "month"}
	first := today.AddDays(9)
	payments := []actions.Payment{}
	for i := range 4 {
		payments = append(payments, actions.Payment{On: first.AddMonths(i), Amount: 20965})
	}
	payments = append(payments, actions.Payment{On: first.AddMonths(4), Amount: 8905})
	if _, err := plan.FromSchedule(today, payments); err != nil {
		return err
	}
	bill, err := actions.CreateSetAside(ctx, b, plan)
	if err != nil {
		return err
	}
	if _, _, err := actions.AddPayLaterLoan(ctx, nil, b, bill, "Affirm"); err != nil {
		return err
	}
	if len(b.Members) > 0 {
		lender := "Plan administrator"
		_, err = actions.CreateLoan(ctx, nil, b, actions.LoanDetails{
			Name: "401(k) loan", Kind: "retirement", Servicer: &lender, Rate: 8_500, Balance: 420_000, Payment: 9_500, MemberID: &b.Members[0].ID,
		}, false)
	}

	return err
}

// escrow is a second budget for the house: Sam's paycheck sends a fixed split to its own account.
func escrow(ctx context.Context, user *models.User, today date.Date) error {
	members, err := actions.HouseholdMembers(ctx, user.HouseholdID)
	if err != nil {
		return err
	}
	split := int64(30000)
	account, err := actions.CreateBudget(ctx, user, actions.BudgetDetails{
		Name: "House escrow", Deposits: []actions.DepositDetails{{MemberID: members[0].ID, Amount: &split}},
	})
	if err != nil {
		return err
	}

	b, err := actions.LoadBudget(ctx, account)
	if err != nil {
		return err
	}
	for _, details := range []actions.SetAsideDetails{
		{Name: "Property tax", Kind: models.Bill, Amount: 210000, Every: 6, Unit: "month", NextDue: today.AddDays(95)},
		{Name: "Home insurance", Kind: models.Bill, Amount: 168000, Every: 1, Unit: "year", NextDue: today.AddMonths(7)},
	} {
		if _, err := actions.CreateSetAside(ctx, b, details); err != nil {
			return err
		}
	}
	_, _, err = actions.RecordCheckIn(ctx, b, &user.ID, 160000, date.Date{}, nil)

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
