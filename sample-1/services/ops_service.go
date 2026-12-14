package services

import (
	"context"

	"go.laravel.com/numeric"

	"app/models"
	"app/rbac"
	"app/repositories"
)

type OpsService struct {
	tx        repositories.TxRunner
	opsB      repositories.OpsBookingRepository
	opsP      repositories.OpsPurchaseRepository
	bookings  repositories.BookingRepository
	purchases repositories.AllotmentPurchaseRepository
	inv       repositories.InventoryRepository
}

func NewOpsService(
	tx repositories.TxRunner,
	opsB repositories.OpsBookingRepository,
	opsP repositories.OpsPurchaseRepository,
	bookings repositories.BookingRepository,
	purchases repositories.AllotmentPurchaseRepository,
	inv repositories.InventoryRepository,
) *OpsService {
	return &OpsService{tx: tx, opsB: opsB, opsP: opsP, bookings: bookings, purchases: purchases, inv: inv}
}

func (s *OpsService) AdminBookingsIndex(ctx context.Context, user *models.User) ([]repositories.AdminBookingRow, []repositories.RoomMarkupRow, []models.BookingConfirmation, error) {
	restricted, ids, err := rbac.AdminHotelScope(ctx, user)
	if err != nil {
		return nil, nil, nil, err
	}
	return s.opsB.ListAdminBookings(ctx, restricted, ids)
}

func (s *OpsService) UpdateRoomMarkup(ctx context.Context, user *models.User, roomTypeID int64, markup numeric.Decimal) (*models.RoomType, string, error) {
	rt, err := s.opsB.FindRoomTypeByID(ctx, roomTypeID)
	if err != nil {
		return nil, "", err
	}
	if rt == nil {
		return nil, "", ErrNotFound
	}
	if ok, err := rbac.CanAdminAccessHotel(ctx, user, rt.HotelID); err != nil {
		return nil, "", err
	} else if !ok {
		return nil, "", ErrNotFound
	}
	if markup.Sign() < 0 || markup.Cmp(numeric.MustParse("200")) > 0 {
		return nil, "", &ValidationError{Field: "b2b_markup_percent", Message: "Markup must be between 0% and 200%."}
	}
	oldMarkup := rt.B2BMarkupPercent.String()
	newMarkup := markup.Round(2)
	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		return s.opsB.UpdateRoomMarkupAndFutureRates(txCtx, rt.ID, newMarkup)
	})
	return rt, oldMarkup, err
}

func (s *OpsService) FindScopedBooking(ctx context.Context, user *models.User, bookingID int64) (*models.Booking, error) {
	b, err := s.opsB.FindBookingByID(ctx, bookingID)
	if err != nil {
		return nil, err
	}
	if b == nil {
		return nil, ErrNotFound
	}
	if ok, err := rbac.CanAdminAccessHotel(ctx, user, b.HotelID); err != nil {
		return nil, err
	} else if !ok {
		return nil, ErrNotFound
	}
	return b, nil
}

func (s *OpsService) AdminApproveBooking(ctx context.Context, user *models.User, bookingID int64) (*models.Booking, error) {
	b, err := s.FindScopedBooking(ctx, user, bookingID)
	if err != nil {
		return nil, err
	}
	if b.Status != models.BookingStatusPendingApproval {
		return nil, &ValidationError{Field: "status", Message: "Only pending bookings can be approved."}
	}
	return b, s.opsB.ApproveBooking(ctx, b.ID, user.ID)
}

func (s *OpsService) AdminPurchasesIndex(ctx context.Context, user *models.User) ([]repositories.AdminPurchaseRow, []repositories.SupplyRoomOption, error) {
	restricted, ids, err := rbac.AdminHotelScope(ctx, user)
	if err != nil {
		return nil, nil, err
	}
	return s.opsP.ListAdminPurchasesAndSupply(ctx, restricted, ids)
}

func (s *OpsService) FindScopedPurchase(ctx context.Context, user *models.User, purchaseID int64) (*models.AllotmentPurchase, error) {
	po, err := s.opsP.FindPurchaseByID(ctx, purchaseID)
	if err != nil {
		return nil, err
	}
	if po == nil {
		return nil, ErrNotFound
	}
	if ok, err := rbac.CanAdminAccessHotel(ctx, user, po.HotelID); err != nil {
		return nil, err
	} else if !ok {
		return nil, ErrNotFound
	}
	return po, nil
}
