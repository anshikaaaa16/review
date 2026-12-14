package repositories

import (
	"context"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func (PostgresUsersAdminRepo) ListAdminsAndSuperAdmins(ctx context.Context, roleIDs []int64) ([]models.User, error) {
	return model.Query[models.User]().WhereIn("role_id", roleIDs).OrderBy("id").Get(ctx)
}

func (PostgresUsersAdminRepo) ListAllUsers(ctx context.Context) ([]models.User, error) {
	return model.Query[models.User]().OrderBy("id").Get(ctx)
}

func (PostgresUsersAdminRepo) ListAllRoles(ctx context.Context) ([]models.Role, error) {
	rows, err := db.Select[models.Role](ctx, "SELECT * FROM roles ORDER BY id")
	return orEmpty(rows), err
}

func (PostgresUsersAdminRepo) ListAllPermissions(ctx context.Context) ([]models.Permission, error) {
	rows, err := db.Select[models.Permission](ctx, "SELECT * FROM permissions ORDER BY module, name")
	return orEmpty(rows), err
}

func (PostgresUsersAdminRepo) ListAllRoleDefaultPermissions(ctx context.Context) (map[string][]string, error) {
	type rpRow struct {
		RoleName string `db:"role_name"`
		PermName string `db:"perm_name"`
	}
	rows, err := db.Select[rpRow](ctx, `
		SELECT r.name AS role_name, p.name AS perm_name
		FROM roles r
		INNER JOIN role_permissions rp ON rp.role_id = r.id
		INNER JOIN permissions p ON p.id = rp.permission_id
		ORDER BY r.name, p.name
	`)
	if err != nil {
		return nil, err
	}
	out := make(map[string][]string)
	for _, row := range rows {
		out[row.RoleName] = append(out[row.RoleName], row.PermName)
	}
	return out, nil
}

func (PostgresUsersAdminRepo) ListAssignablePermissions(ctx context.Context, excluded []string) ([]models.Permission, error) {
	rows, err := db.Select[models.Permission](ctx, "SELECT * FROM permissions WHERE name NOT IN (?) ORDER BY module, name", db.In(excluded))
	return orEmpty(rows), err
}

func (PostgresUsersAdminRepo) ListRolePermissionNames(ctx context.Context, roleID int64) ([]string, error) {
	return db.Select[string](ctx, "SELECT p.name FROM permissions p INNER JOIN role_permissions rp ON rp.permission_id = p.id WHERE rp.role_id = ? ORDER BY p.name", roleID)
}

func (PostgresUsersAdminRepo) ListHotelOptions(ctx context.Context) ([]HotelOption, error) {
	rows, err := db.Select[HotelOption](ctx, "SELECT id, name, city FROM hotels ORDER BY name, id")
	return orEmpty(rows), err
}

func (PostgresUsersAdminRepo) EmailExistsExcept(ctx context.Context, email string, exceptID int64) (bool, error) {
	if exceptID <= 0 {
		return db.SelectOne[bool](ctx, "SELECT EXISTS(SELECT 1 FROM users WHERE LOWER(email) = ?)", email)
	}
	return db.SelectOne[bool](ctx, "SELECT EXISTS(SELECT 1 FROM users WHERE LOWER(email) = ? AND id <> ?)", email, exceptID)
}

func (PostgresUsersAdminRepo) InsertAdminUser(ctx context.Context, name, email, hashed string, roleID int64, scope string) (int64, error) {
	return db.SelectOne[int64](ctx, "INSERT INTO users (name, email, password, role_id, hotel_scope, created_at, updated_at) VALUES (?, ?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP) RETURNING id", name, email, hashed, roleID, scope)
}

func (PostgresUsersAdminRepo) UpdateAdminUser(ctx context.Context, id int64, name, email string, hashed *string, roleID int64, scope string) error {
	if hashed != nil {
		_, err := db.Exec(ctx, "UPDATE users SET name = ?, email = ?, password = ?, role_id = ?, hotel_scope = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?", name, email, *hashed, roleID, scope, id)
		return err
	}
	_, err := db.Exec(ctx, "UPDATE users SET name = ?, email = ?, role_id = ?, hotel_scope = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?", name, email, roleID, scope, id)
	return err
}

func (PostgresUsersAdminRepo) ClearAdminOverrides(ctx context.Context, userID int64) error {
	_, _ = db.Exec(ctx, "DELETE FROM user_permissions WHERE user_id = ?", userID)
	_, _ = db.Exec(ctx, "DELETE FROM admin_hotels WHERE admin_id = ?", userID)
	return nil
}

func (PostgresUsersAdminRepo) SyncUserPermissions(ctx context.Context, userID int64, enabledNames []string) error {
	allPerms, err := db.Select[models.Permission](ctx, "SELECT * FROM permissions")
	if err != nil {
		return err
	}
	for _, p := range allPerms {
		granted := slices.Contains(enabledNames, p.Name)
		if _, err := db.Exec(ctx, "INSERT INTO user_permissions (user_id, permission_id, granted, created_at, updated_at) VALUES (?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP) ON CONFLICT (user_id, permission_id) DO UPDATE SET granted = EXCLUDED.granted, updated_at = CURRENT_TIMESTAMP", userID, p.ID, granted); err != nil {
			return err
		}
	}
	return nil
}

func (PostgresUsersAdminRepo) SyncAdminHotels(ctx context.Context, adminID int64, scope string, hotelIDs []int64) error {
	if _, err := db.Exec(ctx, "DELETE FROM admin_hotels WHERE admin_id = ?", adminID); err != nil {
		return err
	}
	if scope != "assigned" || len(hotelIDs) == 0 {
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
		if _, err := db.Exec(ctx, "INSERT INTO admin_hotels (admin_id, hotel_id, created_at) VALUES (?, ?, CURRENT_TIMESTAMP) ON CONFLICT (admin_id, hotel_id) DO NOTHING", adminID, hid); err != nil {
			return err
		}
	}
	return nil
}
