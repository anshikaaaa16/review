package services

import (
	"context"
	"fmt"
	"strings"

	"app/confirmations"
	"app/models"
	"app/repositories"
)

func (s *OpsService) HotelierBookingsIndex(ctx context.Context, hotelierID int64) ([]repositories.HotelierBookingRow, []repositories.HotelierPurchaseRow, error) {
	bookings, err := s.opsB.ListHotelierBookings(ctx, hotelierID)
	if err != nil {
		return nil, nil, err
	}
	purchases, err := s.opsP.ListHotelierPurchases(ctx, hotelierID)
	return bookings, purchases, err
}

func (s *OpsService) HotelierSaveHCN(ctx context.Context, hotelierID, bookingID int64, rawHCN string) (string, error) {
	b, err := s.opsB.FindBookingByID(ctx, bookingID)
	if err != nil || b == nil {
		if err == nil {
			err = ErrNotFound
		}
		return "", err
	}
	if h, err := s.opsB.FindHotelOwnedBy(ctx, b.HotelID, hotelierID); err != nil || h == nil {
		if err == nil {
			err = ErrNotFound
		}
		return "", err
	}
	hcn := strings.TrimSpace(rawHCN)
	if hcn == "" || len(hcn) > 64 {
		return "", &ValidationError{Field: "hotel_confirmation_number", Message: "Please enter a valid Hotel Confirmation Number (1–64 chars)."}
	}
	return hcn, confirmations.RecordHCN(ctx, b.ID, hcn)
}

func (s *OpsService) HotelierApproveBooking(ctx context.Context, hotelierID, bookingID int64) (*models.Booking, *models.Hotel, error) {
	b, err := s.opsB.FindBookingByID(ctx, bookingID)
	if err != nil || b == nil {
		if err == nil {
			err = ErrNotFound
		}
		return nil, nil, err
	}
	h, err := s.opsB.FindHotelOwnedBy(ctx, b.HotelID, hotelierID)
	if err != nil || h == nil {
		if err == nil {
			err = ErrNotFound
		}
		return nil, nil, err
	}
	if b.Status != models.BookingStatusPendingApproval {
		return nil, nil, &ValidationError{Field: "status", Message: "Only pending_approval bookings can be approved."}
	}
	return b, h, s.opsB.ApproveBooking(ctx, b.ID, hotelierID)
}

func (s *OpsService) HotelierRejectBooking(ctx context.Context, hotelierID, bookingID int64, reason string) (*models.Booking, *models.Hotel, error) {
	b, err := s.opsB.FindBookingByID(ctx, bookingID)
	if err != nil || b == nil {
		if err == nil {
			err = ErrNotFound
		}
		return nil, nil, err
	}
	h, err := s.opsB.FindHotelOwnedBy(ctx, b.HotelID, hotelierID)
	if err != nil || h == nil {
		if err == nil {
			err = ErrNotFound
		}
		return nil, nil, err
	}
	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		locked, err := s.bookings.LockByID(txCtx, b.ID)
		if err != nil || locked == nil || locked.Status != models.BookingStatusPendingApproval {
			return err
		}
		nights, err := s.bookings.FindNights(txCtx, locked.ID)
		if err != nil {
			return err
		}
		for _, n := range nights {
			if err := s.inv.DecrementBooked(txCtx, n.RoomTypeID, n.Date, n.RoomsCount); err != nil {
				return err
			}
		}
		return s.opsB.MarkBookingRejected(txCtx, locked.ID, hotelierID, reason)
	})
	return b, h, err
}

func (s *OpsService) HotelierApprovePurchase(ctx context.Context, hotelierID, purchaseID int64) (*models.AllotmentPurchase, *models.Hotel, *models.RoomType, error) {
	po, err := s.opsP.FindPurchaseByID(ctx, purchaseID)
	if err != nil || po == nil {
		if err == nil {
			err = ErrNotFound
		}
		return nil, nil, nil, err
	}
	h, err := s.opsB.FindHotelOwnedBy(ctx, po.HotelID, hotelierID)
	if err != nil || h == nil {
		if err == nil {
			err = ErrNotFound
		}
		return nil, nil, nil, err
	}
	rt, err := s.opsP.FindRoomTypeForHotel(ctx, h.ID, po.RoomTypeID)
	if err != nil || rt == nil {
		if err == nil {
			err = ErrNotFound
		}
		return nil, nil, nil, err
	}
	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		locked, err := s.purchases.LockByID(txCtx, po.ID)
		if err != nil || locked == nil {
			return err
		}
		if locked.Status != models.PurchaseStatusPendingApproval {
			return &ValidationError{Field: "status", Message: "Only pending_approval purchase requests can be approved."}
		}
		for day := locked.StartDate; !day.After(locked.EndDate); day = day.AddDays(1) {
			existing, err := s.inv.LockByRoomTypeAndDate(txCtx, rt.ID, day)
			if err != nil {
				return err
			}
			newAllot, avail := locked.RoomsPerNight, rt.TotalRooms
			if existing != nil {
				newAllot = existing.PlatformAllotment + locked.RoomsPerNight
				avail = max(existing.AvailableRooms, rt.TotalRooms)
				if newAllot > avail {
					return &ValidationError{Field: "status", Message: fmt.Sprintf("Insufficient rooms on %s (%d remaining of %d).", day.String(), max(avail-existing.PlatformAllotment, 0), avail)}
				}
			}
			if err := s.inv.UpsertPurchasedDay(txCtx, rt.ID, day, avail, newAllot, locked.NetRate, locked.B2BSellingPrice); err != nil {
				return err
			}
		}
		return s.opsP.MarkPurchaseApproved(txCtx, locked.ID, hotelierID)
	})
	return po, h, rt, err
}

func (s *OpsService) HotelierRejectPurchase(ctx context.Context, hotelierID, purchaseID int64, reason string) (*models.AllotmentPurchase, *models.Hotel, error) {
	po, err := s.opsP.FindPurchaseByID(ctx, purchaseID)
	if err != nil || po == nil {
		if err == nil {
			err = ErrNotFound
		}
		return nil, nil, err
	}
	h, err := s.opsB.FindHotelOwnedBy(ctx, po.HotelID, hotelierID)
	if err != nil || h == nil {
		if err == nil {
			err = ErrNotFound
		}
		return nil, nil, err
	}
	if po.Status != models.PurchaseStatusPendingApproval {
		return nil, nil, &ValidationError{Field: "status", Message: "Only pending_approval purchase requests can be rejected."}
	}
	return po, h, s.opsP.MarkPurchaseRejected(ctx, po.ID, hotelierID, reason)
}
