package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createDebtTables adds loans, the details of a card that carries a balance, each budget's credit
// band and extra toward debts, and the latest public rates to compare with. Rates are in
// thousandths of a percent.
func createDebtTables(ctx context.Context) error {
	err := schema.Create(ctx, "loans", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("budget_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("kind")
		table.String("servicer").Nullable()
		table.Integer("rate")
		table.BigInteger("balance")
		table.BigInteger("payment")
		table.Integer("due_day").Nullable()
		table.Integer("term_months").Nullable()
		table.Date("started_on").Nullable()
		table.Date("matures_on").Nullable()
		table.BigInteger("set_aside_id").Nullable()
		table.ForeignID("bank_account_id").Nullable().References("bank_accounts").NullOnDelete()
		table.Text("notes").Nullable()
		table.Timestamp("archived_at").Nullable()
		table.Timestamps()
		table.Index("set_aside_id")
	})
	if err != nil {
		return err
	}

	err = schema.Alter(ctx, "cards", func(table *schema.Blueprint) {
		table.String("rewards").Nullable()
		table.BigInteger("annual_fee").Nullable()
		table.BigInteger("credit_limit").Nullable()
		table.Integer("rate").Nullable()
		table.Integer("promo_rate").Nullable()
		table.Date("promo_ends_on").Nullable()
		table.Boolean("carries_balance").Default(false)
		table.BigInteger("balance").Nullable()
		table.BigInteger("payment").Nullable()
		table.ForeignID("bank_account_id").Nullable().References("bank_accounts").NullOnDelete()
	})
	if err != nil {
		return err
	}

	err = schema.Alter(ctx, "budgets", func(table *schema.Blueprint) {
		table.String("credit_band").Nullable()
		table.BigInteger("debt_extra").Nullable()
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "rate_benchmarks", func(table *schema.Blueprint) {
		table.ID()
		table.String("series").Unique()
		table.Integer("rate")
		table.Date("observed_on")
		table.Timestamps()
	})
}
