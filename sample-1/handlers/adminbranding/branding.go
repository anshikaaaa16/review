package adminbranding

import (
	"regexp"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/audit"
	"app/models"
)

var hexColorRe = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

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

// PublicAPI returns the active branding config for the standalone B2B Agent Portal.
func PublicAPI(r *web.Request) *web.Response {
	return web.JSON(map[string]any{
		"branding": models.CurrentBranding(r),
	})
}

func Show(r *web.Request) *web.Response {
	return inertia.Render("Admin/Branding/Index", inertia.Props{
		"branding": models.CurrentBranding(r),
		"defaults": models.DefaultBranding(),
	})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateBrandingForm]()
	if err != nil {
		return web.Fail(err)
	}

	primary := strings.ToLower(strings.TrimSpace(form.PrimaryColor))
	accent := strings.ToLower(strings.TrimSpace(form.AccentColor))
	if !hexColorRe.MatchString(primary) {
		return web.Invalid("primary_color", "Primary color must be a valid 6-digit hex code (e.g. #0f2544).")
	}
	if !hexColorRe.MatchString(accent) {
		return web.Invalid("accent_color", "Accent color must be a valid 6-digit hex code (e.g. #1d70d8).")
	}

	name := strings.TrimSpace(form.BrandName)
	tagline := strings.TrimSpace(form.Tagline)
	if tagline == "" {
		tagline = models.DefaultBrandTagline
	}

	before := models.CurrentBranding(r)
	row, err := ensureSettingRow(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &row, db.Values{
		"brand_name":    name,
		"tagline":       tagline,
		"primary_color": primary,
		"accent_color":  accent,
		"updated_by":    currentActorID(r),
	}); err != nil {
		return web.Fail(err)
	}

	after := models.CurrentBranding(r)
	audit.Record(r, audit.Entry{
		EntityType: "branding",
		EntityID:   audit.Int64Ptr(row.ID),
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
	before := models.CurrentBranding(r)
	row, err := ensureSettingRow(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &row, db.Values{
		"brand_name":    models.DefaultBrandName,
		"tagline":       models.DefaultBrandTagline,
		"logo_url":      nil,
		"primary_color": models.DefaultPrimaryColor,
		"accent_color":  models.DefaultAccentColor,
		"updated_by":    currentActorID(r),
	}); err != nil {
		return web.Fail(err)
	}

	after := models.CurrentBranding(r)
	audit.Record(r, audit.Entry{
		EntityType: "branding",
		EntityID:   audit.Int64Ptr(row.ID),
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

func ensureSettingRow(r *web.Request) (models.BrandSetting, error) {
	row, err := model.Query[models.BrandSetting]().OrderBy("id").First(r)
	if err == nil {
		return row, nil
	}
	row = models.BrandSetting{
		BrandName:    models.DefaultBrandName,
		Tagline:      models.DefaultBrandTagline,
		PrimaryColor: models.DefaultPrimaryColor,
		AccentColor:  models.DefaultAccentColor,
	}
	if err := model.Create(r, &row); err != nil {
		return models.BrandSetting{}, err
	}
	return row, nil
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
