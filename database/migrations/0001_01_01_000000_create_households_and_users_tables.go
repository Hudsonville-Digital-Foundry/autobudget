package migrations

import (
	"context"

	"go.laravel.com/schema"
	"go.laravel.com/session"
)

func createHouseholdsAndUsersTables(ctx context.Context) error {
	err := schema.Create(ctx, "households", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.BigInteger("cushion").Nullable()
		table.String("timezone").Default("UTC")
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("household_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("email").Unique()
		table.String("password")
		table.RememberToken()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return session.CreateTable(ctx)
}
