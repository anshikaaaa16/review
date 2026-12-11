package roomtypes

import (
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

type StoreRoomType struct {
	Name                     string          `json:"name"`
	Description              *string         `json:"description"`
	MaxOccupancy             int             `json:"max_occupancy"`
	TotalRooms               int             `json:"total_rooms"`
	BasePrice                numeric.Decimal `json:"base_price"`
	Currency                 string          `json:"currency" transform:"uppercase"`
	DefaultPlatformAllotment int             `json:"default_platform_allotment"`
	BookingMode              string          `json:"booking_mode"`
	IsActive                 *bool           `json:"is_active"`
}

func (f *StoreRoomType) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Description, rule.Max(2000)),
		rule.Field(&f.MaxOccupancy, rule.Required, rule.Min(1), rule.Max(50)),
		rule.Field(&f.TotalRooms, rule.Min(0)),
		rule.Field(&f.Currency, rule.Size(3)),
		rule.Field(&f.DefaultPlatformAllotment, rule.Min(0)),
	)
}

type UpdateRoomType struct {
	Name                     validation.Sometimes[string]          `json:"name"`
	Description              validation.Sometimes[*string]         `json:"description"`
	MaxOccupancy             validation.Sometimes[int]             `json:"max_occupancy"`
	TotalRooms               validation.Sometimes[int]             `json:"total_rooms"`
	BasePrice                validation.Sometimes[numeric.Decimal] `json:"base_price"`
	Currency                 validation.Sometimes[string]          `json:"currency" transform:"uppercase"`
	DefaultPlatformAllotment validation.Sometimes[int]             `json:"default_platform_allotment"`
	BookingMode              validation.Sometimes[string]          `json:"booking_mode"`
	IsActive                 validation.Sometimes[bool]            `json:"is_active"`
}

type UpdateBookingModeForm struct {
	BookingMode string `json:"booking_mode"`
}

func (f *UpdateBookingModeForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.BookingMode, rule.Required))
}

func (f *UpdateRoomType) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Description, rule.Max(2000)),
		rule.Field(&f.MaxOccupancy, rule.Required, rule.Min(1), rule.Max(50)),
		rule.Field(&f.TotalRooms, rule.Min(0)),
		rule.Field(&f.Currency, rule.Required, rule.Size(3)),
		rule.Field(&f.DefaultPlatformAllotment, rule.Min(0)),
	)
}
