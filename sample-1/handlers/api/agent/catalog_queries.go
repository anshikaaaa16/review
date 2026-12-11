package agentapi

import (
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/models"
)

func sortSearchResults(items []HotelSearchItem, sortBy string) {
	slices.SortFunc(items, func(a, b HotelSearchItem) int {
		switch sortBy {
		case "price_asc":
			return compareNullableDec(a.LowestNightlyRate, b.LowestNightlyRate, true)
		case "price_desc":
			return compareNullableDec(a.LowestNightlyRate, b.LowestNightlyRate, false)
		case "rating_desc":
			sa, sb := starVal(a.StarRating), starVal(b.StarRating)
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
			return compareNullableDec(a.LowestNightlyRate, b.LowestNightlyRate, true)
		}
	})
}

func compareNullableDec(a, b *numeric.Decimal, asc bool) int {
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

func starVal(s *int16) int {
	if s == nil {
		return 0
	}
	return int(*s)
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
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

func loadHotelCardTaxonomies(r *web.Request, hotelID int64) ([]models.TaxonomyItem, []models.TaxonomyItem, []models.TaxonomyItem, error) {
	badges, err := db.Select[models.TaxonomyItem](r, `
		SELECT b.* FROM badges b
		INNER JOIN hotel_badges hb ON hb.badge_id = b.id
		WHERE hb.hotel_id = ? AND b.is_active = true ORDER BY b.name
	`, hotelID)
	if err != nil {
		return nil, nil, nil, err
	}
	if badges == nil {
		badges = []models.TaxonomyItem{}
	}

	hTypes, err := db.Select[models.TaxonomyItem](r, `
		SELECT ht.* FROM hotel_types ht
		INNER JOIN hotel_hotel_types hht ON hht.hotel_type_id = ht.id
		WHERE hht.hotel_id = ? AND ht.is_active = true ORDER BY ht.name
	`, hotelID)
	if err != nil {
		return nil, nil, nil, err
	}
	if hTypes == nil {
		hTypes = []models.TaxonomyItem{}
	}

	amenities, err := db.Select[models.TaxonomyItem](r, `
		SELECT a.* FROM amenities a
		INNER JOIN hotel_amenities ha ON ha.amenity_id = a.id
		WHERE ha.hotel_id = ? AND a.is_active = true ORDER BY a.name
	`, hotelID)
	if err != nil {
		return nil, nil, nil, err
	}
	if amenities == nil {
		amenities = []models.TaxonomyItem{}
	}

	return badges, hTypes, amenities, nil
}

func loadTravellerTypes(r *web.Request, hotelID int64) ([]models.TaxonomyItem, error) {
	rows, err := db.Select[models.TaxonomyItem](r, `
		SELECT tt.* FROM traveller_types tt
		INNER JOIN hotel_traveller_types htt ON htt.traveller_type_id = tt.id
		WHERE htt.hotel_id = ? AND tt.is_active = true ORDER BY tt.name
	`, hotelID)
	if rows == nil {
		rows = []models.TaxonomyItem{}
	}
	return rows, err
}

func hasHotelType(list []models.TaxonomyItem, id int64) bool {
	for _, it := range list {
		if it.ID == id {
			return true
		}
	}
	return false
}

func hasAmenity(list []models.TaxonomyItem, id int64) bool {
	for _, it := range list {
		if it.ID == id {
			return true
		}
	}
	return false
}
