package models

import (
	"time"

	"go.laravel.com/numeric"
)

const (
	BookingModeInstant          = "instant"
	BookingModeApprovalRequired = "approval_required"
)

type RoomType struct {
	ID                       int64           `json:"id"`
	HotelID                  int64           `json:"hotel_id"`
	Name                     string          `json:"name"`
	Description              *string         `json:"description"`
	MaxOccupancy             int             `json:"max_occupancy"`
	TotalRooms               int             `json:"total_rooms"`
	BasePrice                numeric.Decimal `json:"base_price"`
	Currency                 string          `json:"currency"`
	DefaultPlatformAllotment int             `json:"default_platform_allotment"`
	B2BMarkupPercent         numeric.Decimal `json:"b2b_markup_percent" db:"b2b_markup_percent,default"`
	BookingMode              string          `json:"booking_mode" db:"booking_mode,default"`
	IsActive                 bool            `json:"is_active"`
	CreatedAt                time.Time       `json:"created_at"`
	UpdatedAt                time.Time       `json:"updated_at"`
}
