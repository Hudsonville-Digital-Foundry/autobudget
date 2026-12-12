package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addPlanEnds lets a bill end, for a pay-later plan or a loan, with a last payment that can differ
// from the rest, and lets a loan be taken out of a member's paychecks, such as a 401(k) loan.
func addPlanEnds(ctx context.Context) error {
	err := schema.Alter(ctx, "set_asides", func(table *schema.Blueprint) {
		table.Date("ends_on").Nullable()
		table.BigInteger("final_amount").Nullable()
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "loans", func(table *schema.Blueprint) {
		table.ForeignID("member_id").Nullable().References("members").NullOnDelete()
	})
}
