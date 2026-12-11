package agentapi

import (
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/models"
)

func ShowHotel(r *web.Request) *web.Response {
	hotel, err := model.Query[models.Hotel]().WhereEq("is_active", true).FromRoute(r, "hotel")
	if err != nil {
		return web.Fail(err)
	}
	// Hotel must have an active TripFactory allotment purchase to be visible in the B2B Travel Agent Portal.
	hasPurchased, err := db.SelectOne[bool](r, `
		SELECT EXISTS (
			SELECT 1
			FROM allotment_purchases ap
			INNER JOIN room_types rt ON rt.id = ap.room_type_id
			INNER JOIN room_inventories ri ON ri.room_type_id = ap.room_type_id
			WHERE ap.hotel_id = ? AND ap.status = 'active' AND rt.is_active = true AND ri.platform_allotment > 0 AND ri.date >= CURRENT_DATE
		)
	`, hotel.ID)
	if err != nil {
		return web.Fail(err)
	}
	if !hasPurchased {
		return web.Abort(404)
	}
	rooms := parsePositiveInt(r.URL.Query().Get("rooms"), 1)
	guests := parsePositiveInt(r.URL.Query().Get("guests"), 2)
	checkIn, checkOut, nights, dateErr := ParseStayDates(
		strings.TrimSpace(r.URL.Query().Get("check_in")),
		strings.TrimSpace(r.URL.Query().Get("check_out")),
	)
	if dateErr != "" {
		return web.Invalid("check_in", dateErr)
	}

	profile, err := LoadAgentProfile(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}
	var agentOverride *numeric.Decimal
	if profile != nil {
		agentOverride = profile.MarkupOverridePercent
	}

	roomTypes, err := db.Select[models.RoomType](r, `
		SELECT rt.*
		FROM room_types rt
		WHERE rt.hotel_id = ?
		  AND rt.is_active = true
		  AND EXISTS (
		      SELECT 1 FROM allotment_purchases ap
		      WHERE ap.room_type_id = rt.id AND ap.status = 'active' AND ap.end_date >= CURRENT_DATE
		  )
		ORDER BY rt.base_price ASC, rt.id ASC
	`, hotel.ID)
	if err != nil {
		return web.Fail(err)
	}
	quotes, err := QuoteRoomTypesForStay(r, roomTypes, checkIn, checkOut, rooms, guests, agentOverride)
	if err != nil {
		return web.Fail(err)
	}
	gallery, err := model.Query[models.HotelImage]().WhereEq("hotel_id", hotel.ID).OrderBy("sort_order").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if (hotel.FeaturedImageURL == nil || *hotel.FeaturedImageURL == "") && len(gallery) > 0 {
		u := gallery[0].ImageURL
		hotel.FeaturedImageURL = &u
	}
	nearby, err := model.Query[models.HotelNearbyPlace]().WhereEq("hotel_id", hotel.ID).OrderBy("sort_order").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	badges, hTypes, amenities, err := loadHotelCardTaxonomies(r, hotel.ID)
	if err != nil {
		return web.Fail(err)
	}
	travellerTypes, err := loadTravellerTypes(r, hotel.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"search":          map[string]any{"check_in": checkIn.String(), "check_out": checkOut.String(), "nights": nights, "rooms": rooms, "guests": guests},
		"hotel":           hotel,
		"gallery":         gallery,
		"nearby_places":   nearby,
		"badges":          badges,
		"hotel_types":     hTypes,
		"amenities":       amenities,
		"traveller_types": travellerTypes,
		"room_quotes":     quotes,
	})
}
