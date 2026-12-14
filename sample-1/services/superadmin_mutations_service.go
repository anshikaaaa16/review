package services

import (
	"context"
	"strings"

	"go.laravel.com/hash"

	"app/models"
	"app/rbac"
)

func (s *AdminCoreService) UpdateAdmin(ctx context.Context, adminID int64, in AdminAccountInput) (map[string]any, string, string, []int64, error) {
	adminRoleID, err := rbac.RoleIDByName(ctx, models.RoleAdmin)
	if err != nil {
		return nil, "", "", nil, err
	}
	superRoleID, err := rbac.RoleIDByName(ctx, models.RoleSuperAdmin)
	if err != nil {
		return nil, "", "", nil, err
	}
	target, err := s.users.FindUserByRoleAndID(ctx, []int64{adminRoleID, superRoleID}, adminID)
	if err != nil || target == nil {
		if err == nil {
			err = ErrNotFound
		}
		return nil, "", "", nil, err
	}
	email := strings.TrimSpace(strings.ToLower(in.Email))
	if dup, err := s.users.EmailExistsExcept(ctx, email, target.ID); err != nil {
		return nil, "", "", nil, err
	} else if dup {
		return nil, "", "", nil, &ValidationError{Field: "email", Message: "Another account already uses this email."}
	}
	oldRole, _ := rbac.UserRole(ctx, target)
	targetRole := oldRole
	if strings.TrimSpace(in.Role) != "" {
		targetRole = normRole(in.Role)
	}
	if oldRole == models.RoleSuperAdmin && targetRole != models.RoleSuperAdmin {
		return nil, "", "", nil, &ValidationError{Field: "role", Message: "SuperAdmin accounts cannot be demoted."}
	}
	newRoleID := adminRoleID
	if targetRole == models.RoleSuperAdmin {
		newRoleID = superRoleID
	}
	oldPerms, _ := rbac.UserPermissions(ctx, target)
	oldRest, oldHIDs, _ := rbac.AdminHotelScope(ctx, target)
	oldScope := rbac.HotelScopeAll
	if oldRest {
		oldScope = rbac.HotelScopeAssigned
	}
	oldSnap := map[string]any{"name": target.Name, "email": target.Email, "role": oldRole, "permissions": oldPerms, "hotel_scope": oldScope, "assigned_hotel_ids": oldHIDs}
	scope, assigned := rbac.HotelScopeAll, []int64{}
	if targetRole == models.RoleAdmin {
		scope, assigned = oldScope, oldHIDs
		if strings.TrimSpace(in.HotelScope) != "" {
			scope, assigned = normScope(in.HotelScope), in.AssignedHotelIDs
		}
	}
	var hashedPtr *string
	if in.Password != nil && strings.TrimSpace(*in.Password) != "" {
		pw := strings.TrimSpace(*in.Password)
		if len(pw) < 8 {
			return nil, "", "", nil, &ValidationError{Field: "password", Message: "Password must be at least 8 characters."}
		}
		h, err := hash.Make(ctx, pw)
		if err != nil {
			return nil, "", "", nil, err
		}
		hashedPtr = &h
	}
	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if err := s.users.UpdateAdminUser(txCtx, target.ID, strings.TrimSpace(in.Name), email, hashedPtr, newRoleID, scope); err != nil {
			return err
		}
		if targetRole == models.RoleSuperAdmin {
			return s.users.ClearAdminOverrides(txCtx, target.ID)
		}
		if err := s.users.SyncUserPermissions(txCtx, target.ID, in.Permissions); err != nil {
			return err
		}
		if strings.TrimSpace(in.HotelScope) != "" || oldRole == models.RoleSuperAdmin {
			return s.users.SyncAdminHotels(txCtx, target.ID, scope, assigned)
		}
		return nil
	})
	return oldSnap, targetRole, scope, assigned, err
}

func (s *AdminCoreService) DeleteAdmin(ctx context.Context, actor *models.User, adminID int64) (*models.User, string, error) {
	adminRoleID, err := rbac.RoleIDByName(ctx, models.RoleAdmin)
	if err != nil {
		return nil, "", err
	}
	superRoleID, err := rbac.RoleIDByName(ctx, models.RoleSuperAdmin)
	if err != nil {
		return nil, "", err
	}
	target, err := s.users.FindUserByRoleAndID(ctx, []int64{adminRoleID, superRoleID}, adminID)
	if err != nil || target == nil {
		if err == nil {
			err = ErrNotFound
		}
		return nil, "", err
	}
	if actor != nil && actor.ID == target.ID {
		return nil, "", &ValidationError{Field: "admin", Message: "You cannot delete your own account."}
	}
	role, _ := rbac.UserRole(ctx, target)
	if role == models.RoleSuperAdmin {
		return nil, "", &ValidationError{Field: "admin", Message: "SuperAdmin accounts cannot be deleted."}
	}
	return target, role, s.users.DeleteUserModel(ctx, target)
}
