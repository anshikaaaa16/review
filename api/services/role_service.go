package services

import (
	"context"
	"strings"

	"app/models"
	"app/rbac"
	"app/repositories"
)

type RoleRow struct {
	models.Role
	UsersCount  int64    `json:"users_count"`
	Permissions []string `json:"permissions"`
}

type RoleInput struct {
	Name         string
	Description  *string
	PortalAccess string
	IsSuperAdmin bool
	Permissions  []string
}

type RoleService struct {
	tx    repositories.TxRunner
	roles repositories.RoleRepository
}

func NewRoleService(tx repositories.TxRunner, roles repositories.RoleRepository) *RoleService {
	return &RoleService{tx: tx, roles: roles}
}

func (s *RoleService) List(ctx context.Context) ([]RoleRow, []models.Permission, error) {
	roles, err := s.roles.ListRoles(ctx)
	if err != nil {
		return nil, nil, err
	}
	perms, err := s.roles.ListAllPermissions(ctx)
	if err != nil {
		return nil, nil, err
	}
	counts, err := s.roles.CountUsersByRole(ctx)
	if err != nil {
		return nil, nil, err
	}
	rolePerms, err := s.roles.ListAllRoleDefaultPermissions(ctx)
	if err != nil {
		return nil, nil, err
	}
	allPermNames := make([]string, 0, len(perms))
	for _, p := range perms {
		allPermNames = append(allPermNames, p.Name)
	}

	rows := make([]RoleRow, 0, len(roles))
	for _, r := range roles {
		rp := rolePerms[r.Name]
		if r.IsSuperAdmin {
			rp = allPermNames
		}
		if rp == nil {
			rp = []string{}
		}
		rows = append(rows, RoleRow{
			Role:        r,
			UsersCount:  counts[r.ID],
			Permissions: rp,
		})
	}
	return rows, perms, nil
}

func (s *RoleService) Create(ctx context.Context, in RoleInput) (*models.Role, error) {
	name := strings.TrimSpace(strings.ToLower(in.Name))
	if name == "" {
		return nil, &ValidationError{Field: "name", Message: "Role name is required."}
	}
	if dup, err := s.roles.RoleNameExistsExcept(ctx, name, 0); err != nil {
		return nil, err
	} else if dup {
		return nil, &ValidationError{Field: "name", Message: "A role with this name already exists."}
	}
	portal := normalizePortal(in.PortalAccess)
	var created *models.Role
	err := s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		r, err := s.roles.CreateRole(txCtx, name, trimOptStr(in.Description), portal, in.IsSuperAdmin)
		if err != nil {
			return err
		}
		created = r
		if !r.IsSuperAdmin {
			return s.roles.SyncRolePermissions(txCtx, r.ID, in.Permissions)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	rbac.InvalidateAll()
	return created, nil
}

func (s *RoleService) Update(ctx context.Context, roleID int64, in RoleInput) (*models.Role, error) {
	existing, err := s.roles.FindRoleByID(ctx, roleID)
	if err != nil || existing == nil {
		if err == nil {
			err = ErrNotFound
		}
		return nil, err
	}
	name := strings.TrimSpace(strings.ToLower(in.Name))
	if name == "" {
		return nil, &ValidationError{Field: "name", Message: "Role name is required."}
	}
	if dup, err := s.roles.RoleNameExistsExcept(ctx, name, existing.ID); err != nil {
		return nil, err
	} else if dup {
		return nil, &ValidationError{Field: "name", Message: "Another role already uses this name."}
	}
	if existing.IsSuperAdmin && !in.IsSuperAdmin {
		cnt, err := s.roles.CountSuperAdminRoles(ctx)
		if err != nil {
			return nil, err
		}
		if cnt <= 1 {
			return nil, &ValidationError{Field: "is_superadmin", Message: "Cannot remove SuperAdmin flag from the last SuperAdmin role."}
		}
	}
	portal := normalizePortal(in.PortalAccess)
	var updated *models.Role
	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		r, err := s.roles.UpdateRole(txCtx, existing.ID, name, trimOptStr(in.Description), portal, in.IsSuperAdmin)
		if err != nil {
			return err
		}
		updated = r
		if !r.IsSuperAdmin {
			return s.roles.SyncRolePermissions(txCtx, r.ID, in.Permissions)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	rbac.InvalidateRole(existing.ID)
	return updated, nil
}

func (s *RoleService) Delete(ctx context.Context, roleID int64) (*models.Role, error) {
	existing, err := s.roles.FindRoleByID(ctx, roleID)
	if err != nil || existing == nil {
		if err == nil {
			err = ErrNotFound
		}
		return nil, err
	}
	if existing.IsSuperAdmin {
		cnt, err := s.roles.CountSuperAdminRoles(ctx)
		if err != nil {
			return nil, err
		}
		if cnt <= 1 {
			return nil, &ValidationError{Field: "role", Message: "Cannot delete the last SuperAdmin role."}
		}
	}
	counts, err := s.roles.CountUsersByRole(ctx)
	if err != nil {
		return nil, err
	}
	if counts[existing.ID] > 0 {
		return nil, &ValidationError{Field: "role", Message: "Cannot delete a role while users are still assigned to it. Reassign those users first."}
	}
	if err := s.roles.DeleteRole(ctx, existing.ID); err != nil {
		return nil, err
	}
	rbac.InvalidateAll()
	return existing, nil
}

func normalizePortal(raw string) string {
	switch strings.TrimSpace(strings.ToLower(raw)) {
	case "hotelier":
		return "hotelier"
	case "agent":
		return "agent"
	default:
		return "admin"
	}
}

type PermissionInput struct {
	Name        string
	Module      string
	Description *string
}

func (s *RoleService) CreatePermission(ctx context.Context, in PermissionInput) (*models.Permission, error) {
	name := strings.TrimSpace(strings.ToLower(in.Name))
	module := strings.TrimSpace(strings.ToLower(in.Module))
	if name == "" {
		return nil, &ValidationError{Field: "name", Message: "Permission key is required (e.g. reports.export)."}
	}
	if module == "" {
		if parts := strings.SplitN(name, ".", 2); len(parts) > 0 && parts[0] != "" {
			module = parts[0]
		} else {
			module = "general"
		}
	}
	if dup, err := s.roles.PermissionNameExistsExcept(ctx, name, 0); err != nil {
		return nil, err
	} else if dup {
		return nil, &ValidationError{Field: "name", Message: "A permission with this key already exists."}
	}
	created, err := s.roles.CreatePermission(ctx, name, module, trimOptStr(in.Description))
	if err != nil {
		return nil, err
	}
	rbac.InvalidateAll()
	return created, nil
}

func (s *RoleService) UpdatePermission(ctx context.Context, permID int64, in PermissionInput) (*models.Permission, error) {
	existing, err := s.roles.FindPermissionByID(ctx, permID)
	if err != nil || existing == nil {
		if err == nil {
			err = ErrNotFound
		}
		return nil, err
	}
	name := strings.TrimSpace(strings.ToLower(in.Name))
	module := strings.TrimSpace(strings.ToLower(in.Module))
	if name == "" {
		return nil, &ValidationError{Field: "name", Message: "Permission key is required."}
	}
	if module == "" {
		module = existing.Module
	}
	if dup, err := s.roles.PermissionNameExistsExcept(ctx, name, existing.ID); err != nil {
		return nil, err
	} else if dup {
		return nil, &ValidationError{Field: "name", Message: "Another permission already uses this key."}
	}
	updated, err := s.roles.UpdatePermission(ctx, existing.ID, name, module, trimOptStr(in.Description))
	if err != nil {
		return nil, err
	}
	rbac.InvalidateAll()
	return updated, nil
}

func (s *RoleService) DeletePermission(ctx context.Context, permID int64) (*models.Permission, error) {
	existing, err := s.roles.FindPermissionByID(ctx, permID)
	if err != nil || existing == nil {
		if err == nil {
			err = ErrNotFound
		}
		return nil, err
	}
	if err := s.roles.DeletePermission(ctx, existing.ID); err != nil {
		return nil, err
	}
	rbac.InvalidateAll()
	return existing, nil
}
