package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addCardDebtPlan records which debt management plan a card is enrolled in, so its balance counts
// once, as part of the plan's.
func addCardDebtPlan(ctx context.Context) error {
	return schema.Alter(ctx, "cards", func(table *schema.Blueprint) {
		table.BigInteger("debt_plan_id").Nullable()
	})
}
