package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createHotelTaxonomiesTables(ctx context.Context) error {
	masters := []struct {
		table   string
		pivot   string
		fkCol   string
		refCol  string
	}{
		{"hotel_types", "hotel_hotel_types", "hotel_type_id", "hotel_types"},
		{"traveller_types", "hotel_traveller_types", "traveller_type_id", "traveller_types"},
		{"amenities", "hotel_amenities", "amenity_id", "amenities"},
		{"badges", "hotel_badges", "badge_id", "badges"},
	}

	for _, m := range masters {
		if err := schema.Create(ctx, m.table, func(table *schema.Blueprint) {
			table.ID()
			table.String("name").Unique()
			table.String("slug").Unique()
			table.Text("description").Nullable()
			table.Boolean("is_active").Default(true)
			table.Timestamps()
		}); err != nil {
			return err
		}

		if err := schema.Create(ctx, m.pivot, func(table *schema.Blueprint) {
			table.ID()
			table.ForeignID("hotel_id").Constrained().CascadeOnDelete()
			table.ForeignID(m.fkCol).References(m.refCol).CascadeOnDelete()
			table.Unique("hotel_id", m.fkCol)
			table.Timestamps()
		}); err != nil {
			return err
		}
	}

	return nil
}
