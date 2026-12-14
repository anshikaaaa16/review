package seeders

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

func seedDefaultUsers(ctx context.Context) error {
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
			db.Values{"name": u.Name, "password": password, "role_id": u.RoleID},
		)
		if err != nil {
			return fmt.Errorf("seeding user %s: %w", u.Email, err)
		}
	}

	return nil
}
