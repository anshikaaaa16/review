package rbac

import (
	"context"
	"fmt"
	"slices"

	"go.laravel.com/db"

	"app/models"
)

func RoleIDByName(ctx context.Context, roleName string) (int64, error) {
	id, err := db.SelectOne[int64](ctx, "SELECT id FROM roles WHERE LOWER(name) = LOWER(?)", roleName)
	if err != nil {
		return 0, fmt.Errorf("finding role %q: %w", roleName, err)
	}
	return id, nil
}

// Resolve loads the user's Role and effective Permissions cache-first, falling back to PostgreSQL on cache miss.
func Resolve(ctx context.Context, user *models.User) (*AuthSnapshot, error) {
	if user == nil || user.RoleID == nil {
		return &AuthSnapshot{
			Permissions: []string{},
			PermSet:     map[string]struct{}{},
			Items:       []models.Permission{},
		}, nil
	}
	roleID := *user.RoleID
	return defaultCache.GetOrLoad(ctx, user.ID, roleID, func(ctx context.Context) (*AuthSnapshot, error) {
		role, err := db.SelectOne[models.Role](ctx, "SELECT * FROM roles WHERE id = ?", roleID)
		if db.IsNotFound(err) {
			return &AuthSnapshot{
				UserID:      user.ID,
				RoleID:      roleID,
				Permissions: []string{},
				PermSet:     map[string]struct{}{},
				Items:       []models.Permission{},
			}, nil
		}
		if err != nil {
			return nil, fmt.Errorf("loading role %d: %w", roleID, err)
		}

		var items []models.Permission
		if role.IsSuperAdmin {
			items, err = db.Select[models.Permission](ctx, "SELECT * FROM permissions ORDER BY module, name")
		} else {
			items, err = db.Select[models.Permission](ctx, `
				SELECT p.*
				FROM permissions p
				LEFT JOIN role_permissions rp ON rp.permission_id = p.id AND rp.role_id = ?
				LEFT JOIN user_permissions up ON up.permission_id = p.id AND up.user_id = ?
				WHERE COALESCE(up.granted, rp.permission_id IS NOT NULL) = true
				ORDER BY p.module, p.name
			`, roleID, user.ID)
		}
		if err != nil {
			return nil, fmt.Errorf("loading user permissions: %w", err)
		}
		if items == nil {
			items = []models.Permission{}
		}

		names := make([]string, 0, len(items))
		permSet := make(map[string]struct{}, len(items))
		for _, item := range items {
			names = append(names, item.Name)
			permSet[item.Name] = struct{}{}
		}
		slices.Sort(names)

		return &AuthSnapshot{
			UserID:      user.ID,
			RoleID:      roleID,
			Role:        &role,
			Permissions: names,
			PermSet:     permSet,
			Items:       items,
		}, nil
	})
}

func UserRoleRecord(ctx context.Context, user *models.User) (*models.Role, error) {
	snap, err := Resolve(ctx, user)
	if err != nil {
		return nil, err
	}
	return snap.Role, nil
}

func UserRole(ctx context.Context, user *models.User) (string, error) {
	role, err := UserRoleRecord(ctx, user)
	if err != nil || role == nil {
		return "", err
	}
	return role.Name, nil
}

func IsSuperAdmin(ctx context.Context, user *models.User) (bool, error) {
	role, err := UserRoleRecord(ctx, user)
	if err != nil || role == nil {
		return false, err
	}
	return role.IsSuperAdmin, nil
}

func PortalAccess(ctx context.Context, user *models.User) (string, error) {
	role, err := UserRoleRecord(ctx, user)
	if err != nil || role == nil {
		return "", err
	}
	return role.PortalAccess, nil
}

func HasPortalAccess(ctx context.Context, user *models.User, portals ...string) (bool, error) {
	portal, err := PortalAccess(ctx, user)
	if err != nil || portal == "" {
		return false, err
	}
	return slices.Contains(portals, portal), nil
}

func HasRole(ctx context.Context, user *models.User, roleNames ...string) (bool, error) {
	if len(roleNames) == 0 {
		return false, nil
	}
	role, err := UserRoleRecord(ctx, user)
	if err != nil || role == nil {
		return false, err
	}
	if slices.Contains(roleNames, role.Name) {
		return true, nil
	}
	if role.IsSuperAdmin && slices.Contains(roleNames, "admin") {
		return true, nil
	}
	return false, nil
}

func UserPermissions(ctx context.Context, user *models.User) ([]string, error) {
	snap, err := Resolve(ctx, user)
	if err != nil {
		return nil, err
	}
	return slices.Clone(snap.Permissions), nil
}

func UserPermissionItems(ctx context.Context, user *models.User) ([]models.Permission, error) {
	snap, err := Resolve(ctx, user)
	if err != nil {
		return nil, err
	}
	return slices.Clone(snap.Items), nil
}

func HasPermission(ctx context.Context, user *models.User, permissionKey string) (bool, error) {
	if permissionKey == "" {
		return false, nil
	}
	snap, err := Resolve(ctx, user)
	if err != nil {
		return false, err
	}
	return snap.HasPermission(permissionKey), nil
}

func HasAnyPermission(ctx context.Context, user *models.User, permissionKeys ...string) (bool, error) {
	if len(permissionKeys) == 0 {
		return false, nil
	}
	snap, err := Resolve(ctx, user)
	if err != nil {
		return false, err
	}
	for _, key := range permissionKeys {
		if snap.HasPermission(key) {
			return true, nil
		}
	}
	return false, nil
}
