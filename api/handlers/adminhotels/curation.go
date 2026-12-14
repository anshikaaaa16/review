package adminhotels

import (
	"errors"
	"strconv"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type UpdateCurationForm struct {
	IsFeatured        validation.Sometimes[bool]       `json:"is_featured"`
	BadgeIDs          validation.Sometimes[[]int64]    `json:"badge_ids"`
	SupplierName      validation.Sometimes[*string]    `json:"supplier_name"`
	SupplierContact   validation.Sometimes[*string]    `json:"supplier_contact"`
	SupplierEmail     validation.Sometimes[*string]    `json:"supplier_email" transform:"lowercase"`
	EmergencyContact  validation.Sometimes[*string]    `json:"emergency_contact"`
	ContractStartDate validation.Sometimes[*date.Date] `json:"contract_start_date"`
	ContractEndDate   validation.Sometimes[*date.Date] `json:"contract_end_date"`
	InternalNotes     validation.Sometimes[*string]    `json:"internal_notes"`
}

func (f *UpdateCurationForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.BadgeIDs, rule.Each(rule.Exists("badges", "id"))),
		rule.Field(&f.SupplierName, rule.Max(255)),
		rule.Field(&f.SupplierContact, rule.Max(100)),
		rule.Field(&f.SupplierEmail, rule.Email, rule.Max(255)),
		rule.Field(&f.EmergencyContact, rule.Max(100)),
		rule.Field(&f.InternalNotes, rule.Max(5000)),
	)
}

func ShowSupplier(r *web.Request) *web.Response {
	hotelID, err := strconv.ParseInt(r.PathValue("hotel"), 10, 64)
	if err != nil || hotelID <= 0 {
		return web.Abort(404)
	}
	id, detail, err := services.From(r).HotelCuration.ShowSupplier(r, models.CurrentUser(r), hotelID)
	if err != nil {
		if errors.Is(err, services.ErrNotFound) {
			return web.Abort(404)
		}
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"hotel_id": id, "supplier_detail": detail})
}

func UpdateCuration(r *web.Request) *web.Response {
	hotelID, err := strconv.ParseInt(r.PathValue("hotel"), 10, 64)
	if err != nil || hotelID <= 0 {
		return web.Abort(404)
	}
	form, err := r.Validate[UpdateCurationForm]()
	if err != nil {
		return web.Fail(err)
	}
	in := services.UpdateCurationInput{
		HasSupplier: form.SupplierName.Present || form.SupplierContact.Present || form.SupplierEmail.Present ||
			form.EmergencyContact.Present || form.ContractStartDate.Present || form.ContractEndDate.Present || form.InternalNotes.Present,
	}
	if v, ok := form.IsFeatured.Get(); ok {
		in.SetFeatured, in.IsFeatured = true, v
	}
	if v, ok := form.BadgeIDs.Get(); ok {
		in.SetBadges, in.BadgeIDs = true, v
	}
	if v, ok := form.SupplierName.Get(); ok {
		in.SetSupplierName, in.SupplierName = true, v
	}
	if v, ok := form.SupplierContact.Get(); ok {
		in.SetSupplierPhone, in.SupplierContact = true, v
	}
	if v, ok := form.SupplierEmail.Get(); ok {
		in.SetSupplierEmail, in.SupplierEmail = true, v
	}
	if v, ok := form.EmergencyContact.Get(); ok {
		in.SetEmergency, in.EmergencyContact = true, v
	}
	if v, ok := form.ContractStartDate.Get(); ok {
		in.SetContractStart, in.ContractStartDate = true, v
	}
	if v, ok := form.ContractEndDate.Get(); ok {
		in.SetContractEnd, in.ContractEndDate = true, v
	}
	if v, ok := form.InternalNotes.Get(); ok {
		in.SetNotes, in.InternalNotes = true, v
	}
	hotel, badgeIDs, supplier, err := services.From(r).HotelCuration.UpdateCuration(r, models.CurrentUser(r), hotelID, in)
	if err != nil {
		if errors.Is(err, services.ErrNotFound) {
			return web.Abort(404)
		}
		return web.Fail(err)
	}
	if r.WantsJSON() && r.Header.Get("X-Inertia") == "" {
		return web.JSON(map[string]any{"hotel": hotel, "badge_ids": badgeIDs, "supplier_detail": supplier})
	}
	inertia.Flash(r, "success", "Admin curation and supplier details saved.")
	return web.Redirect("/hotels/" + strconv.FormatInt(hotel.ID, 10))
}
