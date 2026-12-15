package services

import (
	"context"
	"strings"

	"go.laravel.com/hash"

	"app/models"
	"app/rbac"
)

func (s *UserService) Create(ctx context.Context, in UserAccountInput, rawPassword string) (int64, *models.Role, string, error) {
	email := strings.TrimSpace(strings.ToLower(in.Email))
	if dup, err := s.users.EmailExistsExcept(ctx, email, 0); err != nil {
		return 0, nil, "", err
	} else if dup {
		return 0, nil, "", &ValidationError{Field: "email", Message: "An account with this email already exists."}
	}
	roleName := strings.TrimSpace(strings.ToLower(in.Role))
	if roleName == "" {
		roleName = "admin"
	}
	dbRole, err := s.roles.FindRoleByName(ctx, roleName)
	if err != nil {
		return 0, nil, "", err
	}
	if dbRole == nil {
		return 0, nil, "", &ValidationError{Field: "role", Message: "The selected role does not exist in the database."}
	}
	hashed, err := hash.Make(ctx, rawPassword)
	if err != nil {
		return 0, nil, "", err
	}
	scope := rbac.HotelScopeAll
	if dbRole.PortalAccess == "admin" && !dbRole.IsSuperAdmin {
		scope = normalizeHotelScope(in.HotelScope)
	}

	var newID int64
	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		uid, err := s.users.InsertUser(txCtx, strings.TrimSpace(in.Name), email, hashed, dbRole.ID, scope)
		if err != nil {
			return err
		}
		newID = uid
		if dbRole.IsSuperAdmin {
			return nil
		}
		if err := s.users.SyncUserPermissions(txCtx, uid, in.Permissions); err != nil {
			return err
		}
		if dbRole.PortalAccess == "admin" {
			return s.users.SyncAdminHotels(txCtx, uid, scope, in.AssignedHotelIDs)
		}
		return nil
	})
	if err == nil {
		rbac.InvalidateUser(newID)
	}
	return newID, dbRole, scope, err
}

// Update modifies a user's details, role (including safe SuperAdmin downgrade when >=2 SuperAdmins exist),
// effective permissions, and admin hotel scope, invalidating the RBAC cache immediately.
func (s *UserService) Update(ctx context.Context, actor *models.User, userID int64, in UserAccountInput) (map[string]any, *models.Role, string, []int64, error) {
	target, err := s.users.FindUserByID(ctx, userID)
	if err != nil || target == nil {
		if err == nil {
			err = ErrNotFound
		}
		return nil, nil, "", nil, err
	}
	email := strings.TrimSpace(strings.ToLower(in.Email))
	if dup, err := s.users.EmailExistsExcept(ctx, email, target.ID); err != nil {
		return nil, nil, "", nil, err
	} else if dup {
		return nil, nil, "", nil, &ValidationError{Field: "email", Message: "Another account already uses this email."}
	}

	oldRoleRec, _ := rbac.UserRoleRecord(ctx, target)
	oldRoleName, oldIsSuper := "", false
	if oldRoleRec != nil {
		oldRoleName, oldIsSuper = oldRoleRec.Name, oldRoleRec.IsSuperAdmin
	}

	targetRoleName := oldRoleName
	if strings.TrimSpace(in.Role) != "" {
		targetRoleName = strings.TrimSpace(strings.ToLower(in.Role))
	}
	dbRole, err := s.roles.FindRoleByName(ctx, targetRoleName)
	if err != nil {
		return nil, nil, "", nil, err
	}
	if dbRole == nil {
		return nil, nil, "", nil, &ValidationError{Field: "role", Message: "The selected role does not exist in the database."}
	}

	// Safe Role Downgrade: allow downgrading a SuperAdmin ONLY when at least one other SuperAdmin remains.
	if oldIsSuper && !dbRole.IsSuperAdmin {
		if actor != nil && actor.ID == target.ID {
			return nil, nil, "", nil, &ValidationError{Field: "role", Message: "You cannot change the role of your own SuperAdmin account."}
		}
		superCount, err := s.users.CountSuperAdminUsers(ctx)
		if err != nil {
			return nil, nil, "", nil, err
		}
		if superCount <= 1 {
			return nil, nil, "", nil, &ValidationError{Field: "role", Message: "Cannot change the role of the last remaining SuperAdmin account."}
		}
	}

	oldPerms, _ := rbac.UserPermissions(ctx, target)
	oldRest, oldHIDs, _ := rbac.AdminHotelScope(ctx, target)
	oldScope := rbac.HotelScopeAll
	if oldRest {
		oldScope = rbac.HotelScopeAssigned
	}
	oldSnap := map[string]any{
		"name": target.Name, "email": target.Email, "role": oldRoleName,
		"permissions": oldPerms, "hotel_scope": oldScope, "assigned_hotel_ids": oldHIDs,
	}

	scope, assigned := rbac.HotelScopeAll, []int64{}
	if dbRole.PortalAccess == "admin" && !dbRole.IsSuperAdmin {
		scope, assigned = oldScope, oldHIDs
		if strings.TrimSpace(in.HotelScope) != "" {
			scope, assigned = normalizeHotelScope(in.HotelScope), in.AssignedHotelIDs
		}
	}

	var hashedPtr *string
	if in.Password != nil && strings.TrimSpace(*in.Password) != "" {
		pw := strings.TrimSpace(*in.Password)
		if len(pw) < 8 {
			return nil, nil, "", nil, &ValidationError{Field: "password", Message: "Password must be at least 8 characters."}
		}
		h, err := hash.Make(ctx, pw)
		if err != nil {
			return nil, nil, "", nil, err
		}
		hashedPtr = &h
	}

	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if err := s.users.UpdateUserAccount(txCtx, target.ID, strings.TrimSpace(in.Name), email, hashedPtr, dbRole.ID, scope); err != nil {
			return err
		}
		if dbRole.IsSuperAdmin {
			return s.users.ClearUserOverrides(txCtx, target.ID)
		}
		if err := s.users.SyncUserPermissions(txCtx, target.ID, in.Permissions); err != nil {
			return err
		}
		if dbRole.PortalAccess == "admin" && (strings.TrimSpace(in.HotelScope) != "" || oldIsSuper) {
			return s.users.SyncAdminHotels(txCtx, target.ID, scope, assigned)
		}
		return nil
	})
	if err == nil {
		rbac.InvalidateUser(target.ID)
	}
	return oldSnap, dbRole, scope, assigned, err
}

// Delete enforces safe SuperAdmin deletion rules:
// 1) Never allow self-deletion.
// 2) Never allow deleting the last remaining SuperAdmin.
// 3) Allow deleting another SuperAdmin when at least 2 SuperAdmins exist (proper offboarding).
func (s *UserService) Delete(ctx context.Context, actor *models.User, userID int64) (*models.User, string, error) {
	target, err := s.users.FindUserByID(ctx, userID)
	if err != nil || target == nil {
		if err == nil {
			err = ErrNotFound
		}
		return nil, "", err
	}
	if actor != nil && actor.ID == target.ID {
		return nil, "", &ValidationError{Field: "user", Message: "You cannot delete your own account."}
	}
	roleRec, _ := rbac.UserRoleRecord(ctx, target)
	roleName := ""
	if roleRec != nil {
		roleName = roleRec.Name
		if roleRec.IsSuperAdmin {
			superCount, err := s.users.CountSuperAdminUsers(ctx)
			if err != nil {
				return nil, "", err
			}
			if superCount <= 1 {
				return nil, "", &ValidationError{Field: "user", Message: "Cannot delete the last remaining SuperAdmin account."}
			}
		}
	}
	if err := s.users.DeleteUserModel(ctx, target); err != nil {
		return nil, "", err
	}
	rbac.InvalidateUser(target.ID)
	return target, roleName, nil
}

func normalizeHotelScope(raw string) string {
	if strings.TrimSpace(strings.ToLower(raw)) == rbac.HotelScopeAssigned {
		return rbac.HotelScopeAssigned
	}
	return rbac.HotelScopeAll
}
