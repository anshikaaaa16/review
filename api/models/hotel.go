package models

import (
	"time"

	"go.laravel.com/numeric"
)

type Hotel struct {
	ID         int64  `json:"id"`
	HotelierID int64  `json:"hotelier_id"`
	Name       string `json:"name"`

	// Basic & Media
	StarRating       *int16  `json:"star_rating"`
	IsActive         bool    `json:"is_active"`
	IsFeatured       bool    `json:"is_featured" db:",default"`
	Description      *string `json:"description"`
	FeaturedImageURL *string `json:"featured_image_url"`
	VideoURL         *string `json:"video_url"`

	// Location & Distances
	Destination        *string          `json:"destination"`
	City               string           `json:"city"`
	Locality           *string          `json:"locality"`
	Address            string           `json:"address"`
	State              *string          `json:"state"`
	Country            string           `json:"country"`
	PostalCode         *string          `json:"postal_code"`
	Latitude           *numeric.Decimal `json:"latitude"`
	Longitude          *numeric.Decimal `json:"longitude"`
	GoogleMapsURL      *string          `json:"google_maps_url"`
	DistanceAirport    *string          `json:"distance_airport"`
	DistanceCityCenter *string          `json:"distance_city_center"`

	// Policies
	CheckInTime        *string `json:"check_in_time"`
	CheckOutTime       *string `json:"check_out_time"`
	EarlyCheckInPolicy *string `json:"early_check_in_policy"`
	LateCheckOutPolicy *string `json:"late_check_out_policy"`
	MinBookingDays     int     `json:"min_booking_days" db:",default"`
	BookingCutoffDays  int     `json:"booking_cutoff_days" db:",default"`
	GeneralPolicies    *string `json:"general_policies"`
	ChildPolicy        *string `json:"child_policy"`

	// Public Contact
	Phone   *string `json:"phone"`
	Email   *string `json:"email"`
	Website *string `json:"website"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

