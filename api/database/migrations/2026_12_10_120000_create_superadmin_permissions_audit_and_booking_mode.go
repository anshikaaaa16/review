package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSuperadminPermissionsAuditAndBookingMode(ctx context.Context) error {
	if err := schema.Create(ctx, "user_permissions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").References("users").CascadeOnDelete()
		table.ForeignID("permission_id").References("permissions").CascadeOnDelete()
		table.Boolean("granted").Default(true)
		table.Timestamps()

		table.Unique("user_id", "permission_id")
		table.Index("user_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "audit_logs", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("actor_id").Nullable().References("users").NullOnDelete()
		table.String("actor_name")
		table.String("actor_email")
		table.String("actor_role").Length(32)

		table.ForeignID("hotel_id").Nullable().References("hotels").NullOnDelete()
		table.String("hotel_name").Nullable()

		table.String("entity_type").Length(64)
		table.BigInteger("entity_id").Nullable()
		table.String("action").Length(64)
		table.Text("summary")
		table.Text("old_values").Nullable()
		table.Text("new_values").Nullable()
		table.Timestamp("created_at")

		table.Index("created_at")
		table.Index("hotel_id", "created_at")
		table.Index("entity_type", "action")
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "room_types", func(table *schema.Blueprint) {
		table.String("booking_mode").Length(24).Default("instant")
		table.Check("room_types_booking_mode_check", "booking_mode IN ('instant', 'approval_required')")
	}); err != nil {
		return err
	}

	return schema.Alter(ctx, "bookings", func(table *schema.Blueprint) {
		table.ForeignID("reviewed_by").Nullable().References("users").NullOnDelete()
		table.Timestamp("reviewed_at").Nullable()
		table.Text("rejection_reason").Nullable()
	})
}
