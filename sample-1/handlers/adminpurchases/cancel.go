package adminpurchases

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/audit"
	"app/models"
	"app/rbac"
)

func Cancel(r *web.Request) *web.Response {
	po, err := model.FromRoute[models.AllotmentPurchase](r, "purchase")
	if err != nil {
		return web.Fail(err)
	}
	if ok, err := rbac.CanAdminAccessHotel(r, models.CurrentUser(r), po.HotelID); err != nil {
		return web.Fail(err)
	} else if !ok {
		return web.Abort(404)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		locked, err := db.SelectOne[models.AllotmentPurchase](ctx, "SELECT * FROM allotment_purchases WHERE id = ? FOR UPDATE", po.ID)
		if err != nil {
			return err
		}
		if locked.Status == models.PurchaseStatusCancelled || locked.Status == models.PurchaseStatusRejected {
			return nil
		}
		if locked.Status == models.PurchaseStatusPendingApproval {
			_, err = db.Exec(ctx, "UPDATE allotment_purchases SET status = 'cancelled', updated_at = CURRENT_TIMESTAMP WHERE id = ?", locked.ID)
			return err
		}
		for day := locked.StartDate; !day.After(locked.EndDate); day = day.AddDays(1) {
			inv, err := db.SelectOne[models.RoomInventory](ctx,
				"SELECT * FROM room_inventories WHERE room_type_id = ? AND date = ? FOR UPDATE",
				locked.RoomTypeID, day,
			)
			if db.IsNotFound(err) {
				continue
			}
			if err != nil {
				return err
			}
			newAllot := inv.PlatformAllotment - locked.RoomsPerNight
			if newAllot < inv.BookedAllotment {
				return purchaseValErr{"purchase", fmt.Sprintf("Cannot cancel purchase — agents already booked %d room(s) on %s.", inv.BookedAllotment, day.String())}
			}
			if _, err := db.Exec(ctx, "UPDATE room_inventories SET platform_allotment = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?", max(newAllot, 0), inv.ID); err != nil {
				return err
			}
		}
		_, err = db.Exec(ctx, "UPDATE allotment_purchases SET status = 'cancelled', updated_at = CURRENT_TIMESTAMP WHERE id = ?", locked.ID)
		return err
	})
	if err != nil {
		var ve purchaseValErr
		if errors.As(err, &ve) {
			return web.Invalid(ve.field, ve.msg)
		}
		return web.Fail(err)
	}

	audit.Record(r, audit.Entry{
		HotelID:    audit.Int64Ptr(po.HotelID),
		EntityType: "allotment_purchase",
		EntityID:   audit.Int64Ptr(po.ID),
		Action:     "allotment.purchase_cancelled",
		Summary:    fmt.Sprintf("Cancelled purchase order %s and removed unbooked rooms from Agent Portal", po.PurchaseReference),
	})

	if r.WantsJSON() && r.Header.Get("X-Inertia") == "" {
		return web.JSON(map[string]string{"message": "Purchase cancelled."})
	}
	inertia.Flash(r, "success", "Purchase order cancelled and allotment removed from Agent Portal.")
	return web.Redirect("/admin/purchases")
}
