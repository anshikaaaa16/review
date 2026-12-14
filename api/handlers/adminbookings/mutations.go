package adminbookings

import (
	"errors"
	"fmt"
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/audit"
	"app/models"
	"app/services"
)

type UpdateMarkupForm struct {
	B2BMarkupPercent numeric.Decimal `json:"b2b_markup_percent"`
}

func (f *UpdateMarkupForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.B2BMarkupPercent, rule.Required))
}

func UpdateMarkup(r *web.Request) *web.Response {
	rtID, err := strconv.ParseInt(r.PathValue("room_type"), 10, 64)
	if err != nil || rtID <= 0 {
		return web.Abort(404)
	}
	form, err := r.Validate[UpdateMarkupForm]()
	if err != nil {
		return web.Fail(err)
	}
	rt, oldMarkup, err := services.From(r).Ops.UpdateRoomMarkup(r, models.CurrentUser(r), rtID, form.B2BMarkupPercent)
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
		HotelID:    audit.Int64Ptr(rt.HotelID),
		EntityType: "room_type",
		EntityID:   audit.Int64Ptr(rt.ID),
		Action:     "room_type.markup_updated",
		Summary:    fmt.Sprintf("Admin updated B2B markup on \"%s\" from %s%% to %s%%", rt.Name, oldMarkup, form.B2BMarkupPercent.Round(2).String()),
		OldValues:  map[string]any{"b2b_markup_percent": oldMarkup},
		NewValues:  map[string]any{"b2b_markup_percent": form.B2BMarkupPercent.Round(2).String()},
	})
	inertia.Flash(r, "success", "TripFactory B2B selling markup updated.")
	return web.Redirect("/admin/bookings")
}

func Approve(r *web.Request) *web.Response {
	bookingID, err := strconv.ParseInt(r.PathValue("booking"), 10, 64)
	if err != nil || bookingID <= 0 {
		return web.Abort(404)
	}
	booking, err := services.From(r).Ops.AdminApproveBooking(r, models.CurrentUser(r), bookingID)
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
		HotelID:    audit.Int64Ptr(booking.HotelID),
		EntityType: "booking",
		EntityID:   audit.Int64Ptr(booking.ID),
		Action:     "booking.approved",
		Summary:    fmt.Sprintf("Admin approved pending booking %s", booking.BookingReference),
		OldValues:  map[string]any{"status": booking.Status},
		NewValues:  map[string]any{"status": models.BookingStatusConfirmed},
	})
	inertia.Flash(r, "success", "Booking approved and confirmed.")
	return web.Redirect("/admin/bookings")
}

func Cancel(r *web.Request) *web.Response {
	bookingID, err := strconv.ParseInt(r.PathValue("booking"), 10, 64)
	if err != nil || bookingID <= 0 {
		return web.Abort(404)
	}
	booking, err := services.From(r).Ops.FindScopedBooking(r, models.CurrentUser(r), bookingID)
	if err != nil {
		if errors.Is(err, services.ErrNotFound) {
			return web.Abort(404)
		}
		return web.Fail(err)
	}
	if err := services.From(r).Bookings.CancelByAdmin(r, booking.ID, "Cancelled by TripFactory Admin"); err != nil {
		return web.Fail(err)
	}
	audit.Record(r, audit.Entry{
		HotelID:    audit.Int64Ptr(booking.HotelID),
		EntityType: "booking",
		EntityID:   audit.Int64Ptr(booking.ID),
		Action:     "booking.cancelled",
		Summary:    fmt.Sprintf("Admin cancelled booking %s and released allotment", booking.BookingReference),
		OldValues:  map[string]any{"status": booking.Status},
		NewValues:  map[string]any{"status": models.BookingStatusCancelled},
	})
	inertia.Flash(r, "success", "Booking cancelled and allotment released.")
	return web.Redirect("/admin/bookings")
}
