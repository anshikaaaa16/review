package users

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/audit"
	"app/models"
	"app/repositories"
	"app/services"
)

type CreateUserForm struct {
	Name             string   `json:"name"`
	Email            string   `json:"email"`
	Password         string   `json:"password"`
	Role             string   `json:"role"`
	Permissions      []string `json:"permissions"`
	HotelScope       string   `json:"hotel_scope"`
	AssignedHotelIDs []int64  `json:"assigned_hotel_ids"`
}

func (f *CreateUserForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Password, rule.Required, rule.Min(8)),
	)
}

type UpdateUserForm struct {
	Name             string   `json:"name"`
	Email            string   `json:"email"`
	Password         *string  `json:"password"`
	Role             string   `json:"role"`
	Permissions      []string `json:"permissions"`
	HotelScope       string   `json:"hotel_scope"`
	AssignedHotelIDs []int64  `json:"assigned_hotel_ids"`
}

func (f *UpdateUserForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
	)
}

func parseUserID(r *web.Request) (int64, bool) {
	raw := r.PathValue("user")
	if raw == "" {
		raw = r.PathValue("admin")
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	return id, err == nil && id > 0
}

func Index(r *web.Request) *web.Response {
	page, _ := strconv.Atoi(strings.TrimSpace(r.URL.Query().Get("page")))
	perPage, _ := strconv.Atoi(strings.TrimSpace(r.URL.Query().Get("per_page")))
	filter := services.UserFilter{
		Query:      strings.TrimSpace(r.URL.Query().Get("q")),
		Role:       strings.TrimSpace(r.URL.Query().Get("role")),
		Permission: strings.TrimSpace(r.URL.Query().Get("permission")),
		Page:       page,
		PerPage:    perPage,
	}
	data, err := services.From(r).Users.List(r, filter)
	if err != nil {
		return web.Fail(err)
	}
	tab := strings.TrimSpace(r.URL.Query().Get("tab"))
	if tab != "roles" && tab != "permissions" {
		tab = "users"
	}
	if r.WantsJSON() && r.Header.Get("X-Inertia") == "" {
		return web.JSON(map[string]any{
			"users":               data.Users,
			"paginated_users":     data.PaginatedUsers,
			"pagination":          data.Pagination,
			"admins":              data.Admins,
			"all_users":           data.Users,
			"roles":               data.RoleRows,
			"all_roles":           data.AllRoles,
			"all_permissions":     data.AllPermissions,
			"every_permission":    data.AllPermissions,
			"default_admin_perms": data.DefaultAdminPerms,
			"role_default_perms":  data.RoleDefaultPerms,
			"all_hotels":          data.AllHotels,
			"filters":             map[string]string{"q": filter.Query, "role": filter.Role, "permission": filter.Permission},
		})
	}
	props := inertia.Props{
		"users":            data.PaginatedUsers,
		"pagination":       data.Pagination,
		"roleCounts":       data.RoleCounts,
		"totalUsers":       data.TotalUsers,
		"adminsCount":      data.AdminsCount,
		"superAdminCount":  data.SuperAdminCount,
		"rolesCount":       len(data.RoleRows),
		"permissionsCount": len(data.AllPermissions),
		"initialTab":       tab,
		"filters":          map[string]string{"q": filter.Query, "role": filter.Role, "permission": filter.Permission},
		// Lazy on-demand props: only fetched when the user clicks Roles, Permissions, Filter, or Add/Edit modals.
		"roles": inertia.Optional(func(context.Context) ([]services.RoleRow, error) {
			return data.RoleRows, nil
		}),
		"allPermissions": inertia.Optional(func(context.Context) ([]models.Permission, error) {
			return data.AllPermissions, nil
		}),
		"allHotels": inertia.Optional(func(context.Context) ([]repositories.HotelOption, error) {
			return data.AllHotels, nil
		}),
	}
	if tab == "roles" {
		props["roles"] = data.RoleRows
	}
	if tab == "permissions" {
		props["allPermissions"] = data.AllPermissions
	}
	return inertia.Render("Admin/Admins/Index", props)
}

func Show(r *web.Request) *web.Response {
	id, ok := parseUserID(r)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	userRow, permDetails, err := services.From(r).Users.FindByID(r, id)
	if err != nil {
		if errors.Is(err, services.ErrNotFound) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	return web.JSON(map[string]any{
		"user":               userRow,
		"permission_details": permDetails,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[CreateUserForm]()
	if err != nil {
		return web.Fail(err)
	}
	newID, roleRec, scope, err := services.From(r).Users.Create(r, services.UserAccountInput{
		Name: form.Name, Email: form.Email, Role: form.Role, HotelScope: form.HotelScope,
		Permissions: form.Permissions, AssignedHotelIDs: form.AssignedHotelIDs,
	}, form.Password)
	if err != nil {
		var ve *services.ValidationError
		if errors.As(err, &ve) {
			return web.Invalid(ve.Field, ve.Message)
		}
		return web.Fail(err)
	}
	email := strings.TrimSpace(strings.ToLower(form.Email))
	action := "user.created"
	if roleRec.IsSuperAdmin {
		action = "superadmin.created"
	}
	summary := fmt.Sprintf("Created %s account %s (%s) [scope: %s]", roleRec.Name, strings.TrimSpace(form.Name), email, scope)
	flash := fmt.Sprintf("New %s account created.", roleRec.Name)
	audit.Record(r, audit.Entry{
		EntityType: "user", EntityID: audit.Int64Ptr(newID), Action: action, Summary: summary,
		NewValues: map[string]any{"name": strings.TrimSpace(form.Name), "email": email, "role": roleRec.Name, "hotel_scope": scope, "permissions": form.Permissions, "assigned_hotel_ids": form.AssignedHotelIDs},
	})
	if r.WantsJSON() && r.Header.Get("X-Inertia") == "" {
		createdRow, _, _ := services.From(r).Users.FindByID(r, newID)
		return web.JSON(map[string]any{
			"id":      newID,
			"role":    roleRec.Name,
			"user":    createdRow,
			"message": flash,
		}).WithStatus(http.StatusCreated)
	}
	inertia.Flash(r, "success", flash)
	return web.Redirect("/admin/users")
}

func Update(r *web.Request) *web.Response {
	id, ok := parseUserID(r)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[UpdateUserForm]()
	if err != nil {
		return web.Fail(err)
	}
	oldSnap, roleRec, scope, assigned, err := services.From(r).Users.Update(r, models.CurrentUser(r), id, services.UserAccountInput{
		Name: form.Name, Email: form.Email, Password: form.Password, Role: form.Role,
		HotelScope: form.HotelScope, Permissions: form.Permissions, AssignedHotelIDs: form.AssignedHotelIDs,
	})
	if err != nil {
		if errors.Is(err, services.ErrNotFound) {
			return web.Abort(http.StatusNotFound)
		}
		var ve *services.ValidationError
		if errors.As(err, &ve) {
			return web.Invalid(ve.Field, ve.Message)
		}
		return web.Fail(err)
	}
	email := strings.TrimSpace(strings.ToLower(form.Email))
	audit.Record(r, audit.Entry{
		EntityType: "user", EntityID: audit.Int64Ptr(id), Action: "user.permissions_updated",
		Summary:   fmt.Sprintf("Updated %s %s (%s) [scope: %s]", roleRec.Name, strings.TrimSpace(form.Name), email, scope),
		OldValues: oldSnap,
		NewValues: map[string]any{"name": strings.TrimSpace(form.Name), "email": email, "role": roleRec.Name, "permissions": form.Permissions, "hotel_scope": scope, "assigned_hotel_ids": assigned},
	})
	if r.WantsJSON() && r.Header.Get("X-Inertia") == "" {
		return web.JSON(map[string]any{"message": "Account updated.", "role": roleRec.Name})
	}
	inertia.Flash(r, "success", "User account updated.")
	return web.Redirect("/admin/users")
}

func Destroy(r *web.Request) *web.Response {
	id, ok := parseUserID(r)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	target, role, err := services.From(r).Users.Delete(r, models.CurrentUser(r), id)
	if err != nil {
		if errors.Is(err, services.ErrNotFound) {
			return web.Abort(http.StatusNotFound)
		}
		var ve *services.ValidationError
		if errors.As(err, &ve) {
			return web.Invalid(ve.Field, ve.Message)
		}
		return web.Fail(err)
	}
	audit.Record(r, audit.Entry{
		EntityType: "user", EntityID: audit.Int64Ptr(target.ID), Action: "user.deleted",
		Summary:   fmt.Sprintf("Deleted %s account %s (%s)", role, target.Name, target.Email),
		OldValues: map[string]any{"name": target.Name, "email": target.Email, "role": role},
	})
	if r.WantsJSON() && r.Header.Get("X-Inertia") == "" {
		return web.NoContent()
	}
	inertia.Flash(r, "success", "Account deleted.")
	return web.Redirect("/admin/users")
}
