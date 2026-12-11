package superadmin

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/audit"
	"app/models"
	"app/rbac"
)

type UpdateAdminForm struct {
	Name             string   `json:"name"`
	Email            string   `json:"email"`
	Password         *string  `json:"password"`
	Role             string   `json:"role"`
	Permissions      []string `json:"permissions"`
	HotelScope       string   `json:"hotel_scope"`
	AssignedHotelIDs []int64  `json:"assigned_hotel_ids"`
}

func (f *UpdateAdminForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
	)
}

func Update(r *web.Request) *web.Response {
	adminRoleID, err := rbac.RoleIDByName(r, models.RoleAdmin)
	if err != nil {
		return web.Fail(err)
	}
	superRoleID, err := rbac.RoleIDByName(r, models.RoleSuperAdmin)
	if err != nil {
		return web.Fail(err)
	}
	target, err := model.Query[models.User]().WhereIn("role_id", []int64{adminRoleID, superRoleID}).FromRoute(r, "admin")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[UpdateAdminForm]()
	if err != nil {
		return web.Fail(err)
	}
	email := strings.TrimSpace(strings.ToLower(form.Email))
	dup, err := db.SelectOne[bool](r, "SELECT EXISTS(SELECT 1 FROM users WHERE LOWER(email) = ? AND id <> ?)", email, target.ID)
	if err != nil {
		return web.Fail(err)
	}
	if dup {
		return web.Invalid("email", "Another account already uses this email.")
	}

	oldRole, _ := rbac.UserRole(r, &target)
	targetRole := oldRole
	if strings.TrimSpace(form.Role) != "" {
		targetRole = normalizeAdminRole(form.Role)
	}
	if oldRole == models.RoleSuperAdmin && targetRole != models.RoleSuperAdmin {
		return web.Invalid("role", "SuperAdmin accounts cannot be demoted.")
	}

	newRoleID := adminRoleID
	if targetRole == models.RoleSuperAdmin {
		newRoleID = superRoleID
	}

	oldPerms, _ := rbac.UserPermissions(r, &target)
	oldRestricted, oldHotelIDs, _ := rbac.AdminHotelScope(r, &target)
	oldScope := rbac.HotelScopeAll
	if oldRestricted {
		oldScope = rbac.HotelScopeAssigned
	}
	oldSnap := map[string]any{"name": target.Name, "email": target.Email, "role": oldRole, "permissions": oldPerms, "hotel_scope": oldScope, "assigned_hotel_ids": oldHotelIDs}

	hotelScope := rbac.HotelScopeAll
	assignedIDs := []int64{}
	if targetRole == models.RoleAdmin {
		hotelScope = oldScope
		assignedIDs = oldHotelIDs
		if strings.TrimSpace(form.HotelScope) != "" {
			hotelScope = normalizeHotelScope(form.HotelScope)
			assignedIDs = form.AssignedHotelIDs
		}
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if form.Password != nil && strings.TrimSpace(*form.Password) != "" {
			if len(strings.TrimSpace(*form.Password)) < 8 {
				return fmt.Errorf("short_password")
			}
			hashed, err := hash.Make(ctx, strings.TrimSpace(*form.Password))
			if err != nil {
				return err
			}
			_, err = db.Exec(ctx, "UPDATE users SET name = ?, email = ?, password = ?, role_id = ?, hotel_scope = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?",
				strings.TrimSpace(form.Name), email, hashed, newRoleID, hotelScope, target.ID)
			if err != nil {
				return err
			}
		} else {
			_, err = db.Exec(ctx, "UPDATE users SET name = ?, email = ?, role_id = ?, hotel_scope = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?",
				strings.TrimSpace(form.Name), email, newRoleID, hotelScope, target.ID)
			if err != nil {
				return err
			}
		}
		if targetRole == models.RoleSuperAdmin {
			_, _ = db.Exec(ctx, "DELETE FROM user_permissions WHERE user_id = ?", target.ID)
			_, _ = db.Exec(ctx, "DELETE FROM admin_hotels WHERE admin_id = ?", target.ID)
			return nil
		}
		if err := syncUserPermissions(ctx, target.ID, form.Permissions); err != nil {
			return err
		}
		if strings.TrimSpace(form.HotelScope) != "" || oldRole == models.RoleSuperAdmin {
			return syncAdminHotels(ctx, target.ID, hotelScope, assignedIDs)
		}
		return nil
	})
	if err != nil {
		if err.Error() == "short_password" {
			return web.Invalid("password", "Password must be at least 8 characters.")
		}
		return web.Fail(err)
	}

	audit.Record(r, audit.Entry{
		EntityType: "admin_user",
		EntityID:   audit.Int64Ptr(target.ID),
		Action:     "admin.permissions_updated",
		Summary:    fmt.Sprintf("Updated %s %s (%s) [scope: %s]", targetRole, strings.TrimSpace(form.Name), email, hotelScope),
		OldValues:  oldSnap,
		NewValues:  map[string]any{"name": strings.TrimSpace(form.Name), "email": email, "role": targetRole, "permissions": form.Permissions, "hotel_scope": hotelScope, "assigned_hotel_ids": assignedIDs},
	})

	if r.WantsJSON() && r.Header.Get("X-Inertia") == "" {
		return web.JSON(map[string]any{"message": "Account updated."})
	}
	inertia.Flash(r, "success", "Admin / SuperAdmin account updated.")
	return web.Redirect("/admin/admins")
}

func Destroy(r *web.Request) *web.Response {
	actor := models.CurrentUser(r)
	adminRoleID, err := rbac.RoleIDByName(r, models.RoleAdmin)
	if err != nil {
		return web.Fail(err)
	}
	superRoleID, err := rbac.RoleIDByName(r, models.RoleSuperAdmin)
	if err != nil {
		return web.Fail(err)
	}
	target, err := model.Query[models.User]().WhereIn("role_id", []int64{adminRoleID, superRoleID}).FromRoute(r, "admin")
	if err != nil {
		return web.Fail(err)
	}
	if actor != nil && actor.ID == target.ID {
		return web.Invalid("admin", "You cannot delete your own account.")
	}
	targetRole, _ := rbac.UserRole(r, &target)
	if targetRole == models.RoleSuperAdmin {
		return web.Invalid("admin", "SuperAdmin accounts cannot be deleted.")
	}
	if err := model.Delete(r, &target); err != nil {
		return web.Fail(err)
	}
	audit.Record(r, audit.Entry{
		EntityType: "admin_user",
		EntityID:   audit.Int64Ptr(target.ID),
		Action:     "admin.deleted",
		Summary:    fmt.Sprintf("Deleted Admin account %s (%s)", target.Name, target.Email),
		OldValues:  map[string]any{"name": target.Name, "email": target.Email, "role": targetRole},
	})
	if r.WantsJSON() && r.Header.Get("X-Inertia") == "" {
		return web.NoContent()
	}
	inertia.Flash(r, "success", "Account deleted.")
	return web.Redirect("/admin/admins")
}
