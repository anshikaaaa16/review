package services

import (
	"context"

	"go.laravel.com/date"

	"app/models"
	"app/rbac"
	"app/repositories"
)

type HotelCurationService struct {
	tx       repositories.TxRunner
	curation repositories.HotelCurationRepository
}

func NewHotelCurationService(tx repositories.TxRunner, curation repositories.HotelCurationRepository) *HotelCurationService {
	return &HotelCurationService{tx: tx, curation: curation}
}

func (s *HotelCurationService) ShowSupplier(ctx context.Context, user *models.User, hotelID int64) (int64, *models.HotelSupplierDetail, error) {
	hotel, err := s.curation.FindHotelByID(ctx, hotelID)
	if err != nil || hotel == nil {
		if err == nil {
			err = ErrNotFound
		}
		return 0, nil, err
	}
	if ok, err := rbac.CanAdminAccessHotel(ctx, user, hotel.ID); err != nil {
		return 0, nil, err
	} else if !ok {
		return 0, nil, ErrNotFound
	}
	d, err := s.curation.LoadSupplierDetail(ctx, hotel.ID)
	return hotel.ID, d, err
}

type UpdateCurationInput struct {
	SetFeatured       bool
	IsFeatured        bool
	SetBadges         bool
	BadgeIDs          []int64
	HasSupplier       bool
	SetSupplierName   bool
	SupplierName      *string
	SetSupplierPhone  bool
	SupplierContact   *string
	SetSupplierEmail  bool
	SupplierEmail     *string
	SetEmergency      bool
	EmergencyContact  *string
	SetContractStart  bool
	ContractStartDate *date.Date
	SetContractEnd    bool
	ContractEndDate   *date.Date
	SetNotes          bool
	InternalNotes     *string
}

func (s *HotelCurationService) UpdateCuration(ctx context.Context, user *models.User, hotelID int64, in UpdateCurationInput) (*models.Hotel, []int64, *models.HotelSupplierDetail, error) {
	hotel, err := s.curation.FindHotelByID(ctx, hotelID)
	if err != nil || hotel == nil {
		if err == nil {
			err = ErrNotFound
		}
		return nil, nil, nil, err
	}
	if ok, err := rbac.CanAdminAccessHotel(ctx, user, hotel.ID); err != nil {
		return nil, nil, nil, err
	} else if !ok {
		return nil, nil, nil, ErrNotFound
	}
	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if in.SetFeatured {
			if err := s.curation.UpdateHotelFeatured(txCtx, hotel, in.IsFeatured); err != nil {
				return err
			}
		}
		if in.SetBadges {
			if err := s.curation.ReplaceHotelBadges(txCtx, hotel.ID, in.BadgeIDs); err != nil {
				return err
			}
		}
		if in.HasSupplier {
			existing, err := s.curation.LoadSupplierDetail(txCtx, hotel.ID)
			if err != nil {
				return err
			}
			var m models.HotelSupplierDetail
			if existing != nil {
				m = *existing
			}
			if in.SetSupplierName {
				m.SupplierName = in.SupplierName
			}
			if in.SetSupplierPhone {
				m.SupplierContact = in.SupplierContact
			}
			if in.SetSupplierEmail {
				m.SupplierEmail = in.SupplierEmail
			}
			if in.SetEmergency {
				m.EmergencyContact = in.EmergencyContact
			}
			if in.SetContractStart {
				m.ContractStartDate = in.ContractStartDate
			}
			if in.SetContractEnd {
				m.ContractEndDate = in.ContractEndDate
			}
			if in.SetNotes {
				m.InternalNotes = in.InternalNotes
			}
			if err := s.curation.UpsertSupplierDetail(txCtx, hotel.ID, m); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, nil, nil, err
	}
	badges, err := s.curation.ListHotelBadgeIDs(ctx, hotel.ID)
	if err != nil {
		return nil, nil, nil, err
	}
	supplier, err := s.curation.LoadSupplierDetail(ctx, hotel.ID)
	return hotel, badges, supplier, err
}
