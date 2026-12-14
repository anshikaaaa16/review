package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createHotelProfileChildTables(ctx context.Context) error {
	if err := schema.Create(ctx, "hotel_images", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("hotel_id").Constrained().CascadeOnDelete()
		table.Text("image_url")
		table.Integer("sort_order").Default(0)
		table.Timestamps()

		table.Index("hotel_id", "sort_order")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "hotel_nearby_places", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("hotel_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("distance_text")
		table.Integer("sort_order").Default(0)
		table.Timestamps()

		table.Index("hotel_id", "sort_order")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "hotel_supplier_details", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("hotel_id").Unique().Constrained().CascadeOnDelete()
		table.String("supplier_name").Nullable()
		table.String("supplier_contact").Nullable()
		table.String("supplier_email").Nullable()
		table.String("emergency_contact").Nullable()
		table.Date("contract_start_date").Nullable()
		table.Date("contract_end_date").Nullable()
		table.Text("internal_notes").Nullable()
		table.Timestamps()
	})
}
