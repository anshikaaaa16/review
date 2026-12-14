package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"app/models"
	"app/repositories"
)

// ConfirmationNotifier is an OCP/DIP port for sending platform-mediated confirmations
// (DB log today; SMTP email, WhatsApp, or partner webhooks plug in without modifying BookingService).
type ConfirmationNotifier interface {
	DispatchViaPlatform(ctx context.Context, bookingID int64) error
}

type CreateBookingInput struct {
	AgentID         int64
	HotelID         int64
	RoomTypeID      int64
	CheckIn         string
	CheckOut        string
	RoomsCount      int
	GuestsCount     int
	GuestName       string
	GuestEmail      string
	GuestPhone      string
	SpecialRequests *string
}

type BookingService struct {
	tx       repositories.TxRunner
	bookings repositories.BookingRepository
	inv      repositories.InventoryRepository
	supply   repositories.HotelSupplyRepository
	agents   repositories.AgentProfileRepository
	pricing  *PricingService
	notifier ConfirmationNotifier
	now      func() time.Time
}

func NewBookingService(
	tx repositories.TxRunner,
	bookings repositories.BookingRepository,
	inv repositories.InventoryRepository,
	supply repositories.HotelSupplyRepository,
	agents repositories.AgentProfileRepository,
	pricing *PricingService,
	notifier ConfirmationNotifier,
) *BookingService {
	return &BookingService{
		tx: tx, bookings: bookings, inv: inv, supply: supply,
		agents: agents, pricing: pricing, notifier: notifier,
		now: func() time.Time { return time.Now().UTC() },
	}
}

func (s *BookingService) ListForAgent(ctx context.Context, agentID int64, status, q string) ([]repositories.AgentBookingView, error) {
	rows, err := s.bookings.ListViewsForAgent(ctx, agentID)
	if err != nil {
		return nil, err
	}
	status = strings.TrimSpace(status)
	needle := strings.TrimSpace(strings.ToLower(q))

	out := make([]repositories.AgentBookingView, 0, len(rows))
	for _, b := range rows {
		if status != "" && status != "all" && b.Status != status {
			continue
		}
		if needle != "" {
			hay := strings.ToLower(b.BookingReference + " " + b.GuestName + " " + b.HotelName + " " + b.HotelCity + " " + b.RoomTypeName)
			if !strings.Contains(hay, needle) {
				continue
			}
		}
		out = append(out, b)
	}
	return out, nil
}

func (s *BookingService) ShowForAgent(ctx context.Context, agentID, bookingID int64) (*repositories.AgentBookingView, error) {
	owned, err := s.bookings.FindByIDForAgent(ctx, bookingID, agentID)
	if err != nil {
		return nil, err
	}
	if owned == nil {
		return nil, ErrNotFound
	}
	view, err := s.bookings.FindViewForAgent(ctx, agentID, owned.ID)
	if err != nil {
		return nil, err
	}
	if view == nil {
		return nil, ErrNotFound
	}
	return view, nil
}

func (s *BookingService) CancelByAgent(ctx context.Context, agentID, bookingID int64, reason *string) (*repositories.AgentBookingView, error) {
	owned, err := s.bookings.FindByIDForAgent(ctx, bookingID, agentID)
	if err != nil {
		return nil, err
	}
	if owned == nil {
		return nil, ErrNotFound
	}
	if err := s.cancelInternal(ctx, owned.ID, reason, true); err != nil {
		return nil, err
	}
	return s.bookings.FindViewForAgent(ctx, agentID, owned.ID)
}

func (s *BookingService) CancelByAdmin(ctx context.Context, bookingID int64, reason string) error {
	r := reason
	return s.cancelInternal(ctx, bookingID, &r, false)
}

func (s *BookingService) cancelInternal(ctx context.Context, bookingID int64, reason *string, strictAlreadyCancelled bool) error {
	return s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		locked, err := s.bookings.LockByID(txCtx, bookingID)
		if err != nil {
			return err
		}
		if locked == nil {
			return ErrNotFound
		}
		if locked.Status == models.BookingStatusCancelled || locked.Status == models.BookingStatusRejected {
			if strictAlreadyCancelled {
				return Invalid("status", "This booking can no longer be cancelled.")
			}
			return nil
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
		var cleanReason *string
		if reason != nil && strings.TrimSpace(*reason) != "" {
			v := strings.TrimSpace(*reason)
			cleanReason = &v
		}
		return s.bookings.MarkCancelled(txCtx, locked.ID, cleanReason)
	})
}

func (s *BookingService) generateReference() string {
	buf := make([]byte, 3)
	_, _ = rand.Read(buf)
	return fmt.Sprintf("TF-%s-%s", s.now().Format("20060102"), strings.ToUpper(hex.EncodeToString(buf)))
}
