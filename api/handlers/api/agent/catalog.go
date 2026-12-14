package agentapi

import (
	"errors"
	"strconv"
	"strings"

	"go.laravel.com/web"

	"app/models"
	"app/services"
)

func Taxonomies(r *web.Request) *web.Response {
	res, err := services.From(r).Catalog.Taxonomies(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(res)
}

func SearchHotels(r *web.Request) *web.Response {
	star, _ := strconv.Atoi(strings.TrimSpace(r.URL.Query().Get("star_rating")))
	hotelTypeID, _ := strconv.ParseInt(strings.TrimSpace(r.URL.Query().Get("hotel_type_id")), 10, 64)
	amenityID, _ := strconv.ParseInt(strings.TrimSpace(r.URL.Query().Get("amenity_id")), 10, 64)

	res, err := services.From(r).Catalog.SearchHotels(r, services.SearchHotelsInput{
		AgentID:       models.CurrentUser(r).ID,
		Query:         strings.TrimSpace(r.URL.Query().Get("q")),
		City:          strings.TrimSpace(r.URL.Query().Get("city")),
		StarRating:    star,
		HotelTypeID:   hotelTypeID,
		AmenityID:     amenityID,
		SortBy:        strings.TrimSpace(r.URL.Query().Get("sort")),
		OnlyAvailable: r.URL.Query().Get("available_only") == "true",
		Rooms:         parsePositiveInt(r.URL.Query().Get("rooms"), 1),
		Guests:        parsePositiveInt(r.URL.Query().Get("guests"), 2),
		CheckIn:       strings.TrimSpace(r.URL.Query().Get("check_in")),
		CheckOut:      strings.TrimSpace(r.URL.Query().Get("check_out")),
	})
	if err != nil {
		var ve *services.ValidationError
		if errors.As(err, &ve) {
			return web.Invalid(ve.Field, ve.Message)
		}
		return web.Fail(err)
	}
	return web.JSON(res)
}

func parsePositiveInt(s string, fallback int) int {
	v, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil || v < 1 {
		return fallback
	}
	if v > 20 {
		return 20
	}
	return v
}
