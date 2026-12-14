package repositories

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func (PostgresHotelRepo) LoadHotelProfile(ctx context.Context, hotelID int64, includeAdminOnly bool) (HotelProfileData, error) {
	var data HotelProfileData
	var err error
	if data.HotelTypeIDs, err = loadPivot(ctx, "hotel_hotel_types", "hotel_type_id", hotelID); err != nil {
		return data, err
	}
	if data.TravellerTypeIDs, err = loadPivot(ctx, "hotel_traveller_types", "traveller_type_id", hotelID); err != nil {
		return data, err
	}
	if data.AmenityIDs, err = loadPivot(ctx, "hotel_amenities", "amenity_id", hotelID); err != nil {
		return data, err
	}
	if data.BadgeIDs, err = loadPivot(ctx, "hotel_badges", "badge_id", hotelID); err != nil {
		return data, err
	}
	if data.Images, err = model.Query[models.HotelImage]().WhereEq("hotel_id", hotelID).OrderBy("sort_order").OrderBy("id").Get(ctx); err != nil {
		return data, err
	}
	if data.NearbyPlaces, err = model.Query[models.HotelNearbyPlace]().WhereEq("hotel_id", hotelID).OrderBy("sort_order").OrderBy("id").Get(ctx); err != nil {
		return data, err
	}
	data.MasterData = make(map[string][]models.TaxonomyItem, 4)
	for key, table := range map[string]string{
		"hotelTypes": "hotel_types", "travellerTypes": "traveller_types", "amenities": "amenities", "badges": "badges",
	} {
		items, err := db.Select[models.TaxonomyItem](ctx, fmt.Sprintf("SELECT id, name, slug, description, is_active, created_at, updated_at FROM %s WHERE is_active = true ORDER BY name", table))
		if err != nil {
			return data, err
		}
		data.MasterData[key] = orEmpty(items)
	}
	if includeAdminOnly {
		detail, err := db.SelectOne[models.HotelSupplierDetail](ctx, `
			SELECT id, hotel_id, supplier_name, supplier_contact, supplier_email, emergency_contact,
				contract_start_date, contract_end_date, internal_notes, created_at, updated_at
			FROM hotel_supplier_details WHERE hotel_id = ?`, hotelID)
		if err != nil && !db.IsNotFound(err) {
			return data, err
		}
		if err == nil {
			data.SupplierDetail = &detail
		}
	}
	return data, nil
}

func loadPivot(ctx context.Context, table, col string, hotelID int64) ([]int64, error) {
	ids, err := db.Select[int64](ctx, fmt.Sprintf("SELECT %s FROM %s WHERE hotel_id = ? ORDER BY %s", col, table, col), hotelID)
	return orEmpty(ids), err
}

func (PostgresHotelRepo) SyncPivotIDs(ctx context.Context, table, col string, hotelID int64, ids []int64) error {
	if _, err := db.Exec(ctx, fmt.Sprintf("DELETE FROM %s WHERE hotel_id = ?", table), hotelID); err != nil {
		return err
	}
	seen := make(map[int64]struct{}, len(ids))
	for _, id := range ids {
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		if _, err := db.Exec(ctx, fmt.Sprintf("INSERT INTO %s (hotel_id, %s, created_at, updated_at) VALUES (?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP) ON CONFLICT (hotel_id, %s) DO NOTHING", table, col, col), hotelID, id); err != nil {
			return err
		}
	}
	return nil
}

func (PostgresHotelRepo) SyncNearbyPlaces(ctx context.Context, hotelID int64, places []NearbyPlaceRecord) error {
	if _, err := db.Exec(ctx, "DELETE FROM hotel_nearby_places WHERE hotel_id = ?", hotelID); err != nil {
		return err
	}
	order := 0
	for _, p := range places {
		name := strings.TrimSpace(p.Name)
		if name == "" {
			continue
		}
		if _, err := db.Exec(ctx, "INSERT INTO hotel_nearby_places (hotel_id, name, distance_text, sort_order, created_at, updated_at) VALUES (?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)", hotelID, name, strings.TrimSpace(p.DistanceText), order); err != nil {
			return err
		}
		order++
	}
	return nil
}

func (PostgresHotelRepo) NextGalleryOrder(ctx context.Context, hotelID int64) (int, error) {
	return db.SelectOne[int](ctx, "SELECT COALESCE(MAX(sort_order), -1) + 1 FROM hotel_images WHERE hotel_id = ?", hotelID)
}

func (PostgresHotelRepo) CreateHotelImage(ctx context.Context, img *models.HotelImage) error {
	return model.Create(ctx, img)
}

func (PostgresHotelRepo) ReorderHotelImages(ctx context.Context, hotelID int64, ids []int64) error {
	for idx, id := range ids {
		if _, err := db.Exec(ctx, "UPDATE hotel_images SET sort_order = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ? AND hotel_id = ?", idx, id, hotelID); err != nil {
			return err
		}
	}
	return nil
}

func (PostgresHotelRepo) ListHotelImages(ctx context.Context, hotelID int64) ([]models.HotelImage, error) {
	return model.Query[models.HotelImage]().WhereEq("hotel_id", hotelID).OrderBy("sort_order").OrderBy("id").Get(ctx)
}

func (PostgresHotelRepo) FindHotelImage(ctx context.Context, hotelID, imageID int64) (*models.HotelImage, error) {
	img, err := model.Query[models.HotelImage]().WhereEq("hotel_id", hotelID).Find(ctx, imageID)
	if db.IsNotFound(err) {
		return nil, nil
	}
	return &img, err
}

func (PostgresHotelRepo) DeleteHotelImage(ctx context.Context, img *models.HotelImage) error {
	return model.Delete(ctx, img)
}

func (PostgresHotelRepo) FindFirstImage(ctx context.Context, hotelID int64) (*models.HotelImage, error) {
	img, err := model.Query[models.HotelImage]().WhereEq("hotel_id", hotelID).OrderBy("sort_order").OrderBy("id").First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	return &img, err
}
