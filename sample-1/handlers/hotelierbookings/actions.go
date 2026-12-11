package hotelierbookings

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/audit"
	"app/confirmations"
	"app/models"
)

type RejectForm struct {
	Reason *string `json:"reason"`
}

type HCNForm struct {
	HotelConfirmationNumber string `json:"hotel_confirmation_number"`
}

func SaveHCN(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	booking, err := model.FromRoute[models.Booking](r, "booking")
	if err != nil {
		return web.Fail(err)
	}
	if _, err := model.Query[models.Hotel]().WhereEq("hotelier_id", user.ID).Find(r, booking.HotelID); err != nil {
		return web.Fail(err)
	}
	form, err := r.Bind[HCNForm]()
	if err != nil {
		return web.Fail(err)
	}
	hcn := strings.TrimSpace(form.HotelConfirmationNumber)
	if hcn == "" || len(hcn) > 64 {
		return web.Invalid("hotel_confirmation_number", "Please enter a valid Hotel Confirmation Number (1–64 chars).")
	}
	if err := confirmations.RecordHCN(r, booking.ID, hcn); err != nil {
		return web.Fail(err)
	}
	if r.WantsJSON() && r.Header.Get("X-Inertia") == "" {
		return web.JSON(map[string]any{"hotel_confirmation_number": hcn, "message": "Hotel Confirmation Number recorded and relayed via TripFactory."})
	}
	inertia.Flash(r, "success", "HCN "+hcn+" saved and relayed to Travel Agent via TripFactory.")
	return web.Redirect("/hotelier/bookings")
}

func Approve(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	booking, err := model.FromRoute[models.Booking](r, "booking")
	if err != nil {
		return web.Fail(err)
	}
	hotel, err := model.Query[models.Hotel]().WhereEq("hotelier_id", user.ID).Find(r, booking.HotelID)
	if err != nil {
		return web.Fail(err)
	}
	if booking.Status != models.BookingStatusPendingApproval {
		return web.Invalid("status", "Only pending_approval bookings can be approved.")
	}
	if _, err := db.Exec(r, `
		UPDATE bookings SET status = ?, reviewed_by = ?, reviewed_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP WHERE id = ?
	`, models.BookingStatusConfirmed, user.ID, booking.ID); err != nil {
		return web.Fail(err)
	}

	audit.Record(r, audit.Entry{
		HotelID:    audit.Int64Ptr(hotel.ID),
		HotelName:  audit.StrPtr(hotel.Name),
		EntityType: "booking",
		EntityID:   audit.Int64Ptr(booking.ID),
		Action:     "booking.approved",
		Summary:    fmt.Sprintf("Approved on-request booking %s for %s (%s)", booking.BookingReference, booking.GuestName, hotel.Name),
		OldValues:  map[string]any{"status": booking.Status},
		NewValues:  map[string]any{"status": models.BookingStatusConfirmed},
	})

	if r.WantsJSON() && r.Header.Get("X-Inertia") == "" {
		return web.JSON(map[string]any{"message": "Booking approved.", "status": models.BookingStatusConfirmed})
	}
	inertia.Flash(r, "success", "Booking "+booking.BookingReference+" approved and confirmed.")
	return web.Redirect("/hotelier/bookings")
}

func Reject(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	booking, err := model.FromRoute[models.Booking](r, "booking")
	if err != nil {
		return web.Fail(err)
	}
	hotel, err := model.Query[models.Hotel]().WhereEq("hotelier_id", user.ID).Find(r, booking.HotelID)
	if err != nil {
		return web.Fail(err)
	}

	var form RejectForm
	if r.ContentLength > 0 {
		if bound, err := r.Bind[RejectForm](); err == nil {
			form = bound
		}
	}
	reasonText := "Declined by hotel partner"
	if form.Reason != nil && strings.TrimSpace(*form.Reason) != "" {
		reasonText = strings.TrimSpace(*form.Reason)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		locked, err := db.SelectOne[models.Booking](ctx, "SELECT * FROM bookings WHERE id = ? FOR UPDATE", booking.ID)
		if err != nil {
			return err
		}
		if locked.Status != models.BookingStatusPendingApproval {
			return nil
		}
		nights, err := db.Select[models.BookingNight](ctx, "SELECT * FROM booking_nights WHERE booking_id = ?", locked.ID)
		if err != nil {
			return err
		}
		for _, n := range nights {
			if _, err := db.Exec(ctx, `
				UPDATE room_inventories
				SET booked_allotment = GREATEST(0, booked_allotment - ?), updated_at = CURRENT_TIMESTAMP
				WHERE room_type_id = ? AND date = ?
			`, n.RoomsCount, n.RoomTypeID, n.Date); err != nil {
				return err
			}
		}
		_, err = db.Exec(ctx, `
			UPDATE bookings
			SET status = ?, reviewed_by = ?, reviewed_at = CURRENT_TIMESTAMP, rejection_reason = ?, updated_at = CURRENT_TIMESTAMP
			WHERE id = ?
		`, models.BookingStatusRejected, user.ID, reasonText, locked.ID)
		return err
	})
	if err != nil {
		return web.Fail(err)
	}

	audit.Record(r, audit.Entry{
		HotelID:    audit.Int64Ptr(hotel.ID),
		HotelName:  audit.StrPtr(hotel.Name),
		EntityType: "booking",
		EntityID:   audit.Int64Ptr(booking.ID),
		Action:     "booking.rejected",
		Summary:    fmt.Sprintf("Rejected on-request booking %s (%s) — allotment released", booking.BookingReference, reasonText),
		OldValues:  map[string]any{"status": booking.Status},
		NewValues:  map[string]any{"status": models.BookingStatusRejected, "rejection_reason": reasonText},
	})

	if r.WantsJSON() && r.Header.Get("X-Inertia") == "" {
		return web.JSON(map[string]any{"message": "Booking rejected and allotment released.", "status": models.BookingStatusRejected})
	}
	inertia.Flash(r, "success", "Booking "+booking.BookingReference+" rejected and allotment released.")
	return web.Redirect("/hotelier/bookings")
}
