package repositories

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type OpsPurchaseRepository interface {
	ListAdminPurchasesAndSupply(ctx context.Context, restricted bool, allowedHotelIDs []int64) ([]AdminPurchaseRow, []SupplyRoomOption, error)
	FindPurchaseByID(ctx context.Context, id int64) (*models.AllotmentPurchase, error)
	FindRoomTypeForHotel(ctx context.Context, hotelID, roomTypeID int64) (*models.RoomType, error)
	ListHotelierPurchases(ctx context.Context, hotelierID int64) ([]HotelierPurchaseRow, error)
	MarkPurchaseApproved(ctx context.Context, id, reviewerID int64) error
	MarkPurchaseRejected(ctx context.Context, id, reviewerID int64, reason string) error
}

type PostgresOpsPurchaseRepo struct{}

func (PostgresOpsPurchaseRepo) ListAdminPurchasesAndSupply(ctx context.Context, restricted bool, ids []int64) ([]AdminPurchaseRow, []SupplyRoomOption, error) {
	if restricted && len(ids) == 0 {
		return []AdminPurchaseRow{}, []SupplyRoomOption{}, nil
	}
	const pSel = `
		SELECT ap.id, ap.purchase_reference, u.name AS purchased_by_name, ap.hotel_id, h.name AS hotel_name,
			h.city AS hotel_city, ap.room_type_id, rt.name AS room_type_name, rt.booking_mode,
			ap.start_date, ap.end_date, ap.rooms_per_night, ap.net_rate, ap.b2b_selling_price,
			ap.total_net_cost, ap.currency, ap.status, ap.rejection_reason, ap.notes, ap.created_at
		FROM allotment_purchases ap
		INNER JOIN users u ON u.id = ap.purchased_by INNER JOIN hotels h ON h.id = ap.hotel_id INNER JOIN room_types rt ON rt.id = ap.room_type_id`
	const sSel = `
		SELECT h.id AS hotel_id, h.name AS hotel_name, h.city AS hotel_city, h.country AS hotel_country,
			h.address AS hotel_address, h.star_rating,
			COALESCE(NULLIF(h.featured_image_url, ''), (SELECT hi.image_url FROM hotel_images hi WHERE hi.hotel_id = h.id ORDER BY hi.sort_order ASC, hi.id ASC LIMIT 1)) AS featured_image_url,
			EXISTS (SELECT 1 FROM allotment_purchases ap WHERE ap.room_type_id = rt.id AND ap.status = 'active' AND ap.end_date >= CURRENT_DATE) AS is_published,
			COALESCE((SELECT SUM(ap.rooms_per_night) FROM allotment_purchases ap WHERE ap.room_type_id = rt.id AND ap.status = 'active' AND ap.end_date >= CURRENT_DATE), 0) AS active_purchased_rooms,
			(SELECT MAX(ap.end_date) FROM allotment_purchases ap WHERE ap.room_type_id = rt.id AND ap.status = 'active' AND ap.end_date >= CURRENT_DATE) AS active_until,
			(SELECT COUNT(*) FROM allotment_purchases ap WHERE ap.room_type_id = rt.id AND ap.status = 'pending_approval') AS pending_count,
			rt.id AS room_type_id, rt.name AS room_type_name, rt.max_occupancy, rt.booking_mode, rt.total_rooms, rt.base_price, rt.currency
		FROM hotels h INNER JOIN room_types rt ON rt.hotel_id = h.id WHERE h.is_active = true AND rt.is_active = true`

	var purchases []AdminPurchaseRow
	var supply []SupplyRoomOption
	var err error
	if restricted {
		purchases, err = db.Select[AdminPurchaseRow](ctx, pSel+" WHERE ap.hotel_id IN (?) ORDER BY CASE WHEN ap.status = 'pending_approval' THEN 0 ELSE 1 END, ap.created_at DESC, ap.id DESC", db.In(ids))
		if err == nil {
			supply, err = db.Select[SupplyRoomOption](ctx, sSel+" AND h.id IN (?) ORDER BY is_published ASC, h.name ASC, rt.name ASC", db.In(ids))
		}
	} else {
		purchases, err = db.Select[AdminPurchaseRow](ctx, pSel+" ORDER BY CASE WHEN ap.status = 'pending_approval' THEN 0 ELSE 1 END, ap.created_at DESC, ap.id DESC")
		if err == nil {
			supply, err = db.Select[SupplyRoomOption](ctx, sSel+" ORDER BY is_published ASC, h.name ASC, rt.name ASC")
		}
	}
	if err != nil {
		return nil, nil, err
	}
	if purchases == nil {
		purchases = []AdminPurchaseRow{}
	}
	if supply == nil {
		supply = []SupplyRoomOption{}
	}
	return purchases, supply, nil
}

func (PostgresOpsPurchaseRepo) FindPurchaseByID(ctx context.Context, id int64) (*models.AllotmentPurchase, error) {
	po, err := model.Query[models.AllotmentPurchase]().Find(ctx, id)
	if db.IsNotFound(err) {
		return nil, nil
	}
	return &po, err
}

func (PostgresOpsPurchaseRepo) FindRoomTypeForHotel(ctx context.Context, hotelID, roomTypeID int64) (*models.RoomType, error) {
	rt, err := model.Query[models.RoomType]().WhereEq("hotel_id", hotelID).Find(ctx, roomTypeID)
	if db.IsNotFound(err) {
		return nil, nil
	}
	return &rt, err
}

func (PostgresOpsPurchaseRepo) ListHotelierPurchases(ctx context.Context, hotelierID int64) ([]HotelierPurchaseRow, error) {
	rows, err := db.Select[HotelierPurchaseRow](ctx, `
		SELECT ap.id, ap.purchase_reference, u.name AS requested_by_name, h.name AS hotel_name,
			rt.name AS room_type_name, ap.start_date, ap.end_date, ap.rooms_per_night,
			ap.net_rate, ap.total_net_cost, ap.currency, ap.status, ap.notes, ap.rejection_reason, ap.created_at
		FROM allotment_purchases ap
		INNER JOIN users u ON u.id = ap.purchased_by INNER JOIN hotels h ON h.id = ap.hotel_id INNER JOIN room_types rt ON rt.id = ap.room_type_id
		WHERE h.hotelier_id = ?
		ORDER BY CASE WHEN ap.status = 'pending_approval' THEN 0 ELSE 1 END, ap.created_at DESC, ap.id DESC
	`, hotelierID)
	if rows == nil {
		rows = []HotelierPurchaseRow{}
	}
	return rows, err
}

func (PostgresOpsPurchaseRepo) MarkPurchaseApproved(ctx context.Context, id, reviewerID int64) error {
	_, err := db.Exec(ctx, "UPDATE allotment_purchases SET status = ?, reviewed_by = ?, reviewed_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP WHERE id = ?", models.PurchaseStatusActive, reviewerID, id)
	return err
}

func (PostgresOpsPurchaseRepo) MarkPurchaseRejected(ctx context.Context, id, reviewerID int64, reason string) error {
	_, err := db.Exec(ctx, "UPDATE allotment_purchases SET status = ?, reviewed_by = ?, reviewed_at = CURRENT_TIMESTAMP, rejection_reason = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?", models.PurchaseStatusRejected, reviewerID, reason, id)
	return err
}
