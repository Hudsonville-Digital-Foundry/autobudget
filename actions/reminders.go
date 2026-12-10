package actions

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"

	"autobudget/budget"
	"autobudget/mails"
	"autobudget/models"
)

// ReminderHour is the hour of the morning, in the household's time zone, that payday emails go
// out.
const ReminderHour = 7

// cardNoticeDays is how far ahead a payday email mentions a card's autopay.
const cardNoticeDays = 10

// SendPaydayReminders emails each login, once on the morning of a payday, what to move into each
// budget they can see that has a payday today. It returns how many emails it sent. Running it
// again the same day sends nothing new, so it can run as often as it likes.
func SendPaydayReminders(ctx context.Context) (int, error) {
	households, err := model.Query[models.Household]().OrderBy("id").Get(ctx)
	if err != nil {
		return 0, err
	}

	sent := 0
	for _, household := range households {
		n, err := remindHousehold(ctx, household)
		if err != nil {
			return sent, err
		}
		sent += n
	}

	return sent, nil
}

func remindHousehold(ctx context.Context, household models.Household) (int, error) {
	loc := (Budget{Household: household}).Location()
	if date.Now(ctx).In(loc).Hour() < ReminderHour {
		return 0, nil
	}
	today := date.TodayIn(ctx, loc)

	budgets, err := model.Query[models.Budget]().WhereEq("household_id", household.ID).WhereNull("archived_at").OrderBy("id").Get(ctx)
	if err != nil {
		return 0, err
	}

	due := map[int64]mails.PaydayBudget{}
	reminded := []int64{}
	for _, account := range budgets {
		if account.RemindedOn != nil && !account.RemindedOn.Before(today) {
			continue
		}
		_, plan, err := PlanFor(ctx, account)
		if err != nil {
			return 0, err
		}
		if summary, ok := paydaySummary(account, plan, today); ok {
			due[account.ID] = summary
			reminded = append(reminded, account.ID)
		}
	}
	if len(reminded) == 0 {
		return 0, nil
	}

	users, err := model.Query[models.User]().WhereEq("household_id", household.ID).WhereEq("payday_emails", true).OrderBy("id").Get(ctx)
	if err != nil {
		return 0, err
	}
	sent := 0
	for _, user := range users {
		email := mails.Payday{Name: user.Name, On: today}
		for _, account := range budgets {
			summary, ok := due[account.ID]
			if ok && (account.OwnerUserID == nil || *account.OwnerUserID == user.ID) {
				email.Budgets = append(email.Budgets, summary)
			}
		}
		if len(email.Budgets) == 0 {
			continue
		}
		if err := mail.To(mail.Address{Name: user.Name, Email: user.Email}).Send(ctx, email); err != nil {
			return sent, err
		}
		sent++
	}

	_, err = db.Table("budgets").WhereIn("id", reminded).Update(ctx, db.Values{"reminded_on": today, "updated_at": date.Now(ctx)})

	return sent, err
}

// paydaySummary is what a budget's payday email says, when one of its paychecks lands today.
func paydaySummary(account models.Budget, plan budget.Plan, today date.Date) (mails.PaydayBudget, bool) {
	summary := mails.PaydayBudget{Name: account.Name, Status: string(plan.Status), ShortBy: plan.ShortBy, AheadBy: plan.AheadBy, NeededNow: plan.NowNeeded}
	for _, transfer := range plan.Transfers {
		if transfer.Payday != today {
			continue
		}
		summary.Transfers = append(summary.Transfers, mails.PaydayTransfer{
			Name: transfer.Name, Amount: transfer.Amount, Deposit: transfer.Deposit, ByHand: max(transfer.Amount-transfer.Deposit, 0),
		})
	}
	if len(summary.Transfers) == 0 {
		return summary, false
	}

	for _, card := range plan.Cards {
		if card.Payment > 0 && !card.PaymentOn.After(today.AddDays(cardNoticeDays)) {
			summary.Cards = append(summary.Cards, mails.PaydayCard{Name: card.Name, Payment: card.Payment, On: card.PaymentOn})
		}
	}
	for _, change := range plan.SplitChanges {
		summary.Splits = append(summary.Splits, mails.PaydaySplit{Name: change.Name, Split: change.Split, Steady: change.Steady})
	}

	return summary, true
}
