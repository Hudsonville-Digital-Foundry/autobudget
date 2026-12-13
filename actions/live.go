package actions

import (
	"context"

	"go.laravel.com/model"

	"autobudget/live"
	"autobudget/models"
)

// changedBudget tells the household's open pages that a budget changed, for code that only has
// the budget's ID.
func changedBudget(ctx context.Context, budgetID int64, note string) {
	account, err := model.Find[models.Budget](ctx, budgetID)
	if err != nil {
		return
	}
	live.Changed(ctx, account, note)
}
