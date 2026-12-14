package adminbranding

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/audit"
	"app/models"
	"app/services"
)

type UpdateBrandingForm struct {
	BrandName    string `json:"brand_name"`
	Tagline      string `json:"tagline"`
	PrimaryColor string `json:"primary_color"`
	AccentColor  string `json:"accent_color"`
}

func (f *UpdateBrandingForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.BrandName, rule.Required, rule.Min(2), rule.Max(120)),
		rule.Field(&f.Tagline, rule.Max(180)),
		rule.Field(&f.PrimaryColor, rule.Required),
		rule.Field(&f.AccentColor, rule.Required),
	)
}

func PublicAPI(r *web.Request) *web.Response {
	return web.JSON(map[string]any{
		"branding": services.From(r).Branding.Current(r),
	})
}

func Show(r *web.Request) *web.Response {
	return inertia.Render("Admin/Branding/Index", inertia.Props{
		"branding": services.From(r).Branding.Current(r),
		"defaults": models.DefaultBranding(),
	})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateBrandingForm]()
	if err != nil {
		return web.Fail(err)
	}

	rowID, before, after, err := services.From(r).Branding.Update(r, services.UpdateBrandingInput{
		BrandName:    form.BrandName,
		Tagline:      form.Tagline,
		PrimaryColor: form.PrimaryColor,
		AccentColor:  form.AccentColor,
		ActorID:      currentActorID(r),
	})
	if err != nil {
		var ve services.ValidationError
		if errors.As(err, &ve) {
			return web.Invalid(ve.Field, ve.Message)
		}
		return web.Fail(err)
	}

	audit.Record(r, audit.Entry{
		EntityType: "branding",
		EntityID:   audit.Int64Ptr(rowID),
		Action:     "branding.updated",
		Summary:    "Updated platform branding (" + after.BrandName + ", " + after.PrimaryColor + " / " + after.AccentColor + ")",
		OldValues:  before,
		NewValues:  after,
	})

	if wantsJSON(r) {
		return web.JSON(map[string]any{"branding": after})
	}
	inertia.Flash(r, "success", "Branding settings updated across Admin, Hotelier & Agent portals.")
	return web.Redirect("/admin/branding")
}

func Reset(r *web.Request) *web.Response {
	rowID, before, after, err := services.From(r).Branding.Reset(r, currentActorID(r))
	if err != nil {
		return web.Fail(err)
	}

	audit.Record(r, audit.Entry{
		EntityType: "branding",
		EntityID:   audit.Int64Ptr(rowID),
		Action:     "branding.reset",
		Summary:    "Reset platform branding back to TripFactory defaults",
		OldValues:  before,
		NewValues:  after,
	})

	if wantsJSON(r) {
		return web.JSON(map[string]any{"branding": after})
	}
	inertia.Flash(r, "success", "Branding reset to TripFactory defaults.")
	return web.Redirect("/admin/branding")
}

func currentActorID(r *web.Request) *int64 {
	actor := models.CurrentUser(r)
	if actor == nil {
		return nil
	}
	id := actor.ID
	return &id
}

func wantsJSON(r *web.Request) bool {
	return r.WantsJSON() && r.Header.Get("X-Inertia") == ""
}

