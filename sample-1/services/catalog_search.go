package services

import (
	"context"
	"slices"
	"strings"

	"go.laravel.com/numeric"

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

type SearchHotelsInput struct {
	AgentID       int64
	Query         string
	City          string
	StarRating    int
	HotelTypeID   int64
	AmenityID     int64
	SortBy        string
	OnlyAvailable bool
	Rooms         int
	Guests        int
	CheckIn       string
	CheckOut      string
}

func (s *CatalogService) SearchHotels(ctx context.Context, in SearchHotelsInput) (map[string]any, error) {
	checkIn, checkOut, nights, dateErr := s.pricing.ParseStayDates(in.CheckIn, in.CheckOut)
	if dateErr != "" {
		return nil, &ValidationError{Field: "check_in", Message: dateErr}
	}
	agentOverride, err := s.agentMarkupOverride(ctx, in.AgentID)
	if err != nil {
		return nil, err
	}
	purchasedIDs, err := s.catalog.ListPurchasedHotelIDs(ctx)
	if err != nil {
		return nil, err
	}
	searchMeta := map[string]any{
		"check_in": checkIn.String(), "check_out": checkOut.String(),
		"nights": nights, "rooms": in.Rooms, "guests": in.Guests,
	}
	if len(purchasedIDs) == 0 {
		return map[string]any{"search": searchMeta, "hotels": []HotelSearchItem{}, "total": 0}, nil
	}
	hotels, err := s.catalog.ListActiveHotelsByIDs(ctx, purchasedIDs, in.StarRating)
	if err != nil {
		return nil, err
	}

	results := make([]HotelSearchItem, 0, len(hotels))
	for _, h := range hotels {
		if in.City != "" && !strings.EqualFold(strings.TrimSpace(h.City), in.City) {
			continue
		}
		if in.Query != "" {
			hay := strings.ToLower(h.Name + " " + h.City + " " + derefStr(h.Destination) + " " + derefStr(h.Locality) + " " + h.Country)
			if !strings.Contains(hay, strings.ToLower(in.Query)) {
				continue
			}
		}
		badges, hTypes, amenities, err := s.catalog.LoadHotelTaxonomies(ctx, h.ID)
		if err != nil {
			return nil, err
		}
		if (in.HotelTypeID > 0 && !hasTaxID(hTypes, in.HotelTypeID)) || (in.AmenityID > 0 && !hasTaxID(amenities, in.AmenityID)) {
			continue
		}
		roomTypes, err := s.catalog.ListActiveRoomTypes(ctx, h.ID)
		if err != nil {
			return nil, err
		}
		quotes, err := s.QuoteRoomTypes(ctx, roomTypes, checkIn, checkOut, in.Rooms, in.Guests, agentOverride)
		if err != nil {
			return nil, err
		}
		if h.FeaturedImageURL == nil || *h.FeaturedImageURL == "" {
			if firstImg, err := s.catalog.FindFirstHotelImage(ctx, h.ID); err == nil && firstImg != nil {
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
		if in.OnlyAvailable && !item.HasAvailability {
			continue
		}
		results = append(results, item)
	}
	sortSearchItems(results, in.SortBy)
	return map[string]any{"search": searchMeta, "hotels": results, "total": len(results)}, nil
}

func sortSearchItems(items []HotelSearchItem, sortBy string) {
	slices.SortFunc(items, func(a, b HotelSearchItem) int {
		switch sortBy {
		case "price_asc":
			return cmpOptDec(a.LowestNightlyRate, b.LowestNightlyRate, true)
		case "price_desc":
			return cmpOptDec(a.LowestNightlyRate, b.LowestNightlyRate, false)
		case "rating_desc":
			sa, sb := starInt(a.StarRating), starInt(b.StarRating)
			if sa != sb {
				return sb - sa
			}
			return int(a.ID - b.ID)
		default:
			if a.IsFeatured != b.IsFeatured {
				if a.IsFeatured {
					return -1
				}
				return 1
			}
			if a.HasAvailability != b.HasAvailability {
				if a.HasAvailability {
					return -1
				}
				return 1
			}
			return cmpOptDec(a.LowestNightlyRate, b.LowestNightlyRate, true)
		}
	})
}

func cmpOptDec(a, b *numeric.Decimal, asc bool) int {
	if a == nil && b == nil {
		return 0
	}
	if a == nil {
		return 1
	}
	if b == nil {
		return -1
	}
	if asc {
		return a.Cmp(*b)
	}
	return b.Cmp(*a)
}

func starInt(s *int16) int {
	if s == nil {
		return 0
	}
	return int(*s)
}

func derefStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func hasTaxID(list []models.TaxonomyItem, id int64) bool {
	for _, it := range list {
		if it.ID == id {
			return true
		}
	}
	return false
}
