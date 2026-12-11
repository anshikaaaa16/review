package hotels

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type hotelProfileData struct {
	HotelTypeIDs     []int64
	TravellerTypeIDs []int64
	AmenityIDs       []int64
	BadgeIDs         []int64
	Images           []models.HotelImage
	NearbyPlaces     []models.HotelNearbyPlace
	SupplierDetail   *models.HotelSupplierDetail
	MasterData       map[string][]models.TaxonomyItem
}

func loadHotelProfile(ctx context.Context, hotelID int64, includeAdminOnly bool) (hotelProfileData, error) {
	var data hotelProfileData
	var err error

	if data.HotelTypeIDs, err = loadPivotIDs(ctx, "hotel_hotel_types", "hotel_type_id", hotelID); err != nil {
		return data, err
	}
	if data.TravellerTypeIDs, err = loadPivotIDs(ctx, "hotel_traveller_types", "traveller_type_id", hotelID); err != nil {
		return data, err
	}
	if data.AmenityIDs, err = loadPivotIDs(ctx, "hotel_amenities", "amenity_id", hotelID); err != nil {
		return data, err
	}
	if data.BadgeIDs, err = loadPivotIDs(ctx, "hotel_badges", "badge_id", hotelID); err != nil {
		return data, err
	}

	data.Images, err = model.Query[models.HotelImage]().
		WhereEq("hotel_id", hotelID).
		OrderBy("sort_order").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return data, err
	}

	data.NearbyPlaces, err = model.Query[models.HotelNearbyPlace]().
		WhereEq("hotel_id", hotelID).
		OrderBy("sort_order").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return data, err
	}

	data.MasterData = make(map[string][]models.TaxonomyItem, 4)
	for key, table := range map[string]string{
		"hotelTypes":     "hotel_types",
		"travellerTypes": "traveller_types",
		"amenities":      "amenities",
		"badges":         "badges",
	} {
		items, err := db.Select[models.TaxonomyItem](
			ctx,
			fmt.Sprintf(
				"SELECT id, name, slug, description, is_active, created_at, updated_at FROM %s WHERE is_active = true ORDER BY name",
				table,
			),
		)
		if err != nil {
			return data, err
		}
		if items == nil {
			items = []models.TaxonomyItem{}
		}
		data.MasterData[key] = items
	}

	if includeAdminOnly {
		detail, err := db.SelectOne[models.HotelSupplierDetail](
			ctx,
			`SELECT id, hotel_id, supplier_name, supplier_contact, supplier_email, emergency_contact,
			        contract_start_date, contract_end_date, internal_notes, created_at, updated_at
			 FROM hotel_supplier_details WHERE hotel_id = ?`,
			hotelID,
		)
		if err != nil && !db.IsNotFound(err) {
			return data, err
		}
		if err == nil {
			data.SupplierDetail = &detail
		}
	}

	return data, nil
}

func loadPivotIDs(ctx context.Context, table, col string, hotelID int64) ([]int64, error) {
	ids, err := db.Select[int64](
		ctx,
		fmt.Sprintf("SELECT %s FROM %s WHERE hotel_id = ? ORDER BY %s", col, table, col),
		hotelID,
	)
	if err != nil {
		return nil, err
	}
	if ids == nil {
		return []int64{}, nil
	}

	return ids, nil
}

func syncPivotIDs(ctx context.Context, table, col string, hotelID int64, ids []int64) error {
	if _, err := db.Exec(ctx, fmt.Sprintf("DELETE FROM %s WHERE hotel_id = ?", table), hotelID); err != nil {
		return err
	}

	seen := make(map[int64]struct{}, len(ids))
	for _, id := range ids {
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}

		_, err := db.Exec(
			ctx,
			fmt.Sprintf(
				`INSERT INTO %s (hotel_id, %s, created_at, updated_at)
				 VALUES (?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
				 ON CONFLICT (hotel_id, %s) DO NOTHING`,
				table, col, col,
			),
			hotelID, id,
		)
		if err != nil {
			return err
		}
	}

	return nil
}

func syncNearbyPlaces(ctx context.Context, hotelID int64, places []NearbyPlaceInput) error {
	if _, err := db.Exec(ctx, "DELETE FROM hotel_nearby_places WHERE hotel_id = ?", hotelID); err != nil {
		return err
	}

	order := 0
	for _, p := range places {
		name := strings.TrimSpace(p.Name)
		dist := strings.TrimSpace(p.DistanceText)
		if name == "" {
			continue
		}
		_, err := db.Exec(
			ctx,
			`INSERT INTO hotel_nearby_places (hotel_id, name, distance_text, sort_order, created_at, updated_at)
			 VALUES (?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`,
			hotelID, name, dist, order,
		)
		if err != nil {
			return err
		}
		order++
	}

	return nil
}
