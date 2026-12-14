package repositories

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type CatalogTaxonomies struct {
	Cities         []string              `json:"cities"`
	HotelTypes     []models.TaxonomyItem `json:"hotel_types"`
	Amenities      []models.TaxonomyItem `json:"amenities"`
	Badges         []models.TaxonomyItem `json:"badges"`
	TravellerTypes []models.TaxonomyItem `json:"traveller_types"`
}

type CatalogRepository interface {
	LoadTaxonomies(ctx context.Context) (CatalogTaxonomies, error)
	ListPurchasedHotelIDs(ctx context.Context) ([]int64, error)
	ListActiveHotelsByIDs(ctx context.Context, ids []int64, starRating int) ([]models.Hotel, error)
	FindActiveHotel(ctx context.Context, hotelID int64) (*models.Hotel, error)
	HasPurchasedFutureInventory(ctx context.Context, hotelID int64) (bool, error)
	ListActiveRoomTypes(ctx context.Context, hotelID int64) ([]models.RoomType, error)
	ListPurchasedRoomTypes(ctx context.Context, hotelID int64) ([]models.RoomType, error)
	ListInventoriesForRoomTypes(ctx context.Context, roomTypeIDs []int64, from, to date.Date) ([]models.RoomInventory, error)
	ListInventoriesInclusive(ctx context.Context, roomTypeID int64, from, to date.Date) ([]models.RoomInventory, error)
	ListHotelGallery(ctx context.Context, hotelID int64) ([]models.HotelImage, error)
	FindFirstHotelImage(ctx context.Context, hotelID int64) (*models.HotelImage, error)
	ListHotelNearbyPlaces(ctx context.Context, hotelID int64) ([]models.HotelNearbyPlace, error)
	LoadHotelTaxonomies(ctx context.Context, hotelID int64) (badges, hotelTypes, amenities []models.TaxonomyItem, err error)
	LoadHotelTravellerTypes(ctx context.Context, hotelID int64) ([]models.TaxonomyItem, error)
}

type PostgresCatalogRepo struct{}

func (PostgresCatalogRepo) ListPurchasedHotelIDs(ctx context.Context) ([]int64, error) {
	return db.Select[int64](ctx, `
		SELECT DISTINCT ap.hotel_id
		FROM allotment_purchases ap
		INNER JOIN hotels h ON h.id = ap.hotel_id
		INNER JOIN room_types rt ON rt.id = ap.room_type_id
		INNER JOIN room_inventories ri ON ri.room_type_id = ap.room_type_id
		WHERE ap.status = 'active' AND h.is_active = true AND rt.is_active = true
			AND ri.platform_allotment > 0 AND ri.date >= CURRENT_DATE
	`)
}

func (PostgresCatalogRepo) ListActiveHotelsByIDs(ctx context.Context, ids []int64, starRating int) ([]models.Hotel, error) {
	q := model.Query[models.Hotel]().WhereEq("is_active", true).WhereIn("id", ids)
	if starRating >= 1 && starRating <= 5 {
		q = q.WhereEq("star_rating", starRating)
	}
	return q.OrderBy("id").Get(ctx)
}

func (PostgresCatalogRepo) FindActiveHotel(ctx context.Context, hotelID int64) (*models.Hotel, error) {
	h, err := model.Query[models.Hotel]().WhereEq("is_active", true).Find(ctx, hotelID)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &h, nil
}

func (PostgresCatalogRepo) HasPurchasedFutureInventory(ctx context.Context, hotelID int64) (bool, error) {
	return db.SelectOne[bool](ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM allotment_purchases ap
			INNER JOIN room_types rt ON rt.id = ap.room_type_id
			INNER JOIN room_inventories ri ON ri.room_type_id = ap.room_type_id
			WHERE ap.hotel_id = ? AND ap.status = 'active' AND rt.is_active = true
				AND ri.platform_allotment > 0 AND ri.date >= CURRENT_DATE
		)
	`, hotelID)
}

func (PostgresCatalogRepo) ListActiveRoomTypes(ctx context.Context, hotelID int64) ([]models.RoomType, error) {
	return model.Query[models.RoomType]().WhereEq("hotel_id", hotelID).WhereEq("is_active", true).OrderBy("base_price").Get(ctx)
}

func (PostgresCatalogRepo) ListPurchasedRoomTypes(ctx context.Context, hotelID int64) ([]models.RoomType, error) {
	return db.Select[models.RoomType](ctx, `
		SELECT rt.* FROM room_types rt
		WHERE rt.hotel_id = ? AND rt.is_active = true
		  AND EXISTS (
		      SELECT 1 FROM allotment_purchases ap
		      WHERE ap.room_type_id = rt.id AND ap.status = 'active' AND ap.end_date >= CURRENT_DATE
		  )
		ORDER BY rt.base_price ASC, rt.id ASC
	`, hotelID)
}

func (PostgresCatalogRepo) ListInventoriesForRoomTypes(ctx context.Context, ids []int64, from, to date.Date) ([]models.RoomInventory, error) {
	return db.Select[models.RoomInventory](ctx,
		"SELECT * FROM room_inventories WHERE room_type_id IN (?) AND date >= ? AND date < ? ORDER BY room_type_id, date",
		db.In(ids), from, to,
	)
}

func (PostgresCatalogRepo) ListInventoriesInclusive(ctx context.Context, roomTypeID int64, from, to date.Date) ([]models.RoomInventory, error) {
	return db.Select[models.RoomInventory](ctx,
		"SELECT * FROM room_inventories WHERE room_type_id = ? AND date >= ? AND date <= ? ORDER BY date",
		roomTypeID, from, to,
	)
}
