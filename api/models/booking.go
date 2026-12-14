package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

const (
	BookingStatusPendingApproval = "pending_approval"
	BookingStatusConfirmed       = "confirmed"
	BookingStatusRejected        = "rejected"
	BookingStatusCancelled       = "cancelled"
)

type Booking struct {
	ID                      int64           `json:"id"`
	BookingReference        string          `json:"booking_reference"`
	AgentID                 int64           `json:"agent_id"`
	HotelID                 int64           `json:"hotel_id"`
	RoomTypeID              int64           `json:"room_type_id"`
	CheckIn                 date.Date       `json:"check_in"`
	CheckOut                date.Date       `json:"check_out"`
	Nights                  int             `json:"nights"`
	RoomsCount              int             `json:"rooms_count"`
	GuestsCount             int             `json:"guests_count"`
	GuestName               string          `json:"guest_name"`
	GuestEmail              string          `json:"guest_email"`
	GuestPhone              string          `json:"guest_phone"`
	SpecialRequests         *string         `json:"special_requests"`
	Currency                string          `json:"currency"`
	NetTotal                numeric.Decimal `json:"net_total"`
	B2BTotal                numeric.Decimal `json:"b2b_total" db:"b2b_total"`
	Status                  string          `json:"status"`
	HotelConfirmationNumber *string         `json:"hotel_confirmation_number"`
	HotelConfirmedAt        *time.Time      `json:"hotel_confirmed_at"`
	ConfirmationSentAt      *time.Time      `json:"confirmation_sent_at"`
	ReviewedBy              *int64          `json:"reviewed_by"`
	ReviewedAt              *time.Time      `json:"reviewed_at"`
	RejectionReason         *string         `json:"rejection_reason"`
	CancelledAt             *time.Time      `json:"cancelled_at"`
	CancellationReason      *string         `json:"cancellation_reason"`
	CreatedAt               time.Time       `json:"created_at"`
	UpdatedAt               time.Time       `json:"updated_at"`
}

func (Booking) TableName() string {
	return "bookings"
}

type BookingNight struct {
	ID         int64           `json:"id"`
	BookingID  int64           `json:"booking_id"`
	RoomTypeID int64           `json:"room_type_id"`
	Date       date.Date       `json:"date"`
	RoomsCount int             `json:"rooms_count"`
	NetRate    numeric.Decimal `json:"net_rate"`
	B2BRate    numeric.Decimal `json:"b2b_rate" db:"b2b_rate"`
	CreatedAt  time.Time       `json:"created_at"`
	UpdatedAt  time.Time       `json:"updated_at"`
}

func (BookingNight) TableName() string {
	return "booking_nights"
}

type BookingConfirmation struct {
	ID             int64     `json:"id"`
	BookingID      int64     `json:"booking_id"`
	RecipientType  string    `json:"recipient_type"`
	RecipientEmail string    `json:"recipient_email"`
	Channel        string    `json:"channel"`
	SentByPlatform string    `json:"sent_by_platform"`
	Subject        string    `json:"subject"`
	PayloadSummary string    `json:"payload_summary"`
	CreatedAt      time.Time `json:"created_at"`
}

func (BookingConfirmation) TableName() string {
	return "booking_confirmations"
}
