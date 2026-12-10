package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createBankTables adds bank sync through SimpleFIN. A connection belongs to the login that made
// it, and only they see its accounts and transactions. An account linked to a budget checks that
// budget in after each sync.
func createBankTables(ctx context.Context) error {
	err := schema.Create(ctx, "bank_connections", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("household_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Text("access_url")
		table.Timestamp("synced_at").Nullable()
		table.Text("last_error").Nullable()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "bank_accounts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("bank_connection_id").Constrained().CascadeOnDelete()
		table.String("remote_id")
		table.String("name")
		table.String("bank")
		table.String("currency")
		table.BigInteger("balance")
		table.BigInteger("available").Nullable()
		table.Timestamp("balance_at")
		table.ForeignID("budget_id").Nullable().References("budgets").NullOnDelete()
		table.Timestamps()
		table.Unique("bank_connection_id", "remote_id")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "bank_transactions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("bank_account_id").Constrained().CascadeOnDelete()
		table.String("remote_id")
		table.Date("posted_on").Nullable()
		table.BigInteger("amount")
		table.Text("description")
		table.Boolean("pending").Default(false)
		table.Timestamps()
		table.Unique("bank_account_id", "remote_id")
		table.Index("posted_on")
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "check_ins", func(table *schema.Blueprint) {
		table.BigInteger("bank_account_id").Nullable()
	})
}
