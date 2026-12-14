package repositories

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

type PostgresTxRunner struct{}

func (PostgresTxRunner) WithinTx(ctx context.Context, fn func(txCtx context.Context) error) error {
	return db.Transaction(ctx, fn)
}

type PostgresAgentProfileRepo struct{}

func (PostgresAgentProfileRepo) FindByUserID(ctx context.Context, userID int64) (*models.AgentProfile, error) {
	p, err := model.Query[models.AgentProfile]().WhereEq("user_id", userID).First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

type PostgresHotelSupplyRepo struct{}

func (PostgresHotelSupplyRepo) FindActiveHotel(ctx context.Context, hotelID int64) (*models.Hotel, error) {
	h, err := model.Query[models.Hotel]().WhereEq("is_active", true).Find(ctx, hotelID)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &h, nil
}

func (PostgresHotelSupplyRepo) FindActiveRoomType(ctx context.Context, hotelID, roomTypeID int64) (*models.RoomType, error) {
	rt, err := model.Query[models.RoomType]().WhereEq("hotel_id", hotelID).WhereEq("is_active", true).Find(ctx, roomTypeID)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &rt, nil
}

func (PostgresHotelSupplyRepo) HasActiveAllotmentPurchase(ctx context.Context, roomTypeID int64) (bool, error) {
	return db.SelectOne[bool](ctx, `
		SELECT EXISTS (
			SELECT 1 FROM allotment_purchases
			WHERE room_type_id = ? AND status = 'active' AND end_date >= CURRENT_DATE
		)
	`, roomTypeID)
}

type PostgresInventoryRepo struct{}

func (PostgresInventoryRepo) LockByRoomTypeAndDate(ctx context.Context, roomTypeID int64, day date.Date) (*models.RoomInventory, error) {
	inv, err := db.SelectOne[models.RoomInventory](ctx,
		"SELECT * FROM room_inventories WHERE room_type_id = ? AND date = ? FOR UPDATE",
		roomTypeID, day,
	)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &inv, nil
}

func (PostgresInventoryRepo) IncrementBooked(ctx context.Context, inventoryID int64, rooms int) error {
	_, err := db.Exec(ctx,
		"UPDATE room_inventories SET booked_allotment = booked_allotment + ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?",
		rooms, inventoryID,
	)
	return err
}

func (PostgresInventoryRepo) DecrementBooked(ctx context.Context, roomTypeID int64, day date.Date, rooms int) error {
	_, err := db.Exec(ctx, `
		UPDATE room_inventories
		SET booked_allotment = GREATEST(0, booked_allotment - ?), updated_at = CURRENT_TIMESTAMP
		WHERE room_type_id = ? AND date = ?
	`, rooms, roomTypeID, day)
	return err
}

func (PostgresInventoryRepo) UpsertPurchasedDay(ctx context.Context, roomTypeID int64, day date.Date, availRooms, platformAllot int, netRate, b2bPrice numeric.Decimal) error {
	_, err := db.Exec(ctx, `
		INSERT INTO room_inventories (room_type_id, date, available_rooms, platform_allotment, booked_allotment, price, b2b_price, is_closed, created_at, updated_at)
		VALUES (?, ?, ?, ?, 0, ?, ?, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		ON CONFLICT (room_type_id, date) DO UPDATE SET
			available_rooms = EXCLUDED.available_rooms,
			platform_allotment = EXCLUDED.platform_allotment,
			price = EXCLUDED.price,
			b2b_price = EXCLUDED.b2b_price,
			is_closed = false,
			updated_at = CURRENT_TIMESTAMP
	`, roomTypeID, day, availRooms, platformAllot, netRate.Round(2), b2bPrice.Round(2))
	return err
}

func (PostgresInventoryRepo) SetPlatformAllotment(ctx context.Context, inventoryID int64, newAllotment int) error {
	_, err := db.Exec(ctx,
		"UPDATE room_inventories SET platform_allotment = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?",
		max(newAllotment, 0), inventoryID,
	)
	return err
}
