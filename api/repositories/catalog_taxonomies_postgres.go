package repositories

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func (PostgresCatalogRepo) LoadTaxonomies(ctx context.Context) (CatalogTaxonomies, error) {
	cities, err := db.Select[string](ctx, `
		SELECT DISTINCT h.city
		FROM hotels h
		INNER JOIN allotment_purchases ap ON ap.hotel_id = h.id
		WHERE h.is_active = true AND h.city <> '' AND ap.status = 'active' AND ap.end_date >= CURRENT_DATE
		ORDER BY h.city
	`)
	if err != nil {
		return CatalogTaxonomies{}, err
	}
	hTypes, err := db.Select[models.TaxonomyItem](ctx, "SELECT * FROM hotel_types WHERE is_active = true ORDER BY name")
	if err != nil {
		return CatalogTaxonomies{}, err
	}
	amenities, err := db.Select[models.TaxonomyItem](ctx, "SELECT * FROM amenities WHERE is_active = true ORDER BY name")
	if err != nil {
		return CatalogTaxonomies{}, err
	}
	badges, err := db.Select[models.TaxonomyItem](ctx, "SELECT * FROM badges WHERE is_active = true ORDER BY name")
	if err != nil {
		return CatalogTaxonomies{}, err
	}
	tTypes, err := db.Select[models.TaxonomyItem](ctx, "SELECT * FROM traveller_types WHERE is_active = true ORDER BY name")
	if err != nil {
		return CatalogTaxonomies{}, err
	}
	return CatalogTaxonomies{
		Cities: cities, HotelTypes: hTypes, Amenities: amenities, Badges: badges, TravellerTypes: tTypes,
	}, nil
}

func (PostgresCatalogRepo) ListHotelGallery(ctx context.Context, hotelID int64) ([]models.HotelImage, error) {
	return model.Query[models.HotelImage]().WhereEq("hotel_id", hotelID).OrderBy("sort_order").OrderBy("id").Get(ctx)
}

func (PostgresCatalogRepo) FindFirstHotelImage(ctx context.Context, hotelID int64) (*models.HotelImage, error) {
	img, err := model.Query[models.HotelImage]().WhereEq("hotel_id", hotelID).OrderBy("sort_order").OrderBy("id").First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &img, nil
}

func (PostgresCatalogRepo) ListHotelNearbyPlaces(ctx context.Context, hotelID int64) ([]models.HotelNearbyPlace, error) {
	return model.Query[models.HotelNearbyPlace]().WhereEq("hotel_id", hotelID).OrderBy("sort_order").Get(ctx)
}

func (PostgresCatalogRepo) LoadHotelTaxonomies(ctx context.Context, hotelID int64) ([]models.TaxonomyItem, []models.TaxonomyItem, []models.TaxonomyItem, error) {
	badges, err := db.Select[models.TaxonomyItem](ctx, `
		SELECT b.* FROM badges b INNER JOIN hotel_badges hb ON hb.badge_id = b.id
		WHERE hb.hotel_id = ? AND b.is_active = true ORDER BY b.name
	`, hotelID)
	if err != nil {
		return nil, nil, nil, err
	}
	if badges == nil {
		badges = []models.TaxonomyItem{}
	}
	hTypes, err := db.Select[models.TaxonomyItem](ctx, `
		SELECT ht.* FROM hotel_types ht INNER JOIN hotel_hotel_types hht ON hht.hotel_type_id = ht.id
		WHERE hht.hotel_id = ? AND ht.is_active = true ORDER BY ht.name
	`, hotelID)
	if err != nil {
		return nil, nil, nil, err
	}
	if hTypes == nil {
		hTypes = []models.TaxonomyItem{}
	}
	amenities, err := db.Select[models.TaxonomyItem](ctx, `
		SELECT a.* FROM amenities a INNER JOIN hotel_amenities ha ON ha.amenity_id = a.id
		WHERE ha.hotel_id = ? AND a.is_active = true ORDER BY a.name
	`, hotelID)
	if err != nil {
		return nil, nil, nil, err
	}
	if amenities == nil {
		amenities = []models.TaxonomyItem{}
	}
	return badges, hTypes, amenities, nil
}

func (PostgresCatalogRepo) LoadHotelTravellerTypes(ctx context.Context, hotelID int64) ([]models.TaxonomyItem, error) {
	rows, err := db.Select[models.TaxonomyItem](ctx, `
		SELECT tt.* FROM traveller_types tt INNER JOIN hotel_traveller_types htt ON htt.traveller_type_id = tt.id
		WHERE htt.hotel_id = ? AND tt.is_active = true ORDER BY tt.name
	`, hotelID)
	if rows == nil {
		rows = []models.TaxonomyItem{}
	}
	return rows, err
}
