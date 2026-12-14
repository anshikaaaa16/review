package repositories

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

type AdminBookingRow struct {
	ID                      int64           `json:"id" db:"id"`
	BookingReference        string          `json:"booking_reference" db:"booking_reference"`
	AgentName               string          `json:"agent_name" db:"agent_name"`
	AgencyName              string          `json:"agency_name" db:"agency_name"`
	HotelName               string          `json:"hotel_name" db:"hotel_name"`
	HotelCity               string          `json:"hotel_city" db:"hotel_city"`
	RoomTypeName            string          `json:"room_type_name" db:"room_type_name"`
	CheckIn                 date.Date       `json:"check_in" db:"check_in"`
	CheckOut                date.Date       `json:"check_out" db:"check_out"`
	Nights                  int             `json:"nights" db:"nights"`
	RoomsCount              int             `json:"rooms_count" db:"rooms_count"`
	GuestsCount             int             `json:"guests_count" db:"guests_count"`
	GuestName               string          `json:"guest_name" db:"guest_name"`
	Currency                string          `json:"currency" db:"currency"`
	NetTotal                numeric.Decimal `json:"net_total" db:"net_total"`
	B2BTotal                numeric.Decimal `json:"b2b_total" db:"b2b_total"`
	MarginTotal             numeric.Decimal `json:"margin_total" db:"margin_total"`
	Status                  string          `json:"status" db:"status"`
	HotelConfirmationNumber *string         `json:"hotel_confirmation_number" db:"hotel_confirmation_number"`
	ConfirmationSentAt      *time.Time      `json:"confirmation_sent_at" db:"confirmation_sent_at"`
	CreatedAt               time.Time       `json:"created_at" db:"created_at"`
}

type RoomMarkupRow struct {
	RoomTypeID               int64           `json:"room_type_id" db:"room_type_id"`
	HotelName                string          `json:"hotel_name" db:"hotel_name"`
	RoomTypeName             string          `json:"room_type_name" db:"room_type_name"`
	BasePrice                numeric.Decimal `json:"base_price" db:"base_price"`
	Currency                 string          `json:"currency" db:"currency"`
	DefaultPlatformAllotment int             `json:"default_platform_allotment" db:"default_platform_allotment"`
	B2BMarkupPercent         numeric.Decimal `json:"b2b_markup_percent" db:"b2b_markup_percent"`
}

type HotelierBookingRow struct {
	ID                      int64           `json:"id" db:"id"`
	BookingReference        string          `json:"booking_reference" db:"booking_reference"`
	HotelName               string          `json:"hotel_name" db:"hotel_name"`
	RoomTypeName            string          `json:"room_type_name" db:"room_type_name"`
	BookingMode             string          `json:"booking_mode" db:"booking_mode"`
	CheckIn                 date.Date       `json:"check_in" db:"check_in"`
	CheckOut                date.Date       `json:"check_out" db:"check_out"`
	Nights                  int             `json:"nights" db:"nights"`
	RoomsCount              int             `json:"rooms_count" db:"rooms_count"`
	GuestsCount             int             `json:"guests_count" db:"guests_count"`
	GuestName               string          `json:"guest_name" db:"guest_name"`
	GuestPhone              string          `json:"guest_phone" db:"guest_phone"`
	SpecialRequests         *string         `json:"special_requests" db:"special_requests"`
	Currency                string          `json:"currency" db:"currency"`
	NetTotal                numeric.Decimal `json:"net_total" db:"net_total"`
	Status                  string          `json:"status" db:"status"`
	HotelConfirmationNumber *string         `json:"hotel_confirmation_number" db:"hotel_confirmation_number"`
	HotelConfirmedAt        *time.Time      `json:"hotel_confirmed_at" db:"hotel_confirmed_at"`
	ConfirmationSentAt      *time.Time      `json:"confirmation_sent_at" db:"confirmation_sent_at"`
	RejectionReason         *string         `json:"rejection_reason" db:"rejection_reason"`
	CreatedAt               time.Time       `json:"created_at" db:"created_at"`
}
