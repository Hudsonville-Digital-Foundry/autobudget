package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addLoanEscrow keeps what a loan's bill carries on top of the payment, such as a mortgage's taxes
// and insurance, so changing the payment doesn't drop it from the bill.
func addLoanEscrow(ctx context.Context) error {
	return schema.Alter(ctx, "loans", func(table *schema.Blueprint) {
		table.BigInteger("escrow").Nullable()
	})
}
