package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addBankAccountSharing lets the person who connected a bank share an account with the rest of the
// household, so one SimpleFIN connection can serve everyone.
func addBankAccountSharing(ctx context.Context) error {
	return schema.Alter(ctx, "bank_accounts", func(table *schema.Blueprint) {
		table.Boolean("shared").Default(false)
	})
}
