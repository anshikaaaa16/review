package services

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/models"
	"app/repositories"
)

func (s *BookingService) Create(ctx context.Context, in CreateBookingInput) (*repositories.AgentBookingView, error) {
	checkIn, checkOut, nightsCount, dateErr := s.pricing.ParseStayDates(in.CheckIn, in.CheckOut)
	if dateErr != "" {
		return nil, Invalid("check_in", dateErr)
	}
	today := date.Of(s.now())
	if checkIn.Before(today) {
		return nil, Invalid("check_in", "Check-in date cannot be in the past.")
	}

	profile, err := s.agents.FindByUserID(ctx, in.AgentID)
	if err != nil {
		return nil, err
	}
	if profile != nil && !profile.IsActive {
		return nil, ErrForbidden
	}
	var agentMarkup *numeric.Decimal
	if profile != nil {
		agentMarkup = profile.MarkupOverridePercent
	}

	hotel, err := s.supply.FindActiveHotel(ctx, in.HotelID)
	if err != nil {
		return nil, err
	}
	if hotel == nil {
		return nil, Invalid("hotel_id", "Selected hotel is not available for B2B bookings.")
	}
	if hotel.MinBookingDays > 1 && nightsCount < hotel.MinBookingDays {
		return nil, Invalid("check_out", fmt.Sprintf("Minimum stay for this hotel is %d nights.", hotel.MinBookingDays))
	}
	if hotel.BookingCutoffDays > 0 && today.DaysUntil(checkIn) < hotel.BookingCutoffDays {
		return nil, Invalid("check_in", fmt.Sprintf("This hotel requires booking at least %d days in advance.", hotel.BookingCutoffDays))
	}

	rt, err := s.supply.FindActiveRoomType(ctx, hotel.ID, in.RoomTypeID)
	if err != nil {
		return nil, err
	}
	if rt == nil {
		return nil, Invalid("room_type_id", "Selected room type is not active for this hotel.")
	}
	purchased, err := s.supply.HasActiveAllotmentPurchase(ctx, rt.ID)
	if err != nil {
		return nil, err
	}
	if !purchased {
		return nil, Invalid("room_type_id", "This room category is not available in TripFactory's purchased allotment yet.")
	}
	if in.GuestsCount > rt.MaxOccupancy*in.RoomsCount {
		return nil, Invalid("guests_count", fmt.Sprintf("Selected %d room(s) support at most %d guests.", in.RoomsCount, rt.MaxOccupancy*in.RoomsCount))
	}

	var bookingID int64
	if err := s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		roomsDec := numeric.FromInt(int64(in.RoomsCount))
		netTotal, b2bTotal := numeric.FromInt(0), numeric.FromInt(0)
		nightRecs := make([]repositories.NewBookingNightRecord, 0, nightsCount)

		for day := checkIn; day.Before(checkOut); day = day.AddDays(1) {
			inv, err := s.inv.LockByRoomTypeAndDate(txCtx, rt.ID, day)
			if err != nil {
				return err
			}
			if inv == nil {
				return Invalid("check_in", fmt.Sprintf("TripFactory has not purchased room allotment on %s.", day.String()))
			}
			if inv.IsClosed {
				return Invalid("check_in", fmt.Sprintf("Rooms are closed for sale on %s.", day.String()))
			}
			rem := inv.PlatformAllotment - inv.BookedAllotment
			if rem < in.RoomsCount {
				return Invalid("rooms_count", fmt.Sprintf("Only %d room(s) left in TripFactory allotment on %s.", max(rem, 0), day.String()))
			}

			b2bRate := s.pricing.ComputeB2BRate(inv.Price, inv.B2BPrice, rt.B2BMarkupPercent, agentMarkup)
			netTotal = netTotal.Add(inv.Price.Mul(roomsDec))
			b2bTotal = b2bTotal.Add(b2bRate.Mul(roomsDec))
			nightRecs = append(nightRecs, repositories.NewBookingNightRecord{
				RoomTypeID: rt.ID, Date: day, RoomsCount: in.RoomsCount, NetRate: inv.Price, B2BRate: b2bRate,
			})
			if err := s.inv.IncrementBooked(txCtx, inv.ID, in.RoomsCount); err != nil {
				return err
			}
		}

		var specReq *string
		if in.SpecialRequests != nil && strings.TrimSpace(*in.SpecialRequests) != "" {
			v := strings.TrimSpace(*in.SpecialRequests)
			specReq = &v
		}

		id, err := s.bookings.Create(txCtx, repositories.NewBookingRecord{
			BookingReference: s.generateReference(),
			AgentID:          in.AgentID,
			HotelID:          hotel.ID,
			RoomTypeID:       rt.ID,
			CheckIn:          checkIn,
			CheckOut:         checkOut,
			Nights:           nightsCount,
			RoomsCount:       in.RoomsCount,
			GuestsCount:      in.GuestsCount,
			GuestName:        strings.TrimSpace(in.GuestName),
			GuestEmail:       strings.TrimSpace(in.GuestEmail),
			GuestPhone:       strings.TrimSpace(in.GuestPhone),
			SpecialRequests:  specReq,
			Currency:         rt.Currency,
			NetTotal:         netTotal.Round(2),
			B2BTotal:         b2bTotal.Round(2),
			Status:           models.BookingStatusConfirmed,
		}, nightRecs)
		if err != nil {
			return err
		}
		bookingID = id
		return nil
	}); err != nil {
		return nil, err
	}

	if s.notifier != nil {
		_ = s.notifier.DispatchViaPlatform(ctx, bookingID)
	}
	return s.bookings.FindViewForAgent(ctx, in.AgentID, bookingID)
}
