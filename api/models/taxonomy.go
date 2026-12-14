package models

import (
	"time"

	"go.laravel.com/date"
)

type TaxonomyItem struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	Description *string   `json:"description"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type HotelImage struct {
	ID        int64     `json:"id"`
	HotelID   int64     `json:"hotel_id"`
	ImageURL  string    `json:"image_url"`
	SortOrder int       `json:"sort_order"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type HotelNearbyPlace struct {
	ID           int64     `json:"id"`
	HotelID      int64     `json:"hotel_id"`
	Name         string    `json:"name"`
	DistanceText string    `json:"distance_text"`
	SortOrder    int       `json:"sort_order"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type HotelSupplierDetail struct {
	ID                int64      `json:"id"`
	HotelID           int64      `json:"hotel_id"`
	SupplierName      *string    `json:"supplier_name"`
	SupplierContact   *string    `json:"supplier_contact"`
	SupplierEmail     *string    `json:"supplier_email"`
	EmergencyContact  *string    `json:"emergency_contact"`
	ContractStartDate *date.Date `json:"contract_start_date"`
	ContractEndDate   *date.Date `json:"contract_end_date"`
	InternalNotes     *string    `json:"internal_notes"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}
