package feature_test

import (
	"strconv"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/models"
	"app/tests"
)

func TestAdminConfigurableBrandingAndPublicAPI(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	client.Seed("rbac")

	admin := createUserWithRole(t, client, models.RoleAdmin)
	hotelier := createUserWithRole(t, client, models.RoleHotelier)

	// 1. Public API returns default TripFactory branding before any admin edits
	initBody := client.GetJSON("/api/v1/branding").AssertOK().JSON[struct {
		Branding models.BrandConfig `json:"branding"`
	}]()
	if initBody.Branding.BrandName != "TripFactory" || initBody.Branding.PrimaryColor != "#0f2544" || initBody.Branding.AccentColor != "#1d70d8" {
		t.Fatalf("unexpected default branding: %+v", initBody.Branding)
	}

	// 2. Non-admin (hotelier) cannot modify admin branding routes
	client.ActingAs(&hotelier).PutJSON("/admin/branding", map[string]any{
		"brand_name":    "HackedBrand",
		"tagline":       "Nope",
		"primary_color": "#111111",
		"accent_color":  "#222222",
	}).AssertForbidden()

	// 3. Admin updates brand name, tagline & colors -> reflected immediately on public API
	client.ActingAs(&admin).PutJSON("/admin/branding", map[string]any{
		"brand_name":    "VoyageHub",
		"tagline":       "Luxury B2B Stays",
		"primary_color": "#0c2d27",
		"accent_color":  "#0f9d7a",
	}).AssertOK()

	// Invalid hex color rejected with 422
	client.ActingAs(&admin).PutJSON("/admin/branding", map[string]any{
		"brand_name":    "VoyageHub",
		"tagline":       "Luxury B2B Stays",
		"primary_color": "not-a-hex",
		"accent_color":  "#0f9d7a",
	}).AssertUnprocessable()

	// 4. Admin uploads custom PNG logo
	uploaded := client.ActingAs(&admin).WithHeader("Accept", "application/json").
		Upload("/admin/branding/logo", nil, webtest.FakeImage("logo", "brand.png", 32, 32)).
		AssertOK().JSON[struct {
		Branding models.BrandConfig `json:"branding"`
	}]()
	if uploaded.Branding.LogoURL == nil || !strings.HasPrefix(*uploaded.Branding.LogoURL, "/storage/branding/logos/") {
		t.Fatalf("expected logo_url under /storage/branding/logos/, got: %+v", uploaded.Branding.LogoURL)
	}

	// 5. Public API now exposes updated brand name, colors, and uploaded logo for B2B Agent Portal
	updatedBody := client.GetJSON("/api/v1/branding").AssertOK().JSON[struct {
		Branding models.BrandConfig `json:"branding"`
	}]()
	if updatedBody.Branding.BrandName != "VoyageHub" || updatedBody.Branding.PrimaryColor != "#0c2d27" || updatedBody.Branding.AccentColor != "#0f9d7a" {
		t.Fatalf("public branding API did not reflect admin updates: %+v", updatedBody.Branding)
	}
	if updatedBody.Branding.LogoURL == nil || *updatedBody.Branding.LogoURL != *uploaded.Branding.LogoURL {
		t.Fatalf("public branding API missing uploaded logo: %+v", updatedBody.Branding)
	}

	// 6. SuperAdmin revokes branding.manage permission from Admin -> Admin is immediately forbidden (403)
	superAdmin := createUserWithRole(t, client, models.RoleSuperAdmin)
	client.ActingAs(&superAdmin).PatchJSON("/admin/admins/"+strconv.FormatInt(admin.ID, 10), map[string]any{
		"name":        admin.Name,
		"email":       admin.Email,
		"permissions": []string{models.PermissionAuditView},
	}).AssertOK()

	client.ActingAs(&admin).PutJSON("/admin/branding", map[string]any{
		"brand_name":    "BlockedBrand",
		"tagline":       "No Perm",
		"primary_color": "#0f2544",
		"accent_color":  "#1d70d8",
	}).AssertForbidden()

	// SuperAdmin still has full branding access and resets back to TripFactory defaults
	client.ActingAs(&superAdmin).PostJSON("/admin/branding/reset", nil).AssertOK()
	resetBody := client.GetJSON("/api/v1/branding").AssertOK().JSON[struct {
		Branding models.BrandConfig `json:"branding"`
	}]()
	if resetBody.Branding.BrandName != "TripFactory" || resetBody.Branding.LogoURL != nil || resetBody.Branding.PrimaryColor != "#0f2544" {
		t.Fatalf("branding reset failed: %+v", resetBody.Branding)
	}
}

