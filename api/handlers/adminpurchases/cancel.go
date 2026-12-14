package adminpurchases

import (
	"errors"
	"fmt"
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/audit"
	"app/models"
	"app/services"
)

func Cancel(r *web.Request) *web.Response {
	purchaseID, err := strconv.ParseInt(r.PathValue("purchase"), 10, 64)
	if err != nil || purchaseID <= 0 {
		return web.Abort(404)
	}
	po, err := services.From(r).Ops.FindScopedPurchase(r, models.CurrentUser(r), purchaseID)
	if err != nil {
		if errors.Is(err, services.ErrNotFound) {
			return web.Abort(404)
		}
		return web.Fail(err)
	}
	if err := services.From(r).Allotments.Cancel(r, po.ID); err != nil {
		var ve *services.ValidationError
		if errors.As(err, &ve) {
			return web.Invalid(ve.Field, ve.Message)
		}
		if errors.Is(err, services.ErrNotFound) {
			return web.Abort(404)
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
