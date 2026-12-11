package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addReviewFieldsToAllotmentPurchases(ctx context.Context) error {
	return schema.Alter(ctx, "allotment_purchases", func(table *schema.Blueprint) {
		table.ForeignID("reviewed_by").Nullable().References("users").NullOnDelete()
		table.Timestamp("reviewed_at").Nullable()
		table.Text("rejection_reason").Nullable()
	})
}
