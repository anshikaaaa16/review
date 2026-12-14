package adminbranding

import (
	"go.laravel.com/inertia"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/audit"
	"app/services"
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

	rowID, before, after, err := services.From(r).Branding.SetLogo(r, &url, currentActorID(r))
	if err != nil {
		return web.Fail(err)
	}

	audit.Record(r, audit.Entry{
		EntityType: "branding",
		EntityID:   audit.Int64Ptr(rowID),
		Action:     "branding.logo_uploaded",
		Summary:    "Uploaded new platform brand logo",
		OldValues:  map[string]any{"logo_url": before.LogoURL},
		NewValues:  map[string]any{"logo_url": url},
	})

	if wantsJSON(r) {
		return web.JSON(map[string]any{"branding": after})
	}
	inertia.Flash(r, "success", "Brand logo updated.")
	return web.Redirect("/admin/branding")
}

func RemoveLogo(r *web.Request) *web.Response {
	rowID, before, after, err := services.From(r).Branding.SetLogo(r, nil, currentActorID(r))
	if err != nil {
		return web.Fail(err)
	}

	audit.Record(r, audit.Entry{
		EntityType: "branding",
		EntityID:   audit.Int64Ptr(rowID),
		Action:     "branding.logo_removed",
		Summary:    "Removed custom brand logo (reverted to default icon)",
		OldValues:  map[string]any{"logo_url": before.LogoURL},
		NewValues:  map[string]any{"logo_url": nil},
	})

	if wantsJSON(r) {
		return web.JSON(map[string]any{"branding": after})
	}
	inertia.Flash(r, "success", "Custom logo removed.")
	return web.Redirect("/admin/branding")
}

