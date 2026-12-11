package adminhotels

import (
	"context"
	"strconv"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/rbac"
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
	hotel, err := model.FromRoute[models.Hotel](r, "hotel")
	if err != nil {
		return web.Fail(err)
	}
	if ok, err := rbac.CanAdminAccessHotel(r, models.CurrentUser(r), hotel.ID); err != nil {
		return web.Fail(err)
	} else if !ok {
		return web.Abort(404)
	}
	detail, err := loadSupplier(r, hotel.ID)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"hotel_id": hotel.ID, "supplier_detail": detail})
}

func UpdateCuration(r *web.Request) *web.Response {
	hotel, err := model.FromRoute[models.Hotel](r, "hotel")
	if err != nil {
		return web.Fail(err)
	}
	if ok, err := rbac.CanAdminAccessHotel(r, models.CurrentUser(r), hotel.ID); err != nil {
		return web.Fail(err)
	} else if !ok {
		return web.Abort(404)
	}
	form, err := r.Validate[UpdateCurationForm]()
	if err != nil {
		return web.Fail(err)
	}

	hasSupplier := form.SupplierName.Present || form.SupplierContact.Present ||
		form.SupplierEmail.Present || form.EmergencyContact.Present ||
		form.ContractStartDate.Present || form.ContractEndDate.Present || form.InternalNotes.Present

	if err := db.Transaction(r, func(ctx context.Context) error {
		if form.IsFeatured.Present {
			if err := model.Update(ctx, &hotel, db.Values{"is_featured": form.IsFeatured}); err != nil {
				return err
			}
		}
		if badgeIDs, ok := form.BadgeIDs.Get(); ok {
			if _, err := db.Exec(ctx, "DELETE FROM hotel_badges WHERE hotel_id = ?", hotel.ID); err != nil {
				return err
			}
			seen := map[int64]struct{}{}
			for _, id := range badgeIDs {
				if _, dup := seen[id]; dup {
					continue
				}
				seen[id] = struct{}{}
				if _, err := db.Exec(ctx,
					`INSERT INTO hotel_badges (hotel_id, badge_id, created_at, updated_at)
					 VALUES (?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
					 ON CONFLICT (hotel_id, badge_id) DO NOTHING`,
					hotel.ID, id,
				); err != nil {
					return err
				}
			}
		}
		if hasSupplier {
			existing, err := loadSupplier(ctx, hotel.ID)
			if err != nil {
				return err
			}
			m := mergeSupplier(existing, form)
			_, err = db.Exec(ctx,
				`INSERT INTO hotel_supplier_details
				 (hotel_id, supplier_name, supplier_contact, supplier_email, emergency_contact, contract_start_date, contract_end_date, internal_notes, created_at, updated_at)
				 VALUES (?, ?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
				 ON CONFLICT (hotel_id) DO UPDATE SET
				   supplier_name = EXCLUDED.supplier_name, supplier_contact = EXCLUDED.supplier_contact,
				   supplier_email = EXCLUDED.supplier_email, emergency_contact = EXCLUDED.emergency_contact,
				   contract_start_date = EXCLUDED.contract_start_date, contract_end_date = EXCLUDED.contract_end_date,
				   internal_notes = EXCLUDED.internal_notes, updated_at = CURRENT_TIMESTAMP`,
				hotel.ID, m.SupplierName, m.SupplierContact, m.SupplierEmail,
				m.EmergencyContact, m.ContractStartDate, m.ContractEndDate, m.InternalNotes,
			)
			if err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return web.Fail(err)
	}

	badgeIDs, err := db.Select[int64](r, "SELECT badge_id FROM hotel_badges WHERE hotel_id = ? ORDER BY badge_id", hotel.ID)
	if err != nil {
		return web.Fail(err)
	}
	if badgeIDs == nil {
		badgeIDs = []int64{}
	}
	supplier, err := loadSupplier(r, hotel.ID)
	if err != nil {
		return web.Fail(err)
	}

	if r.WantsJSON() && r.Header.Get("X-Inertia") == "" {
		return web.JSON(map[string]any{"hotel": hotel, "badge_ids": badgeIDs, "supplier_detail": supplier})
	}
	inertia.Flash(r, "success", "Admin curation and supplier details saved.")
	return web.Redirect("/hotels/" + strconv.FormatInt(hotel.ID, 10))
}

func loadSupplier(ctx context.Context, hotelID int64) (*models.HotelSupplierDetail, error) {
	detail, err := db.SelectOne[models.HotelSupplierDetail](ctx,
		`SELECT id, hotel_id, supplier_name, supplier_contact, supplier_email, emergency_contact,
		        contract_start_date, contract_end_date, internal_notes, created_at, updated_at
		 FROM hotel_supplier_details WHERE hotel_id = ?`, hotelID,
	)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &detail, nil
}

func mergeSupplier(existing *models.HotelSupplierDetail, f UpdateCurationForm) models.HotelSupplierDetail {
	var out models.HotelSupplierDetail
	if existing != nil {
		out = *existing
	}
	if v, ok := f.SupplierName.Get(); ok {
		out.SupplierName = v
	}
	if v, ok := f.SupplierContact.Get(); ok {
		out.SupplierContact = v
	}
	if v, ok := f.SupplierEmail.Get(); ok {
		out.SupplierEmail = v
	}
	if v, ok := f.EmergencyContact.Get(); ok {
		out.EmergencyContact = v
	}
	if v, ok := f.ContractStartDate.Get(); ok {
		out.ContractStartDate = v
	}
	if v, ok := f.ContractEndDate.Get(); ok {
		out.ContractEndDate = v
	}
	if v, ok := f.InternalNotes.Get(); ok {
		out.InternalNotes = v
	}
	return out
}
