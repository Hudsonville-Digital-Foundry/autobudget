package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addVariablePay lets a paycheck vary, such as hourly pay. A member can be marked as variable and
// matched to its deposits in a login's bank transactions; pay_records keeps what each check came
// to, from the bank or from a check-in, so the app can show the range and suggest a take-home.
// A deposit can also carry a fixed amount toward the shared set-asides.
func addVariablePay(ctx context.Context) error {
	err := schema.Alter(ctx, "members", func(table *schema.Blueprint) {
		table.Boolean("variable_pay").Default(false)
		table.String("pay_match").Nullable()
		table.ForeignID("pay_match_user_id").Nullable().References("users").NullOnDelete()
	})
	if err != nil {
		return err
	}

	err = schema.Alter(ctx, "deposits", func(table *schema.Blueprint) {
		table.BigInteger("fixed").Nullable()
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "pay_records", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("member_id").Constrained().CascadeOnDelete()
		table.Date("paid_on")
		table.BigInteger("amount")
		table.String("source")
		table.ForeignID("user_id").Nullable().References("users").NullOnDelete()
		table.Timestamps()
		table.Unique("member_id", "paid_on")
	})
}
