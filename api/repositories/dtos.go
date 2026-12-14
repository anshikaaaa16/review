package repositories

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

// AgentBookingNight is the read DTO for a single night of an agent booking.
type AgentBookingNight struct {
	Date       string          `json:"date"`
	RoomsCount int             `json:"rooms_count"`
	B2BRate    numeric.Decimal `json:"b2b_rate"`
	LineTotal  numeric.Decimal `json:"line_total"`
}

// AgentBookingView is the agent-safe read DTO (intentionally omits hotel net cost & supplier details).
type AgentBookingView struct {
	ID                      int64               `json:"id"`
	BookingReference        string              `json:"booking_reference"`
	HotelID                 int64               `json:"hotel_id"`
	HotelName               string              `json:"hotel_name"`
	HotelCity               string              `json:"hotel_city"`
	HotelCountry            string              `json:"hotel_country"`
	HotelAddress            string              `json:"hotel_address"`
	HotelPhone              *string             `json:"hotel_phone"`
	HotelImageURL           *string             `json:"hotel_image_url"`
	RoomTypeID              int64               `json:"room_type_id"`
	RoomTypeName            string              `json:"room_type_name"`
	CheckIn                 string              `json:"check_in"`
	CheckOut                string              `json:"check_out"`
	Nights                  int                 `json:"nights"`
	RoomsCount              int                 `json:"rooms_count"`
	GuestsCount             int                 `json:"guests_count"`
	GuestName               string              `json:"guest_name"`
	GuestEmail              string              `json:"guest_email"`
	GuestPhone              string              `json:"guest_phone"`
	SpecialRequests         *string             `json:"special_requests"`
	Currency                string              `json:"currency"`
	B2BTotal                numeric.Decimal     `json:"b2b_total"`
	Status                  string              `json:"status"`
	HotelConfirmationNumber *string             `json:"hotel_confirmation_number"`
	HotelConfirmedAt        *time.Time          `json:"hotel_confirmed_at"`
	ConfirmationSentAt      *time.Time          `json:"confirmation_sent_at"`
	BookingMode             string              `json:"booking_mode"`
	RejectionReason         *string             `json:"rejection_reason"`
	CancelledAt             *time.Time          `json:"cancelled_at"`
	CancellationReason      *string             `json:"cancellation_reason"`
	CreatedAt               time.Time           `json:"created_at"`
	NightlyBreakdown        []AgentBookingNight `json:"nightly_breakdown,omitempty"`
}

// NewBookingRecord holds validated values to insert into bookings.
type NewBookingRecord struct {
	BookingReference string
	AgentID          int64
	HotelID          int64
	RoomTypeID       int64
	CheckIn          date.Date
	CheckOut         date.Date
	Nights           int
	RoomsCount       int
	GuestsCount      int
	GuestName        string
	GuestEmail       string
	GuestPhone       string
	SpecialRequests  *string
	Currency         string
	NetTotal         numeric.Decimal
	B2BTotal         numeric.Decimal
	Status           string
}

// NewBookingNightRecord holds a single night snapshot to insert into booking_nights.
type NewBookingNightRecord struct {
	RoomTypeID int64
	Date       date.Date
	RoomsCount int
	NetRate    numeric.Decimal
	B2BRate    numeric.Decimal
}

// NewAllotmentPurchaseRecord holds values to insert into allotment_purchases.
type NewAllotmentPurchaseRecord struct {
	PurchaseReference string
	PurchasedBy       int64
	HotelID           int64
	RoomTypeID        int64
	StartDate         date.Date
	EndDate           date.Date
	RoomsPerNight     int
	NetRate           numeric.Decimal
	B2BSellingPrice   numeric.Decimal
	TotalNetCost      numeric.Decimal
	Currency          string
	Status            string
	Notes             *string
}
