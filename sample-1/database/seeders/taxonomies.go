package seeders

import (
	"context"
	"fmt"

	"go.laravel.com/db"
)

func seedTaxonomies(ctx context.Context) error {
	datasets := []struct {
		table string
		items []struct {
			name string
			slug string
		}
	}{
		{
			table: "hotel_types",
			items: []struct{ name, slug string }{
				{"Resort", "resort"},
				{"Boutique Hotel", "boutique-hotel"},
				{"Business Hotel", "business-hotel"},
				{"Heritage Property", "heritage-property"},
				{"Luxury Villa", "luxury-villa"},
				{"City Hotel", "city-hotel"},
			},
		},
		{
			table: "traveller_types",
			items: []struct{ name, slug string }{
				{"Business", "business"},
				{"Family", "family"},
				{"Couples", "couples"},
				{"Solo", "solo"},
				{"Groups", "groups"},
				{"Luxury", "luxury"},
			},
		},
		{
			table: "amenities",
			items: []struct{ name, slug string }{
				{"Free Wi-Fi", "free-wifi"},
				{"Swimming Pool", "swimming-pool"},
				{"Spa & Wellness", "spa-wellness"},
				{"Fitness Center", "fitness-center"},
				{"Restaurant", "restaurant"},
				{"Airport Shuttle", "airport-shuttle"},
				{"Free Parking", "free-parking"},
				{"Conference Hall", "conference-hall"},
				{"24/7 Room Service", "room-service-24-7"},
				{"Pet Friendly", "pet-friendly"},
			},
		},
		{
			table: "badges",
			items: []struct{ name, slug string }{
				{"Verified Partner", "verified-partner"},
				{"Top Rated", "top-rated"},
				{"Eco Certified", "eco-certified"},
				{"Instant Confirmation", "instant-confirmation"},
				{"Luxury Collection", "luxury-collection"},
			},
		},
	}

	for _, ds := range datasets {
		for _, item := range ds.items {
			_, err := db.Exec(ctx,
				fmt.Sprintf(
					`INSERT INTO %s (name, slug, is_active, created_at, updated_at)
					 VALUES (?, ?, true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
					 ON CONFLICT (name) DO NOTHING`,
					ds.table,
				),
				item.name, item.slug,
			)
			if err != nil {
				return fmt.Errorf("seeding %s %q: %w", ds.table, item.name, err)
			}
		}
	}

	return nil
}
