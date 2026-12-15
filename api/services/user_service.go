package services

import (
	"context"
	"slices"
	"strings"

	"app/models"
	"app/rbac"
	"app/repositories"
)

type UserAccountRow struct {
	ID               int64    `json:"id"`
	Name             string   `json:"name"`
	Email            string   `json:"email"`
	Role             string   `json:"role"`
	RoleID           *int64   `json:"role_id"`
	IsSuperAdmin     bool     `json:"is_superadmin"`
	PortalAccess     string   `json:"portal_access"`
	Permissions      []string `json:"permissions"`
	HotelScope       string   `json:"hotel_scope"`
	AssignedHotelIDs []int64  `json:"assigned_hotel_ids"`
}

type UserFilter struct {
	Query      string
	Role       string
	Permission string
	Page       int
	PerPage    int
}

type PaginationMeta struct {
	Page     int `json:"page"`
	PerPage  int `json:"per_page"`
	Total    int `json:"total"`
	LastPage int `json:"last_page"`
	From     int `json:"from"`
	To       int `json:"to"`
}

type UserAccountInput struct {
	Name, Email, Role, HotelScope string
	Password                      *string
	Permissions                   []string
	AssignedHotelIDs              []int64
}

type UserDirectoryData struct {
	Users             []UserAccountRow
	PaginatedUsers    []UserAccountRow
	Pagination        PaginationMeta
	Admins            []UserAccountRow
	RoleCounts        map[string]int
	TotalUsers        int
	AdminsCount       int
	SuperAdminCount   int
	RoleRows          []RoleRow
	AllRoles          []models.Role
	AllPermissions    []models.Permission
	DefaultAdminPerms []string
	RoleDefaultPerms  map[string][]string
	AllHotels         []repositories.HotelOption
}

type UserService struct {
	tx    repositories.TxRunner
	users repositories.UserRepository
	roles repositories.RoleRepository
}

func NewUserService(tx repositories.TxRunner, users repositories.UserRepository, roles repositories.RoleRepository) *UserService {
	return &UserService{tx: tx, users: users, roles: roles}
}

// List loads users, roles, permissions, and admin scopes in O(1) batch queries (no N+1).
func (s *UserService) List(ctx context.Context, filter UserFilter) (UserDirectoryData, error) {
	var out UserDirectoryData
	rawUsers, err := s.users.ListAllUsers(ctx)
	if err != nil {
		return out, err
	}
	if out.AllRoles, err = s.roles.ListRoles(ctx); err != nil {
		return out, err
	}
	if out.AllPermissions, err = s.roles.ListAllPermissions(ctx); err != nil {
		return out, err
	}
	if out.RoleDefaultPerms, err = s.roles.ListAllRoleDefaultPermissions(ctx); err != nil {
		return out, err
	}
	if out.AllHotels, err = s.users.ListHotelOptions(ctx); err != nil {
		return out, err
	}
	overrides, err := s.users.ListAllUserPermissionOverrides(ctx)
	if err != nil {
		return out, err
	}
	hotelLinks, err := s.users.ListAllAdminHotelLinks(ctx)
	if err != nil {
		return out, err
	}

	out.DefaultAdminPerms = out.RoleDefaultPerms["admin"]
	if out.DefaultAdminPerms == nil {
		out.DefaultAdminPerms = []string{}
	}

	roleByID := make(map[int64]models.Role, len(out.AllRoles))
	for _, r := range out.AllRoles {
		roleByID[r.ID] = r
	}
	allPermNames := make([]string, 0, len(out.AllPermissions))
	for _, p := range out.AllPermissions {
		allPermNames = append(allPermNames, p.Name)
	}
	slices.Sort(allPermNames)

	ovByUser := make(map[int64]map[string]bool)
	for _, ov := range overrides {
		if ovByUser[ov.UserID] == nil {
			ovByUser[ov.UserID] = make(map[string]bool)
		}
		ovByUser[ov.UserID][ov.PermName] = ov.Granted
	}
	hotelsByAdmin := make(map[int64][]int64)
	for _, l := range hotelLinks {
		hotelsByAdmin[l.AdminID] = append(hotelsByAdmin[l.AdminID], l.HotelID)
	}

	q := strings.TrimSpace(strings.ToLower(filter.Query))
	roleFilter := strings.TrimSpace(strings.ToLower(filter.Role))
	permFilter := strings.TrimSpace(filter.Permission)

	out.Users = make([]UserAccountRow, 0, len(rawUsers))
	out.Admins = make([]UserAccountRow, 0)
	out.RoleCounts = map[string]int{"all": len(rawUsers), "none": 0}
	out.TotalUsers = len(rawUsers)
	for _, r := range out.AllRoles {
		out.RoleCounts[r.Name] = 0
	}

	for _, u := range rawUsers {
		r, hasRole := models.Role{}, false
		if u.RoleID != nil {
			r, hasRole = roleByID[*u.RoleID]
		}
		if hasRole {
			out.RoleCounts[r.Name]++
			if r.IsSuperAdmin {
				out.SuperAdminCount++
			}
			if r.PortalAccess == "admin" {
				out.AdminsCount++
			}
		} else {
			out.RoleCounts["none"]++
		}
		perms := resolveBatchPermissions(hasRole, r, allPermNames, out.RoleDefaultPerms[r.Name], ovByUser[u.ID])
		scope, assigned := rbac.HotelScopeAll, []int64{}
		if hasRole && r.PortalAccess == "admin" && !r.IsSuperAdmin && u.HotelScope == rbac.HotelScopeAssigned {
			scope = rbac.HotelScopeAssigned
			if ids := hotelsByAdmin[u.ID]; ids != nil {
				assigned = ids
			}
		}

		row := UserAccountRow{
			ID: u.ID, Name: u.Name, Email: u.Email, Role: r.Name, RoleID: u.RoleID,
			IsSuperAdmin: r.IsSuperAdmin, PortalAccess: r.PortalAccess,
			Permissions: perms, HotelScope: scope, AssignedHotelIDs: assigned,
		}
		if !matchesUserFilter(row, q, roleFilter, permFilter) {
			continue
		}
		out.Users = append(out.Users, row)
		if hasRole && r.PortalAccess == "admin" {
			out.Admins = append(out.Admins, row)
		}
	}

	// Build RoleRows from the already-loaded data (zero duplicate DB queries!).
	userCountByRole := make(map[int64]int64, len(out.AllRoles))
	for _, u := range rawUsers {
		if u.RoleID != nil {
			userCountByRole[*u.RoleID]++
		}
	}
	out.RoleRows = make([]RoleRow, 0, len(out.AllRoles))
	for _, r := range out.AllRoles {
		rp := out.RoleDefaultPerms[r.Name]
		if r.IsSuperAdmin {
			rp = allPermNames
		}
		if rp == nil {
			rp = []string{}
		}
		out.RoleRows = append(out.RoleRows, RoleRow{
			Role:        r,
			UsersCount:  userCountByRole[r.ID],
			Permissions: rp,
		})
	}

	// Clean server-side pagination over the matched users list.
	perPage := filter.PerPage
	if perPage <= 0 {
		perPage = 10
	}
	if perPage > 100 {
		perPage = 100
	}
	total := len(out.Users)
	lastPage := max((total+perPage-1)/perPage, 1)
	page := filter.Page
	if page < 1 {
		page = 1
	}
	if page > lastPage {
		page = lastPage
	}
	start := (page - 1) * perPage
	end := min(start+perPage, total)
	from, to := 0, 0
	if total > 0 {
		from, to = start+1, end
		out.PaginatedUsers = out.Users[start:end]
	} else {
		out.PaginatedUsers = []UserAccountRow{}
	}
	out.Pagination = PaginationMeta{
		Page: page, PerPage: perPage, Total: total, LastPage: lastPage, From: from, To: to,
	}

	return out, nil
}

func (s *UserService) FindByID(ctx context.Context, userID int64) (*UserAccountRow, []models.Permission, error) {
	u, err := s.users.FindUserByID(ctx, userID)
	if err != nil || u == nil {
		if err == nil {
			err = ErrNotFound
		}
		return nil, nil, err
	}
	snap, err := rbac.Resolve(ctx, u)
	if err != nil {
		return nil, nil, err
	}
	scope, assigned := rbac.HotelScopeAll, []int64{}
	if snap.Role != nil && snap.Role.PortalAccess == "admin" && !snap.Role.IsSuperAdmin {
		if rest, ids, err := rbac.AdminHotelScope(ctx, u); err == nil && rest {
			scope, assigned = rbac.HotelScopeAssigned, ids
		}
	}
	roleName, portal, isSuper := "", "", false
	if snap.Role != nil {
		roleName, portal, isSuper = snap.Role.Name, snap.Role.PortalAccess, snap.Role.IsSuperAdmin
	}
	row := &UserAccountRow{
		ID: u.ID, Name: u.Name, Email: u.Email, Role: roleName, RoleID: u.RoleID,
		IsSuperAdmin: isSuper, PortalAccess: portal, Permissions: slices.Clone(snap.Permissions),
		HotelScope: scope, AssignedHotelIDs: assigned,
	}
	return row, slices.Clone(snap.Items), nil
}

func resolveBatchPermissions(hasRole bool, r models.Role, allPerms, roleDefaults []string, overrides map[string]bool) []string {
	if !hasRole {
		return []string{}
	}
	if r.IsSuperAdmin {
		return slices.Clone(allPerms)
	}
	set := make(map[string]bool, len(roleDefaults))
	for _, p := range roleDefaults {
		set[p] = true
	}
	for p, granted := range overrides {
		if granted {
			set[p] = true
		} else {
			delete(set, p)
		}
	}
	out := make([]string, 0, len(set))
	for p := range set {
		out = append(out, p)
	}
	slices.Sort(out)
	return out
}

func matchesUserFilter(row UserAccountRow, q, roleFilter, permFilter string) bool {
	if roleFilter != "" && roleFilter != "all" {
		if roleFilter == "none" && row.Role != "" {
			return false
		}
		if roleFilter != "none" && !strings.EqualFold(row.Role, roleFilter) {
			return false
		}
	}
	if permFilter != "" && !slices.Contains(row.Permissions, permFilter) {
		return false
	}
	if q != "" {
		hay := strings.ToLower(row.Name + " " + row.Email + " " + row.Role)
		if !strings.Contains(hay, q) {
			return false
		}
	}
	return true
}
