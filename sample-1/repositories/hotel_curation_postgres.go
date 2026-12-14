package repositories

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type HotelCurationRepository interface {
	FindHotelByID(ctx context.Context, id int64) (*models.Hotel, error)
	LoadSupplierDetail(ctx context.Context, hotelID int64) (*models.HotelSupplierDetail, error)
	UpdateHotelFeatured(ctx context.Context, hotel *models.Hotel, featured bool) error
	ReplaceHotelBadges(ctx context.Context, hotelID int64, badgeIDs []int64) error
	ListHotelBadgeIDs(ctx context.Context, hotelID int64) ([]int64, error)
	UpsertSupplierDetail(ctx context.Context, hotelID int64, d models.HotelSupplierDetail) error
}

type PostgresHotelCurationRepo struct{}

func (PostgresHotelCurationRepo) FindHotelByID(ctx context.Context, id int64) (*models.Hotel, error) {
	h, err := model.Query[models.Hotel]().Find(ctx, id)
	if db.IsNotFound(err) {
		return nil, nil
	}
	return &h, err
}

func (PostgresHotelCurationRepo) LoadSupplierDetail(ctx context.Context, hotelID int64) (*models.HotelSupplierDetail, error) {
	d, err := db.SelectOne[models.HotelSupplierDetail](ctx, `
		SELECT id, hotel_id, supplier_name, supplier_contact, supplier_email, emergency_contact,
			contract_start_date, contract_end_date, internal_notes, created_at, updated_at
		FROM hotel_supplier_details WHERE hotel_id = ?
	`, hotelID)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &d, nil
}

func (PostgresHotelCurationRepo) UpdateHotelFeatured(ctx context.Context, hotel *models.Hotel, featured bool) error {
	return model.Update(ctx, hotel, db.Values{"is_featured": featured})
}

func (PostgresHotelCurationRepo) ReplaceHotelBadges(ctx context.Context, hotelID int64, badgeIDs []int64) error {
	if _, err := db.Exec(ctx, "DELETE FROM hotel_badges WHERE hotel_id = ?", hotelID); err != nil {
		return err
	}
	seen := map[int64]struct{}{}
	for _, id := range badgeIDs {
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		if _, err := db.Exec(ctx,
			"INSERT INTO hotel_badges (hotel_id, badge_id, created_at, updated_at) VALUES (?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP) ON CONFLICT (hotel_id, badge_id) DO NOTHING",
			hotelID, id,
		); err != nil {
			return err
		}
	}
	return nil
}

func (PostgresHotelCurationRepo) ListHotelBadgeIDs(ctx context.Context, hotelID int64) ([]int64, error) {
	ids, err := db.Select[int64](ctx, "SELECT badge_id FROM hotel_badges WHERE hotel_id = ? ORDER BY badge_id", hotelID)
	if ids == nil {
		ids = []int64{}
	}
	return ids, err
}

func (PostgresHotelCurationRepo) UpsertSupplierDetail(ctx context.Context, hotelID int64, m models.HotelSupplierDetail) error {
	_, err := db.Exec(ctx, `
		INSERT INTO hotel_supplier_details
		 (hotel_id, supplier_name, supplier_contact, supplier_email, emergency_contact, contract_start_date, contract_end_date, internal_notes, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		ON CONFLICT (hotel_id) DO UPDATE SET
		  supplier_name = EXCLUDED.supplier_name, supplier_contact = EXCLUDED.supplier_contact,
		  supplier_email = EXCLUDED.supplier_email, emergency_contact = EXCLUDED.emergency_contact,
		  contract_start_date = EXCLUDED.contract_start_date, contract_end_date = EXCLUDED.contract_end_date,
		  internal_notes = EXCLUDED.internal_notes, updated_at = CURRENT_TIMESTAMP
	`, hotelID, m.SupplierName, m.SupplierContact, m.SupplierEmail, m.EmergencyContact, m.ContractStartDate, m.ContractEndDate, m.InternalNotes)
	return err
}
