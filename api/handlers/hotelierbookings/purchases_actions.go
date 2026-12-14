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

func ApprovePurchase(r *web.Request) *web.Response {
	purchaseID, err := strconv.ParseInt(r.PathValue("purchase"), 10, 64)
	if err != nil || purchaseID <= 0 {
		return web.Abort(404)
	}
	po, hotel, rt, err := services.From(r).Ops.HotelierApprovePurchase(r, models.CurrentUser(r).ID, purchaseID)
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
		EntityType: "allotment_purchase", EntityID: audit.Int64Ptr(po.ID), Action: "allotment.purchase_approved",
		Summary:   fmt.Sprintf("Hotelier approved TripFactory purchase %s (%d rms/night of \"%s\", %s ? %s) - published to Agent Portal", po.PurchaseReference, po.RoomsPerNight, rt.Name, po.StartDate.String(), po.EndDate.String()),
		OldValues: map[string]any{"status": po.Status},
		NewValues: map[string]any{"status": models.PurchaseStatusActive},
	})
	if r.WantsJSON() && r.Header.Get("X-Inertia") == "" {
		return web.JSON(map[string]any{"message": "Allotment purchase approved and published.", "status": models.PurchaseStatusActive})
	}
	inertia.Flash(r, "success", "Approved "+po.PurchaseReference+" - rooms are now live for TripFactory.")
	return web.Redirect("/hotelier/bookings")
}

func RejectPurchase(r *web.Request) *web.Response {
	purchaseID, err := strconv.ParseInt(r.PathValue("purchase"), 10, 64)
	if err != nil || purchaseID <= 0 {
		return web.Abort(404)
	}
	reasonText := "Declined by hotelier"
	if r.ContentLength > 0 {
		if bound, err := r.Bind[RejectForm](); err == nil && bound.Reason != nil && strings.TrimSpace(*bound.Reason) != "" {
			reasonText = strings.TrimSpace(*bound.Reason)
		}
	}
	po, hotel, err := services.From(r).Ops.HotelierRejectPurchase(r, models.CurrentUser(r).ID, purchaseID, reasonText)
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
		EntityType: "allotment_purchase", EntityID: audit.Int64Ptr(po.ID), Action: "allotment.purchase_rejected",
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
