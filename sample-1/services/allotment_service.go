package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/models"
	"app/repositories"
)

type PurchaseAllotmentInput struct {
	AdminID         int64
	HotelID         int64
	RoomTypeID      int64
	StartDate       date.Date
	EndDate         date.Date
	RoomsPerNight   int
	NetRate         numeric.Decimal
	B2BSellingPrice numeric.Decimal
	Notes           *string
}

type PurchaseAllotmentResult struct {
	ID                int64
	PurchaseReference string
	Status            string
	HotelName         string
	RoomTypeName      string
	NeedsApproval     bool
}

type AllotmentService struct {
	tx        repositories.TxRunner
	purchases repositories.AllotmentPurchaseRepository
	inv       repositories.InventoryRepository
	supply    repositories.HotelSupplyRepository
	now       func() time.Time
}

func NewAllotmentService(
	tx repositories.TxRunner,
	purchases repositories.AllotmentPurchaseRepository,
	inv repositories.InventoryRepository,
	supply repositories.HotelSupplyRepository,
) *AllotmentService {
	return &AllotmentService{
		tx: tx, purchases: purchases, inv: inv, supply: supply,
		now: func() time.Time { return time.Now().UTC() },
	}
}

func (s *AllotmentService) Purchase(ctx context.Context, in PurchaseAllotmentInput) (*PurchaseAllotmentResult, error) {
	today := date.Of(s.now())
	if in.StartDate.Before(today) {
		return nil, Invalid("start_date", "Start date cannot be in the past.")
	}
	if in.EndDate.Before(in.StartDate) {
		return nil, Invalid("end_date", "End date must be on or after start date.")
	}
	days := in.StartDate.DaysUntil(in.EndDate) + 1
	if days > 180 {
		return nil, Invalid("end_date", "Maximum 180 days per allotment block.")
	}
	if in.NetRate.Sign() <= 0 || in.B2BSellingPrice.Sign() <= 0 {
		return nil, Invalid("net_rate", "Rates must be greater than 0.")
	}

	hotel, err := s.supply.FindActiveHotel(ctx, in.HotelID)
	if err != nil {
		return nil, err
	}
	if hotel == nil {
		return nil, Invalid("hotel_id", "Selected hotel is not active.")
	}
	rt, err := s.supply.FindActiveRoomType(ctx, hotel.ID, in.RoomTypeID)
	if err != nil {
		return nil, err
	}
	if rt == nil {
		return nil, Invalid("room_type_id", "Invalid room type for selected hotel.")
	}
	if in.RoomsPerNight > rt.TotalRooms {
		return nil, Invalid("rooms_per_night", fmt.Sprintf("Cannot buy more than hotel's %d total rooms.", rt.TotalRooms))
	}

	ref := s.generatePORef()
	totalCost := in.NetRate.Mul(numeric.FromInt(int64(in.RoomsPerNight * days))).Round(2)
	var notes *string
	if in.Notes != nil && strings.TrimSpace(*in.Notes) != "" {
		v := strings.TrimSpace(*in.Notes)
		notes = &v
	}

	needsApproval := rt.BookingMode == models.BookingModeApprovalRequired
	status := models.PurchaseStatusActive
	if needsApproval {
		status = models.PurchaseStatusPendingApproval
	}

	var purchaseID int64
	if err := s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if !needsApproval {
			for day := in.StartDate; !day.After(in.EndDate); day = day.AddDays(1) {
				existing, err := s.inv.LockByRoomTypeAndDate(txCtx, rt.ID, day)
				if err != nil {
					return err
				}
				avail, newAllot := rt.TotalRooms, in.RoomsPerNight
				if existing != nil {
					avail = max(existing.AvailableRooms, rt.TotalRooms)
					newAllot = existing.PlatformAllotment + in.RoomsPerNight
					if newAllot > avail {
						return Invalid("rooms_per_night", fmt.Sprintf("On %s, only %d unpurchased rooms remain.", day.String(), max(avail-existing.PlatformAllotment, 0)))
					}
				}
				if err := s.inv.UpsertPurchasedDay(txCtx, rt.ID, day, avail, newAllot, in.NetRate, in.B2BSellingPrice); err != nil {
					return err
				}
			}
		}
		id, err := s.purchases.Create(txCtx, repositories.NewAllotmentPurchaseRecord{
			PurchaseReference: ref, PurchasedBy: in.AdminID, HotelID: hotel.ID, RoomTypeID: rt.ID,
			StartDate: in.StartDate, EndDate: in.EndDate, RoomsPerNight: in.RoomsPerNight,
			NetRate: in.NetRate.Round(2), B2BSellingPrice: in.B2BSellingPrice.Round(2),
			TotalNetCost: totalCost, Currency: rt.Currency, Status: status, Notes: notes,
		})
		if err != nil {
			return err
		}
		purchaseID = id
		return nil
	}); err != nil {
		return nil, err
	}

	return &PurchaseAllotmentResult{
		ID: purchaseID, PurchaseReference: ref, Status: status,
		HotelName: hotel.Name, RoomTypeName: rt.Name, NeedsApproval: needsApproval,
	}, nil
}

func (s *AllotmentService) Cancel(ctx context.Context, purchaseID int64) error {
	return s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		locked, err := s.purchases.LockByID(txCtx, purchaseID)
		if err != nil {
			return err
		}
		if locked == nil {
			return ErrNotFound
		}
		if locked.Status == models.PurchaseStatusCancelled || locked.Status == models.PurchaseStatusRejected {
			return nil
		}
		if locked.Status == models.PurchaseStatusPendingApproval {
			return s.purchases.MarkStatus(txCtx, locked.ID, models.PurchaseStatusCancelled)
		}
		for day := locked.StartDate; !day.After(locked.EndDate); day = day.AddDays(1) {
			inv, err := s.inv.LockByRoomTypeAndDate(txCtx, locked.RoomTypeID, day)
			if err != nil {
				return err
			}
			if inv == nil {
				continue
			}
			newAllot := inv.PlatformAllotment - locked.RoomsPerNight
			if newAllot < inv.BookedAllotment {
				return Invalid("purchase", fmt.Sprintf("Cannot cancel purchase — agents already booked %d room(s) on %s.", inv.BookedAllotment, day.String()))
			}
			if err := s.inv.SetPlatformAllotment(txCtx, inv.ID, newAllot); err != nil {
				return err
			}
		}
		return s.purchases.MarkStatus(txCtx, locked.ID, models.PurchaseStatusCancelled)
	})
}

func (s *AllotmentService) generatePORef() string {
	buf := make([]byte, 3)
	_, _ = rand.Read(buf)
	return fmt.Sprintf("PO-%s-%s", s.now().Format("20060102"), strings.ToUpper(hex.EncodeToString(buf)))
}
