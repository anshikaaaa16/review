package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addConfirmationTrackingToBookings(ctx context.Context) error {
	if err := schema.Alter(ctx, "bookings", func(table *schema.Blueprint) {
		table.String("hotel_confirmation_number").Length(64).Nullable()
		table.Timestamp("hotel_confirmed_at").Nullable()
		table.Timestamp("confirmation_sent_at").Nullable()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "booking_confirmations", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("booking_id").References("bookings").CascadeOnDelete()
		table.String("recipient_type").Length(16) // hotel | agent
		table.String("recipient_email")
		table.String("channel").Length(24).Default("platform")
		table.String("sent_by_platform").Length(64).Default("TripFactory")
		table.String("subject")
		table.Text("payload_summary")
		table.Timestamp("created_at")

		table.Index("booking_id", "recipient_type")
		table.Check("booking_confirmations_recipient_check", "recipient_type IN ('hotel', 'agent')")
	})
}
