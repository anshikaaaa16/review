package rbac

import (
	"context"
	"fmt"
	"slices"

	"go.laravel.com/db"

	"app/models"
)

func RoleIDByName(ctx context.Context, roleName string) (int64, error) {
	id, err := db.SelectOne[int64](
		ctx,
		"SELECT id FROM roles WHERE name = ?",
		roleName,
	)
	if err != nil {
		return 0, fmt.Errorf("finding role %q: %w", roleName, err)
	}

	return id, nil
}

func UserRole(ctx context.Context, user *models.User) (string, error) {
	if user == nil || user.RoleID == nil {
		return "", nil
	}

	role, err := db.SelectOne[string](
		ctx,
		"SELECT name FROM roles WHERE id = ?",
		*user.RoleID,
	)
	if db.IsNotFound(err) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("loading user role: %w", err)
	}

	return role, nil
}

func HasRole(ctx context.Context, user *models.User, roleNames ...string) (bool, error) {
	if user == nil || user.RoleID == nil || len(roleNames) == 0 {
		return false, nil
	}

	role, err := UserRole(ctx, user)
	if err != nil {
		return false, err
	}
	if role == "" {
		return false, nil
	}
	if slices.Contains(roleNames, role) {
		return true, nil
	}
	// SuperAdmin inherits all Admin role access automatically.
	if role == models.RoleSuperAdmin && slices.Contains(roleNames, models.RoleAdmin) {
		return true, nil
	}
	return false, nil
}

func UserPermissions(ctx context.Context, user *models.User) ([]string, error) {
	if user == nil || user.RoleID == nil {
		return []string{}, nil
	}

	role, err := UserRole(ctx, user)
	if err != nil {
		return nil, err
	}
	if role == models.RoleSuperAdmin {
		permissions, err := db.Select[string](ctx, "SELECT name FROM permissions ORDER BY name")
		if err != nil {
			return nil, fmt.Errorf("loading superadmin permissions: %w", err)
		}
		if permissions == nil {
			return []string{}, nil
		}
		return permissions, nil
	}

	// Effective permissions = user_permissions override when present, else role_permissions default.
	permissions, err := db.Select[string](
		ctx,
		`SELECT p.name
		 FROM permissions p
		 LEFT JOIN role_permissions rp ON rp.permission_id = p.id AND rp.role_id = ?
		 LEFT JOIN user_permissions up ON up.permission_id = p.id AND up.user_id = ?
		 WHERE COALESCE(up.granted, rp.permission_id IS NOT NULL) = true
		 ORDER BY p.name`,
		*user.RoleID,
		user.ID,
	)
	if err != nil {
		return nil, fmt.Errorf("loading user permissions: %w", err)
	}
	if permissions == nil {
		return []string{}, nil
	}

	return permissions, nil
}

// UserPermissionItems returns the user's effective Permission rows (including module and human-readable description) directly from PostgreSQL.
func UserPermissionItems(ctx context.Context, user *models.User) ([]models.Permission, error) {
	if user == nil || user.RoleID == nil {
		return []models.Permission{}, nil
	}

	role, err := UserRole(ctx, user)
	if err != nil {
		return nil, err
	}
	if role == models.RoleSuperAdmin {
		items, err := db.Select[models.Permission](ctx, "SELECT * FROM permissions ORDER BY module, name")
		if err != nil {
			return nil, fmt.Errorf("loading superadmin permission items: %w", err)
		}
		if items == nil {
			return []models.Permission{}, nil
		}
		return items, nil
	}

	items, err := db.Select[models.Permission](
		ctx,
		`SELECT p.*
		 FROM permissions p
		 LEFT JOIN role_permissions rp ON rp.permission_id = p.id AND rp.role_id = ?
		 LEFT JOIN user_permissions up ON up.permission_id = p.id AND up.user_id = ?
		 WHERE COALESCE(up.granted, rp.permission_id IS NOT NULL) = true
		 ORDER BY p.module, p.name`,
		*user.RoleID,
		user.ID,
	)
	if err != nil {
		return nil, fmt.Errorf("loading user permission items: %w", err)
	}
	if items == nil {
		return []models.Permission{}, nil
	}

	return items, nil
}

func HasPermission(ctx context.Context, user *models.User, permissionKey string) (bool, error) {
	if user == nil || user.RoleID == nil || permissionKey == "" {
		return false, nil
	}

	role, err := UserRole(ctx, user)
	if err != nil {
		return false, err
	}
	if role == models.RoleSuperAdmin {
		return true, nil
	}

	allowed, err := db.SelectOne[bool](
		ctx,
		`SELECT EXISTS (
			SELECT 1
			FROM permissions p
			LEFT JOIN role_permissions rp ON rp.permission_id = p.id AND rp.role_id = ?
			LEFT JOIN user_permissions up ON up.permission_id = p.id AND up.user_id = ?
			WHERE p.name = ? AND COALESCE(up.granted, rp.permission_id IS NOT NULL) = true
		)`,
		*user.RoleID,
		user.ID,
		permissionKey,
	)
	if err != nil {
		return false, fmt.Errorf("checking permission %q: %w", permissionKey, err)
	}

	return allowed, nil
}

func HasAnyPermission(ctx context.Context, user *models.User, permissionKeys ...string) (bool, error) {
	if user == nil || user.RoleID == nil || len(permissionKeys) == 0 {
		return false, nil
	}

	role, err := UserRole(ctx, user)
	if err != nil {
		return false, err
	}
	if role == models.RoleSuperAdmin {
		return true, nil
	}

	allowed, err := db.SelectOne[bool](
		ctx,
		`SELECT EXISTS (
			SELECT 1
			FROM permissions p
			LEFT JOIN role_permissions rp ON rp.permission_id = p.id AND rp.role_id = ?
			LEFT JOIN user_permissions up ON up.permission_id = p.id AND up.user_id = ?
			WHERE p.name IN (?) AND COALESCE(up.granted, rp.permission_id IS NOT NULL) = true
		)`,
		*user.RoleID,
		user.ID,
		db.In(permissionKeys),
	)
	if err != nil {
		return false, fmt.Errorf("checking permissions: %w", err)
	}

	return allowed, nil
}
