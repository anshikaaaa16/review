package agentapi

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/models"
)

func reserveBookingTx(
	r *web.Request,
	agentID, hotelID int64,
	rt models.RoomType,
	form CreateBookingRequest,
	checkIn, checkOut date.Date,
	nightsCount int,
	agentOverride *numeric.Decimal,
) (int64, error) {
	return db.TransactionValue(r, func(ctx context.Context) (int64, error) {
		roomsDec := numeric.FromInt(int64(form.RoomsCount))
		netTotal, b2bTotal := numeric.FromInt(0), numeric.FromInt(0)
		type nightAlloc struct {
			day     date.Date
			netRate numeric.Decimal
			b2bRate numeric.Decimal
		}
		allocs := make([]nightAlloc, 0, nightsCount)

		for day := checkIn; day.Before(checkOut); day = day.AddDays(1) {
			inv, err := db.SelectOne[models.RoomInventory](ctx,
				"SELECT * FROM room_inventories WHERE room_type_id = ? AND date = ? FOR UPDATE",
				rt.ID, day,
			)
			if db.IsNotFound(err) {
				return 0, bookingValidationErr{"check_in", fmt.Sprintf("TripFactory has not purchased room allotment on %s.", day.String())}
			}
			if err != nil {
				return 0, err
			}
			if inv.IsClosed {
				return 0, bookingValidationErr{"check_in", fmt.Sprintf("Rooms are closed for sale on %s.", day.String())}
			}
			rem := inv.PlatformAllotment - inv.BookedAllotment
			if rem < form.RoomsCount {
				return 0, bookingValidationErr{"rooms_count", fmt.Sprintf("Only %d room(s) left in TripFactory allotment on %s.", max(rem, 0), day.String())}
			}

			b2bRate := ComputeB2BRate(inv.Price, inv.B2BPrice, rt.B2BMarkupPercent, agentOverride)
			netTotal = netTotal.Add(inv.Price.Mul(roomsDec))
			b2bTotal = b2bTotal.Add(b2bRate.Mul(roomsDec))
			allocs = append(allocs, nightAlloc{day: day, netRate: inv.Price, b2bRate: b2bRate})

			if _, err := db.Exec(ctx,
				"UPDATE room_inventories SET booked_allotment = booked_allotment + ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?",
				form.RoomsCount, inv.ID,
			); err != nil {
				return 0, err
			}
		}

		var specReq *string
		if form.SpecialRequests != nil && strings.TrimSpace(*form.SpecialRequests) != "" {
			s := strings.TrimSpace(*form.SpecialRequests)
			specReq = &s
		}

	// Once TripFactory owns an active approved allotment block, travel agent bookings confirm immediately.
	initialStatus := models.BookingStatusConfirmed

		id, err := db.SelectOne[int64](ctx, `
			INSERT INTO bookings (
				booking_reference, agent_id, hotel_id, room_type_id,
				check_in, check_out, nights, rooms_count, guests_count,
				guest_name, guest_email, guest_phone, special_requests,
				currency, net_total, b2b_total, status, created_at, updated_at
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
			RETURNING id
		`,
			generateBookingReference(), agentID, hotelID, rt.ID,
			checkIn, checkOut, nightsCount, form.RoomsCount, form.GuestsCount,
			strings.TrimSpace(form.GuestName), strings.TrimSpace(form.GuestEmail), strings.TrimSpace(form.GuestPhone), specReq,
			rt.Currency, netTotal.Round(2), b2bTotal.Round(2), initialStatus,
		)
		if err != nil {
			return 0, err
		}

		for _, a := range allocs {
			if _, err := db.Exec(ctx, `
				INSERT INTO booking_nights (booking_id, room_type_id, date, rooms_count, net_rate, b2b_rate, created_at, updated_at)
				VALUES (?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
			`, id, rt.ID, a.day, form.RoomsCount, a.netRate, a.b2bRate); err != nil {
				return 0, err
			}
		}
		return id, nil
	})
}

func generateBookingReference() string {
	buf := make([]byte, 3)
	_, _ = rand.Read(buf)
	return fmt.Sprintf("TF-%s-%s", time.Now().UTC().Format("20060102"), strings.ToUpper(hex.EncodeToString(buf)))
}
