package hotelierbookings

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/audit"
	"app/models"
)

type purchaseApproveErr struct{ msg string }

func (e purchaseApproveErr) Error() string { return e.msg }

func ApprovePurchase(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	po, err := model.FromRoute[models.AllotmentPurchase](r, "purchase")
	if err != nil {
		return web.Fail(err)
	}
	hotel, err := model.Query[models.Hotel]().WhereEq("hotelier_id", user.ID).Find(r, po.HotelID)
	if err != nil {
		return web.Fail(err)
	}
	rt, err := model.Query[models.RoomType]().WhereEq("hotel_id", hotel.ID).Find(r, po.RoomTypeID)
	if err != nil {
		return web.Fail(err)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		locked, err := db.SelectOne[models.AllotmentPurchase](ctx, "SELECT * FROM allotment_purchases WHERE id = ? FOR UPDATE", po.ID)
		if err != nil {
			return err
		}
		if locked.Status != models.PurchaseStatusPendingApproval {
			return purchaseApproveErr{"Only pending_approval purchase requests can be approved."}
		}

		for day := locked.StartDate; !day.After(locked.EndDate); day = day.AddDays(1) {
			existing, err := db.SelectOne[models.RoomInventory](ctx,
				"SELECT * FROM room_inventories WHERE room_type_id = ? AND date = ? FOR UPDATE",
				rt.ID, day,
			)
			if err != nil && !db.IsNotFound(err) {
				return err
			}
			if err == nil {
				newAllot := existing.PlatformAllotment + locked.RoomsPerNight
				avail := max(existing.AvailableRooms, rt.TotalRooms)
				if newAllot > avail {
					return purchaseApproveErr{fmt.Sprintf("Insufficient rooms on %s (%d remaining of %d).", day.String(), max(avail-existing.PlatformAllotment, 0), avail)}
				}
				if _, err := db.Exec(ctx, `
					UPDATE room_inventories SET available_rooms = ?, platform_allotment = ?, price = ?, b2b_price = ?, is_closed = false, updated_at = CURRENT_TIMESTAMP WHERE id = ?
				`, avail, newAllot, locked.NetRate, locked.B2BSellingPrice, existing.ID); err != nil {
					return err
				}
			} else {
				if _, err := db.Exec(ctx, `
					INSERT INTO room_inventories (room_type_id, date, available_rooms, platform_allotment, booked_allotment, price, b2b_price, is_closed, created_at, updated_at)
					VALUES (?, ?, ?, ?, 0, ?, ?, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
				`, rt.ID, day, rt.TotalRooms, locked.RoomsPerNight, locked.NetRate, locked.B2BSellingPrice); err != nil {
					return err
				}
			}
		}

		_, err = db.Exec(ctx, `
			UPDATE allotment_purchases SET status = ?, reviewed_by = ?, reviewed_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP WHERE id = ?
		`, models.PurchaseStatusActive, user.ID, locked.ID)
		return err
	})
	if err != nil {
		var pe purchaseApproveErr
		if errors.As(err, &pe) {
			return web.Invalid("status", pe.msg)
		}
		return web.Fail(err)
	}

	audit.Record(r, audit.Entry{
		HotelID: audit.Int64Ptr(hotel.ID), HotelName: audit.StrPtr(hotel.Name),
		EntityType: "allotment_purchase", EntityID: audit.Int64Ptr(po.ID),
		Action:    "allotment.purchase_approved",
		Summary:   fmt.Sprintf("Hotelier approved TripFactory purchase %s (%d rms/night of \"%s\", %s → %s) — published to Agent Portal", po.PurchaseReference, po.RoomsPerNight, rt.Name, po.StartDate.String(), po.EndDate.String()),
		OldValues: map[string]any{"status": po.Status},
		NewValues: map[string]any{"status": models.PurchaseStatusActive},
	})

	if r.WantsJSON() && r.Header.Get("X-Inertia") == "" {
		return web.JSON(map[string]any{"message": "Allotment purchase approved and published.", "status": models.PurchaseStatusActive})
	}
	inertia.Flash(r, "success", "Approved "+po.PurchaseReference+" — rooms are now live for TripFactory.")
	return web.Redirect("/hotelier/bookings")
}

func RejectPurchase(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	po, err := model.FromRoute[models.AllotmentPurchase](r, "purchase")
	if err != nil {
		return web.Fail(err)
	}
	hotel, err := model.Query[models.Hotel]().WhereEq("hotelier_id", user.ID).Find(r, po.HotelID)
	if err != nil {
		return web.Fail(err)
	}
	if po.Status != models.PurchaseStatusPendingApproval {
		return web.Invalid("status", "Only pending_approval purchase requests can be rejected.")
	}

	var form RejectForm
	if r.ContentLength > 0 {
		if bound, err := r.Bind[RejectForm](); err == nil {
			form = bound
		}
	}
	reasonText := "Declined by hotelier"
	if form.Reason != nil && strings.TrimSpace(*form.Reason) != "" {
		reasonText = strings.TrimSpace(*form.Reason)
	}

	if _, err := db.Exec(r, `
		UPDATE allotment_purchases SET status = ?, reviewed_by = ?, reviewed_at = CURRENT_TIMESTAMP, rejection_reason = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?
	`, models.PurchaseStatusRejected, user.ID, reasonText, po.ID); err != nil {
		return web.Fail(err)
	}

	audit.Record(r, audit.Entry{
		HotelID: audit.Int64Ptr(hotel.ID), HotelName: audit.StrPtr(hotel.Name),
		EntityType: "allotment_purchase", EntityID: audit.Int64Ptr(po.ID),
		Action:    "allotment.purchase_rejected",
		Summary:   fmt.Sprintf("Hotelier rejected TripFactory purchase %s (%s)", po.PurchaseReference, reasonText),
		OldValues: map[string]any{"status": po.Status},
		NewValues: map[string]any{"status": models.PurchaseStatusRejected, "rejection_reason": reasonText},
	})

	if r.WantsJSON() && r.Header.Get("X-Inertia") == "" {
		return web.JSON(map[string]any{"message": "Allotment purchase rejected.", "status": models.PurchaseStatusRejected})
	}
	inertia.Flash(r, "success", "Rejected purchase request "+po.PurchaseReference+".")
	return web.Redirect("/hotelier/bookings")
}
