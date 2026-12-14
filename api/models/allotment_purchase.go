package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

const (
	PurchaseStatusPendingApproval = "pending_approval"
	PurchaseStatusActive          = "active"
	PurchaseStatusRejected        = "rejected"
	PurchaseStatusCancelled       = "cancelled"
)

type AllotmentPurchase struct {
	ID                int64           `json:"id"`
	PurchaseReference string          `json:"purchase_reference"`
	PurchasedBy       int64           `json:"purchased_by"`
	HotelID           int64           `json:"hotel_id"`
	RoomTypeID        int64           `json:"room_type_id"`
	StartDate         date.Date       `json:"start_date"`
	EndDate           date.Date       `json:"end_date"`
	RoomsPerNight     int             `json:"rooms_per_night"`
	NetRate           numeric.Decimal `json:"net_rate"`
	B2BSellingPrice   numeric.Decimal `json:"b2b_selling_price" db:"b2b_selling_price"`
	TotalNetCost      numeric.Decimal `json:"total_net_cost"`
	Currency          string          `json:"currency"`
	Status            string          `json:"status"`
	ReviewedBy        *int64          `json:"reviewed_by"`
	ReviewedAt        *time.Time      `json:"reviewed_at"`
	RejectionReason   *string         `json:"rejection_reason"`
	Notes             *string         `json:"notes"`
	CreatedAt         time.Time       `json:"created_at"`
	UpdatedAt         time.Time       `json:"updated_at"`
}

func (AllotmentPurchase) TableName() string {
	return "allotment_purchases"
}
