package services

import (
	"context"
	"strings"

	"go.laravel.com/hash"

	"app/models"
	"app/rbac"
	"app/repositories"
)

type AdminAccountRow struct {
	ID               int64    `json:"id"`
	Name             string   `json:"name"`
	Email            string   `json:"email"`
	Role             string   `json:"role"`
	Permissions      []string `json:"permissions"`
	HotelScope       string   `json:"hotel_scope"`
	AssignedHotelIDs []int64  `json:"assigned_hotel_ids"`
}

type AdminAccountInput struct {
	Name, Email, Role, HotelScope string
	Password                      *string
	Permissions                   []string
	AssignedHotelIDs              []int64
}

type AdminListData struct {
	Admins            []AdminAccountRow
	AllUsers          []AdminAccountRow
	AllRoles          []models.Role
	AllPermissions    []models.Permission
	EveryPermission   []models.Permission
	DefaultAdminPerms []string
	RoleDefaultPerms  map[string][]string
	AllHotels         []repositories.HotelOption
}

func (s *AdminCoreService) ListAdmins(ctx context.Context) (AdminListData, error) {
	var out AdminListData
	allUsersRaw, err := s.users.ListAllUsers(ctx)
	if err != nil {
		return out, err
	}
	if out.AllRoles, err = s.users.ListAllRoles(ctx); err != nil {
		return out, err
	}
	if out.EveryPermission, err = s.users.ListAllPermissions(ctx); err != nil {
		return out, err
	}
	// Load all permissions directly from the database (no hardcoded exclusion list).
	out.AllPermissions = out.EveryPermission
	if out.RoleDefaultPerms, err = s.users.ListAllRoleDefaultPermissions(ctx); err != nil {
		return out, err
	}
	out.DefaultAdminPerms = out.RoleDefaultPerms[models.RoleAdmin]
	if out.DefaultAdminPerms == nil {
		out.DefaultAdminPerms = []string{}
	}
	if out.AllHotels, err = s.users.ListHotelOptions(ctx); err != nil {
		return out, err
	}

	out.Admins = make([]AdminAccountRow, 0)
	out.AllUsers = make([]AdminAccountRow, 0, len(allUsersRaw))
	for _, u := range allUsersRaw {
		rn, err := rbac.UserRole(ctx, &u)
		if err != nil {
			return out, err
		}
		perms, err := rbac.UserPermissions(ctx, &u)
		if err != nil {
			return out, err
		}
		scope, assigned := rbac.HotelScopeAll, []int64{}
		if rn == models.RoleAdmin {
			if restricted, ids, err := rbac.AdminHotelScope(ctx, &u); err != nil {
				return out, err
			} else if restricted {
				scope, assigned = rbac.HotelScopeAssigned, ids
			}
		}
		row := AdminAccountRow{
			ID: u.ID, Name: u.Name, Email: u.Email, Role: rn,
			Permissions: perms, HotelScope: scope, AssignedHotelIDs: assigned,
		}
		out.AllUsers = append(out.AllUsers, row)
		if rn == models.RoleSuperAdmin || rn == models.RoleAdmin {
			out.Admins = append(out.Admins, row)
		}
	}
	return out, nil
}

func (s *AdminCoreService) CreateAdmin(ctx context.Context, in AdminAccountInput, rawPassword string) (int64, string, string, error) {
	email := strings.TrimSpace(strings.ToLower(in.Email))
	if dup, err := s.users.EmailExistsExcept(ctx, email, 0); err != nil {
		return 0, "", "", err
	} else if dup {
		return 0, "", "", &ValidationError{Field: "email", Message: "An account with this email already exists."}
	}
	roleName := strings.TrimSpace(strings.ToLower(in.Role))
	if roleName == "" {
		roleName = models.RoleAdmin
	}
	dbRole, err := s.users.FindRoleByName(ctx, roleName)
	if err != nil {
		return 0, "", "", err
	}
	if dbRole == nil {
		return 0, "", "", &ValidationError{Field: "role", Message: "The selected role does not exist in the database."}
	}
	targetRole := dbRole.Name
	hashed, err := hash.Make(ctx, rawPassword)
	if err != nil {
		return 0, "", "", err
	}
	scope := rbac.HotelScopeAll
	if targetRole == models.RoleAdmin {
		scope = normScope(in.HotelScope)
	}
	var newID int64
	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		uid, err := s.users.InsertAdminUser(txCtx, strings.TrimSpace(in.Name), email, hashed, dbRole.ID, scope)
		if err != nil {
			return err
		}
		newID = uid
		if targetRole == models.RoleSuperAdmin {
			return nil
		}
		if err := s.users.SyncUserPermissions(txCtx, uid, in.Permissions); err != nil {
			return err
		}
		if targetRole == models.RoleAdmin {
			return s.users.SyncAdminHotels(txCtx, uid, scope, in.AssignedHotelIDs)
		}
		return nil
	})
	return newID, targetRole, scope, err
}

func normScope(raw string) string {
	if strings.TrimSpace(strings.ToLower(raw)) == rbac.HotelScopeAssigned {
		return rbac.HotelScopeAssigned
	}
	return rbac.HotelScopeAll
}
