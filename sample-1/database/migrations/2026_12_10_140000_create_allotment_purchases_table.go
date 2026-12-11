package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAllotmentPurchasesTable(ctx context.Context) error {
	return schema.Create(ctx, "allotment_purchases", func(table *schema.Blueprint) {
		table.ID()
		table.String("purchase_reference").Length(32).Unique()
		table.ForeignID("purchased_by").References("users").RestrictOnDelete()
		table.ForeignID("hotel_id").References("hotels").CascadeOnDelete()
		table.ForeignID("room_type_id").References("room_types").CascadeOnDelete()
		table.Date("start_date")
		table.Date("end_date")
		table.Integer("rooms_per_night")
		table.Decimal("net_rate", 10, 2)
		table.Decimal("b2b_selling_price", 10, 2)
		table.Decimal("total_net_cost", 12, 2)
		table.String("currency").Length(3).Default("INR")
		table.String("status").Length(20).Default("active")
		table.Text("notes").Nullable()
		table.Timestamps()

		table.Index("hotel_id", "status")
		table.Index("room_type_id", "start_date", "end_date")
		table.Check("allotment_purchases_dates_check", "end_date >= start_date")
		table.Check("allotment_purchases_rooms_check", "rooms_per_night >= 1")
		table.Check("allotment_purchases_rates_check", "net_rate > 0 AND b2b_selling_price > 0")
	})
}
