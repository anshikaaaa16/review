package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createRoomTypesTable(ctx context.Context) error {
	return schema.Create(ctx, "room_types", func(table *schema.Blueprint) {
		table.ID()

		table.ForeignID("hotel_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.Text("description").Nullable()
		table.Integer("max_occupancy").Default(2)
		table.Integer("total_rooms").Default(0)
		table.Decimal("base_price", 10, 2)
		table.String("currency").Length(3).Default("USD")
		table.Integer("default_platform_allotment").Default(0)
		table.Boolean("is_active").Default(true)
		table.Timestamps()

		table.Unique("hotel_id", "name")
		table.Index("hotel_id")
		table.Check("room_types_max_occupancy_check", "max_occupancy >= 1")
		table.Check("room_types_total_rooms_check", "total_rooms >= 0")
		table.Check("room_types_base_price_check", "base_price > 0")
		table.Check("room_types_allotment_check", "default_platform_allotment >= 0 AND default_platform_allotment <= total_rooms")
	})
}
