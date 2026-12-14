package repositories

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

type RoomRepository interface {
	ListRoomTypes(ctx context.Context, hotelID int64) ([]models.RoomType, error)
	FindRoomType(ctx context.Context, hotelID, roomTypeID int64) (*models.RoomType, error)
	CreateRoomType(ctx context.Context, rt *models.RoomType) (bool, error)
	UpdateRoomType(ctx context.Context, rt *models.RoomType, vals map[string]any) (bool, error)
	DeleteRoomType(ctx context.Context, rt *models.RoomType) error
	UpdateRoomBookingMode(ctx context.Context, id int64, mode string) error
	ListRoomInventories(ctx context.Context, roomTypeID int64, from, to *date.Date) ([]models.RoomInventory, error)
	FindRoomInventory(ctx context.Context, roomTypeID, invID int64) (*models.RoomInventory, error)
	LockBookedAllotment(ctx context.Context, roomTypeID int64, day date.Date) (int, error)
	UpsertDailyInventory(ctx context.Context, roomTypeID int64, day date.Date, avail, allot int, price, markup numeric.Decimal, closed bool) error
	DeleteRoomInventory(ctx context.Context, entry *models.RoomInventory) error
}

type PostgresRoomRepo struct{}

func (PostgresRoomRepo) ListRoomTypes(ctx context.Context, hotelID int64) ([]models.RoomType, error) {
	return model.Query[models.RoomType]().WhereEq("hotel_id", hotelID).OrderBy("id").Get(ctx)
}

func (PostgresRoomRepo) FindRoomType(ctx context.Context, hotelID, roomTypeID int64) (*models.RoomType, error) {
	rt, err := model.Query[models.RoomType]().WhereEq("hotel_id", hotelID).Find(ctx, roomTypeID)
	if db.IsNotFound(err) {
		return nil, nil
	}
	return &rt, err
}

func (PostgresRoomRepo) CreateRoomType(ctx context.Context, rt *models.RoomType) (bool, error) {
	err := model.Create(ctx, rt)
	if db.IsUniqueViolation(err) {
		return true, nil
	}
	return false, err
}

func (PostgresRoomRepo) UpdateRoomType(ctx context.Context, rt *models.RoomType, vals map[string]any) (bool, error) {
	err := model.Update(ctx, rt, db.Values(vals))
	if db.IsUniqueViolation(err) {
		return true, nil
	}
	return false, err
}

func (PostgresRoomRepo) DeleteRoomType(ctx context.Context, rt *models.RoomType) error {
	return model.Delete(ctx, rt)
}

func (PostgresRoomRepo) UpdateRoomBookingMode(ctx context.Context, id int64, mode string) error {
	_, err := db.Exec(ctx, "UPDATE room_types SET booking_mode = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?", mode, id)
	return err
}

func (PostgresRoomRepo) ListRoomInventories(ctx context.Context, roomTypeID int64, from, to *date.Date) ([]models.RoomInventory, error) {
	q := model.Query[models.RoomInventory]().WhereEq("room_type_id", roomTypeID).OrderBy("date")
	if from != nil {
		q = q.WhereGe("date", *from)
	}
	if to != nil {
		q = q.WhereLe("date", *to)
	}
	return q.Get(ctx)
}

func (PostgresRoomRepo) FindRoomInventory(ctx context.Context, roomTypeID, invID int64) (*models.RoomInventory, error) {
	e, err := model.Query[models.RoomInventory]().WhereEq("room_type_id", roomTypeID).Find(ctx, invID)
	if db.IsNotFound(err) {
		return nil, nil
	}
	return &e, err
}

func (PostgresRoomRepo) LockBookedAllotment(ctx context.Context, roomTypeID int64, day date.Date) (int, error) {
	b, err := db.SelectOne[int](ctx, "SELECT booked_allotment FROM room_inventories WHERE room_type_id = ? AND date = ? FOR UPDATE", roomTypeID, day)
	if db.IsNotFound(err) {
		return 0, nil
	}
	return b, err
}

func (PostgresRoomRepo) UpsertDailyInventory(ctx context.Context, rtID int64, day date.Date, avail, allot int, price, markup numeric.Decimal, closed bool) error {
	_, err := db.Exec(ctx, `
		INSERT INTO room_inventories
		(room_type_id, date, available_rooms, platform_allotment, price, b2b_price, is_closed, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ROUND(? * (1 + ? / 100.0), 2), ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		ON CONFLICT (room_type_id, date) DO UPDATE SET
			available_rooms = EXCLUDED.available_rooms,
			platform_allotment = EXCLUDED.platform_allotment,
			price = EXCLUDED.price,
			b2b_price = CASE
				WHEN room_inventories.price <> EXCLUDED.price OR room_inventories.b2b_price IS NULL
				THEN ROUND(EXCLUDED.price * (1 + ? / 100.0), 2)
				ELSE room_inventories.b2b_price
			END,
			is_closed = EXCLUDED.is_closed,
			updated_at = CURRENT_TIMESTAMP
	`, rtID, day, avail, allot, price, price, markup, closed, markup)
	return err
}

func (PostgresRoomRepo) DeleteRoomInventory(ctx context.Context, entry *models.RoomInventory) error {
	return model.Delete(ctx, entry)
}
