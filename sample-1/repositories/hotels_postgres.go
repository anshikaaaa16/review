package repositories

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type NearbyPlaceRecord struct {
	Name         string
	DistanceText string
}

type HotelProfileData struct {
	HotelTypeIDs     []int64
	TravellerTypeIDs []int64
	AmenityIDs       []int64
	BadgeIDs         []int64
	Images           []models.HotelImage
	NearbyPlaces     []models.HotelNearbyPlace
	SupplierDetail   *models.HotelSupplierDetail
	MasterData       map[string][]models.TaxonomyItem
}

type HotelRepository interface {
	ListHotels(ctx context.Context, isAdmin bool, restricted bool, allowedIDs []int64, filterHotelierID *int64, ownerID int64) ([]models.Hotel, error)
	ListHotelImagesForHotels(ctx context.Context, hotelIDs []int64) ([]models.HotelImage, error)
	ListRoomTypesForHotels(ctx context.Context, hotelIDs []int64) ([]models.RoomType, error)
	FindHotel(ctx context.Context, id int64) (*models.Hotel, error)
	FindUser(ctx context.Context, id int64) (*models.User, error)
	UserHasRole(ctx context.Context, userID, roleID int64) (bool, error)
	ListRoomTypesForHotel(ctx context.Context, hotelID int64) ([]models.RoomType, error)
	ListInventoriesForRoomTypeIDs(ctx context.Context, rtIDs []int64) ([]models.RoomInventory, error)
	LoadHotelProfile(ctx context.Context, hotelID int64, includeAdminOnly bool) (HotelProfileData, error)
	CreateHotel(ctx context.Context, h *models.Hotel) error
	UpdateHotelFields(ctx context.Context, h *models.Hotel, vals map[string]any) error
	SyncPivotIDs(ctx context.Context, table, col string, hotelID int64, ids []int64) error
	SyncNearbyPlaces(ctx context.Context, hotelID int64, places []NearbyPlaceRecord) error
	DeleteHotel(ctx context.Context, h *models.Hotel) error
	NextGalleryOrder(ctx context.Context, hotelID int64) (int, error)
	CreateHotelImage(ctx context.Context, img *models.HotelImage) error
	ReorderHotelImages(ctx context.Context, hotelID int64, ids []int64) error
	ListHotelImages(ctx context.Context, hotelID int64) ([]models.HotelImage, error)
	FindHotelImage(ctx context.Context, hotelID, imageID int64) (*models.HotelImage, error)
	DeleteHotelImage(ctx context.Context, img *models.HotelImage) error
	FindFirstImage(ctx context.Context, hotelID int64) (*models.HotelImage, error)
}

type PostgresHotelRepo struct{}

func (PostgresHotelRepo) ListHotels(ctx context.Context, isAdmin, restricted bool, allowedIDs []int64, filterHotelierID *int64, ownerID int64) ([]models.Hotel, error) {
	q := model.Query[models.Hotel]().OrderBy("id")
	if isAdmin {
		if filterHotelierID != nil {
			q = q.WhereEq("hotelier_id", *filterHotelierID)
		}
		if restricted {
			if len(allowedIDs) == 0 {
				q = q.WhereEq("id", -1)
			} else {
				q = q.WhereIn("id", allowedIDs)
			}
		}
	} else {
		q = q.WhereEq("hotelier_id", ownerID)
	}
	return q.Get(ctx)
}

func (PostgresHotelRepo) ListHotelImagesForHotels(ctx context.Context, ids []int64) ([]models.HotelImage, error) {
	return model.Query[models.HotelImage]().WhereIn("hotel_id", ids).OrderBy("sort_order").OrderBy("id").Get(ctx)
}

func (PostgresHotelRepo) ListRoomTypesForHotels(ctx context.Context, ids []int64) ([]models.RoomType, error) {
	return model.Query[models.RoomType]().WhereIn("hotel_id", ids).Get(ctx)
}

func (PostgresHotelRepo) FindHotel(ctx context.Context, id int64) (*models.Hotel, error) {
	h, err := model.Query[models.Hotel]().Find(ctx, id)
	if db.IsNotFound(err) {
		return nil, nil
	}
	return &h, err
}

func (PostgresHotelRepo) FindUser(ctx context.Context, id int64) (*models.User, error) {
	u, err := model.Find[models.User](ctx, id)
	if db.IsNotFound(err) {
		return nil, nil
	}
	return &u, err
}

func (PostgresHotelRepo) UserHasRole(ctx context.Context, userID, roleID int64) (bool, error) {
	return model.Query[models.User]().WhereEq("id", userID).WhereEq("role_id", roleID).Exists(ctx)
}

func (PostgresHotelRepo) ListRoomTypesForHotel(ctx context.Context, hotelID int64) ([]models.RoomType, error) {
	return model.Query[models.RoomType]().WhereEq("hotel_id", hotelID).OrderBy("id").Get(ctx)
}

func (PostgresHotelRepo) ListInventoriesForRoomTypeIDs(ctx context.Context, rtIDs []int64) ([]models.RoomInventory, error) {
	return model.Query[models.RoomInventory]().WhereIn("room_type_id", rtIDs).OrderBy("date").Get(ctx)
}

func (PostgresHotelRepo) CreateHotel(ctx context.Context, h *models.Hotel) error {
	return model.Create(ctx, h)
}

func (PostgresHotelRepo) UpdateHotelFields(ctx context.Context, h *models.Hotel, vals map[string]any) error {
	return model.Update(ctx, h, db.Values(vals))
}

func (PostgresHotelRepo) DeleteHotel(ctx context.Context, h *models.Hotel) error {
	return model.Delete(ctx, h)
}
