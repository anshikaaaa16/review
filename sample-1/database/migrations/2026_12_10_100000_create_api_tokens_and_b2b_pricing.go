package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAPITokensAndB2BPricing(ctx context.Context) error {
	if err := schema.Create(ctx, "api_tokens", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("name").Default("B2B Portal")
		table.String("token_hash").Length(64).Unique()
		table.Timestamp("last_used_at").Nullable()
		table.Timestamp("expires_at").Nullable()
		table.Timestamps()

		table.Index("user_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "agent_profiles", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Unique().Constrained().CascadeOnDelete()
		table.String("agency_name")
		table.String("contact_phone").Nullable()
		table.String("city").Nullable()
		table.String("country").Nullable()
		table.Decimal("markup_override_percent", 5, 2).Nullable()
		table.Boolean("is_active").Default(true)
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "room_types", func(table *schema.Blueprint) {
		table.Decimal("b2b_markup_percent", 5, 2).Default(10.00)
	}); err != nil {
		return err
	}

	return schema.Alter(ctx, "room_inventories", func(table *schema.Blueprint) {
		table.Decimal("b2b_price", 10, 2).Nullable()
		table.Integer("booked_allotment").Default(0)
		table.Check("room_inventories_booked_allotment_check", "booked_allotment >= 0 AND booked_allotment <= platform_allotment")
	})
}
