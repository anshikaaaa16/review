package superadmin

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/rbac"
)

type AdminAccountRow struct {
	ID               int64    `json:"id"`
	Name             string   `json:"name"`
	Email            string   `json:"email"`
	Role             string   `json:"role"`
	Permissions      []string `json:"permissions"`
	HotelScope       string   `json:"hotel_scope"`
	AssignedHotelIDs []int64  `json:"assigned_hotel_ids"`
}

type HotelOption struct {
	ID   int64  `json:"id" db:"id"`
	Name string `json:"name" db:"name"`
	City string `json:"city" db:"city"`
}

func Index(r *web.Request) *web.Response {
	adminRoleID, err := rbac.RoleIDByName(r, models.RoleAdmin)
	if err != nil {
		return web.Fail(err)
	}
	superAdminRoleID, err := rbac.RoleIDByName(r, models.RoleSuperAdmin)
	if err != nil {
		return web.Fail(err)
	}

	users, err := model.Query[models.User]().
		WhereIn("role_id", []int64{superAdminRoleID, adminRoleID}).
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	allPermissions, err := db.Select[models.Permission](r, `
		SELECT * FROM permissions
		WHERE name NOT IN (?, ?, ?, ?, ?, ?, ?)
		ORDER BY module, name
	`,
		models.PermissionCatalogSearch,
		models.PermissionBookingCreate,
		models.PermissionHotelUpdate,
		models.PermissionAdminView,
		models.PermissionAdminCreate,
		models.PermissionAdminUpdate,
		models.PermissionAdminDelete,
	)
	if err != nil {
		return web.Fail(err)
	}
	if allPermissions == nil {
		allPermissions = []models.Permission{}
	}

	defaultAdminPerms, err := db.Select[string](r, `
		SELECT p.name FROM permissions p
		INNER JOIN role_permissions rp ON rp.permission_id = p.id
		WHERE rp.role_id = ?
		ORDER BY p.name
	`, adminRoleID)
	if err != nil {
		return web.Fail(err)
	}

	allHotels, err := db.Select[HotelOption](r, "SELECT id, name, city FROM hotels ORDER BY name, id")
	if err != nil {
		return web.Fail(err)
	}
	if allHotels == nil {
		allHotels = []HotelOption{}
	}

	rows := make([]AdminAccountRow, 0, len(users))
	for _, u := range users {
		roleName, err := rbac.UserRole(r, &u)
		if err != nil {
			return web.Fail(err)
		}
		perms, err := rbac.UserPermissions(r, &u)
		if err != nil {
			return web.Fail(err)
		}
		scope := rbac.HotelScopeAll
		assignedIDs := []int64{}
		if roleName == models.RoleAdmin {
			restricted, ids, err := rbac.AdminHotelScope(r, &u)
			if err != nil {
				return web.Fail(err)
			}
			if restricted {
				scope = rbac.HotelScopeAssigned
				assignedIDs = ids
			}
		}
		rows = append(rows, AdminAccountRow{
			ID:               u.ID,
			Name:             u.Name,
			Email:            u.Email,
			Role:             roleName,
			Permissions:      perms,
			HotelScope:       scope,
			AssignedHotelIDs: assignedIDs,
		})
	}

	if r.WantsJSON() && r.Header.Get("X-Inertia") == "" {
		return web.JSON(map[string]any{
			"admins":              rows,
			"all_permissions":     allPermissions,
			"default_admin_perms": defaultAdminPerms,
			"all_hotels":          allHotels,
		})
	}

	return inertia.Render("Admin/Admins/Index", inertia.Props{
		"admins":            rows,
		"allPermissions":    allPermissions,
		"defaultAdminPerms": defaultAdminPerms,
		"allHotels":         allHotels,
	})
}
