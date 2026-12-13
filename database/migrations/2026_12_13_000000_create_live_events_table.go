package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createLiveEventsTable keeps the last hour of household changes, so open pages update on their own.
func createLiveEventsTable(ctx context.Context) error {
	return schema.Create(ctx, "live_events", func(table *schema.Blueprint) {
		table.ID()
		table.String("channel")
		table.String("event")
		table.BigInteger("by_user_id").Nullable()
		table.String("by_name").Default("")
		table.String("note").Default("")
		table.Timestamp("created_at")

		table.Index("channel", "id")
		table.Index("created_at")
	})
}
