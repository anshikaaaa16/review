package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createBrandSettingsTable(ctx context.Context) error {
	return schema.Create(ctx, "brand_settings", func(table *schema.Blueprint) {
		table.ID()
		table.String("brand_name").Length(120).Default("TripFactory")
		table.String("tagline").Length(180).Default("Partner. Grow. Together.")
		table.String("logo_url").Length(500).Nullable()
		table.String("primary_color").Length(20).Default("#0f2544")
		table.String("accent_color").Length(20).Default("#1d70d8")
		table.BigInteger("updated_by").Nullable()
		table.Timestamps()
	})
}

