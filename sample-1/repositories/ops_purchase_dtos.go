package repositories

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

type AdminPurchaseRow struct {
	ID                int64           `json:"id" db:"id"`
	PurchaseReference string          `json:"purchase_reference" db:"purchase_reference"`
	PurchasedByName   string          `json:"purchased_by_name" db:"purchased_by_name"`
	HotelID           int64           `json:"hotel_id" db:"hotel_id"`
	HotelName         string          `json:"hotel_name" db:"hotel_name"`
	HotelCity         string          `json:"hotel_city" db:"hotel_city"`
	RoomTypeID        int64           `json:"room_type_id" db:"room_type_id"`
	RoomTypeName      string          `json:"room_type_name" db:"room_type_name"`
	StartDate         date.Date       `json:"start_date" db:"start_date"`
	EndDate           date.Date       `json:"end_date" db:"end_date"`
	RoomsPerNight     int             `json:"rooms_per_night" db:"rooms_per_night"`
	NetRate           numeric.Decimal `json:"net_rate" db:"net_rate"`
	B2BSellingPrice   numeric.Decimal `json:"b2b_selling_price" db:"b2b_selling_price"`
	TotalNetCost      numeric.Decimal `json:"total_net_cost" db:"total_net_cost"`
	Currency          string          `json:"currency" db:"currency"`
	Status            string          `json:"status" db:"status"`
	BookingMode       string          `json:"booking_mode" db:"booking_mode"`
	RejectionReason   *string         `json:"rejection_reason" db:"rejection_reason"`
	Notes             *string         `json:"notes" db:"notes"`
	CreatedAt         time.Time       `json:"created_at" db:"created_at"`
}

type SupplyRoomOption struct {
	HotelID              int64           `json:"hotel_id" db:"hotel_id"`
	HotelName            string          `json:"hotel_name" db:"hotel_name"`
	HotelCity            string          `json:"hotel_city" db:"hotel_city"`
	HotelCountry         string          `json:"hotel_country" db:"hotel_country"`
	HotelAddress         string          `json:"hotel_address" db:"hotel_address"`
	StarRating           *int            `json:"star_rating" db:"star_rating"`
	FeaturedImageURL     *string         `json:"featured_image_url" db:"featured_image_url"`
	IsPublished          bool            `json:"is_published" db:"is_published"`
	ActivePurchasedRooms int             `json:"active_purchased_rooms" db:"active_purchased_rooms"`
	ActiveUntil          *date.Date      `json:"active_until" db:"active_until"`
	PendingCount         int             `json:"pending_count" db:"pending_count"`
	RoomTypeID           int64           `json:"room_type_id" db:"room_type_id"`
	RoomTypeName         string          `json:"room_type_name" db:"room_type_name"`
	MaxOccupancy         int             `json:"max_occupancy" db:"max_occupancy"`
	BookingMode          string          `json:"booking_mode" db:"booking_mode"`
	TotalRooms           int             `json:"total_rooms" db:"total_rooms"`
	BasePrice            numeric.Decimal `json:"base_price" db:"base_price"`
	Currency             string          `json:"currency" db:"currency"`
}

type HotelierPurchaseRow struct {
	ID                int64           `json:"id" db:"id"`
	PurchaseReference string          `json:"purchase_reference" db:"purchase_reference"`
	RequestedByName   string          `json:"requested_by_name" db:"requested_by_name"`
	HotelName         string          `json:"hotel_name" db:"hotel_name"`
	RoomTypeName      string          `json:"room_type_name" db:"room_type_name"`
	StartDate         date.Date       `json:"start_date" db:"start_date"`
	EndDate           date.Date       `json:"end_date" db:"end_date"`
	RoomsPerNight     int             `json:"rooms_per_night" db:"rooms_per_night"`
	NetRate           numeric.Decimal `json:"net_rate" db:"net_rate"`
	TotalNetCost      numeric.Decimal `json:"total_net_cost" db:"total_net_cost"`
	Currency          string          `json:"currency" db:"currency"`
	Status            string          `json:"status" db:"status"`
	Notes             *string         `json:"notes" db:"notes"`
	RejectionReason   *string         `json:"rejection_reason" db:"rejection_reason"`
	CreatedAt         time.Time       `json:"created_at" db:"created_at"`
}
