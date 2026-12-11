package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createHotelsTable(ctx context.Context) error {
	return schema.Create(ctx, "hotels", func(table *schema.Blueprint) {
		table.ID()

		table.ForeignID("hotelier_id").References("users").CascadeOnDelete()
		table.String("name")
		table.Text("description").Nullable()
		table.String("address")
		table.String("city")
		table.String("state").Nullable()
		table.String("country")
		table.String("postal_code").Nullable()
		table.String("phone").Nullable()
		table.String("email").Nullable()
		table.SmallInteger("star_rating").Nullable()
		table.Boolean("is_active").Default(true)
		table.Timestamps()

		table.Index("hotelier_id")
		table.Index("city")
		table.Check("hotels_star_rating_check", "star_rating IS NULL OR (star_rating >= 1 AND star_rating <= 5)")
	})
}
