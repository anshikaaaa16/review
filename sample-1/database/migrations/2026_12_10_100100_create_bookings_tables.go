package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createBookingsTables(ctx context.Context) error {
	if err := schema.Create(ctx, "bookings", func(table *schema.Blueprint) {
		table.ID()
		table.String("booking_reference").Length(32).Unique()
		table.ForeignID("agent_id").References("users").RestrictOnDelete()
		table.ForeignID("hotel_id").References("hotels").RestrictOnDelete()
		table.ForeignID("room_type_id").References("room_types").RestrictOnDelete()

		table.Date("check_in")
		table.Date("check_out")
		table.Integer("nights")
		table.Integer("rooms_count")
		table.Integer("guests_count")

		table.String("guest_name")
		table.String("guest_email")
		table.String("guest_phone")
		table.Text("special_requests").Nullable()

		table.String("currency").Length(3).Default("USD")
		table.Decimal("net_total", 10, 2)
		table.Decimal("b2b_total", 10, 2)
		table.String("status").Length(20).Default("confirmed")
		table.Timestamp("cancelled_at").Nullable()
		table.Text("cancellation_reason").Nullable()
		table.Timestamps()

		table.Index("agent_id", "status")
		table.Index("hotel_id", "check_in")
		table.Index("room_type_id", "check_in", "check_out")
		table.Check("bookings_dates_check", "check_out > check_in")
		table.Check("bookings_rooms_count_check", "rooms_count >= 1")
		table.Check("bookings_guests_count_check", "guests_count >= 1")
		table.Check("bookings_totals_check", "net_total > 0 AND b2b_total > 0")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "booking_nights", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("booking_id").References("bookings").CascadeOnDelete()
		table.ForeignID("room_type_id").References("room_types").RestrictOnDelete()
		table.Date("date")
		table.Integer("rooms_count")
		table.Decimal("net_rate", 10, 2)
		table.Decimal("b2b_rate", 10, 2)
		table.Timestamps()

		table.Unique("booking_id", "date")
		table.Index("room_type_id", "date")
	})
}
