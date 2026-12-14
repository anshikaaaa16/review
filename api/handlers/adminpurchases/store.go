package adminpurchases

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/audit"
	"app/models"
	"app/rbac"
	"app/services"
)

type CreatePurchaseForm struct {
	HotelID         int64           `json:"hotel_id"`
	RoomTypeID      int64           `json:"room_type_id"`
	StartDate       date.Date       `json:"start_date"`
	EndDate         date.Date       `json:"end_date"`
	RoomsPerNight   int             `json:"rooms_per_night"`
	NetRate         numeric.Decimal `json:"net_rate"`
	B2BSellingPrice numeric.Decimal `json:"b2b_selling_price"`
	Notes           *string         `json:"notes"`
}

func (f *CreatePurchaseForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.HotelID, rule.Required, rule.Min(1)),
		rule.Field(&f.RoomTypeID, rule.Required, rule.Min(1)),
		rule.Field(&f.StartDate, rule.Required),
		rule.Field(&f.EndDate, rule.Required),
		rule.Field(&f.RoomsPerNight, rule.Required, rule.Min(1)),
	)
}

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	form, err := r.Validate[CreatePurchaseForm]()
	if err != nil {
		return web.Fail(err)
	}
	if ok, err := rbac.CanAdminAccessHotel(r, user, form.HotelID); err != nil {
		return web.Fail(err)
	} else if !ok {
		return web.Abort(http.StatusNotFound)
	}

	res, err := services.From(r).Allotments.Purchase(r, services.PurchaseAllotmentInput{
		AdminID:         user.ID,
		HotelID:         form.HotelID,
		RoomTypeID:      form.RoomTypeID,
		StartDate:       form.StartDate,
		EndDate:         form.EndDate,
		RoomsPerNight:   form.RoomsPerNight,
		NetRate:         form.NetRate,
		B2BSellingPrice: form.B2BSellingPrice,
		Notes:           form.Notes,
	})
	if err != nil {
		var ve services.ValidationError
		if errors.As(err, &ve) {
			return web.Invalid(ve.Field, ve.Message)
		}
		return web.Fail(err)
	}

	action := "allotment.purchased"
	summary := fmt.Sprintf("Purchased %d rms/night of \"%s\" (%s → %s) net ₹%s / B2B ₹%s [%s]", form.RoomsPerNight, res.RoomTypeName, form.StartDate.String(), form.EndDate.String(), form.NetRate.Round(2).String(), form.B2BSellingPrice.Round(2).String(), res.PurchaseReference)
	flashMsg := fmt.Sprintf("Purchased %d rooms/night from %s (%s) — now live in Agent Portal!", form.RoomsPerNight, res.HotelName, res.PurchaseReference)
	if res.NeedsApproval {
		action = "allotment.purchase_requested"
		summary = fmt.Sprintf("Requested hotelier approval to buy %d rms/night of \"%s\" (%s → %s) net ₹%s [%s]", form.RoomsPerNight, res.RoomTypeName, form.StartDate.String(), form.EndDate.String(), form.NetRate.Round(2).String(), res.PurchaseReference)
		flashMsg = fmt.Sprintf("Purchase request %s sent to %s for hotelier approval. Rooms will go live in Agent Portal once approved.", res.PurchaseReference, res.HotelName)
	}

	audit.Record(r, audit.Entry{
		HotelID: audit.Int64Ptr(form.HotelID), HotelName: audit.StrPtr(res.HotelName),
		EntityType: "allotment_purchase", EntityID: audit.Int64Ptr(res.ID),
		Action: action, Summary: summary,
	})

	if r.WantsJSON() && r.Header.Get("X-Inertia") == "" {
		return web.JSON(map[string]any{"id": res.ID, "purchase_reference": res.PurchaseReference, "status": res.Status}).WithStatus(http.StatusCreated)
	}
	inertia.Flash(r, "success", flashMsg)
	return web.Redirect("/admin/purchases")
}

