package seeders

import (
	"context"
	"fmt"

	"go.laravel.com/db"
)

func seedRolesAndPermissions(ctx context.Context) error {
	roles := []struct {
		Name         string
		Description  string
		IsSuperAdmin bool
		PortalAccess string
	}{
		{"superadmin", "Full unrestricted platform control including managing users, roles, and permissions", true, "admin"},
		{"admin", "Manages platform operations, hoteliers, agents, B2B pricing, and audit oversight", false, "admin"},
		{"hotelier", "Manages their own hotel properties, room modes, and contracted allotment", false, "hotelier"},
		{"agent", "Books pre-purchased TripFactory B2B room allotment via API", false, "agent"},
	}

	for _, role := range roles {
		_, err := db.Exec(ctx, `
			INSERT INTO roles (name, description, is_superadmin, portal_access, created_at, updated_at)
			VALUES (?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
			ON CONFLICT (name) DO UPDATE SET
				is_superadmin = EXCLUDED.is_superadmin,
				portal_access = EXCLUDED.portal_access,
				updated_at = CURRENT_TIMESTAMP
		`, role.Name, role.Description, role.IsSuperAdmin, role.PortalAccess)
		if err != nil {
			return fmt.Errorf("seeding role %s: %w", role.Name, err)
		}
	}

	permissions := []struct {
		Name        string
		Module      string
		Description string
		Roles       []string
	}{
		{"hotelier.view", "hotelier", "View hoteliers", []string{"admin"}},
		{"hotelier.create", "hotelier", "Create hoteliers", []string{"admin"}},
		{"hotelier.update", "hotelier", "Update hoteliers", []string{"admin"}},
		{"hotelier.delete", "hotelier", "Delete hoteliers", []string{"admin"}},

		{"hotel.view", "hotel", "View hotels", []string{"admin", "hotelier"}},
		{"hotel.create", "hotel", "Create hotels", []string{"admin", "hotelier"}},
		{"hotel.update", "hotel", "Update hotels", []string{"hotelier"}},
		{"hotel.delete", "hotel", "Delete hotels", []string{"admin", "hotelier"}},

		{"agent.view", "agent", "View travel agents", []string{"admin"}},
		{"agent.create", "agent", "Create travel agents", []string{"admin"}},
		{"agent.update", "agent", "Update travel agents", []string{"admin"}},
		{"agent.delete", "agent", "Delete travel agents", []string{"admin"}},

		{"catalog.search", "catalog", "Search B2B hotel catalog & live availability", []string{"superadmin", "agent"}},
		{"booking.view", "booking", "View B2B bookings", []string{"superadmin", "admin", "hotelier", "agent"}},
		{"booking.create", "booking", "Create B2B bookings from platform allotment", []string{"superadmin", "agent"}},
		{"booking.cancel", "booking", "Cancel B2B bookings", []string{"superadmin", "admin", "agent"}},
		{"booking.approve", "booking", "Approve or reject on-request B2B bookings", []string{"superadmin", "admin", "hotelier"}},

		{"admin.view", "users", "View user accounts & permissions", []string{"superadmin"}},
		{"admin.create", "users", "Create new user accounts", []string{"superadmin"}},
		{"admin.update", "users", "Edit user roles, permissions & territory scope", []string{"superadmin"}},
		{"admin.delete", "users", "Delete user accounts", []string{"superadmin"}},

		{"role.view", "roles", "View RBAC roles & permission matrices", []string{"superadmin"}},
		{"role.manage", "roles", "Create, edit & delete custom RBAC roles", []string{"superadmin"}},

		{"audit.view", "audit", "View hotel & platform audit trail", []string{"superadmin", "admin"}},
		{"branding.manage", "branding", "Configure platform logo, brand name & theme colors", []string{"superadmin", "admin"}},
	}

	for _, permission := range permissions {
		_, err := db.Exec(ctx,
			`INSERT INTO permissions (name, module, description, created_at, updated_at)
			 VALUES (?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
			 ON CONFLICT (name) DO UPDATE SET
			   module = EXCLUDED.module,
			   description = EXCLUDED.description,
			   updated_at = CURRENT_TIMESTAMP`,
			permission.Name, permission.Module, permission.Description,
		)
		if err != nil {
			return fmt.Errorf("seeding permission %s: %w", permission.Name, err)
		}

		for _, roleName := range permission.Roles {
			_, err := db.Exec(ctx,
				`INSERT INTO role_permissions (role_id, permission_id, created_at, updated_at)
				 SELECT r.id, p.id, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
				 FROM roles r CROSS JOIN permissions p
				 WHERE r.name = ? AND p.name = ?
				 ON CONFLICT (role_id, permission_id) DO NOTHING`,
				roleName, permission.Name,
			)
			if err != nil {
				return fmt.Errorf("assigning permission %s to role %s: %w", permission.Name, roleName, err)
			}
		}
	}

	return nil
}
