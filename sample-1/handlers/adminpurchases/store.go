package adminpurchases

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/date"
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

type purchaseValErr struct{ field, msg string }

func (e purchaseValErr) Error() string { return e.msg }

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	form, err := r.Validate[CreatePurchaseForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.StartDate.Before(date.Today(r)) {
		return web.Invalid("start_date", "Start date cannot be in the past.")
	}
	if form.EndDate.Before(form.StartDate) {
		return web.Invalid("end_date", "End date must be on or after start date.")
	}
	days := form.StartDate.DaysUntil(form.EndDate) + 1
	if days > 180 {
		return web.Invalid("end_date", "Maximum 180 days per allotment block.")
	}
	if form.NetRate.Sign() <= 0 || form.B2BSellingPrice.Sign() <= 0 {
		return web.Invalid("net_rate", "Rates must be greater than 0.")
	}

	hotel, err := model.Query[models.Hotel]().WhereEq("is_active", true).Find(r, form.HotelID)
	if db.IsNotFound(err) {
		return web.Invalid("hotel_id", "Selected hotel is not active.")
	}
	if err != nil {
		return web.Fail(err)
	}
	if ok, err := rbac.CanAdminAccessHotel(r, user, hotel.ID); err != nil {
		return web.Fail(err)
	} else if !ok {
		return web.Abort(http.StatusNotFound)
	}
	rt, err := model.Query[models.RoomType]().WhereEq("hotel_id", hotel.ID).WhereEq("is_active", true).Find(r, form.RoomTypeID)
	if db.IsNotFound(err) {
		return web.Invalid("room_type_id", "Invalid room type for selected hotel.")
	}
	if err != nil {
		return web.Fail(err)
	}
	if form.RoomsPerNight > rt.TotalRooms {
		return web.Invalid("rooms_per_night", fmt.Sprintf("Cannot buy more than hotel's %d total rooms.", rt.TotalRooms))
	}

	ref := generatePORef()
	totalCost := form.NetRate.Mul(numeric.FromInt(int64(form.RoomsPerNight * days))).Round(2)
	var notes *string
	if form.Notes != nil && strings.TrimSpace(*form.Notes) != "" {
		s := strings.TrimSpace(*form.Notes)
		notes = &s
	}

	needsApproval := rt.BookingMode == models.BookingModeApprovalRequired
	purchaseID, err := purchaseBlockTx(r, user.ID, hotel.ID, rt, form, ref, totalCost, notes, needsApproval)
	if err != nil {
		var ve purchaseValErr
		if errors.As(err, &ve) {
			return web.Invalid(ve.field, ve.msg)
		}
		return web.Fail(err)
	}

	status := models.PurchaseStatusActive
	action := "allotment.purchased"
	summary := fmt.Sprintf("Purchased %d rms/night of \"%s\" (%s → %s) net ₹%s / B2B ₹%s [%s]", form.RoomsPerNight, rt.Name, form.StartDate.String(), form.EndDate.String(), form.NetRate.Round(2).String(), form.B2BSellingPrice.Round(2).String(), ref)
	flashMsg := fmt.Sprintf("Purchased %d rooms/night from %s (%s) — now live in Agent Portal!", form.RoomsPerNight, hotel.Name, ref)
	if needsApproval {
		status = models.PurchaseStatusPendingApproval
		action = "allotment.purchase_requested"
		summary = fmt.Sprintf("Requested hotelier approval to buy %d rms/night of \"%s\" (%s → %s) net ₹%s [%s]", form.RoomsPerNight, rt.Name, form.StartDate.String(), form.EndDate.String(), form.NetRate.Round(2).String(), ref)
		flashMsg = fmt.Sprintf("Purchase request %s sent to %s for hotelier approval. Rooms will go live in Agent Portal once approved.", ref, hotel.Name)
	}

	audit.Record(r, audit.Entry{
		HotelID: audit.Int64Ptr(hotel.ID), HotelName: audit.StrPtr(hotel.Name),
		EntityType: "allotment_purchase", EntityID: audit.Int64Ptr(purchaseID),
		Action: action, Summary: summary,
	})

	if r.WantsJSON() && r.Header.Get("X-Inertia") == "" {
		return web.JSON(map[string]any{"id": purchaseID, "purchase_reference": ref, "status": status}).WithStatus(http.StatusCreated)
	}
	inertia.Flash(r, "success", flashMsg)
	return web.Redirect("/admin/purchases")
}

func generatePORef() string {
	buf := make([]byte, 3)
	_, _ = rand.Read(buf)
	return fmt.Sprintf("PO-%s-%s", time.Now().UTC().Format("20060102"), strings.ToUpper(hex.EncodeToString(buf)))
}
