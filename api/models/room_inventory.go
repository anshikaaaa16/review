package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

type RoomInventory struct {
	ID                int64            `json:"id"`
	RoomTypeID        int64            `json:"room_type_id"`
	Date              date.Date        `json:"date"`
	AvailableRooms    int              `json:"available_rooms"`
	PlatformAllotment int              `json:"platform_allotment"`
	BookedAllotment   int              `json:"booked_allotment" db:"booked_allotment,default"`
	Price             numeric.Decimal  `json:"price"`
	B2BPrice          *numeric.Decimal `json:"b2b_price" db:"b2b_price"`
	IsClosed          bool             `json:"is_closed"`
	CreatedAt         time.Time        `json:"created_at"`
	UpdatedAt         time.Time        `json:"updated_at"`
}

func (RoomInventory) TableName() string {
	return "room_inventories"
}
