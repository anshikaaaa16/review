package agentapi

import (
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/models"
)

type HotelSearchItem struct {
	models.Hotel
	Badges             []models.TaxonomyItem `json:"badges"`
	HotelTypes         []models.TaxonomyItem `json:"hotel_types"`
	Amenities          []models.TaxonomyItem `json:"amenities"`
	AvailableRoomTypes int                   `json:"available_room_types"`
	TotalRemaining     int                   `json:"total_remaining_allotment"`
	LowestNightlyRate  *numeric.Decimal      `json:"lowest_nightly_b2b_rate"`
	LowestTotalPrice   *numeric.Decimal      `json:"lowest_total_b2b_price"`
	Currency           string                `json:"currency"`
	HasAvailability    bool                  `json:"has_availability"`
}

func Taxonomies(r *web.Request) *web.Response {
	cities, err := db.Select[string](r, `
		SELECT DISTINCT h.city
		FROM hotels h
		INNER JOIN allotment_purchases ap ON ap.hotel_id = h.id
		WHERE h.is_active = true AND h.city <> '' AND ap.status = 'active' AND ap.end_date >= CURRENT_DATE
		ORDER BY h.city
	`)
	if err != nil {
		return web.Fail(err)
	}
	hotelTypes, err := db.Select[models.TaxonomyItem](r, "SELECT * FROM hotel_types WHERE is_active = true ORDER BY name")
	if err != nil {
		return web.Fail(err)
	}
	amenities, err := db.Select[models.TaxonomyItem](r, "SELECT * FROM amenities WHERE is_active = true ORDER BY name")
	if err != nil {
		return web.Fail(err)
	}
	badges, err := db.Select[models.TaxonomyItem](r, "SELECT * FROM badges WHERE is_active = true ORDER BY name")
	if err != nil {
		return web.Fail(err)
	}
	travellerTypes, err := db.Select[models.TaxonomyItem](r, "SELECT * FROM traveller_types WHERE is_active = true ORDER BY name")
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{
		"cities":          cities,
		"hotel_types":     hotelTypes,
		"amenities":       amenities,
		"badges":          badges,
		"traveller_types": travellerTypes,
	})
}

func SearchHotels(r *web.Request) *web.Response {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	city := strings.TrimSpace(r.URL.Query().Get("city"))
	starStr := strings.TrimSpace(r.URL.Query().Get("star_rating"))
	hotelTypeID, _ := strconv.ParseInt(strings.TrimSpace(r.URL.Query().Get("hotel_type_id")), 10, 64)
	amenityID, _ := strconv.ParseInt(strings.TrimSpace(r.URL.Query().Get("amenity_id")), 10, 64)
	sortBy := strings.TrimSpace(r.URL.Query().Get("sort"))
	onlyAvailable := r.URL.Query().Get("available_only") == "true"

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

	// Only hotels with active TripFactory allotment purchases AND remaining future allotment are visible in the Agent Portal.
	purchasedHotelIDs, err := db.Select[int64](r, `
		SELECT DISTINCT ap.hotel_id
		FROM allotment_purchases ap
		INNER JOIN hotels h ON h.id = ap.hotel_id
		INNER JOIN room_types rt ON rt.id = ap.room_type_id
		INNER JOIN room_inventories ri ON ri.room_type_id = ap.room_type_id
		WHERE ap.status = 'active'
			AND h.is_active = true
			AND rt.is_active = true
			AND ri.platform_allotment > 0
			AND ri.date >= CURRENT_DATE
	`)
	if err != nil {
		return web.Fail(err)
	}
	if len(purchasedHotelIDs) == 0 {
		return web.JSON(map[string]any{
			"search": map[string]any{"check_in": checkIn.String(), "check_out": checkOut.String(), "nights": nights, "rooms": rooms, "guests": guests},
			"hotels": []HotelSearchItem{},
			"total":  0,
		})
	}

	query := model.Query[models.Hotel]().WhereEq("is_active", true).WhereIn("id", purchasedHotelIDs)
	if star, err := strconv.Atoi(starStr); err == nil && star >= 1 && star <= 5 {
		query = query.WhereEq("star_rating", star)
	}
	hotels, err := query.OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	results := make([]HotelSearchItem, 0, len(hotels))
	for _, h := range hotels {
		if city != "" && !strings.EqualFold(strings.TrimSpace(h.City), city) {
			continue
		}
		if q != "" {
			hay := strings.ToLower(h.Name + " " + h.City + " " + deref(h.Destination) + " " + deref(h.Locality) + " " + h.Country)
			if !strings.Contains(hay, strings.ToLower(q)) {
				continue
			}
		}
		badges, hTypes, amenities, err := loadHotelCardTaxonomies(r, h.ID)
		if err != nil {
			return web.Fail(err)
		}
		if (hotelTypeID > 0 && !hasHotelType(hTypes, hotelTypeID)) || (amenityID > 0 && !hasAmenity(amenities, amenityID)) {
			continue
		}

		roomTypes, err := model.Query[models.RoomType]().
			WhereEq("hotel_id", h.ID).WhereEq("is_active", true).OrderBy("base_price").Get(r)
		if err != nil {
			return web.Fail(err)
		}
		quotes, err := QuoteRoomTypesForStay(r, roomTypes, checkIn, checkOut, rooms, guests, agentOverride)
		if err != nil {
			return web.Fail(err)
		}

		if h.FeaturedImageURL == nil || *h.FeaturedImageURL == "" {
			if firstImg, err := model.Query[models.HotelImage]().WhereEq("hotel_id", h.ID).OrderBy("sort_order").OrderBy("id").First(r); err == nil {
				u := firstImg.ImageURL
				h.FeaturedImageURL = &u
			}
		}

		item := HotelSearchItem{Hotel: h, Badges: badges, HotelTypes: hTypes, Amenities: amenities, Currency: "INR"}
		for _, qt := range quotes {
			if qt.Currency != "" {
				item.Currency = qt.Currency
			}
			if qt.IsAvailable {
				item.AvailableRoomTypes++
				item.TotalRemaining += qt.RemainingAllotment
				item.HasAvailability = true
				if item.LowestNightlyRate == nil || qt.AvgNightlyB2BRate.Cmp(*item.LowestNightlyRate) < 0 {
					v, t := qt.AvgNightlyB2BRate, qt.TotalB2BPrice
					item.LowestNightlyRate, item.LowestTotalPrice = &v, &t
				}
			}
		}
		if onlyAvailable && !item.HasAvailability {
			continue
		}
		results = append(results, item)
	}

	sortSearchResults(results, sortBy)
	return web.JSON(map[string]any{
		"search": map[string]any{"check_in": checkIn.String(), "check_out": checkOut.String(), "nights": nights, "rooms": rooms, "guests": guests},
		"hotels": results,
		"total":  len(results),
	})
}
