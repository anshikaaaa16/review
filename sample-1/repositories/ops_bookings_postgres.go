package repositories

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

type OpsBookingRepository interface {
	ListAdminBookings(ctx context.Context, restricted bool, ids []int64) ([]AdminBookingRow, []RoomMarkupRow, []models.BookingConfirmation, error)
	FindRoomTypeByID(ctx context.Context, id int64) (*models.RoomType, error)
	UpdateRoomMarkupAndFutureRates(ctx context.Context, roomTypeID int64, markup numeric.Decimal) error
	FindBookingByID(ctx context.Context, id int64) (*models.Booking, error)
	FindHotelOwnedBy(ctx context.Context, hotelID, hotelierID int64) (*models.Hotel, error)
	ApproveBooking(ctx context.Context, bookingID, reviewerID int64) error
	MarkBookingRejected(ctx context.Context, bookingID, reviewerID int64, reason string) error
	ListHotelierBookings(ctx context.Context, hotelierID int64) ([]HotelierBookingRow, error)
}

type PostgresOpsBookingRepo struct{}

func orEmpty[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

func (PostgresOpsBookingRepo) ListAdminBookings(ctx context.Context, restricted bool, ids []int64) ([]AdminBookingRow, []RoomMarkupRow, []models.BookingConfirmation, error) {
	if restricted && len(ids) == 0 {
		return []AdminBookingRow{}, []RoomMarkupRow{}, []models.BookingConfirmation{}, nil
	}
	const bSel = `SELECT b.id, b.booking_reference, u.name AS agent_name, COALESCE(ap.agency_name, u.name) AS agency_name,
		h.name AS hotel_name, h.city AS hotel_city, rt.name AS room_type_name, b.check_in, b.check_out, b.nights,
		b.rooms_count, b.guests_count, b.guest_name, b.currency, b.net_total, b.b2b_total, (b.b2b_total - b.net_total) AS margin_total,
		b.status, b.hotel_confirmation_number, b.confirmation_sent_at, b.created_at
		FROM bookings b INNER JOIN users u ON u.id = b.agent_id LEFT JOIN agent_profiles ap ON ap.user_id = u.id
		INNER JOIN hotels h ON h.id = b.hotel_id INNER JOIN room_types rt ON rt.id = b.room_type_id`
	const mSel = `SELECT rt.id AS room_type_id, h.name AS hotel_name, rt.name AS room_type_name, rt.base_price, rt.currency, rt.default_platform_allotment, rt.b2b_markup_percent FROM room_types rt INNER JOIN hotels h ON h.id = rt.hotel_id`

	var bookings []AdminBookingRow
	var markups []RoomMarkupRow
	var logs []models.BookingConfirmation
	var err error
	if restricted {
		bookings, err = db.Select[AdminBookingRow](ctx, bSel+" WHERE b.hotel_id IN (?) ORDER BY b.created_at DESC", db.In(ids))
		if err == nil {
			markups, err = db.Select[RoomMarkupRow](ctx, mSel+" WHERE rt.hotel_id IN (?) ORDER BY h.name, rt.name", db.In(ids))
		}
		if err == nil {
			logs, err = db.Select[models.BookingConfirmation](ctx, "SELECT bc.* FROM booking_confirmations bc INNER JOIN bookings b ON b.id = bc.booking_id WHERE b.hotel_id IN (?) ORDER BY bc.created_at DESC, bc.id DESC LIMIT 60", db.In(ids))
		}
	} else {
		bookings, err = db.Select[AdminBookingRow](ctx, bSel+" ORDER BY b.created_at DESC")
		if err == nil {
			markups, err = db.Select[RoomMarkupRow](ctx, mSel+" ORDER BY h.name, rt.name")
		}
		if err == nil {
			logs, err = db.Select[models.BookingConfirmation](ctx, "SELECT * FROM booking_confirmations ORDER BY created_at DESC, id DESC LIMIT 60")
		}
	}
	return orEmpty(bookings), orEmpty(markups), orEmpty(logs), err
}

func (PostgresOpsBookingRepo) FindRoomTypeByID(ctx context.Context, id int64) (*models.RoomType, error) {
	rt, err := model.Query[models.RoomType]().Find(ctx, id)
	if db.IsNotFound(err) {
		return nil, nil
	}
	return &rt, err
}

func (PostgresOpsBookingRepo) UpdateRoomMarkupAndFutureRates(ctx context.Context, id int64, markup numeric.Decimal) error {
	if _, err := db.Exec(ctx, "UPDATE room_types SET b2b_markup_percent = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?", markup, id); err != nil {
		return err
	}
	_, err := db.Exec(ctx, "UPDATE room_inventories SET b2b_price = ROUND(price * (1 + ? / 100.0), 2), updated_at = CURRENT_TIMESTAMP WHERE room_type_id = ? AND date >= CURRENT_DATE", markup, id)
	return err
}

func (PostgresOpsBookingRepo) FindBookingByID(ctx context.Context, id int64) (*models.Booking, error) {
	b, err := model.Query[models.Booking]().Find(ctx, id)
	if db.IsNotFound(err) {
		return nil, nil
	}
	return &b, err
}

func (PostgresOpsBookingRepo) FindHotelOwnedBy(ctx context.Context, hotelID, hotelierID int64) (*models.Hotel, error) {
	h, err := model.Query[models.Hotel]().WhereEq("hotelier_id", hotelierID).Find(ctx, hotelID)
	if db.IsNotFound(err) {
		return nil, nil
	}
	return &h, err
}

func (PostgresOpsBookingRepo) ApproveBooking(ctx context.Context, id, reviewerID int64) error {
	_, err := db.Exec(ctx, "UPDATE bookings SET status = ?, reviewed_by = ?, reviewed_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP WHERE id = ?", models.BookingStatusConfirmed, reviewerID, id)
	return err
}

func (PostgresOpsBookingRepo) MarkBookingRejected(ctx context.Context, id, reviewerID int64, reason string) error {
	_, err := db.Exec(ctx, "UPDATE bookings SET status = ?, reviewed_by = ?, reviewed_at = CURRENT_TIMESTAMP, rejection_reason = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?", models.BookingStatusRejected, reviewerID, reason, id)
	return err
}

func (PostgresOpsBookingRepo) ListHotelierBookings(ctx context.Context, hotelierID int64) ([]HotelierBookingRow, error) {
	rows, err := db.Select[HotelierBookingRow](ctx, `
		SELECT b.id, b.booking_reference, h.name AS hotel_name, rt.name AS room_type_name, rt.booking_mode,
			b.check_in, b.check_out, b.nights, b.rooms_count, b.guests_count, b.guest_name, b.guest_phone,
			b.special_requests, b.currency, b.net_total, b.status, b.hotel_confirmation_number,
			b.hotel_confirmed_at, b.confirmation_sent_at, b.rejection_reason, b.created_at
		FROM bookings b INNER JOIN hotels h ON h.id = b.hotel_id INNER JOIN room_types rt ON rt.id = b.room_type_id
		WHERE h.hotelier_id = ? ORDER BY CASE WHEN b.status = 'pending_approval' THEN 0 ELSE 1 END, b.created_at DESC
	`, hotelierID)
	return orEmpty(rows), err
}
