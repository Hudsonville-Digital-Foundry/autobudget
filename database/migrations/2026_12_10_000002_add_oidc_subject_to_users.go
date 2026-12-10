package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addOIDCSubjectToUsers stores the single sign-on provider's subject (such as Pocket ID's) once a
// login is linked.
func addOIDCSubjectToUsers(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("oidc_subject").Nullable().Unique()
	})
}
