package repositories

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"
)

func (r PostgresBookingRepo) ListViewsForAgent(ctx context.Context, agentID int64) ([]AgentBookingView, error) {
	return r.queryViews(ctx, agentID, 0)
}

func (r PostgresBookingRepo) FindViewForAgent(ctx context.Context, agentID, bookingID int64) (*AgentBookingView, error) {
	views, err := r.queryViews(ctx, agentID, bookingID)
	if err != nil || len(views) == 0 {
		return nil, err
	}
	nights, err := r.FindNights(ctx, bookingID)
	if err != nil {
		return nil, err
	}
	outNights := make([]AgentBookingNight, 0, len(nights))
	for _, n := range nights {
		outNights = append(outNights, AgentBookingNight{
			Date:       n.Date.String(),
			RoomsCount: n.RoomsCount,
			B2BRate:    n.B2BRate,
			LineTotal:  n.B2BRate.Mul(numeric.FromInt(int64(n.RoomsCount))).Round(2),
		})
	}
	views[0].NightlyBreakdown = outNights
	return &views[0], nil
}

func (PostgresBookingRepo) queryViews(ctx context.Context, agentID, bookingID int64) ([]AgentBookingView, error) {
	type rawRow struct {
		ID                      int64           `db:"id"`
		BookingReference        string          `db:"booking_reference"`
		HotelID                 int64           `db:"hotel_id"`
		HotelName               string          `db:"hotel_name"`
		HotelCity               string          `db:"hotel_city"`
		HotelCountry            string          `db:"hotel_country"`
		HotelAddress            string          `db:"hotel_address"`
		HotelPhone              *string         `db:"hotel_phone"`
		HotelImageURL           *string         `db:"hotel_image_url"`
		RoomTypeID              int64           `db:"room_type_id"`
		RoomTypeName            string          `db:"room_type_name"`
		CheckIn                 date.Date       `db:"check_in"`
		CheckOut                date.Date       `db:"check_out"`
		Nights                  int             `db:"nights"`
		RoomsCount              int             `db:"rooms_count"`
		GuestsCount             int             `db:"guests_count"`
		GuestName               string          `db:"guest_name"`
		GuestEmail              string          `db:"guest_email"`
		GuestPhone              string          `db:"guest_phone"`
		SpecialRequests         *string         `db:"special_requests"`
		Currency                string          `db:"currency"`
		B2BTotal                numeric.Decimal `db:"b2b_total"`
		Status                  string          `db:"status"`
		HotelConfirmationNumber *string         `db:"hotel_confirmation_number"`
		HotelConfirmedAt        *time.Time      `db:"hotel_confirmed_at"`
		ConfirmationSentAt      *time.Time      `db:"confirmation_sent_at"`
		BookingMode             string          `db:"booking_mode"`
		RejectionReason         *string         `db:"rejection_reason"`
		CancelledAt             *time.Time      `db:"cancelled_at"`
		CancellationReason      *string         `db:"cancellation_reason"`
		CreatedAt               time.Time       `db:"created_at"`
	}

	baseSQL := `
		SELECT
			b.id, b.booking_reference, b.hotel_id, h.name AS hotel_name, h.city AS hotel_city,
			h.country AS hotel_country, h.address AS hotel_address, h.phone AS hotel_phone,
			h.featured_image_url AS hotel_image_url,
			b.room_type_id, rt.name AS room_type_name,
			b.check_in, b.check_out, b.nights, b.rooms_count, b.guests_count,
			b.guest_name, b.guest_email, b.guest_phone, b.special_requests,
			b.currency, b.b2b_total, b.status, b.hotel_confirmation_number, b.hotel_confirmed_at, b.confirmation_sent_at,
			rt.booking_mode, b.rejection_reason,
			b.cancelled_at, b.cancellation_reason, b.created_at
		FROM bookings b
		INNER JOIN hotels h ON h.id = b.hotel_id
		INNER JOIN room_types rt ON rt.id = b.room_type_id
		WHERE b.agent_id = ?
	`
	var rows []rawRow
	var err error
	if bookingID > 0 {
		rows, err = db.Select[rawRow](ctx, baseSQL+" AND b.id = ? ORDER BY b.created_at DESC", agentID, bookingID)
	} else {
		rows, err = db.Select[rawRow](ctx, baseSQL+" ORDER BY b.created_at DESC", agentID)
	}
	if err != nil {
		return nil, err
	}

	out := make([]AgentBookingView, 0, len(rows))
	for _, row := range rows {
		out = append(out, AgentBookingView{
			ID: row.ID, BookingReference: row.BookingReference,
			HotelID: row.HotelID, HotelName: row.HotelName, HotelCity: row.HotelCity,
			HotelCountry: row.HotelCountry, HotelAddress: row.HotelAddress,
			HotelPhone: row.HotelPhone, HotelImageURL: row.HotelImageURL,
			RoomTypeID: row.RoomTypeID, RoomTypeName: row.RoomTypeName,
			CheckIn: row.CheckIn.String(), CheckOut: row.CheckOut.String(),
			Nights: row.Nights, RoomsCount: row.RoomsCount, GuestsCount: row.GuestsCount,
			GuestName: row.GuestName, GuestEmail: row.GuestEmail, GuestPhone: row.GuestPhone,
			SpecialRequests: row.SpecialRequests, Currency: row.Currency,
			B2BTotal: row.B2BTotal, Status: row.Status,
			HotelConfirmationNumber: row.HotelConfirmationNumber, HotelConfirmedAt: row.HotelConfirmedAt, ConfirmationSentAt: row.ConfirmationSentAt,
			BookingMode: row.BookingMode, RejectionReason: row.RejectionReason,
			CancelledAt: row.CancelledAt, CancellationReason: row.CancellationReason,
			CreatedAt: row.CreatedAt,
		})
	}
	return out, nil
}
