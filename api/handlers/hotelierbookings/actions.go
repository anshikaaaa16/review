package hotelierbookings

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/audit"
	"app/models"
	"app/services"
)

type RejectForm struct {
	Reason *string `json:"reason"`
}

type HCNForm struct {
	HotelConfirmationNumber string `json:"hotel_confirmation_number"`
}

func SaveHCN(r *web.Request) *web.Response {
	bookingID, err := strconv.ParseInt(r.PathValue("booking"), 10, 64)
	if err != nil || bookingID <= 0 {
		return web.Abort(404)
	}
	form, err := r.Bind[HCNForm]()
	if err != nil {
		return web.Fail(err)
	}
	hcn, err := services.From(r).Ops.HotelierSaveHCN(r, models.CurrentUser(r).ID, bookingID, form.HotelConfirmationNumber)
	if err != nil {
		if errors.Is(err, services.ErrNotFound) {
			return web.Abort(404)
		}
		var ve *services.ValidationError
		if errors.As(err, &ve) {
			return web.Invalid(ve.Field, ve.Message)
		}
		return web.Fail(err)
	}
	if r.WantsJSON() && r.Header.Get("X-Inertia") == "" {
		return web.JSON(map[string]any{"hotel_confirmation_number": hcn, "message": "Hotel Confirmation Number recorded and relayed via TripFactory."})
	}
	inertia.Flash(r, "success", "HCN "+hcn+" saved and relayed to Travel Agent via TripFactory.")
	return web.Redirect("/hotelier/bookings")
}

func Approve(r *web.Request) *web.Response {
	bookingID, err := strconv.ParseInt(r.PathValue("booking"), 10, 64)
	if err != nil || bookingID <= 0 {
		return web.Abort(404)
	}
	booking, hotel, err := services.From(r).Ops.HotelierApproveBooking(r, models.CurrentUser(r).ID, bookingID)
	if err != nil {
		if errors.Is(err, services.ErrNotFound) {
			return web.Abort(404)
		}
		var ve *services.ValidationError
		if errors.As(err, &ve) {
			return web.Invalid(ve.Field, ve.Message)
		}
		return web.Fail(err)
	}
	audit.Record(r, audit.Entry{
		HotelID: audit.Int64Ptr(hotel.ID), HotelName: audit.StrPtr(hotel.Name),
		EntityType: "booking", EntityID: audit.Int64Ptr(booking.ID), Action: "booking.approved",
		Summary:   fmt.Sprintf("Approved on-request booking %s for %s (%s)", booking.BookingReference, booking.GuestName, hotel.Name),
		OldValues: map[string]any{"status": booking.Status},
		NewValues: map[string]any{"status": models.BookingStatusConfirmed},
	})
	if r.WantsJSON() && r.Header.Get("X-Inertia") == "" {
		return web.JSON(map[string]any{"message": "Booking approved.", "status": models.BookingStatusConfirmed})
	}
	inertia.Flash(r, "success", "Booking "+booking.BookingReference+" approved and confirmed.")
	return web.Redirect("/hotelier/bookings")
}

func Reject(r *web.Request) *web.Response {
	bookingID, err := strconv.ParseInt(r.PathValue("booking"), 10, 64)
	if err != nil || bookingID <= 0 {
		return web.Abort(404)
	}
	reasonText := "Declined by hotel partner"
	if r.ContentLength > 0 {
		if bound, err := r.Bind[RejectForm](); err == nil && bound.Reason != nil && strings.TrimSpace(*bound.Reason) != "" {
			reasonText = strings.TrimSpace(*bound.Reason)
		}
	}
	booking, hotel, err := services.From(r).Ops.HotelierRejectBooking(r, models.CurrentUser(r).ID, bookingID, reasonText)
	if err != nil {
		if errors.Is(err, services.ErrNotFound) {
			return web.Abort(404)
		}
		return web.Fail(err)
	}
	audit.Record(r, audit.Entry{
		HotelID: audit.Int64Ptr(hotel.ID), HotelName: audit.StrPtr(hotel.Name),
		EntityType: "booking", EntityID: audit.Int64Ptr(booking.ID), Action: "booking.rejected",
		Summary:   fmt.Sprintf("Rejected on-request booking %s (%s) - allotment released", booking.BookingReference, reasonText),
		OldValues: map[string]any{"status": booking.Status},
		NewValues: map[string]any{"status": models.BookingStatusRejected, "rejection_reason": reasonText},
	})
	if r.WantsJSON() && r.Header.Get("X-Inertia") == "" {
		return web.JSON(map[string]any{"message": "Booking rejected and allotment released.", "status": models.BookingStatusRejected})
	}
	inertia.Flash(r, "success", "Booking "+booking.BookingReference+" rejected and allotment released.")
	return web.Redirect("/hotelier/bookings")
}
