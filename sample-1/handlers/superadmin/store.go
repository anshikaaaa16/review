package superadmin

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/audit"
	"app/models"
	"app/rbac"
)

type CreateAdminForm struct {
	Name             string   `json:"name"`
	Email            string   `json:"email"`
	Password         string   `json:"password"`
	Role             string   `json:"role"`
	Permissions      []string `json:"permissions"`
	HotelScope       string   `json:"hotel_scope"`
	AssignedHotelIDs []int64  `json:"assigned_hotel_ids"`
}

func (f *CreateAdminForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Password, rule.Required, rule.Min(8)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[CreateAdminForm]()
	if err != nil {
		return web.Fail(err)
	}
	email := strings.TrimSpace(strings.ToLower(form.Email))
	exists, err := db.SelectOne[bool](r, "SELECT EXISTS(SELECT 1 FROM users WHERE LOWER(email) = ?)", email)
	if err != nil {
		return web.Fail(err)
	}
	if exists {
		return web.Invalid("email", "An account with this email already exists.")
	}

	targetRole := normalizeAdminRole(form.Role)
	roleID, err := rbac.RoleIDByName(r, targetRole)
	if err != nil {
		return web.Fail(err)
	}
	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	hotelScope := rbac.HotelScopeAll
	if targetRole == models.RoleAdmin {
		hotelScope = normalizeHotelScope(form.HotelScope)
	}

	var newID int64
	err = db.Transaction(r, func(ctx context.Context) error {
		uid, err := db.SelectOne[int64](ctx, `
			INSERT INTO users (name, email, password, role_id, hotel_scope, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
			RETURNING id
		`, strings.TrimSpace(form.Name), email, hashed, roleID, hotelScope)
		if err != nil {
			return err
		}
		newID = uid
		if targetRole == models.RoleSuperAdmin {
			return nil
		}
		if err := syncUserPermissions(ctx, uid, form.Permissions); err != nil {
			return err
		}
		return syncAdminHotels(ctx, uid, hotelScope, form.AssignedHotelIDs)
	})
	if err != nil {
		return web.Fail(err)
	}

	action := "admin.created"
	summary := fmt.Sprintf("SuperAdmin created Admin %s (%s) [scope: %s, %d perms]", strings.TrimSpace(form.Name), email, hotelScope, len(form.Permissions))
	flash := "New Admin account created with selected permissions."
	if targetRole == models.RoleSuperAdmin {
		action = "superadmin.created"
		summary = fmt.Sprintf("SuperAdmin created SuperAdmin %s (%s) with full global access", strings.TrimSpace(form.Name), email)
		flash = "New SuperAdmin account created with full global access."
	}

	audit.Record(r, audit.Entry{
		EntityType: "admin_user",
		EntityID:   audit.Int64Ptr(newID),
		Action:     action,
		Summary:    summary,
		NewValues:  map[string]any{"name": strings.TrimSpace(form.Name), "email": email, "role": targetRole, "hotel_scope": hotelScope, "permissions": form.Permissions, "assigned_hotel_ids": form.AssignedHotelIDs},
	})

	if r.WantsJSON() && r.Header.Get("X-Inertia") == "" {
		return web.JSON(map[string]any{"id": newID, "role": targetRole, "message": flash}).WithStatus(http.StatusCreated)
	}
	inertia.Flash(r, "success", flash)
	return web.Redirect("/admin/admins")
}

func normalizeAdminRole(raw string) string {
	if strings.TrimSpace(strings.ToLower(raw)) == models.RoleSuperAdmin {
		return models.RoleSuperAdmin
	}
	return models.RoleAdmin
}

func syncUserPermissions(ctx context.Context, userID int64, enabledNames []string) error {
	allPerms, err := db.Select[models.Permission](ctx, "SELECT * FROM permissions")
	if err != nil {
		return err
	}
	for _, p := range allPerms {
		granted := slices.Contains(enabledNames, p.Name)
		if _, err := db.Exec(ctx, `
			INSERT INTO user_permissions (user_id, permission_id, granted, created_at, updated_at)
			VALUES (?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
			ON CONFLICT (user_id, permission_id) DO UPDATE SET granted = EXCLUDED.granted, updated_at = CURRENT_TIMESTAMP
		`, userID, p.ID, granted); err != nil {
			return err
		}
	}
	return nil
}

func normalizeHotelScope(raw string) string {
	if strings.TrimSpace(strings.ToLower(raw)) == rbac.HotelScopeAssigned {
		return rbac.HotelScopeAssigned
	}
	return rbac.HotelScopeAll
}

func syncAdminHotels(ctx context.Context, adminID int64, scope string, hotelIDs []int64) error {
	if _, err := db.Exec(ctx, "DELETE FROM admin_hotels WHERE admin_id = ?", adminID); err != nil {
		return err
	}
	if scope != rbac.HotelScopeAssigned || len(hotelIDs) == 0 {
		return nil
	}
	seen := map[int64]struct{}{}
	for _, hid := range hotelIDs {
		if hid <= 0 {
			continue
		}
		if _, dup := seen[hid]; dup {
			continue
		}
		seen[hid] = struct{}{}
		exists, err := db.SelectOne[bool](ctx, "SELECT EXISTS(SELECT 1 FROM hotels WHERE id = ?)", hid)
		if err != nil {
			return err
		}
		if !exists {
			continue
		}
		if _, err := db.Exec(ctx, `
			INSERT INTO admin_hotels (admin_id, hotel_id, created_at)
			VALUES (?, ?, CURRENT_TIMESTAMP)
			ON CONFLICT (admin_id, hotel_id) DO NOTHING
		`, adminID, hid); err != nil {
			return err
		}
	}
	return nil
}
