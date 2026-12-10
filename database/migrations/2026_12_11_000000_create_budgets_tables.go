package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// createBudgetsTables lets a household keep several budgets, each its own account with its own
// set-asides, cushion, and check-ins. Every existing household gets one budget, "Bills", holding
// everything it had, funded by all of its paychecks.
func createBudgetsTables(ctx context.Context) error {
	err := schema.Create(ctx, "budgets", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("household_id").Constrained().CascadeOnDelete()
		table.String("name")
		// A budget with an owner is that login's alone; without one, everyone in the household sees it.
		table.ForeignID("owner_user_id").Nullable().References("users").NullOnDelete()
		table.BigInteger("cushion").Nullable()
		table.Timestamp("archived_at").Nullable()
		table.Timestamps()
		table.Index("household_id", "archived_at")
	})
	if err != nil {
		return err
	}

	// A deposit is a paycheck that funds a budget, with the fixed direct-deposit split it sends
	// there, if it has one.
	err = schema.Create(ctx, "deposits", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("budget_id").Constrained().CascadeOnDelete()
		table.ForeignID("member_id").Constrained().CascadeOnDelete()
		table.BigInteger("amount").Nullable()
		table.Timestamps()
		table.Unique("budget_id", "member_id")
	})
	if err != nil {
		return err
	}

	for _, name := range []string{"set_asides", "check_ins"} {
		err := schema.Alter(ctx, name, func(table *schema.Blueprint) {
			table.BigInteger("budget_id").Nullable()
			table.Index("budget_id")
		})
		if err != nil {
			return err
		}
	}

	statements := []string{
		`insert into budgets (household_id, name, cushion, created_at, updated_at)
			select id, 'Bills', cushion, created_at, updated_at from households`,
		`update set_asides set budget_id = (select budgets.id from budgets where budgets.household_id = set_asides.household_id)`,
		`update check_ins set budget_id = (select budgets.id from budgets where budgets.household_id = check_ins.household_id)`,
		`insert into deposits (budget_id, member_id, created_at, updated_at)
			select budgets.id, members.id, members.created_at, members.updated_at
			from members join budgets on budgets.household_id = members.household_id
			where members.archived_at is null`,
	}
	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}

	return schema.Alter(ctx, "households", func(table *schema.Blueprint) {
		table.DropColumn("cushion")
	})
}
