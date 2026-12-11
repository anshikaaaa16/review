package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func extendHotelsTable(ctx context.Context) error {
	return schema.Alter(ctx, "hotels", func(table *schema.Blueprint) {
		table.Boolean("is_featured").Default(false)
		table.Text("featured_image_url").Nullable()
		table.Text("video_url").Nullable()

		table.String("destination").Nullable()
		table.String("locality").Nullable()
		table.Text("address").Change()
		table.Decimal("latitude", 10, 7).Nullable()
		table.Decimal("longitude", 10, 7).Nullable()
		table.Text("google_maps_url").Nullable()
		table.String("distance_airport").Nullable()
		table.String("distance_city_center").Nullable()

		table.String("check_in_time").Nullable()
		table.String("check_out_time").Nullable()
		table.String("early_check_in_policy").Nullable()
		table.String("late_check_out_policy").Nullable()
		table.Integer("min_booking_days").Default(1)
		table.Integer("booking_cutoff_days").Default(0)
		table.Text("general_policies").Nullable()
		table.Text("child_policy").Nullable()

		table.String("website").Nullable()

		table.Check("hotels_min_booking_days_check", "min_booking_days >= 1")
		table.Check("hotels_booking_cutoff_days_check", "booking_cutoff_days >= 0")
		table.Check("hotels_latitude_check", "latitude IS NULL OR (latitude >= -90 AND latitude <= 90)")
		table.Check("hotels_longitude_check", "longitude IS NULL OR (longitude >= -180 AND longitude <= 180)")
	})
}
