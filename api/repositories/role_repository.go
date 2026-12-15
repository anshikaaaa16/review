package repositories

import (
	"context"

	"go.laravel.com/db"

	"app/models"
)

type RoleUserCount struct {
	RoleID int64 `db:"role_id"`
	Total  int64 `db:"total"`
}

type RoleRepository interface {
	ListRoles(ctx context.Context) ([]models.Role, error)
	FindRoleByID(ctx context.Context, id int64) (*models.Role, error)
	FindRoleByName(ctx context.Context, name string) (*models.Role, error)
	RoleNameExistsExcept(ctx context.Context, name string, exceptID int64) (bool, error)
	CountSuperAdminRoles(ctx context.Context) (int64, error)
	CountUsersByRole(ctx context.Context) (map[int64]int64, error)
	ListAllPermissions(ctx context.Context) ([]models.Permission, error)
	ListAllRoleDefaultPermissions(ctx context.Context) (map[string][]string, error)
	CreateRole(ctx context.Context, name string, description *string, portalAccess string, isSuperAdmin bool) (*models.Role, error)
	UpdateRole(ctx context.Context, id int64, name string, description *string, portalAccess string, isSuperAdmin bool) (*models.Role, error)
	SyncRolePermissions(ctx context.Context, roleID int64, permNames []string) error
	DeleteRole(ctx context.Context, id int64) error
	FindPermissionByID(ctx context.Context, id int64) (*models.Permission, error)
	PermissionNameExistsExcept(ctx context.Context, name string, exceptID int64) (bool, error)
	CreatePermission(ctx context.Context, name, module string, description *string) (*models.Permission, error)
	UpdatePermission(ctx context.Context, id int64, name, module string, description *string) (*models.Permission, error)
	DeletePermission(ctx context.Context, id int64) error
}

type PostgresRoleRepo struct{}

func (PostgresRoleRepo) ListRoles(ctx context.Context) ([]models.Role, error) {
	rows, err := db.Select[models.Role](ctx, "SELECT * FROM roles ORDER BY id")
	return orEmpty(rows), err
}

func (PostgresRoleRepo) FindRoleByID(ctx context.Context, id int64) (*models.Role, error) {
	r, err := db.SelectOne[models.Role](ctx, "SELECT * FROM roles WHERE id = ?", id)
	if db.IsNotFound(err) {
		return nil, nil
	}
	return &r, err
}

func (PostgresRoleRepo) FindRoleByName(ctx context.Context, name string) (*models.Role, error) {
	r, err := db.SelectOne[models.Role](ctx, "SELECT * FROM roles WHERE LOWER(name) = LOWER(?)", name)
	if db.IsNotFound(err) {
		return nil, nil
	}
	return &r, err
}

func (PostgresRoleRepo) RoleNameExistsExcept(ctx context.Context, name string, exceptID int64) (bool, error) {
	if exceptID <= 0 {
		return db.SelectOne[bool](ctx, "SELECT EXISTS(SELECT 1 FROM roles WHERE LOWER(name) = LOWER(?))", name)
	}
	return db.SelectOne[bool](ctx, "SELECT EXISTS(SELECT 1 FROM roles WHERE LOWER(name) = LOWER(?) AND id <> ?)", name, exceptID)
}

func (PostgresRoleRepo) CountSuperAdminRoles(ctx context.Context) (int64, error) {
	return db.SelectOne[int64](ctx, "SELECT COUNT(*) FROM roles WHERE is_superadmin = true")
}

func (PostgresRoleRepo) CountUsersByRole(ctx context.Context) (map[int64]int64, error) {
	rows, err := db.Select[RoleUserCount](ctx, "SELECT role_id, COUNT(*) AS total FROM users WHERE role_id IS NOT NULL GROUP BY role_id")
	if err != nil {
		return nil, err
	}
	out := make(map[int64]int64, len(rows))
	for _, r := range rows {
		out[r.RoleID] = r.Total
	}
	return out, nil
}

func (PostgresRoleRepo) ListAllPermissions(ctx context.Context) ([]models.Permission, error) {
	rows, err := db.Select[models.Permission](ctx, "SELECT * FROM permissions ORDER BY module, name")
	return orEmpty(rows), err
}

func (PostgresRoleRepo) ListAllRoleDefaultPermissions(ctx context.Context) (map[string][]string, error) {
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

func (PostgresRoleRepo) CreateRole(ctx context.Context, name string, description *string, portalAccess string, isSuperAdmin bool) (*models.Role, error) {
	r, err := db.SelectOne[models.Role](ctx, `
		INSERT INTO roles (name, description, portal_access, is_superadmin, created_at, updated_at)
		VALUES (?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		RETURNING *
	`, name, description, portalAccess, isSuperAdmin)
	return &r, err
}

func (PostgresRoleRepo) UpdateRole(ctx context.Context, id int64, name string, description *string, portalAccess string, isSuperAdmin bool) (*models.Role, error) {
	r, err := db.SelectOne[models.Role](ctx, `
		UPDATE roles
		SET name = ?, description = ?, portal_access = ?, is_superadmin = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
		RETURNING *
	`, name, description, portalAccess, isSuperAdmin, id)
	return &r, err
}

func (PostgresRoleRepo) SyncRolePermissions(ctx context.Context, roleID int64, permNames []string) error {
	if _, err := db.Exec(ctx, "DELETE FROM role_permissions WHERE role_id = ?", roleID); err != nil {
		return err
	}
	if len(permNames) == 0 {
		return nil
	}
	_, err := db.Exec(ctx, `
		INSERT INTO role_permissions (role_id, permission_id, created_at, updated_at)
		SELECT ?, p.id, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		FROM permissions p
		WHERE p.name IN (?)
		ON CONFLICT (role_id, permission_id) DO NOTHING
	`, roleID, db.In(permNames))
	return err
}

func (PostgresRoleRepo) DeleteRole(ctx context.Context, id int64) error {
	_, err := db.Exec(ctx, "DELETE FROM roles WHERE id = ?", id)
	return err
}

func (PostgresRoleRepo) FindPermissionByID(ctx context.Context, id int64) (*models.Permission, error) {
	p, err := db.SelectOne[models.Permission](ctx, "SELECT * FROM permissions WHERE id = ?", id)
	if db.IsNotFound(err) {
		return nil, nil
	}
	return &p, err
}

func (PostgresRoleRepo) PermissionNameExistsExcept(ctx context.Context, name string, exceptID int64) (bool, error) {
	if exceptID <= 0 {
		return db.SelectOne[bool](ctx, "SELECT EXISTS(SELECT 1 FROM permissions WHERE LOWER(name) = LOWER(?))", name)
	}
	return db.SelectOne[bool](ctx, "SELECT EXISTS(SELECT 1 FROM permissions WHERE LOWER(name) = LOWER(?) AND id <> ?)", name, exceptID)
}

func (PostgresRoleRepo) CreatePermission(ctx context.Context, name, module string, description *string) (*models.Permission, error) {
	p, err := db.SelectOne[models.Permission](ctx, `
		INSERT INTO permissions (name, module, description, created_at, updated_at)
		VALUES (?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		RETURNING *
	`, name, module, description)
	return &p, err
}

func (PostgresRoleRepo) UpdatePermission(ctx context.Context, id int64, name, module string, description *string) (*models.Permission, error) {
	p, err := db.SelectOne[models.Permission](ctx, `
		UPDATE permissions
		SET name = ?, module = ?, description = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
		RETURNING *
	`, name, module, description, id)
	return &p, err
}

func (PostgresRoleRepo) DeletePermission(ctx context.Context, id int64) error {
	_, err := db.Exec(ctx, "DELETE FROM permissions WHERE id = ?", id)
	return err
}
