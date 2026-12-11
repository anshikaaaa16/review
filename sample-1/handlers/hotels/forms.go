package hotels

import (
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

type HotelFilters struct {
	HotelierID *int64 `json:"hotelier_id"`
}

type NearbyPlaceInput struct {
	Name         string `json:"name"`
	DistanceText string `json:"distance_text"`
}

type StoreHotel struct {
	HotelierID  *int64  `json:"hotelier_id"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
	Destination *string `json:"destination"`
	Locality    *string `json:"locality"`
	Address     string  `json:"address"`
	City        string  `json:"city"`
	State       *string `json:"state"`
	Country     string  `json:"country"`
	PostalCode  *string `json:"postal_code"`
	Phone       *string `json:"phone"`
	Email       *string `json:"email" transform:"lowercase"`
	Website     *string `json:"website"`
	StarRating  *int16  `json:"star_rating"`
	IsActive    *bool   `json:"is_active"`
}

func (f *StoreHotel) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Description, rule.Max(5000)),
		rule.Field(&f.Destination, rule.Max(255)),
		rule.Field(&f.Locality, rule.Max(255)),
		rule.Field(&f.Address, rule.Required, rule.Max(1000)),
		rule.Field(&f.City, rule.Required, rule.Max(255)),
		rule.Field(&f.State, rule.Max(255)),
		rule.Field(&f.Country, rule.Required, rule.Max(255)),
		rule.Field(&f.PostalCode, rule.Max(50)),
		rule.Field(&f.Phone, rule.Required, rule.Max(50)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Website, rule.URL, rule.Max(500)),
		rule.Field(&f.StarRating, rule.Min(1), rule.Max(5)),
	)
}

type UpdateHotel struct {
	IsFeatured   validation.Sometimes[any] `json:"is_featured"`
	BadgeIDs     validation.Sometimes[any] `json:"badge_ids"`
	SupplierName validation.Sometimes[any] `json:"supplier_name"`

	Name             validation.Sometimes[string]  `json:"name"`
	Description      validation.Sometimes[*string] `json:"description"`
	StarRating       validation.Sometimes[*int16]  `json:"star_rating"`
	IsActive         validation.Sometimes[bool]    `json:"is_active"`
	FeaturedImageURL validation.Sometimes[*string] `json:"featured_image_url"`
	VideoURL         validation.Sometimes[*string] `json:"video_url"`

	Destination        validation.Sometimes[*string]          `json:"destination"`
	City               validation.Sometimes[string]           `json:"city"`
	Locality           validation.Sometimes[*string]          `json:"locality"`
	Address            validation.Sometimes[string]           `json:"address"`
	State              validation.Sometimes[*string]          `json:"state"`
	Country            validation.Sometimes[string]           `json:"country"`
	PostalCode         validation.Sometimes[*string]          `json:"postal_code"`
	Latitude           validation.Sometimes[*numeric.Decimal] `json:"latitude"`
	Longitude          validation.Sometimes[*numeric.Decimal] `json:"longitude"`
	GoogleMapsURL      validation.Sometimes[*string]          `json:"google_maps_url"`
	DistanceAirport    validation.Sometimes[*string]          `json:"distance_airport"`
	DistanceCityCenter validation.Sometimes[*string]          `json:"distance_city_center"`

	CheckInTime        validation.Sometimes[*string] `json:"check_in_time"`
	CheckOutTime       validation.Sometimes[*string] `json:"check_out_time"`
	EarlyCheckInPolicy validation.Sometimes[*string] `json:"early_check_in_policy"`
	LateCheckOutPolicy validation.Sometimes[*string] `json:"late_check_out_policy"`
	MinBookingDays     validation.Sometimes[int]     `json:"min_booking_days"`
	BookingCutoffDays  validation.Sometimes[int]     `json:"booking_cutoff_days"`
	GeneralPolicies    validation.Sometimes[*string] `json:"general_policies"`
	ChildPolicy        validation.Sometimes[*string] `json:"child_policy"`

	Phone   validation.Sometimes[*string] `json:"phone"`
	Email   validation.Sometimes[*string] `json:"email" transform:"lowercase"`
	Website validation.Sometimes[*string] `json:"website"`

	HotelTypeIDs     validation.Sometimes[[]int64]            `json:"hotel_type_ids"`
	TravellerTypeIDs validation.Sometimes[[]int64]            `json:"traveller_type_ids"`
	AmenityIDs       validation.Sometimes[[]int64]            `json:"amenity_ids"`
	NearbyPlaces     validation.Sometimes[[]NearbyPlaceInput] `json:"nearby_places"`
}

func (f *UpdateHotel) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Description, rule.Max(5000)),
		rule.Field(&f.StarRating, rule.Min(1), rule.Max(5)),
		rule.Field(&f.VideoURL, rule.URL, rule.Max(1000)),
		rule.Field(&f.Destination, rule.Max(255)),
		rule.Field(&f.City, rule.Required, rule.Max(255)),
		rule.Field(&f.Locality, rule.Max(255)),
		rule.Field(&f.Address, rule.Required, rule.Max(1000)),
		rule.Field(&f.State, rule.Max(255)),
		rule.Field(&f.Country, rule.Required, rule.Max(255)),
		rule.Field(&f.PostalCode, rule.Max(50)),
		rule.Field(&f.GoogleMapsURL, rule.URL, rule.Max(1000)),
		rule.Field(&f.DistanceAirport, rule.Max(255)),
		rule.Field(&f.DistanceCityCenter, rule.Max(255)),
		rule.Field(&f.CheckInTime, rule.Max(100)),
		rule.Field(&f.CheckOutTime, rule.Max(100)),
		rule.Field(&f.EarlyCheckInPolicy, rule.Max(255)),
		rule.Field(&f.LateCheckOutPolicy, rule.Max(255)),
		rule.Field(&f.MinBookingDays, rule.Min(1), rule.Max(365)),
		rule.Field(&f.BookingCutoffDays, rule.Min(0), rule.Max(365)),
		rule.Field(&f.GeneralPolicies, rule.Max(5000)),
		rule.Field(&f.ChildPolicy, rule.Max(5000)),
		rule.Field(&f.Phone, rule.Required, rule.Max(50)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Website, rule.URL, rule.Max(500)),
		rule.Field(&f.HotelTypeIDs, rule.Each(rule.Exists("hotel_types", "id"))),
		rule.Field(&f.TravellerTypeIDs, rule.Each(rule.Exists("traveller_types", "id"))),
		rule.Field(&f.AmenityIDs, rule.Each(rule.Exists("amenities", "id"))),
	)
}
