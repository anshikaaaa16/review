package hotelierbookings

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/models"
)

// HotelierBookingRow intentionally omits TripFactory's B2B resale price and margin;
// hoteliers only see their contracted net payout against pre-purchased TripFactory allotment.
type HotelierBookingRow struct {
	ID               int64           `json:"id" db:"id"`
	BookingReference string          `json:"booking_reference" db:"booking_reference"`
	HotelName        string          `json:"hotel_name" db:"hotel_name"`
	RoomTypeName     string          `json:"room_type_name" db:"room_type_name"`
	BookingMode      string          `json:"booking_mode" db:"booking_mode"`
	CheckIn          date.Date       `json:"check_in" db:"check_in"`
	CheckOut         date.Date       `json:"check_out" db:"check_out"`
	Nights           int             `json:"nights" db:"nights"`
	RoomsCount       int             `json:"rooms_count" db:"rooms_count"`
	GuestsCount      int             `json:"guests_count" db:"guests_count"`
	GuestName        string          `json:"guest_name" db:"guest_name"`
	GuestPhone       string          `json:"guest_phone" db:"guest_phone"`
	SpecialRequests  *string         `json:"special_requests" db:"special_requests"`
	Currency         string          `json:"currency" db:"currency"`
	NetTotal         numeric.Decimal `json:"net_total" db:"net_total"`
	Status                  string     `json:"status" db:"status"`
	HotelConfirmationNumber *string    `json:"hotel_confirmation_number" db:"hotel_confirmation_number"`
	HotelConfirmedAt        *time.Time `json:"hotel_confirmed_at" db:"hotel_confirmed_at"`
	ConfirmationSentAt      *time.Time `json:"confirmation_sent_at" db:"confirmation_sent_at"`
	RejectionReason         *string    `json:"rejection_reason" db:"rejection_reason"`
	CreatedAt        time.Time       `json:"created_at" db:"created_at"`
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	bookings, err := db.Select[HotelierBookingRow](r, `
		SELECT
			b.id, b.booking_reference, h.name AS hotel_name, rt.name AS room_type_name, rt.booking_mode,
			b.check_in, b.check_out, b.nights, b.rooms_count, b.guests_count,
			b.guest_name, b.guest_phone, b.special_requests,
			b.currency, b.net_total, b.status, b.hotel_confirmation_number, b.hotel_confirmed_at, b.confirmation_sent_at, b.rejection_reason, b.created_at
		FROM bookings b
		INNER JOIN hotels h ON h.id = b.hotel_id
		INNER JOIN room_types rt ON rt.id = b.room_type_id
		WHERE h.hotelier_id = ?
		ORDER BY CASE WHEN b.status = 'pending_approval' THEN 0 ELSE 1 END, b.created_at DESC
	`, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	if bookings == nil {
		bookings = []HotelierBookingRow{}
	}
	purchaseRequests, err := loadHotelierPurchases(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	if r.WantsJSON() && r.Header.Get("X-Inertia") == "" {
		return web.JSON(map[string]any{"bookings": bookings, "purchase_requests": purchaseRequests})
	}
	return inertia.Render("Hotelier/Bookings/Index", inertia.Props{
		"bookings":         bookings,
		"purchaseRequests": purchaseRequests,
	})
}
