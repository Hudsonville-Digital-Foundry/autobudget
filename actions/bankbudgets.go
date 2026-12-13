package actions

import (
	"context"
	"math"
	"slices"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"autobudget/live"
	"autobudget/models"
)

// accountLinks are the budgets each bank account keeps up to date, by account ID.
func accountLinks(ctx context.Context, accountIDs []int64) (map[int64][]int64, error) {
	type link struct {
		BudgetID      int64 `db:"budget_id"`
		BankAccountID int64 `db:"bank_account_id"`
	}
	links := map[int64][]int64{}
	if len(accountIDs) == 0 {
		return links, nil
	}
	rows, err := db.Table("budget_bank_accounts").Select("budget_id", "bank_account_id").WhereIn("bank_account_id", accountIDs).
		WhereIn("budget_id", db.Table("budgets").WhereNull("archived_at").Select("id")).OrderBy("budget_id").Get[link](ctx)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		links[row.BankAccountID] = append(links[row.BankAccountID], row.BudgetID)
	}

	return links, nil
}

// withBudgetIDs fills in the budgets each account keeps up to date that this person can see.
func withBudgetIDs(ctx context.Context, user *models.User, accounts []models.BankAccount) error {
	visible, err := visibleBudgetIDs(ctx, user)
	if err != nil {
		return err
	}
	ids := []int64{}
	for _, account := range accounts {
		ids = append(ids, account.ID)
	}
	links, err := accountLinks(ctx, ids)
	if err != nil {
		return err
	}
	for i := range accounts {
		accounts[i].BudgetIDs = []int64{}
		for _, id := range links[accounts[i].ID] {
			if slices.Contains(visible, id) {
				accounts[i].BudgetIDs = append(accounts[i].BudgetIDs, id)
			}
		}
	}

	return nil
}

func visibleBudgetIDs(ctx context.Context, user *models.User) ([]int64, error) {
	budgets, err := VisibleBudgets(ctx, user)
	if err != nil {
		return nil, err
	}
	ids := []int64{}
	for _, b := range budgets {
		ids = append(ids, b.ID)
	}

	return ids, nil
}

// LinkBankAccount sets the budgets a bank account keeps up to date after each sync, among the
// budgets this person can see; none stops it. Links to someone else's private budget stay as they
// are. A budget can follow several accounts, and an account several budgets: they split its
// balance by what each needs. Every budget it now keeps up to date checks in right away from the
// last sync.
func LinkBankAccount(ctx context.Context, user *models.User, account models.BankAccount, budgetIDs []int64) (models.BankAccount, error) {
	visible, err := visibleBudgetIDs(ctx, user)
	if err != nil {
		return account, err
	}
	wanted := []int64{}
	for _, id := range budgetIDs {
		if !slices.Contains(visible, id) {
			return account, &Problem{"budget_ids", "Pick budgets you can see."}
		}
		if !slices.Contains(wanted, id) {
			wanted = append(wanted, id)
		}
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Table("budget_bank_accounts").WhereEq("bank_account_id", account.ID).WhereIn("budget_id", visible).Delete(ctx); err != nil {
			return err
		}
		now := date.Now(ctx)
		for _, id := range wanted {
			row := db.Values{"budget_id": id, "bank_account_id": account.ID, "created_at": now, "updated_at": now}
			if err := db.Table("budget_bank_accounts").Insert(ctx, row); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return account, err
	}
	live.HouseholdWide(ctx, user.HouseholdID, "")

	accounts := []models.BankAccount{account}
	if err := withBudgetIDs(ctx, user, accounts); err != nil {
		return account, err
	}

	return accounts[0], checkInBudgetsOf(ctx, []int64{account.ID})
}

// checkInBudgetsOf checks in every budget these bank accounts keep up to date, along with the
// budgets that share an account with one of them, since their shares move together.
func checkInBudgetsOf(ctx context.Context, accountIDs []int64) error {
	links, err := accountLinks(ctx, accountIDs)
	if err != nil {
		return err
	}
	budgetIDs := []int64{}
	for _, ids := range links {
		for _, id := range ids {
			if !slices.Contains(budgetIDs, id) {
				budgetIDs = append(budgetIDs, id)
			}
		}
	}
	slices.Sort(budgetIDs)

	needs := map[int64]int64{}
	for _, id := range budgetIDs {
		if err := checkInFromBank(ctx, id, needs); err != nil {
			return err
		}
	}

	return nil
}

// checkInFromBank records a budget's balance from the bank accounts it follows, at the end of the
// day before the latest bank balance date: each balance less what posted that day. Check-ins mean
// the end of a day, after that day's payday, so a balance read at noon would otherwise miss a
// deposit still to come. An account that keeps several budgets up to date counts toward each in
// proportion to what each needs (needs caches that by budget ID). A check-in a person entered for
// that day or later wins.
func checkInFromBank(ctx context.Context, budgetID int64, needs map[int64]int64) error {
	budgetModel, err := model.Query[models.Budget]().WhereEq("id", budgetID).WhereNull("archived_at").First(ctx)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	accounts, err := model.Query[models.BankAccount]().
		WhereIn("id", db.Table("budget_bank_accounts").WhereEq("budget_id", budgetID).Select("bank_account_id")).OrderBy("id").Get(ctx)
	if err != nil || len(accounts) == 0 {
		return err
	}
	b, err := LoadBudget(ctx, budgetModel)
	if err != nil {
		return err
	}

	today := b.Today(ctx)
	var on date.Date
	for _, account := range accounts {
		if day := date.Of(account.BalanceAt.In(b.Location())).AddDays(-1); on.IsZero() || day.After(on) {
			on = day
		}
	}
	if on.After(today) {
		on = today
	}

	byPerson, err := db.Table("check_ins").WhereEq("budget_id", budgetID).WhereNull("bank_account_id").Where("on_date", ">=", on).Count(ctx)
	if err != nil || byPerson > 0 {
		return err
	}

	ids := []int64{}
	for _, account := range accounts {
		ids = append(ids, account.ID)
	}
	links, err := accountLinks(ctx, ids)
	if err != nil {
		return err
	}

	var balance float64
	names := []string{}
	for _, account := range accounts {
		day := date.Of(account.BalanceAt.In(b.Location()))
		var postedThatDay int64
		transactions, err := model.Query[models.BankTransaction]().WhereEq("bank_account_id", account.ID).WhereEq("pending", false).WhereEq("posted_on", day).Get(ctx)
		if err != nil {
			return err
		}
		for _, t := range transactions {
			postedThatDay += t.Amount
		}

		share, err := shareOf(ctx, budgetID, links[account.ID], on, needs)
		if err != nil {
			return err
		}
		balance += float64(account.Balance-postedThatDay) * share
		name := strings.TrimSpace(account.Bank + " " + account.Name)
		if share < 1 {
			name = "part of " + name
		}
		names = append(names, name)
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Table("check_ins").WhereEq("budget_id", budgetID).WhereNotNull("bank_account_id").Where("on_date", ">=", on).Delete(ctx); err != nil {
			return err
		}
		b, err := LoadBudget(ctx, budgetModel)
		if err != nil {
			return err
		}
		note := "From bank sync: " + strings.Join(names, ", ")
		_, _, err = recordCheckIn(ctx, b, nil, &accounts[0].ID, int64(math.Round(balance)), on, &note)

		return err
	})
}

// shareOf is the part of a bank account's balance that belongs to one of the budgets it keeps up
// to date: in proportion to what each needs on the day, and evenly when none needs anything.
func shareOf(ctx context.Context, budgetID int64, budgetIDs []int64, on date.Date, needs map[int64]int64) (float64, error) {
	if len(budgetIDs) <= 1 {
		return 1, nil
	}
	var total, own int64
	for _, id := range budgetIDs {
		need, err := needOf(ctx, id, on, needs)
		if err != nil {
			return 0, err
		}
		total += need
		if id == budgetID {
			own = need
		}
	}
	if total == 0 {
		return 1 / float64(len(budgetIDs)), nil
	}

	return float64(own) / float64(total), nil
}

// needOf is what a budget needs to hold at the end of a day to be on track: its plan's catch-up if
// the account were empty then.
func needOf(ctx context.Context, budgetID int64, on date.Date, needs map[int64]int64) (int64, error) {
	if need, ok := needs[budgetID]; ok {
		return need, nil
	}
	account, err := model.Find[models.Budget](ctx, budgetID)
	if err != nil {
		return 0, err
	}
	b, err := LoadBudget(ctx, account)
	if err != nil {
		return 0, err
	}
	b.LastCheckIn = &models.CheckIn{Balance: 0, On: on}
	need := max(int64(b.Plan(ctx).ShortBy), 0)
	needs[budgetID] = need

	return need, nil
}
