package hotelierprofile

import (
	"errors"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/audit"
	"app/models"
	"app/rbac"
	"app/services"
)

type UpdateProfile struct {
	Name  validation.Sometimes[string] `json:"name"`
	Email validation.Sometimes[string] `json:"email" transform:"lowercase"`
}

func (f *UpdateProfile) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Bail, rule.Required, rule.Email, rule.Max(255)),
	)
}

type ChangePassword struct {
	CurrentPassword string `json:"current_password"`
	Password        string `json:"password"`
}

func (f *ChangePassword) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CurrentPassword, rule.Required, auth.CurrentPassword),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	role, err := rbac.UserRole(r, user)
	if err != nil {
		return web.Fail(err)
	}
	permissions, err := rbac.UserPermissions(r, user)
	if err != nil {
		return web.Fail(err)
	}
	permissionDetails, err := rbac.UserPermissionItems(r, user)
	if err != nil {
		return web.Fail(err)
	}
	if wantsJSON(r) {
		return web.JSON(map[string]any{
			"profile":            user,
			"role":               role,
			"permissions":        permissions,
			"permission_details": permissionDetails,
		})
	}
	page := "Hotelier/Profile"
	if strings.HasPrefix(r.URL.Path, "/account") {
		page = "Account/Settings"
	}
	return inertia.Render(page, inertia.Props{
		"profile":           user,
		"role":              role,
		"permissions":       permissions,
		"permissionDetails": permissionDetails,
	})
}

func Update(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	form, err := r.Validate[UpdateProfile]()
	if err != nil {
		return web.Fail(err)
	}
	before := map[string]any{"name": user.Name, "email": user.Email}
	if err := services.From(r).Account.UpdateOwnProfile(r, user, map[string]any{"name": form.Name, "email": form.Email}); err != nil {
		var ve *services.ValidationError
		if errors.As(err, &ve) {
			return web.Invalid(ve.Field, ve.Message)
		}
		return web.Fail(err)
	}
	audit.Record(r, audit.Entry{
		EntityType: "account", EntityID: audit.Int64Ptr(user.ID), Action: "account.profile_updated",
		Summary: "Updated account profile details for " + user.Email, OldValues: before,
		NewValues: map[string]any{"name": user.Name, "email": user.Email},
	})
	if wantsJSON(r) {
		return web.JSON(map[string]any{"profile": user})
	}
	inertia.Flash(r, "success", "Profile updated.")
	return web.Redirect(redirectTarget(r))
}

func UpdatePassword(r *web.Request) *web.Response {
	form, err := r.Validate[ChangePassword]()
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.UpdatePassword(r, form.Password); err != nil {
		return web.Fail(err)
	}
	if user := models.CurrentUser(r); user != nil {
		audit.Record(r, audit.Entry{
			EntityType: "account", EntityID: audit.Int64Ptr(user.ID), Action: "account.password_changed",
			Summary: "Changed account password for " + user.Email,
		})
	}
	if wantsJSON(r) {
		return web.JSON(map[string]any{"message": "Password updated successfully."})
	}
	inertia.Flash(r, "success", "Password updated.")
	return web.Redirect(redirectTarget(r))
}

func redirectTarget(r *web.Request) string {
	if strings.HasPrefix(r.URL.Path, "/account") {
		return "/account"
	}
	return "/hotelier/profile"
}

func wantsJSON(r *web.Request) bool { return r.WantsJSON() && r.Header.Get("X-Inertia") == "" }
