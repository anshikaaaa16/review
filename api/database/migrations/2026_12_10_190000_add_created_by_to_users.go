package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addCreatedByToUsers(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.ForeignID("created_by").Nullable().References("users").NullOnDelete()
		table.Index("created_by")
	})
}
