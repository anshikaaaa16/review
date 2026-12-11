package seeders

import (
	"context"
	"fmt"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

var All = []laravel.Seeder{
	{Name: "rbac", Run: seedRolesAndPermissions, WithoutEvents: true},
	{Name: "taxonomies", Run: seedTaxonomies, WithoutEvents: true},
	{Name: "demo", Run: seedDemoData, WithoutEvents: true},
	{Name: "database", Run: database, WithoutEvents: true},
}

func database(ctx context.Context) error {
	if err := laravel.CallSeeder(ctx, "rbac"); err != nil {
		return err
	}
	if err := laravel.CallSeeder(ctx, "taxonomies"); err != nil {
		return err
	}

	superAdminRoleID, err := db.SelectOne[int64](ctx, "SELECT id FROM roles WHERE name = ?", models.RoleSuperAdmin)
	if err != nil {
		return fmt.Errorf("finding superadmin role: %w", err)
	}

	adminRoleID, err := db.SelectOne[int64](ctx, "SELECT id FROM roles WHERE name = ?", models.RoleAdmin)
	if err != nil {
		return fmt.Errorf("finding admin role: %w", err)
	}

	hotelierRoleID, err := db.SelectOne[int64](ctx, "SELECT id FROM roles WHERE name = ?", models.RoleHotelier)
	if err != nil {
		return fmt.Errorf("finding hotelier role: %w", err)
	}

	agentRoleID, err := db.SelectOne[int64](ctx, "SELECT id FROM roles WHERE name = ?", models.RoleAgent)
	if err != nil {
		return fmt.Errorf("finding agent role: %w", err)
	}

	password, err := hash.Make(ctx, "password")
	if err != nil {
		return fmt.Errorf("hashing default password: %w", err)
	}

	defaultUsers := []struct {
		Name   string
		Email  string
		RoleID *int64
	}{
		{"Super Administrator", "superadmin@example.com", &superAdminRoleID},
		{"Platform Admin", "admin@example.com", &adminRoleID},
		{"Sample Hotelier", "hotelier@example.com", &hotelierRoleID},
		{"Skyline Travel Agent", "agent@example.com", &agentRoleID},
		{"Test User", "test@example.com", nil},
	}

	for _, u := range defaultUsers {
		_, _, err := model.FirstOrCreate[models.User](
			ctx,
			db.Values{"email": u.Email},
			db.Values{
				"name":     u.Name,
				"password": password,
				"role_id":  u.RoleID,
			},
		)
		if err != nil {
			return fmt.Errorf("seeding user %s: %w", u.Email, err)
		}
	}

	if err := laravel.CallSeeder(ctx, "demo"); err != nil {
		return err
	}

	return nil
}

func seedRolesAndPermissions(ctx context.Context) error {
	roles := []struct {
		Name        string
		Description string
	}{
		{models.RoleSuperAdmin, "Full unrestricted platform control including managing admins and per-admin permissions"},
		{models.RoleAdmin, "Manages platform operations, hoteliers, agents, B2B pricing, and audit oversight"},
		{models.RoleHotelier, "Manages their own hotel properties, room modes, and contracted allotment"},
		{models.RoleAgent, "Books pre-purchased TripFactory B2B room allotment via API"},
	}

	for _, role := range roles {
		_, err := db.Exec(ctx,
			`INSERT INTO roles (name, description, created_at, updated_at)
			 VALUES (?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
			 ON CONFLICT (name) DO NOTHING`,
			role.Name, role.Description,
		)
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
		{models.PermissionHotelierView, "hotelier", "View hoteliers", []string{models.RoleAdmin}},
		{models.PermissionHotelierCreate, "hotelier", "Create hoteliers", []string{models.RoleAdmin}},
		{models.PermissionHotelierUpdate, "hotelier", "Update hoteliers", []string{models.RoleAdmin}},
		{models.PermissionHotelierDelete, "hotelier", "Delete hoteliers", []string{models.RoleAdmin}},

		{models.PermissionHotelView, "hotel", "View hotels", []string{models.RoleAdmin, models.RoleHotelier}},
		{models.PermissionHotelCreate, "hotel", "Create hotels", []string{models.RoleAdmin, models.RoleHotelier}},
		{models.PermissionHotelUpdate, "hotel", "Update hotels", []string{models.RoleHotelier}},
		{models.PermissionHotelDelete, "hotel", "Delete hotels", []string{models.RoleAdmin, models.RoleHotelier}},

		{models.PermissionAgentView, "agent", "View travel agents", []string{models.RoleAdmin}},
		{models.PermissionAgentCreate, "agent", "Create travel agents", []string{models.RoleAdmin}},
		{models.PermissionAgentUpdate, "agent", "Update travel agents", []string{models.RoleAdmin}},
		{models.PermissionAgentDelete, "agent", "Delete travel agents", []string{models.RoleAdmin}},

		{models.PermissionCatalogSearch, "catalog", "Search B2B hotel catalog & live availability", []string{models.RoleSuperAdmin, models.RoleAgent}},
		{models.PermissionBookingView, "booking", "View B2B bookings", []string{models.RoleSuperAdmin, models.RoleAdmin, models.RoleHotelier, models.RoleAgent}},
		{models.PermissionBookingCreate, "booking", "Create B2B bookings from platform allotment", []string{models.RoleSuperAdmin, models.RoleAgent}},
		{models.PermissionBookingCancel, "booking", "Cancel B2B bookings", []string{models.RoleSuperAdmin, models.RoleAdmin, models.RoleAgent}},
		{models.PermissionBookingApprove, "booking", "Approve or reject on-request B2B bookings", []string{models.RoleSuperAdmin, models.RoleAdmin, models.RoleHotelier}},

		{models.PermissionAdminView, "admin", "View admin accounts & permissions", []string{models.RoleSuperAdmin}},
		{models.PermissionAdminCreate, "admin", "Create new admin accounts", []string{models.RoleSuperAdmin}},
		{models.PermissionAdminUpdate, "admin", "Edit admin permissions & toggles", []string{models.RoleSuperAdmin}},
		{models.PermissionAdminDelete, "admin", "Delete admin accounts", []string{models.RoleSuperAdmin}},

		{models.PermissionAuditView, "audit", "View hotel & platform audit trail", []string{models.RoleSuperAdmin, models.RoleAdmin}},
		{models.PermissionBrandingManage, "branding", "Configure platform logo, brand name & theme colors", []string{models.RoleSuperAdmin, models.RoleAdmin}},
	}

	for _, permission := range permissions {
		_, err := db.Exec(ctx,
			`INSERT INTO permissions (name, module, description, created_at, updated_at)
			 VALUES (?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
			 ON CONFLICT (name) DO NOTHING`,
			permission.Name,
			permission.Module,
			permission.Description,
		)
		if err != nil {
			return fmt.Errorf("seeding permission %s: %w", permission.Name, err)
		}

		for _, roleName := range permission.Roles {
			_, err := db.Exec(ctx,
				`INSERT INTO role_permissions
				 (role_id, permission_id, created_at, updated_at)
				 SELECT r.id, p.id, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
				 FROM roles r
				 CROSS JOIN permissions p
				 WHERE r.name = ? AND p.name = ?
				 ON CONFLICT (role_id, permission_id) DO NOTHING`,
				roleName,
				permission.Name,
			)
			if err != nil {
				return fmt.Errorf(
					"assigning permission %s to role %s: %w",
					permission.Name,
					roleName,
					err,
				)
			}
		}
	}

	return nil
}
