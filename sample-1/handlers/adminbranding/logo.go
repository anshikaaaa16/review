package adminbranding

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/audit"
	"app/models"
)

type UploadLogoForm struct {
	Logo *web.Upload `json:"logo"`
}

func (f *UploadLogoForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Logo, rule.Required, rule.Mimes("jpg", "jpeg", "png", "webp", "svg"), rule.Max(5120)),
	)
}

func UploadLogo(r *web.Request) *web.Response {
	form, err := r.Validate[UploadLogoForm]()
	if err != nil {
		return web.Fail(err)
	}

	path, err := form.Logo.Store(r, storage.Use("public"), "branding/logos")
	if err != nil {
		return web.Fail(err)
	}
	url := "/storage/" + path

	before := models.CurrentBranding(r)
	row, err := ensureSettingRow(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &row, db.Values{
		"logo_url":   url,
		"updated_by": currentActorID(r),
	}); err != nil {
		return web.Fail(err)
	}

	audit.Record(r, audit.Entry{
		EntityType: "branding",
		EntityID:   audit.Int64Ptr(row.ID),
		Action:     "branding.logo_uploaded",
		Summary:    "Uploaded new platform brand logo",
		OldValues:  map[string]any{"logo_url": before.LogoURL},
		NewValues:  map[string]any{"logo_url": url},
	})

	if wantsJSON(r) {
		return web.JSON(map[string]any{"branding": models.CurrentBranding(r)})
	}
	inertia.Flash(r, "success", "Brand logo updated.")
	return web.Redirect("/admin/branding")
}

func RemoveLogo(r *web.Request) *web.Response {
	before := models.CurrentBranding(r)
	row, err := ensureSettingRow(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &row, db.Values{
		"logo_url":   nil,
		"updated_by": currentActorID(r),
	}); err != nil {
		return web.Fail(err)
	}

	audit.Record(r, audit.Entry{
		EntityType: "branding",
		EntityID:   audit.Int64Ptr(row.ID),
		Action:     "branding.logo_removed",
		Summary:    "Removed custom brand logo (reverted to default icon)",
		OldValues:  map[string]any{"logo_url": before.LogoURL},
		NewValues:  map[string]any{"logo_url": nil},
	})

	if wantsJSON(r) {
		return web.JSON(map[string]any{"branding": models.CurrentBranding(r)})
	}
	inertia.Flash(r, "success", "Custom logo removed.")
	return web.Redirect("/admin/branding")
}
