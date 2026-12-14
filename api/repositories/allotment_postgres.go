package repositories

import (
	"context"

	"go.laravel.com/db"

	"app/models"
)

type PostgresAllotmentPurchaseRepo struct{}

func (PostgresAllotmentPurchaseRepo) Create(ctx context.Context, rec NewAllotmentPurchaseRecord) (int64, error) {
	return db.SelectOne[int64](ctx, `
		INSERT INTO allotment_purchases (
			purchase_reference, purchased_by, hotel_id, room_type_id,
			start_date, end_date, rooms_per_night, net_rate, b2b_selling_price,
			total_net_cost, currency, status, notes, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		RETURNING id
	`, rec.PurchaseReference, rec.PurchasedBy, rec.HotelID, rec.RoomTypeID,
		rec.StartDate, rec.EndDate, rec.RoomsPerNight,
		rec.NetRate.Round(2), rec.B2BSellingPrice.Round(2), rec.TotalNetCost,
		rec.Currency, rec.Status, rec.Notes)
}

func (PostgresAllotmentPurchaseRepo) LockByID(ctx context.Context, purchaseID int64) (*models.AllotmentPurchase, error) {
	po, err := db.SelectOne[models.AllotmentPurchase](ctx, "SELECT * FROM allotment_purchases WHERE id = ? FOR UPDATE", purchaseID)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &po, nil
}

func (PostgresAllotmentPurchaseRepo) MarkStatus(ctx context.Context, purchaseID int64, status string) error {
	_, err := db.Exec(ctx, "UPDATE allotment_purchases SET status = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?", status, purchaseID)
	return err
}
