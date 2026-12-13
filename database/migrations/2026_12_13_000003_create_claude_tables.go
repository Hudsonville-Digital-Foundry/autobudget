package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createClaudeTables lets a household add its own Claude API key, so Claude can suggest what
// unmatched bank transactions paid for and which repeat purchases deserve a rule, within a monthly
// limit.
func createClaudeTables(ctx context.Context) error {
	err := schema.Create(ctx, "claude_settings", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("household_id").Unique().Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Text("api_key")
		table.String("model")
		table.BigInteger("monthly_limit")
		table.Timestamp("checked_at").Nullable()
		table.Text("last_error").Nullable()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "claude_usage", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("household_id").Constrained().CascadeOnDelete()
		table.String("model")
		table.Integer("input_tokens")
		table.Integer("cache_write_tokens")
		table.Integer("cache_read_tokens")
		table.Integer("output_tokens")
		table.BigInteger("cost_micros")
		table.Timestamps()
		table.Index("household_id", "created_at")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "match_suggestions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("bank_transaction_id").Constrained().CascadeOnDelete()
		table.ForeignID("set_aside_id").Constrained().CascadeOnDelete()
		table.BigInteger("amount")
		table.String("reason").Nullable()
		table.String("rule").Nullable()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "rule_suggestions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("household_id").Constrained().CascadeOnDelete()
		table.ForeignID("set_aside_id").Constrained().CascadeOnDelete()
		table.String("pattern")
		table.String("reason").Nullable()
		table.Integer("seen")
		table.Timestamp("dismissed_at").Nullable()
		table.Timestamps()
		table.Unique("household_id", "pattern")
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "bank_transactions", func(table *schema.Blueprint) {
		table.Timestamp("reviewed_at").Nullable()
	})
}
