package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAdminHotelsScope(ctx context.Context) error {
	if err := schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("hotel_scope").Length(24).Default("all")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "admin_hotels", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("admin_id").References("users").CascadeOnDelete()
		table.ForeignID("hotel_id").References("hotels").CascadeOnDelete()
		table.Timestamp("created_at")

		table.Unique("admin_id", "hotel_id")
		table.Index("admin_id")
		table.Index("hotel_id")
	})
}
