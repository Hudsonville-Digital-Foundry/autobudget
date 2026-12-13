package migrations

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// shareAcrossBudgets lets one bank account keep several budgets up to date and one budget follow
// several accounts, lets a card carry bills from more than one budget, and adds the to-dos that
// moving a bill to another budget leaves behind.
func shareAcrossBudgets(ctx context.Context) error {
	err := schema.Create(ctx, "budget_bank_accounts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("budget_id").Constrained().CascadeOnDelete()
		table.ForeignID("bank_account_id").Constrained().CascadeOnDelete()
		table.Timestamps()
		table.Unique("budget_id", "bank_account_id")
	})
	if err != nil {
		return err
	}

	type link struct {
		ID       int64 `db:"id"`
		BudgetID int64 `db:"budget_id"`
	}
	links, err := db.Table("bank_accounts").Select("id", "budget_id").WhereNotNull("budget_id").Get[link](ctx)
	if err != nil {
		return err
	}
	now := time.Now()
	for _, l := range links {
		row := db.Values{"budget_id": l.BudgetID, "bank_account_id": l.ID, "created_at": now, "updated_at": now}
		if err := db.Table("budget_bank_accounts").Insert(ctx, row); err != nil {
			return err
		}
	}
	err = schema.Alter(ctx, "bank_accounts", func(table *schema.Blueprint) {
		table.DropConstrainedForeignID("budget_id")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "budget_cards", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("budget_id").Constrained().CascadeOnDelete()
		table.ForeignID("card_id").Constrained().CascadeOnDelete()
		table.Timestamps()
		table.Unique("budget_id", "card_id")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "todos", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("household_id").Constrained().CascadeOnDelete()
		table.ForeignID("budget_id").Nullable().Constrained().CascadeOnDelete()
		table.Text("text")
		table.ForeignID("created_by_user_id").Nullable().References("users").NullOnDelete()
		table.Timestamp("done_at").Nullable()
		table.ForeignID("done_by_user_id").Nullable().References("users").NullOnDelete()
		table.Timestamps()
		table.Index("household_id", "done_at")
	})
}
