package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createSpendingTables matches bank transactions to the bills and goals they paid for, split across
// several when one receipt covered more than one, and keeps the rules that match new ones on their
// own.
func createSpendingTables(ctx context.Context) error {
	err := schema.Create(ctx, "transaction_matches", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("bank_transaction_id").Constrained().CascadeOnDelete()
		table.ForeignID("set_aside_id").Constrained().CascadeOnDelete()
		table.BigInteger("amount")
		table.Date("due_on")
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		table.Timestamps()
		table.Index("set_aside_id", "due_on")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "match_rules", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("household_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("set_aside_id").Constrained().CascadeOnDelete()
		table.String("pattern")
		table.Timestamps()
		table.Unique("household_id", "pattern")
	})
}
