package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createCardsTable adds the credit cards a budget's account pays off by autopay. A set-aside
// charged to a card leaves the account on the card's payment date.
func createCardsTable(ctx context.Context) error {
	err := schema.Create(ctx, "cards", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("budget_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.Integer("close_day")
		table.Integer("due_day")
		table.Timestamp("archived_at").Nullable()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "set_asides", func(table *schema.Blueprint) {
		table.BigInteger("card_id").Nullable()
		table.Index("card_id")
	})
}
