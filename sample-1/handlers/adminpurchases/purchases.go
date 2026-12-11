package adminpurchases

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/models"
	"app/rbac"
)

type PurchaseRow struct {
	ID                int64           `json:"id" db:"id"`
	PurchaseReference string          `json:"purchase_reference" db:"purchase_reference"`
	PurchasedByName   string          `json:"purchased_by_name" db:"purchased_by_name"`
	HotelID           int64           `json:"hotel_id" db:"hotel_id"`
	HotelName         string          `json:"hotel_name" db:"hotel_name"`
	HotelCity         string          `json:"hotel_city" db:"hotel_city"`
	RoomTypeID        int64           `json:"room_type_id" db:"room_type_id"`
	RoomTypeName      string          `json:"room_type_name" db:"room_type_name"`
	StartDate         date.Date       `json:"start_date" db:"start_date"`
	EndDate           date.Date       `json:"end_date" db:"end_date"`
	RoomsPerNight     int             `json:"rooms_per_night" db:"rooms_per_night"`
	NetRate           numeric.Decimal `json:"net_rate" db:"net_rate"`
	B2BSellingPrice   numeric.Decimal `json:"b2b_selling_price" db:"b2b_selling_price"`
	TotalNetCost      numeric.Decimal `json:"total_net_cost" db:"total_net_cost"`
	Currency          string          `json:"currency" db:"currency"`
	Status            string          `json:"status" db:"status"`
	BookingMode       string          `json:"booking_mode" db:"booking_mode"`
	RejectionReason   *string         `json:"rejection_reason" db:"rejection_reason"`
	Notes             *string         `json:"notes" db:"notes"`
	CreatedAt         time.Time       `json:"created_at" db:"created_at"`
}

type SupplyRoomOption struct {
	HotelID              int64           `json:"hotel_id" db:"hotel_id"`
	HotelName            string          `json:"hotel_name" db:"hotel_name"`
	HotelCity            string          `json:"hotel_city" db:"hotel_city"`
	HotelCountry         string          `json:"hotel_country" db:"hotel_country"`
	HotelAddress         string          `json:"hotel_address" db:"hotel_address"`
	StarRating           *int            `json:"star_rating" db:"star_rating"`
	FeaturedImageURL     *string         `json:"featured_image_url" db:"featured_image_url"`
	IsPublished          bool            `json:"is_published" db:"is_published"`
	ActivePurchasedRooms int             `json:"active_purchased_rooms" db:"active_purchased_rooms"`
	ActiveUntil          *date.Date      `json:"active_until" db:"active_until"`
	PendingCount         int             `json:"pending_count" db:"pending_count"`
	RoomTypeID           int64           `json:"room_type_id" db:"room_type_id"`
	RoomTypeName         string          `json:"room_type_name" db:"room_type_name"`
	MaxOccupancy         int             `json:"max_occupancy" db:"max_occupancy"`
	BookingMode          string          `json:"booking_mode" db:"booking_mode"`
	TotalRooms           int             `json:"total_rooms" db:"total_rooms"`
	BasePrice            numeric.Decimal `json:"base_price" db:"base_price"`
	Currency             string          `json:"currency" db:"currency"`
}

func Index(r *web.Request) *web.Response {
	restricted, allowedHotelIDs, err := rbac.AdminHotelScope(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	var purchases []PurchaseRow
	var supplyOptions []SupplyRoomOption

	if restricted && len(allowedHotelIDs) == 0 {
		purchases = []PurchaseRow{}
		supplyOptions = []SupplyRoomOption{}
	} else if restricted {
		purchases, err = db.Select[PurchaseRow](r, `
			SELECT
				ap.id, ap.purchase_reference, u.name AS purchased_by_name,
				ap.hotel_id, h.name AS hotel_name, h.city AS hotel_city,
				ap.room_type_id, rt.name AS room_type_name, rt.booking_mode,
				ap.start_date, ap.end_date, ap.rooms_per_night,
				ap.net_rate, ap.b2b_selling_price, ap.total_net_cost,
				ap.currency, ap.status, ap.rejection_reason, ap.notes, ap.created_at
			FROM allotment_purchases ap
			INNER JOIN users u ON u.id = ap.purchased_by
			INNER JOIN hotels h ON h.id = ap.hotel_id
			INNER JOIN room_types rt ON rt.id = ap.room_type_id
			WHERE ap.hotel_id IN (?)
			ORDER BY CASE WHEN ap.status = 'pending_approval' THEN 0 ELSE 1 END, ap.created_at DESC, ap.id DESC
		`, db.In(allowedHotelIDs))
		if err != nil {
			return web.Fail(err)
		}
		supplyOptions, err = db.Select[SupplyRoomOption](r, `
			SELECT
				h.id AS hotel_id, h.name AS hotel_name, h.city AS hotel_city,
				h.country AS hotel_country, h.address AS hotel_address, h.star_rating,
				COALESCE(
					NULLIF(h.featured_image_url, ''),
					(SELECT hi.image_url FROM hotel_images hi WHERE hi.hotel_id = h.id ORDER BY hi.sort_order ASC, hi.id ASC LIMIT 1)
				) AS featured_image_url,
				EXISTS (
					SELECT 1 FROM allotment_purchases ap
					WHERE ap.room_type_id = rt.id AND ap.status = 'active' AND ap.end_date >= CURRENT_DATE
				) AS is_published,
				COALESCE((
					SELECT SUM(ap.rooms_per_night) FROM allotment_purchases ap
					WHERE ap.room_type_id = rt.id AND ap.status = 'active' AND ap.end_date >= CURRENT_DATE
				), 0) AS active_purchased_rooms,
				(
					SELECT MAX(ap.end_date) FROM allotment_purchases ap
					WHERE ap.room_type_id = rt.id AND ap.status = 'active' AND ap.end_date >= CURRENT_DATE
				) AS active_until,
				(
					SELECT COUNT(*) FROM allotment_purchases ap
					WHERE ap.room_type_id = rt.id AND ap.status = 'pending_approval'
				) AS pending_count,
				rt.id AS room_type_id, rt.name AS room_type_name, rt.max_occupancy, rt.booking_mode,
				rt.total_rooms, rt.base_price, rt.currency
			FROM hotels h
			INNER JOIN room_types rt ON rt.hotel_id = h.id
			WHERE h.is_active = true AND rt.is_active = true AND h.id IN (?)
			ORDER BY is_published ASC, h.name ASC, rt.name ASC
		`, db.In(allowedHotelIDs))
		if err != nil {
			return web.Fail(err)
		}
	} else {
		purchases, err = db.Select[PurchaseRow](r, `
			SELECT
				ap.id, ap.purchase_reference, u.name AS purchased_by_name,
				ap.hotel_id, h.name AS hotel_name, h.city AS hotel_city,
				ap.room_type_id, rt.name AS room_type_name, rt.booking_mode,
				ap.start_date, ap.end_date, ap.rooms_per_night,
				ap.net_rate, ap.b2b_selling_price, ap.total_net_cost,
				ap.currency, ap.status, ap.rejection_reason, ap.notes, ap.created_at
			FROM allotment_purchases ap
			INNER JOIN users u ON u.id = ap.purchased_by
			INNER JOIN hotels h ON h.id = ap.hotel_id
			INNER JOIN room_types rt ON rt.id = ap.room_type_id
			ORDER BY CASE WHEN ap.status = 'pending_approval' THEN 0 ELSE 1 END, ap.created_at DESC, ap.id DESC
		`)
		if err != nil {
			return web.Fail(err)
		}
		supplyOptions, err = db.Select[SupplyRoomOption](r, `
			SELECT
				h.id AS hotel_id, h.name AS hotel_name, h.city AS hotel_city,
				h.country AS hotel_country, h.address AS hotel_address, h.star_rating,
				COALESCE(
					NULLIF(h.featured_image_url, ''),
					(SELECT hi.image_url FROM hotel_images hi WHERE hi.hotel_id = h.id ORDER BY hi.sort_order ASC, hi.id ASC LIMIT 1)
				) AS featured_image_url,
				EXISTS (
					SELECT 1 FROM allotment_purchases ap
					WHERE ap.room_type_id = rt.id AND ap.status = 'active' AND ap.end_date >= CURRENT_DATE
				) AS is_published,
				COALESCE((
					SELECT SUM(ap.rooms_per_night) FROM allotment_purchases ap
					WHERE ap.room_type_id = rt.id AND ap.status = 'active' AND ap.end_date >= CURRENT_DATE
				), 0) AS active_purchased_rooms,
				(
					SELECT MAX(ap.end_date) FROM allotment_purchases ap
					WHERE ap.room_type_id = rt.id AND ap.status = 'active' AND ap.end_date >= CURRENT_DATE
				) AS active_until,
				(
					SELECT COUNT(*) FROM allotment_purchases ap
					WHERE ap.room_type_id = rt.id AND ap.status = 'pending_approval'
				) AS pending_count,
				rt.id AS room_type_id, rt.name AS room_type_name, rt.max_occupancy, rt.booking_mode,
				rt.total_rooms, rt.base_price, rt.currency
			FROM hotels h
			INNER JOIN room_types rt ON rt.hotel_id = h.id
			WHERE h.is_active = true AND rt.is_active = true
			ORDER BY is_published ASC, h.name ASC, rt.name ASC
		`)
		if err != nil {
			return web.Fail(err)
		}
	}
	if purchases == nil {
		purchases = []PurchaseRow{}
	}
	if supplyOptions == nil {
		supplyOptions = []SupplyRoomOption{}
	}

	if r.WantsJSON() && r.Header.Get("X-Inertia") == "" {
		return web.JSON(map[string]any{"purchases": purchases, "supply_options": supplyOptions})
	}
	return inertia.Render("Admin/Purchases/Index", inertia.Props{
		"purchases":     purchases,
		"supplyOptions": supplyOptions,
	})
}
