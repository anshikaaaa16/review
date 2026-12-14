package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createRoomInventoriesTable(ctx context.Context) error {
	return schema.Create(ctx, "room_inventories", func(table *schema.Blueprint) {
		table.ID()

		table.ForeignID("room_type_id").Constrained().CascadeOnDelete()
		table.Date("date")
		table.Integer("available_rooms").Default(0)
		table.Integer("platform_allotment").Default(0)
		table.Decimal("price", 10, 2)
		table.Boolean("is_closed").Default(false)
		table.Timestamps()

		table.Unique("room_type_id", "date")
		table.Index("room_type_id", "date")
		table.Check("room_inventories_available_rooms_check", "available_rooms >= 0")
		table.Check("room_inventories_allotment_check", "platform_allotment >= 0 AND platform_allotment <= available_rooms")
		table.Check("room_inventories_price_check", "price > 0")
	})
}
