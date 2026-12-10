package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addPaydayEmails lets each login turn the payday email off, and records the last day each
// budget's payday email went out so it goes once.
func addPaydayEmails(ctx context.Context) error {
	err := schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Boolean("payday_emails").Default(true)
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "budgets", func(table *schema.Blueprint) {
		table.Date("reminded_on").Nullable()
	})
}
