package repositories

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type PostgresBookingRepo struct{}

func (PostgresBookingRepo) Create(ctx context.Context, b NewBookingRecord, nights []NewBookingNightRecord) (int64, error) {
	id, err := db.SelectOne[int64](ctx, `
		INSERT INTO bookings (
			booking_reference, agent_id, hotel_id, room_type_id,
			check_in, check_out, nights, rooms_count, guests_count,
			guest_name, guest_email, guest_phone, special_requests,
			currency, net_total, b2b_total, status, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		RETURNING id
	`,
		b.BookingReference, b.AgentID, b.HotelID, b.RoomTypeID,
		b.CheckIn, b.CheckOut, b.Nights, b.RoomsCount, b.GuestsCount,
		b.GuestName, b.GuestEmail, b.GuestPhone, b.SpecialRequests,
		b.Currency, b.NetTotal.Round(2), b.B2BTotal.Round(2), b.Status,
	)
	if err != nil {
		return 0, err
	}
	for _, n := range nights {
		if _, err := db.Exec(ctx, `
			INSERT INTO booking_nights (booking_id, room_type_id, date, rooms_count, net_rate, b2b_rate, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		`, id, n.RoomTypeID, n.Date, n.RoomsCount, n.NetRate, n.B2BRate); err != nil {
			return 0, err
		}
	}
	return id, nil
}

func (PostgresBookingRepo) FindByIDForAgent(ctx context.Context, bookingID, agentID int64) (*models.Booking, error) {
	b, err := model.Query[models.Booking]().WhereEq("agent_id", agentID).Find(ctx, bookingID)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &b, nil
}

func (PostgresBookingRepo) LockByID(ctx context.Context, bookingID int64) (*models.Booking, error) {
	b, err := db.SelectOne[models.Booking](ctx, "SELECT * FROM bookings WHERE id = ? FOR UPDATE", bookingID)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &b, nil
}

func (PostgresBookingRepo) FindNights(ctx context.Context, bookingID int64) ([]models.BookingNight, error) {
	return db.Select[models.BookingNight](ctx, "SELECT * FROM booking_nights WHERE booking_id = ? ORDER BY date", bookingID)
}

func (PostgresBookingRepo) MarkCancelled(ctx context.Context, bookingID int64, reason *string) error {
	_, err := db.Exec(ctx, `
		UPDATE bookings
		SET status = ?, cancelled_at = CURRENT_TIMESTAMP, cancellation_reason = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`, models.BookingStatusCancelled, reason, bookingID)
	return err
}
