package agentapi

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/models"
)

type CancelBookingRequest struct {
	Reason *string `json:"reason"`
}

type AgentBookingNight struct {
	Date       string          `json:"date"`
	RoomsCount int             `json:"rooms_count"`
	B2BRate    numeric.Decimal `json:"b2b_rate"`
	LineTotal  numeric.Decimal `json:"line_total"`
}

type AgentBookingView struct {
	ID                 int64               `json:"id"`
	BookingReference   string              `json:"booking_reference"`
	HotelID            int64               `json:"hotel_id"`
	HotelName          string              `json:"hotel_name"`
	HotelCity          string              `json:"hotel_city"`
	HotelCountry       string              `json:"hotel_country"`
	HotelAddress       string              `json:"hotel_address"`
	HotelPhone         *string             `json:"hotel_phone"`
	HotelImageURL      *string             `json:"hotel_image_url"`
	RoomTypeID         int64               `json:"room_type_id"`
	RoomTypeName       string              `json:"room_type_name"`
	CheckIn            string              `json:"check_in"`
	CheckOut           string              `json:"check_out"`
	Nights             int                 `json:"nights"`
	RoomsCount         int                 `json:"rooms_count"`
	GuestsCount        int                 `json:"guests_count"`
	GuestName          string              `json:"guest_name"`
	GuestEmail         string              `json:"guest_email"`
	GuestPhone         string              `json:"guest_phone"`
	SpecialRequests    *string             `json:"special_requests"`
	Currency           string              `json:"currency"`
	B2BTotal           numeric.Decimal     `json:"b2b_total"`
	Status                  string              `json:"status"`
	HotelConfirmationNumber *string             `json:"hotel_confirmation_number"`
	HotelConfirmedAt        *time.Time          `json:"hotel_confirmed_at"`
	ConfirmationSentAt      *time.Time          `json:"confirmation_sent_at"`
	BookingMode             string              `json:"booking_mode"`
	RejectionReason    *string             `json:"rejection_reason"`
	CancelledAt        *time.Time          `json:"cancelled_at"`
	CancellationReason *string             `json:"cancellation_reason"`
	CreatedAt          time.Time           `json:"created_at"`
	NightlyBreakdown   []AgentBookingNight `json:"nightly_breakdown,omitempty"`
}

type bookingValidationErr struct {
	field string
	msg   string
}

func (e bookingValidationErr) Error() string { return e.msg }

func ListBookings(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	status := strings.TrimSpace(r.URL.Query().Get("status"))
	q := strings.TrimSpace(strings.ToLower(r.URL.Query().Get("q")))

	rows, err := loadAgentBookingViews(r, user.ID, 0)
	if err != nil {
		return web.Fail(err)
	}

	filtered := make([]AgentBookingView, 0, len(rows))
	for _, b := range rows {
		if status != "" && status != "all" && b.Status != status {
			continue
		}
		if q != "" {
			hay := strings.ToLower(b.BookingReference + " " + b.GuestName + " " + b.HotelName + " " + b.HotelCity + " " + b.RoomTypeName)
			if !strings.Contains(hay, q) {
				continue
			}
		}
		filtered = append(filtered, b)
	}
	return web.JSON(map[string]any{"bookings": filtered, "total": len(filtered)})
}

func ShowBooking(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	booking, err := model.Query[models.Booking]().WhereEq("agent_id", user.ID).FromRoute(r, "booking")
	if err != nil {
		return web.Fail(err)
	}
	views, err := loadAgentBookingViews(r, user.ID, booking.ID)
	if err != nil || len(views) == 0 {
		return web.Fail(err)
	}
	nights, err := loadBookingNightViews(r, booking.ID)
	if err != nil {
		return web.Fail(err)
	}
	views[0].NightlyBreakdown = nights
	return web.JSON(map[string]any{"booking": views[0]})
}

func CancelBooking(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	booking, err := model.Query[models.Booking]().WhereEq("agent_id", user.ID).FromRoute(r, "booking")
	if err != nil {
		return web.Fail(err)
	}

	var form CancelBookingRequest
	if r.ContentLength > 0 {
		if bound, err := r.Bind[CancelBookingRequest](); err == nil {
			form = bound
		}
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		locked, err := db.SelectOne[models.Booking](ctx, "SELECT * FROM bookings WHERE id = ? FOR UPDATE", booking.ID)
		if err != nil {
			return err
		}
		if locked.Status == models.BookingStatusCancelled || locked.Status == models.BookingStatusRejected {
			return bookingValidationErr{"status", "This booking can no longer be cancelled."}
		}

		nights, err := db.Select[models.BookingNight](ctx, "SELECT * FROM booking_nights WHERE booking_id = ? ORDER BY date", locked.ID)
		if err != nil {
			return err
		}
		for _, n := range nights {
			if _, err := db.Exec(ctx, `
				UPDATE room_inventories
				SET booked_allotment = GREATEST(0, booked_allotment - ?), updated_at = CURRENT_TIMESTAMP
				WHERE room_type_id = ? AND date = ?
			`, n.RoomsCount, n.RoomTypeID, n.Date); err != nil {
				return err
			}
		}

		var reason *string
		if form.Reason != nil && strings.TrimSpace(*form.Reason) != "" {
			s := strings.TrimSpace(*form.Reason)
			reason = &s
		}
		_, err = db.Exec(ctx, `
			UPDATE bookings
			SET status = ?, cancelled_at = CURRENT_TIMESTAMP, cancellation_reason = ?, updated_at = CURRENT_TIMESTAMP
			WHERE id = ?
		`, models.BookingStatusCancelled, reason, locked.ID)
		return err
	})
	if err != nil {
		var ve bookingValidationErr
		if errors.As(err, &ve) {
			return web.Invalid(ve.field, ve.msg)
		}
		return web.Fail(err)
	}

	views, err := loadAgentBookingViews(r, user.ID, booking.ID)
	if err != nil || len(views) == 0 {
		return web.Fail(err)
	}
	nights, err := loadBookingNightViews(r, booking.ID)
	if err != nil {
		return web.Fail(err)
	}
	views[0].NightlyBreakdown = nights

	return web.JSON(map[string]any{
		"message": "Booking cancelled and allotment released back to TripFactory inventory.",
		"booking": views[0],
	})
}
