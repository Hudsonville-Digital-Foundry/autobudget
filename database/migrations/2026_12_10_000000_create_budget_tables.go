package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createBudgetTables(ctx context.Context) error {
	err := schema.Create(ctx, "members", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("household_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("frequency")
		table.Date("next_payday")
		table.Integer("first_day").Nullable()
		table.Integer("second_day").Nullable()
		table.BigInteger("take_home").Nullable()
		table.Timestamp("archived_at").Nullable()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "set_asides", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("household_id").Constrained().CascadeOnDelete()
		table.ForeignID("member_id").Nullable().Constrained().NullOnDelete()
		table.String("name")
		table.String("kind").Default("bill")
		table.BigInteger("amount")
		table.Integer("every").Default(1)
		table.String("unit")
		table.Date("next_due")
		table.Boolean("variable").Default(false)
		table.Text("notes").Nullable()
		table.Timestamp("archived_at").Nullable()
		table.Timestamps()
		table.Index("household_id", "archived_at")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "check_ins", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("household_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		table.BigInteger("balance")
		table.Date("on_date")
		table.Text("note").Nullable()
		table.String("status")
		table.BigInteger("transfer").Default(0)
		table.BigInteger("short_by").Default(0)
		table.BigInteger("ahead_by").Default(0)
		table.Timestamps()
		table.Index("household_id", "on_date")
	})
}
