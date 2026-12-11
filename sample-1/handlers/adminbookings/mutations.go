package adminbookings

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/audit"
	"app/models"
	"app/rbac"
)

type UpdateMarkupForm struct {
	B2BMarkupPercent numeric.Decimal `json:"b2b_markup_percent"`
}

func (f *UpdateMarkupForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.B2BMarkupPercent, rule.Required))
}

func UpdateMarkup(r *web.Request) *web.Response {
	rt, err := model.FromRoute[models.RoomType](r, "room_type")
	if err != nil {
		return web.Fail(err)
	}
	if ok, err := rbac.CanAdminAccessHotel(r, models.CurrentUser(r), rt.HotelID); err != nil {
		return web.Fail(err)
	} else if !ok {
		return web.Abort(404)
	}
	form, err := r.Validate[UpdateMarkupForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.B2BMarkupPercent.Sign() < 0 || form.B2BMarkupPercent.Cmp(numeric.MustParse("200")) > 0 {
		return web.Invalid("b2b_markup_percent", "Markup must be between 0% and 200%.")
	}
	oldMarkup := rt.B2BMarkupPercent.String()
	newMarkup := form.B2BMarkupPercent.Round(2)
	err = db.Transaction(r, func(ctx context.Context) error {
		if _, err := db.Exec(ctx, "UPDATE room_types SET b2b_markup_percent = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?", newMarkup, rt.ID); err != nil {
			return err
		}
		// Keep all future/live purchased room_inventories rows in sync so Agent Portal rates update immediately.
		_, err := db.Exec(ctx, `
			UPDATE room_inventories
			SET b2b_price = ROUND(price * (1 + ? / 100.0), 2), updated_at = CURRENT_TIMESTAMP
			WHERE room_type_id = ? AND date >= CURRENT_DATE
		`, newMarkup, rt.ID)
		return err
	})
	if err != nil {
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
	user := models.CurrentUser(r)
	booking, err := model.FromRoute[models.Booking](r, "booking")
	if err != nil {
		return web.Fail(err)
	}
	if ok, err := rbac.CanAdminAccessHotel(r, user, booking.HotelID); err != nil {
		return web.Fail(err)
	} else if !ok {
		return web.Abort(404)
	}
	if booking.Status != models.BookingStatusPendingApproval {
		return web.Invalid("status", "Only pending bookings can be approved.")
	}
	if _, err := db.Exec(r, `
		UPDATE bookings SET status = ?, reviewed_by = ?, reviewed_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP WHERE id = ?
	`, models.BookingStatusConfirmed, user.ID, booking.ID); err != nil {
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
	booking, err := model.FromRoute[models.Booking](r, "booking")
	if err != nil {
		return web.Fail(err)
	}
	if ok, err := rbac.CanAdminAccessHotel(r, models.CurrentUser(r), booking.HotelID); err != nil {
		return web.Fail(err)
	} else if !ok {
		return web.Abort(404)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		locked, err := db.SelectOne[models.Booking](ctx, "SELECT * FROM bookings WHERE id = ? FOR UPDATE", booking.ID)
		if err != nil {
			return err
		}
		if locked.Status == models.BookingStatusCancelled || locked.Status == models.BookingStatusRejected {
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
			SET status = ?, cancelled_at = CURRENT_TIMESTAMP, cancellation_reason = 'Cancelled by TripFactory Admin', updated_at = CURRENT_TIMESTAMP
			WHERE id = ?
		`, models.BookingStatusCancelled, locked.ID)
		return err
	})
	if err != nil {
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
